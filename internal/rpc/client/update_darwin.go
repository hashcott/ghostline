//go:build darwin

package client

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/updater"
)

const (
	darwinAppsDir      = "/Applications"
	darwinDittoPath    = "/usr/bin/ditto"
	darwinCodesignPath = "/usr/bin/codesign"
	darwinChownPath    = "/usr/sbin/chown"

	prepareCallTimeout = 15 * time.Minute
	cancelCallTimeout  = 10 * time.Second
)

func (c *Conn) quit() {
	c.mu.Lock()
	fn := c.onQuit
	c.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// darwinSwapper encapsulates the macOS GUI's atomic /Applications/Ghostline.app
// swap and osascript administrator fallback. System calls are struct fields so
// unit tests run without root or touching /Applications.
type darwinSwapper struct {
	appsDir        string
	pid            int
	uid            int
	ditto          func(ctx context.Context, src, dst string) error
	codesignVerify func(ctx context.Context, appPath string) error
	rename         func(oldpath, newpath string) error
	removeAll      func(path string) error
	runAdmin       func(name string, args ...string) error
}

func newDarwinSwapper() *darwinSwapper {
	return &darwinSwapper{
		appsDir:        darwinAppsDir,
		pid:            os.Getpid(),
		uid:            os.Getuid(),
		ditto:          defaultDarwinDitto,
		codesignVerify: defaultDarwinCodesignVerify,
		rename:         os.Rename,
		removeAll:      os.RemoveAll,
		runAdmin:       defaultDarwinAdmin,
	}
}

func (sw *darwinSwapper) resolved() *darwinSwapper {
	if sw == nil {
		return newDarwinSwapper()
	}
	out := *sw
	if out.appsDir == "" {
		out.appsDir = darwinAppsDir
	}
	if out.pid == 0 {
		out.pid = os.Getpid()
	}
	if out.uid == 0 {
		out.uid = os.Getuid()
	}
	if out.ditto == nil {
		out.ditto = defaultDarwinDitto
	}
	if out.codesignVerify == nil {
		out.codesignVerify = defaultDarwinCodesignVerify
	}
	if out.rename == nil {
		out.rename = os.Rename
	}
	if out.removeAll == nil {
		out.removeAll = os.RemoveAll
	}
	if out.runAdmin == nil {
		out.runAdmin = defaultDarwinAdmin
	}
	return &out
}

func (s *Service) installUpdate() error {
	if !s.inst.inFlight.CompareAndSwap(false, true) {
		return errors.New("update: installation already in progress")
	}
	defer s.inst.inFlight.Store(false)

	pctx, cancel := context.WithTimeout(context.Background(), prepareCallTimeout)
	defer cancel()

	var staged updater.StagedUpdate
	if err := s.call(pctx, "PrepareUpdate", &staged); err != nil {
		return err
	}
	if staged.AppPath == "" {
		s.cancelStagedUpdate()
		return errors.New("update: daemon returned empty staged app path")
	}

	sw := s.inst.swapper.resolved()
	hadTarget, elevated, backupApp, targetApp, newApp, err := sw.swapAppBundle(context.Background(), staged.AppPath)
	if err != nil {
		s.cancelStagedUpdate()
		return err
	}

	if err := s.call(context.Background(), "CommitUpdate", nil); err != nil {
		rbErr := sw.rollbackSwap(targetApp, newApp, backupApp, hadTarget, elevated)
		s.cancelStagedUpdate()
		if rbErr != nil {
			return fmt.Errorf("update: commit failed (%w); rollback also failed (%v)", err, rbErr)
		}
		return err
	}

	if hadTarget {
		if err := sw.removeAll(backupApp); err != nil && s.log != nil {
			s.log.Warn("update: remove backup app", "path", backupApp, "err", err)
		}
	}
	s.conn.quit()
	return nil
}

func (s *Service) cancelStagedUpdate() {
	ctx, cancel := context.WithTimeout(context.Background(), cancelCallTimeout)
	defer cancel()
	_ = s.call(ctx, "CancelStagedUpdate", nil)
}

func (sw *darwinSwapper) swapAppBundle(ctx context.Context, stagedApp string) (hadTarget, elevated bool, backupApp, targetApp, newApp string, err error) {
	if err := checkRealDir(sw.appsDir, "applications directory"); err != nil {
		return false, false, "", "", "", err
	}
	if err := checkRealDir(stagedApp, "staged app bundle"); err != nil {
		return false, false, "", "", "", err
	}

	targetApp = filepath.Join(sw.appsDir, brand.AppName+".app")
	newApp = filepath.Join(sw.appsDir, fmt.Sprintf(".%s.app.new.%d", brand.AppName, sw.pid))
	backupApp = filepath.Join(sw.appsDir, fmt.Sprintf(".%s.app.old.%d", brand.AppName, sw.pid))

	fi, statErr := os.Lstat(targetApp)
	switch {
	case statErr == nil:
		if fi.Mode()&os.ModeSymlink != 0 {
			return false, false, "", "", "", fmt.Errorf("update: refusing to replace symlink %s", targetApp)
		}
		if !fi.IsDir() {
			return false, false, "", "", "", fmt.Errorf("update: %s is not a directory", targetApp)
		}
		hadTarget = true
	case errors.Is(statErr, os.ErrNotExist):
		hadTarget = false
	default:
		return false, false, "", "", "", fmt.Errorf("update: inspect %s: %w", targetApp, statErr)
	}

	_ = sw.removeAll(newApp)
	_ = sw.removeAll(backupApp)

	needElevate := false
	if err := sw.ditto(ctx, stagedApp, newApp); err != nil {
		_ = sw.removeAll(newApp)
		if isPermErr(err) {
			needElevate = true
		} else {
			return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: copy app bundle: %w", err)
		}
	}

	if !needElevate {
		if err := sw.codesignVerify(ctx, newApp); err != nil {
			_ = sw.removeAll(newApp)
			return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: verify app signature: %w", err)
		}

		if hadTarget {
			if err := sw.rename(targetApp, backupApp); err != nil {
				_ = sw.removeAll(newApp)
				if isPermErr(err) {
					needElevate = true
				} else {
					return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: move existing app aside: %w", err)
				}
			}
		}

		if !needElevate {
			if err := sw.rename(newApp, targetApp); err != nil {
				var rbErr error
				if hadTarget {
					rbErr = sw.rename(backupApp, targetApp)
				}
				_ = sw.removeAll(newApp)
				if isPermErr(err) && (!hadTarget || rbErr == nil) {
					needElevate = true
				} else if rbErr != nil {
					return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: move new app into place: %w (rollback failed: %v)", err, rbErr)
				} else {
					return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: move new app into place: %w", err)
				}
			}
		}
	}

	if needElevate {
		script := elevatedSwapScript(sw.appsDir, stagedApp, targetApp, newApp, backupApp, sw.uid)
		if err := sw.runOsascript(script); err != nil {
			return hadTarget, false, backupApp, targetApp, newApp, fmt.Errorf("update: administrator app swap failed: %w", err)
		}
		return hadTarget, true, backupApp, targetApp, newApp, nil
	}

	return hadTarget, false, backupApp, targetApp, newApp, nil
}

func (sw *darwinSwapper) rollbackSwap(targetApp, newApp, backupApp string, hadTarget, elevated bool) error {
	if elevated {
		return sw.runOsascript(elevatedRollbackScript(targetApp, newApp, backupApp, hadTarget))
	}
	if !hadTarget {
		return sw.removeAll(targetApp)
	}
	_ = sw.removeAll(newApp)
	if err := sw.rename(targetApp, newApp); err != nil {
		return err
	}
	if err := sw.rename(backupApp, targetApp); err != nil {
		_ = sw.rename(newApp, targetApp)
		return err
	}
	_ = sw.removeAll(newApp)
	return nil
}

func (sw *darwinSwapper) runOsascript(script string) error {
	return sw.runAdmin(darwinOsascriptPath,
		"-e", "on run argv",
		"-e", "do shell script (item 1 of argv) with administrator privileges",
		"-e", "end run",
		"--", script)
}

func checkRealDir(p, label string) error {
	fi, err := os.Lstat(p)
	if err != nil {
		return fmt.Errorf("update: inspect %s %s: %w", label, p, err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("update: symlink not allowed for %s: %s", label, p)
	}
	if !fi.IsDir() {
		return fmt.Errorf("update: %s is not a directory: %s", label, p)
	}
	return nil
}

func isPermErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "operation not permitted") || strings.Contains(msg, "permission denied")
}

func elevatedSwapScript(appsDir, stagedApp, targetApp, newApp, backupApp string, guiUID int) string {
	qApps := shellQuote(appsDir)
	qStaged := shellQuote(stagedApp)
	qTarget := shellQuote(targetApp)
	qNew := shellQuote(newApp)
	qBackup := shellQuote(backupApp)
	stalePrefix := shellQuote(filepath.Join(appsDir, "."+brand.AppName+".app.old."))
	chownBackup := ""
	if guiUID > 0 {
		chownBackup = fmt.Sprintf(`%s -R %d %s || true; `, darwinChownPath, guiUID, qBackup)
	}
	return fmt.Sprintf(
		`set -e; `+
			`[ ! -L %s ] && [ -d %s ] && [ ! -L %s ] && [ ! -L %s ] && [ -d %s ]; `+
			`for stale in %s[0-9]*; do if [ -e "$stale" ] && [ ! -L "$stale" ]; then rm -rf "$stale"; fi; done; `+
			`rm -rf %s %s; `+
			`%s %s %s; `+
			`%s --verify --deep --strict %s || { rm -rf %s; exit 1; }; `+
			`if [ -e %s ]; then `+
			`mv %s %s; `+
			`if ! mv %s %s; then mv %s %s || true; rm -rf %s; exit 1; fi; `+
			`%s`+
			`else `+
			`mv %s %s; `+
			`fi`,
		qApps, qApps, qTarget, qStaged, qStaged,
		stalePrefix,
		qNew, qBackup,
		darwinDittoPath, qStaged, qNew,
		darwinCodesignPath, qNew, qNew,
		qTarget,
		qTarget, qBackup,
		qNew, qTarget, qBackup, qTarget, qNew,
		chownBackup,
		qNew, qTarget,
	)
}

func elevatedRollbackScript(targetApp, newApp, backupApp string, hadTarget bool) string {
	qTarget := shellQuote(targetApp)
	qNew := shellQuote(newApp)
	qBackup := shellQuote(backupApp)
	if !hadTarget {
		return fmt.Sprintf(`set -e; rm -rf %s %s`, qTarget, qNew)
	}
	return fmt.Sprintf(
		`set -e; rm -rf %s; if [ -e %s ]; then mv %s %s; if ! mv %s %s; then mv %s %s || true; exit 1; fi; rm -rf %s; fi`,
		qNew, qBackup, qTarget, qNew, qBackup, qTarget, qNew, qTarget, qNew,
	)
}

func defaultDarwinDitto(ctx context.Context, src, dst string) error {
	return runDarwinCmd(ctx, darwinDittoPath, src, dst)
}

func defaultDarwinCodesignVerify(ctx context.Context, appPath string) error {
	return runDarwinCmd(ctx, darwinCodesignPath, "--verify", "--deep", "--strict", appPath)
}

func defaultDarwinAdmin(name string, args ...string) error {
	// No short timeout: the user may take time entering Touch ID or password.
	return runDarwinCmd(context.Background(), name, args...)
}

func runDarwinCmd(ctx context.Context, name string, args ...string) error {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s %s: %w: %s", filepath.Base(name), strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("%s %s: %w", filepath.Base(name), strings.Join(args, " "), err)
	}
	return nil
}
