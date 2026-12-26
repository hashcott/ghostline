//go:build darwin

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/core"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/rpc"
	"github.com/hashcott/ghostline/internal/updater"
)

const (
	darwinStageDir      = "/Library/Application Support/Ghostline/update"
	darwinDaemonDst     = "/Library/Application Support/Ghostline/bin/ghostlined"
	darwinAppPath       = "/Applications/Ghostline.app"
	darwinLaunchctlPath = "/bin/launchctl"
	darwinOpenPath      = "/usr/bin/open"

	prepareUpdateTimeout = 15 * time.Minute
	guiExitWaitTimeout   = 5 * time.Second
	guiTermWaitTimeout   = 2 * time.Second
	guiExitPollInterval  = 50 * time.Millisecond
	replyFlushGraceDelay = 250 * time.Millisecond
	reopenGUIAttempts    = 3
	reopenGUIRetryDelay  = 500 * time.Millisecond
)

type stagerAPI interface {
	Prepare(ctx context.Context, tag string) (updater.StagedUpdate, error)
	Commit(wasConnected bool, callerUID uint32) error
	Cancel()
	CleanStale()
}

type daemonUpdater struct {
	stager       stagerAPI
	announcedTag func() string
	isConnected  func() bool
	stopDaemon   func()
	log          *slog.Logger

	waitTimeout     time.Duration
	termTimeout     time.Duration
	pollEvery       time.Duration
	replyFlushDelay time.Duration
	pidAlive        func(pid int) bool
	pidTerm         func(pid int) error
	sleep           func(time.Duration)

	restarting atomic.Bool
}

func selfUpdateCapable(a Args) bool {
	return a.DataDir == ""
}

// newDaemonUpdater wires the macOS root-side update stager for the production
// launchd layout. In --data-dir dev/test mode it returns nil so tests never
// touch /Library/Application Support/Ghostline.
func newDaemonUpdater(a Args, p platform.Deps, c *core.Core, stopDaemon func(), log *slog.Logger) *daemonUpdater {
	if a.DataDir != "" {
		return nil
	}
	stager := &updater.DarwinStager{
		DownloadDir:    filepath.Join(p.Paths.DataDir, "update-dl"),
		StageDir:       darwinStageDir,
		DaemonDst:      darwinDaemonDst,
		CurrentVersion: brand.Version,
		Emit: func(pr app.UpdateProgress) {
			c.Bus.Emit(app.EventUpdateProgress, pr)
		},
		SavePostUpdate: c.SetPostUpdateState,
	}
	return &daemonUpdater{
		stager:       stager,
		announcedTag: c.AnnouncedTag,
		isConnected:  c.IsConnected,
		stopDaemon:   stopDaemon,
		log:          log,
		waitTimeout:     guiExitWaitTimeout,
		termTimeout:     guiTermWaitTimeout,
		pollEvery:       guiExitPollInterval,
		replyFlushDelay: replyFlushGraceDelay,
		pidAlive:        defaultPIDAlive,
		pidTerm:         defaultPIDTerm,
		sleep:           time.Sleep,
	}
}

func (u *daemonUpdater) cleanStale() {
	if u == nil || u.stager == nil {
		return
	}
	u.stager.CleanStale()
}

func (u *daemonUpdater) wrapHandler(base rpc.Handler) rpc.Handler {
	if u == nil {
		return base
	}
	return func(ctx context.Context, method string, args []json.RawMessage) (json.RawMessage, error) {
		switch method {
		case "PrepareUpdate":
			if len(args) != 0 {
				return nil, fmt.Errorf("rpc: %s takes 0 arguments, got %d", method, len(args))
			}
			if u.restarting.Load() {
				return nil, errors.New("daemon is restarting for update")
			}
			pctx, cancel := context.WithTimeout(ctx, prepareUpdateTimeout)
			defer cancel()
			staged, err := u.stager.Prepare(pctx, u.announcedTag())
			if err != nil {
				return nil, err
			}
			return json.Marshal(staged)

		case "CommitUpdate":
			if len(args) != 0 {
				return nil, fmt.Errorf("rpc: %s takes 0 arguments, got %d", method, len(args))
			}
			if u.restarting.Load() {
				return nil, errors.New("daemon is restarting for update")
			}
			callerUID, _ := rpc.CallerUID(ctx)
			callerPID, hasPID := rpc.CallerPID(ctx)
			if err := u.stager.Commit(u.isConnected(), callerUID); err != nil {
				return nil, err
			}
			u.restarting.Store(true)
			go u.finishRestart(callerPID, hasPID)
			return json.RawMessage("null"), nil

		case "CancelStagedUpdate":
			if len(args) != 0 {
				return nil, fmt.Errorf("rpc: %s takes 0 arguments, got %d", method, len(args))
			}
			if !u.restarting.Load() {
				u.stager.Cancel()
			}
			return json.RawMessage("null"), nil

		default:
			return base(ctx, method, args)
		}
	}
}

func (u *daemonUpdater) finishRestart(callerPID int, hasPID bool) {
	waitTimeout := u.waitTimeout
	if waitTimeout <= 0 {
		waitTimeout = guiExitWaitTimeout
	}
	termTimeout := u.termTimeout
	if termTimeout <= 0 {
		termTimeout = guiTermWaitTimeout
	}
	if hasPID && callerPID > 0 && callerPID != os.Getpid() {
		u.waitForExit(callerPID, waitTimeout, termTimeout)
	} else if u.replyFlushDelay > 0 {
		sleep := u.sleep
		if sleep == nil {
			sleep = time.Sleep
		}
		sleep(u.replyFlushDelay)
	}
	if u.stopDaemon != nil {
		u.stopDaemon()
	}
}

func (u *daemonUpdater) waitForExit(pid int, waitTimeout, termTimeout time.Duration) {
	if pid <= 0 {
		return
	}
	alive := u.pidAlive
	if alive == nil {
		alive = defaultPIDAlive
	}
	term := u.pidTerm
	if term == nil {
		term = defaultPIDTerm
	}
	poll := u.pollEvery
	if poll <= 0 {
		poll = guiExitPollInterval
	}
	sleep := u.sleep
	if sleep == nil {
		sleep = time.Sleep
	}

	if waitUntilGone(pid, waitTimeout, poll, alive, sleep) {
		return
	}
	if u.log != nil {
		u.log.Info("update: GUI still alive after wait; sending SIGTERM", "pid", pid)
	}
	if err := term(pid); err != nil && !errors.Is(err, syscall.ESRCH) && u.log != nil {
		u.log.Warn("update: SIGTERM to GUI failed", "pid", pid, "err", err)
	}
	waitUntilGone(pid, termTimeout, poll, alive, sleep)
}

func waitUntilGone(pid int, timeout, poll time.Duration, alive func(int) bool, sleep func(time.Duration)) bool {
	if !alive(pid) {
		return true
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		sleep(poll)
		if !alive(pid) {
			return true
		}
	}
	return !alive(pid)
}

func defaultPIDAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func defaultPIDTerm(pid int) error {
	return syscall.Kill(pid, syscall.SIGTERM)
}

// reopenGUI launches /Applications/Ghostline.app inside uid's graphical user
// session after a daemon-driven self-update. Root (uid 0) is always skipped.
func reopenGUI(uid uint32, log *slog.Logger) {
	reopenGUIWith(uid, log, func(name string, args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg != "" {
				return fmt.Errorf("%w: %s", err, msg)
			}
			return err
		}
		return nil
	}, time.Sleep)
}

func reopenGUIWith(uid uint32, log *slog.Logger, run func(name string, args ...string) error, sleep func(time.Duration)) {
	if uid == 0 {
		return
	}
	uidStr := strconv.FormatUint(uint64(uid), 10)
	var lastErr error
	for attempt := 1; attempt <= reopenGUIAttempts; attempt++ {
		if err := run(darwinLaunchctlPath, "asuser", uidStr, darwinOpenPath, darwinAppPath); err == nil {
			if log != nil {
				log.Info("update: reopened GUI", "uid", uid)
			}
			return
		} else {
			lastErr = err
			if attempt < reopenGUIAttempts {
				sleep(reopenGUIRetryDelay)
			}
		}
	}
	if log != nil && lastErr != nil {
		log.Warn("update: failed to reopen GUI", "uid", uid, "err", lastErr)
	}
}
