//go:build darwin

package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/rpc"
	"github.com/hashcott/ghostline/internal/testutil"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

type fakeUpdateRPC struct {
	mu           sync.Mutex
	calls        []string
	staged       updater.StagedUpdate
	prepareErr   error
	commitErr    error
	cancelErr    error
	onPrepare    func()
	onCommitCall func()
}

func (f *fakeUpdateRPC) handle(_ context.Context, method string, _ []json.RawMessage) (json.RawMessage, error) {
	f.mu.Lock()
	f.calls = append(f.calls, method)
	staged := f.staged
	prepareErr := f.prepareErr
	commitErr := f.commitErr
	cancelErr := f.cancelErr
	onPrepare := f.onPrepare
	onCommit := f.onCommitCall
	f.mu.Unlock()

	switch method {
	case "PrepareUpdate":
		if onPrepare != nil {
			onPrepare()
		}
		if prepareErr != nil {
			return nil, prepareErr
		}
		return json.Marshal(staged)
	case "CommitUpdate":
		if onCommit != nil {
			onCommit()
		}
		if commitErr != nil {
			return nil, commitErr
		}
		return json.RawMessage("null"), nil
	case "CancelStagedUpdate":
		if cancelErr != nil {
			return nil, cancelErr
		}
		return json.RawMessage("null"), nil
	default:
		return nil, errors.New("unexpected method: " + method)
	}
}

func (f *fakeUpdateRPC) recorded() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.calls))
	copy(out, f.calls)
	return out
}

func startUpdateRPCServer(t *testing.T, f *fakeUpdateRPC) string {
	t.Helper()
	sock := testutil.SockPath(t)
	l, err := net.Listen("unix", sock)
	require.NoError(t, err)
	srv := rpc.NewServer(f.handle, "0.9.0-beta.5", func(net.Conn) error { return nil }, quiet())
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { _ = srv.Close() })
	return sock
}

func makeFakeAppBundle(t *testing.T, appPath, marker string) {
	t.Helper()
	macosDir := filepath.Join(appPath, "Contents", "MacOS")
	require.NoError(t, os.MkdirAll(macosDir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(appPath, "Contents", "Info.plist"), []byte(marker), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(macosDir, brand.AppName), []byte("gui-"+marker), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(macosDir, "ghostlined"), []byte("daemon-"+marker), 0o755))
}

func readAppMarker(t *testing.T, appPath string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info.plist"))
	require.NoError(t, err)
	return string(b)
}

func copyDirFakeDitto(_ context.Context, src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, info.Mode().Perm())
	})
}

func TestDarwinSwap_DirectSuccessAndCommit(t *testing.T) {
	appsDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, targetApp, "old")
	makeFakeAppBundle(t, stagedApp, "new")

	var steps []string
	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
		onCommitCall: func() {
			steps = append(steps, "commit")
		},
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() {
		quitCalled = true
		steps = append(steps, "quit")
	})

	var adminCalls [][]string
	s.inst.swapper = &darwinSwapper{
		appsDir: appsDir,
		pid:     4242,
		ditto: func(ctx context.Context, src, dst string) error {
			steps = append(steps, "ditto")
			require.Equal(t, stagedApp, src)
			return copyDirFakeDitto(ctx, src, dst)
		},
		codesignVerify: func(_ context.Context, appPath string) error {
			steps = append(steps, "codesign")
			require.Equal(t, filepath.Join(appsDir, ".Ghostline.app.new.4242"), appPath)
			return nil
		},
		rename: func(oldpath, newpath string) error {
			steps = append(steps, "rename:"+filepath.Base(oldpath)+"->"+filepath.Base(newpath))
			return os.Rename(oldpath, newpath)
		},
		removeAll: func(p string) error {
			if filepath.Base(p) == ".Ghostline.app.old.4242" {
				if _, err := os.Lstat(p); err == nil {
					steps = append(steps, "remove-backup")
				}
			}
			return os.RemoveAll(p)
		},
		runAdmin: func(name string, args ...string) error {
			adminCalls = append(adminCalls, append([]string{name}, args...))
			return nil
		},
	}

	require.NoError(t, s.InstallUpdate())
	require.Equal(t, []string{"PrepareUpdate", "CommitUpdate"}, rpcFake.recorded())
	require.Equal(t, []string{
		"ditto",
		"codesign",
		"rename:Ghostline.app->.Ghostline.app.old.4242",
		"rename:.Ghostline.app.new.4242->Ghostline.app",
		"commit",
		"remove-backup",
		"quit",
	}, steps)
	require.Empty(t, adminCalls)
	require.True(t, quitCalled)
	require.Equal(t, "new", readAppMarker(t, targetApp))
	_, err := os.Lstat(filepath.Join(appsDir, ".Ghostline.app.old.4242"))
	require.True(t, os.IsNotExist(err), "backup should be removed after commit")
}

// Review Focus #3: CommitUpdate failure after swap must roll back backup to
// /Applications/Ghostline.app and must NOT call onQuit().
func TestDarwinSwap_CommitFailsRollsBackApp(t *testing.T) {
	appsDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, targetApp, "old")
	makeFakeAppBundle(t, stagedApp, "new")

	commitBoom := errors.New("daemon binary replace failed")
	rpcFake := &fakeUpdateRPC{
		staged:    updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
		commitErr: commitBoom,
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() { quitCalled = true })

	s.inst.swapper = &darwinSwapper{
		appsDir:        appsDir,
		pid:            5151,
		ditto:          copyDirFakeDitto,
		codesignVerify: func(context.Context, string) error { return nil },
		rename:         os.Rename,
		removeAll:      os.RemoveAll,
		runAdmin: func(string, ...string) error {
			t.Fatal("unexpected admin call")
			return nil
		},
	}

	err := s.InstallUpdate()
	require.ErrorContains(t, err, commitBoom.Error())
	require.False(t, quitCalled, "onQuit must not be called when CommitUpdate fails")
	require.Equal(t, "old", readAppMarker(t, targetApp), "original app must be restored")
	_, err = os.Lstat(filepath.Join(appsDir, ".Ghostline.app.old.5151"))
	require.True(t, os.IsNotExist(err), "backup path should be moved back")
	_, err = os.Lstat(filepath.Join(appsDir, ".Ghostline.app.new.5151"))
	require.True(t, os.IsNotExist(err), "failed new app should be removed")
}

func TestDarwinSwap_EPERMFallsBackToOsascript(t *testing.T) {
	t.Run("rename EPERM succeeds via osascript and commits", func(t *testing.T) {
		appsDir := t.TempDir()
		stageDir := t.TempDir()
		targetApp := filepath.Join(appsDir, brand.AppName+".app")
		stagedApp := filepath.Join(stageDir, brand.AppName+".app")
		makeFakeAppBundle(t, targetApp, "old")
		makeFakeAppBundle(t, stagedApp, "new")

		rpcFake := &fakeUpdateRPC{
			staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
		}
		sock := startUpdateRPCServer(t, rpcFake)
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()

		quitCalled := false
		conn.SetQuit(func() { quitCalled = true })

		var adminCalls [][]string
		backupApp := filepath.Join(appsDir, ".Ghostline.app.old.7777")
		s.inst.swapper = &darwinSwapper{
			appsDir:        appsDir,
			pid:            7777,
			uid:            501,
			ditto:          copyDirFakeDitto,
			codesignVerify: func(context.Context, string) error { return nil },
			rename: func(oldpath, newpath string) error {
				return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EPERM}
			},
			removeAll: os.RemoveAll,
			runAdmin: func(name string, args ...string) error {
				adminCalls = append(adminCalls, append([]string{name}, args...))
				// Simulate the elevated swap keeping backup until CommitUpdate.
				require.NoError(t, os.Rename(targetApp, backupApp))
				require.NoError(t, copyDirFakeDitto(context.Background(), stagedApp, targetApp))
				return nil
			},
		}

		require.NoError(t, s.InstallUpdate())
		require.Len(t, adminCalls, 1)
		require.Equal(t, darwinOsascriptPath, adminCalls[0][0])
		script := adminCalls[0][len(adminCalls[0])-1]
		require.Contains(t, script, shellQuote(stagedApp))
		require.Contains(t, script, shellQuote(targetApp))
		require.Contains(t, script, shellQuote(backupApp))
		require.Contains(t, script, darwinChownPath+" -R 501 "+shellQuote(backupApp))
		require.Contains(t, script, shellQuote(filepath.Join(appsDir, ".Ghostline.app.old."))+"[0-9]*")
		require.Equal(t, []string{"PrepareUpdate", "CommitUpdate"}, rpcFake.recorded())
		require.True(t, quitCalled)
		require.Equal(t, "new", readAppMarker(t, targetApp))
	})

	t.Run("ditto EPERM succeeds via osascript and rolls back via osascript if commit fails", func(t *testing.T) {
		appsDir := t.TempDir()
		stageDir := t.TempDir()
		targetApp := filepath.Join(appsDir, brand.AppName+".app")
		stagedApp := filepath.Join(stageDir, brand.AppName+".app")
		makeFakeAppBundle(t, targetApp, "old")
		makeFakeAppBundle(t, stagedApp, "new")

		rpcFake := &fakeUpdateRPC{
			staged:    updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
			commitErr: errors.New("commit boom"),
		}
		sock := startUpdateRPCServer(t, rpcFake)
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()

		quitCalled := false
		conn.SetQuit(func() { quitCalled = true })

		var adminScripts []string
		backupApp := filepath.Join(appsDir, ".Ghostline.app.old.8888")
		s.inst.swapper = &darwinSwapper{
			appsDir: appsDir,
			pid:     8888,
			ditto: func(context.Context, string, string) error {
				return os.ErrPermission
			},
			codesignVerify: func(context.Context, string) error { return nil },
			rename:         os.Rename,
			removeAll:      os.RemoveAll,
			runAdmin: func(name string, args ...string) error {
				require.Equal(t, darwinOsascriptPath, name)
				script := args[len(args)-1]
				adminScripts = append(adminScripts, script)
				if len(adminScripts) == 1 {
					require.NoError(t, os.Rename(targetApp, backupApp))
					require.NoError(t, copyDirFakeDitto(context.Background(), stagedApp, targetApp))
				} else {
					require.NoError(t, os.RemoveAll(targetApp))
					require.NoError(t, os.Rename(backupApp, targetApp))
				}
				return nil
			},
		}

		err := s.InstallUpdate()
		require.ErrorContains(t, err, "commit boom")
		require.Len(t, adminScripts, 2, "expected elevated swap and elevated rollback")
		require.Contains(t, adminScripts[1], shellQuote(backupApp))
		require.Contains(t, adminScripts[1], shellQuote(targetApp))
		require.False(t, quitCalled)
		require.Equal(t, "old", readAppMarker(t, targetApp))
	})

	t.Run("osascript canceled cancels staged update without commit or quit", func(t *testing.T) {
		appsDir := t.TempDir()
		stageDir := t.TempDir()
		targetApp := filepath.Join(appsDir, brand.AppName+".app")
		stagedApp := filepath.Join(stageDir, brand.AppName+".app")
		makeFakeAppBundle(t, targetApp, "old")
		makeFakeAppBundle(t, stagedApp, "new")

		rpcFake := &fakeUpdateRPC{
			staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
		}
		sock := startUpdateRPCServer(t, rpcFake)
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()

		quitCalled := false
		conn.SetQuit(func() { quitCalled = true })

		s.inst.swapper = &darwinSwapper{
			appsDir:        appsDir,
			pid:            9999,
			ditto:          copyDirFakeDitto,
			codesignVerify: func(context.Context, string) error { return nil },
			rename: func(oldpath, newpath string) error {
				return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: syscall.EPERM}
			},
			removeAll: os.RemoveAll,
			runAdmin: func(string, ...string) error {
				return &exec.ExitError{}
			},
		}

		err := s.InstallUpdate()
		require.Error(t, err)
		require.Equal(t, []string{"PrepareUpdate", "CancelStagedUpdate"}, rpcFake.recorded())
		require.False(t, quitCalled)
		require.Equal(t, "old", readAppMarker(t, targetApp))
	})
}

func TestDarwinSwap_RejectsSymlinkTarget(t *testing.T) {
	appsDir := t.TempDir()
	realDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, realDir, "old")
	makeFakeAppBundle(t, stagedApp, "new")
	require.NoError(t, os.Symlink(realDir, targetApp))

	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() { quitCalled = true })

	dittoCalled := false
	adminCalled := false
	s.inst.swapper = &darwinSwapper{
		appsDir: appsDir,
		pid:     1234,
		ditto: func(context.Context, string, string) error {
			dittoCalled = true
			return nil
		},
		codesignVerify: func(context.Context, string) error { return nil },
		rename:         os.Rename,
		removeAll:      os.RemoveAll,
		runAdmin: func(string, ...string) error {
			adminCalled = true
			return nil
		},
	}

	err := s.InstallUpdate()
	require.Error(t, err)
	require.True(t, strings.Contains(strings.ToLower(err.Error()), "symlink"), err.Error())
	require.Equal(t, []string{"PrepareUpdate", "CancelStagedUpdate"}, rpcFake.recorded())
	require.False(t, dittoCalled)
	require.False(t, adminCalled)
	require.False(t, quitCalled)
}

func TestDarwinSwap_RejectsSymlinkAppsDir(t *testing.T) {
	realApps := t.TempDir()
	linkApps := filepath.Join(t.TempDir(), "Applications")
	require.NoError(t, os.Symlink(realApps, linkApps))
	stageDir := t.TempDir()
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, stagedApp, "new")

	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() { quitCalled = true })

	s.inst.swapper = &darwinSwapper{
		appsDir:        linkApps,
		pid:            1235,
		ditto:          func(context.Context, string, string) error { t.Fatal("ditto should not run"); return nil },
		codesignVerify: func(context.Context, string) error { return nil },
		rename:         os.Rename,
		removeAll:      os.RemoveAll,
		runAdmin:       func(string, ...string) error { t.Fatal("admin should not run"); return nil },
	}

	err := s.InstallUpdate()
	require.Error(t, err)
	require.Contains(t, strings.ToLower(err.Error()), "symlink")
	require.Equal(t, []string{"PrepareUpdate", "CancelStagedUpdate"}, rpcFake.recorded())
	require.False(t, quitCalled)
}

func TestDarwinSwap_CodesignFailureCancelsWithoutElevating(t *testing.T) {
	appsDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, targetApp, "old")
	makeFakeAppBundle(t, stagedApp, "new")

	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() { quitCalled = true })

	s.inst.swapper = &darwinSwapper{
		appsDir: appsDir,
		pid:     2468,
		ditto:   copyDirFakeDitto,
		codesignVerify: func(context.Context, string) error {
			return errors.New("invalid signature")
		},
		rename:    os.Rename,
		removeAll: os.RemoveAll,
		runAdmin: func(string, ...string) error {
			t.Fatal("codesign failure must never elevate to osascript")
			return nil
		},
	}

	err := s.InstallUpdate()
	require.ErrorContains(t, err, "invalid signature")
	require.Equal(t, []string{"PrepareUpdate", "CancelStagedUpdate"}, rpcFake.recorded())
	require.False(t, quitCalled)
	require.Equal(t, "old", readAppMarker(t, targetApp))
	_, statErr := os.Lstat(filepath.Join(appsDir, ".Ghostline.app.new.2468"))
	require.True(t, os.IsNotExist(statErr), "temporary .new bundle must be cleaned up")
}

func TestDarwinSwap_ElevatedScriptsValidShellSyntax(t *testing.T) {
	appsDir := "/Users/Harry's Mac/Applications"
	staged := "/Library/Application Support/Ghostline/update/Ghostline.app"
	target := filepath.Join(appsDir, "Ghostline.app")
	newApp := filepath.Join(appsDir, ".Ghostline.app.new.42")
	backup := filepath.Join(appsDir, ".Ghostline.app.old.42")

	for _, script := range []string{
		elevatedSwapScript(appsDir, staged, target, newApp, backup, 501),
		elevatedSwapScript(appsDir, staged, target, newApp, backup, 0),
		elevatedRollbackScript(target, newApp, backup, true),
		elevatedRollbackScript(target, newApp, backup, false),
	} {
		out, err := exec.Command("/bin/sh", "-n", "-c", script).CombinedOutput()
		require.NoError(t, err, "sh -n failed for script %q: %s", script, string(out))
	}
}

func TestDarwinSwap_ElevatedSwapSweepsStaleBackups(t *testing.T) {
	appsDir := t.TempDir()
	staleDir := filepath.Join(appsDir, ".Ghostline.app.old.1111")
	keepDir := filepath.Join(appsDir, "Other.app")
	symlinkTarget := t.TempDir()
	staleLink := filepath.Join(appsDir, ".Ghostline.app.old.2222")
	require.NoError(t, os.MkdirAll(filepath.Join(staleDir, "Contents"), 0o755))
	require.NoError(t, os.MkdirAll(keepDir, 0o755))
	require.NoError(t, os.Symlink(symlinkTarget, staleLink))

	stalePrefix := shellQuote(filepath.Join(appsDir, "."+brand.AppName+".app.old."))
	sweepCmd := `set -e; for stale in ` + stalePrefix + `[0-9]*; do if [ -e "$stale" ] && [ ! -L "$stale" ]; then rm -rf "$stale"; fi; done`
	out, err := exec.Command("/bin/sh", "-c", sweepCmd).CombinedOutput()
	require.NoError(t, err, string(out))

	_, err = os.Lstat(staleDir)
	require.True(t, os.IsNotExist(err), "stale backup directory should be removed")
	_, err = os.Lstat(keepDir)
	require.NoError(t, err, "unrelated app must remain intact")
	_, err = os.Lstat(staleLink)
	require.NoError(t, err, "symlink must not be followed or removed")
	_, err = os.Stat(symlinkTarget)
	require.NoError(t, err, "symlink target must remain intact")
}

func TestDarwinSwap_LogsBackupRemoveError(t *testing.T) {
	appsDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, targetApp, "old")
	makeFakeAppBundle(t, stagedApp, "new")

	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
	}
	sock := startUpdateRPCServer(t, rpcFake)

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	s, conn := New(sock, logger, nil)
	defer conn.Close()

	quitCalled := false
	conn.SetQuit(func() { quitCalled = true })

	backupApp := filepath.Join(appsDir, ".Ghostline.app.old.6060")
	s.inst.swapper = &darwinSwapper{
		appsDir:        appsDir,
		pid:            6060,
		uid:            501,
		ditto:          copyDirFakeDitto,
		codesignVerify: func(context.Context, string) error { return nil },
		rename:         os.Rename,
		removeAll: func(p string) error {
			if p == backupApp {
				if _, err := os.Lstat(p); err == nil {
					return os.ErrPermission
				}
			}
			return os.RemoveAll(p)
		},
		runAdmin: func(string, ...string) error { return nil },
	}

	require.NoError(t, s.InstallUpdate())
	require.True(t, quitCalled)
	logged := logBuf.String()
	require.Contains(t, logged, "WARN")
	require.Contains(t, logged, "remove backup app")
	require.Contains(t, logged, backupApp)
	require.Contains(t, strings.ToLower(logged), "permission")
}

func TestDarwinSwap_DefaultAdminPreservesStderr(t *testing.T) {
	inst := newInstaller()
	require.NotNil(t, inst.swapper)
	err := inst.swapper.runAdmin("/bin/sh", "-c", "echo 'User canceled. (-128)' >&2; exit 1")
	require.Error(t, err)
	require.Contains(t, err.Error(), "User canceled. (-128)")
}

func TestDarwinSwap_ConcurrentInstallRejected(t *testing.T) {
	appsDir := t.TempDir()
	stageDir := t.TempDir()
	targetApp := filepath.Join(appsDir, brand.AppName+".app")
	stagedApp := filepath.Join(stageDir, brand.AppName+".app")
	makeFakeAppBundle(t, targetApp, "old")
	makeFakeAppBundle(t, stagedApp, "new")

	var prepareCalls atomic.Int32
	var stageResetWhileInSwap atomic.Bool
	var inSwap atomic.Bool
	rpcFake := &fakeUpdateRPC{
		staged: updater.StagedUpdate{Tag: "v0.9.0-beta.6", AppPath: stagedApp},
		onPrepare: func() {
			prepareCalls.Add(1)
			if inSwap.Load() {
				stageResetWhileInSwap.Store(true)
				_ = os.RemoveAll(stageDir)
			}
		},
	}
	sock := startUpdateRPCServer(t, rpcFake)
	s, conn := New(sock, quiet(), nil)
	defer conn.Close()

	var quitCount atomic.Int32
	conn.SetQuit(func() { quitCount.Add(1) })

	enteredSwap := make(chan struct{})
	releaseSwap := make(chan struct{})
	var dittoCalls atomic.Int32
	s.inst.swapper = &darwinSwapper{
		appsDir: appsDir,
		pid:     3131,
		ditto: func(ctx context.Context, src, dst string) error {
			n := dittoCalls.Add(1)
			if n == 1 {
				inSwap.Store(true)
				close(enteredSwap)
				<-releaseSwap
				inSwap.Store(false)
			}
			return copyDirFakeDitto(ctx, src, dst)
		},
		codesignVerify: func(context.Context, string) error { return nil },
		rename:         os.Rename,
		removeAll:      os.RemoveAll,
		runAdmin: func(string, ...string) error {
			t.Fatal("unexpected admin call")
			return nil
		},
	}

	firstErrCh := make(chan error, 1)
	go func() {
		firstErrCh <- s.InstallUpdate()
	}()

	<-enteredSwap

	// Concurrent second call must fail immediately without calling PrepareUpdate,
	// touching StageDir, or calling CancelStagedUpdate.
	err := s.InstallUpdate()
	require.ErrorContains(t, err, "already in progress")
	require.Equal(t, int32(1), prepareCalls.Load())
	require.Equal(t, int32(1), dittoCalls.Load())
	require.False(t, stageResetWhileInSwap.Load())
	require.Equal(t, []string{"PrepareUpdate"}, rpcFake.recorded())

	close(releaseSwap)
	require.NoError(t, <-firstErrCh)
	require.Equal(t, []string{"PrepareUpdate", "CommitUpdate"}, rpcFake.recorded())
	require.Equal(t, int32(1), quitCount.Load())
	require.Equal(t, "new", readAppMarker(t, targetApp))

	// A subsequent call after the first finishes must succeed normally.
	require.NoError(t, s.InstallUpdate())
	require.Equal(t, int32(2), prepareCalls.Load())
	require.Equal(t, []string{"PrepareUpdate", "CommitUpdate", "PrepareUpdate", "CommitUpdate"}, rpcFake.recorded())
	require.Equal(t, int32(2), quitCount.Load())
}
