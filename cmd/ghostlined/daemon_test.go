//go:build linux || darwin

package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/backup"
	"github.com/hashcott/ghostline/internal/rpc/client"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/testutil"
	"github.com/stretchr/testify/require"
)

func TestDaemon_EndToEnd(t *testing.T) {
	if os.Geteuid() == 0 {
		// As root, Connect would really change this machine's DNS; the
		// root integration tests cover that path on purpose.
		t.Skip("runs only as a normal user")
	}
	dir := t.TempDir()
	sock := testutil.SockPath(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runDaemon(ctx, Args{Command: "daemon", DataDir: filepath.Join(dir, "d"), Socket: sock, AllowUID: os.Getuid()})
	}()
	require.Eventually(t, func() bool { _, err := os.Stat(sock); return err == nil }, 5*time.Second, 20*time.Millisecond)

	s, conn := client.New(sock, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	defer conn.Close()
	events := make(chan string, 64)
	conn.OnEvent(func(name string, _ json.RawMessage) { events <- name })
	uiKinds := make(chan []json.RawMessage, 1)
	conn.OnUI(func(_ context.Context, kind string, args []json.RawMessage) (any, error) {
		require.Equal(t, "saveFile", kind)
		uiKinds <- args
		return nil, nil
	})

	st := s.GetSettings()
	require.Equal(t, "vi", st.Language)
	st.Language = "en"
	require.NoError(t, s.SaveSettings(st))
	require.Eventually(t, func() bool {
		for {
			select {
			case n := <-events:
				if n == "settings" {
					return true
				}
			default:
				return false
			}
		}
	}, 2*time.Second, 10*time.Millisecond)

	require.Equal(t, app.StatusDisconnected, s.GetSnapshot().Status)
	require.Error(t, s.Connect(), "not root: connecting stops at NOT_ADMIN, before any change")

	require.NoError(t, s.ExportSettings(context.Background(), backup.AllSections))
	select {
	case args := <-uiKinds:
		var name string
		require.NoError(t, json.Unmarshal(args[0], &name))
		require.Regexp(t, `\.ghostline\.json$`, name)
	case <-time.After(2 * time.Second):
		t.Fatal("no saveFile reverse call")
	}

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(12 * time.Second):
		t.Fatal("daemon did not stop")
	}
	_, err := os.Stat(sock)
	require.True(t, os.IsNotExist(err), "socket removed on shutdown")
}

// launchd has no ExecStopPost: a daemon that cannot open its log restores what
// a killed one left before it gives up, in its own data directory.
func TestRunDaemon_RestoresWhenTheLogCannotBeOpened(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("runs only as a normal user")
	}
	dir := t.TempDir()
	statePath := filepath.Join(dir, "data", "state.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(statePath), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "log"), nil, 0o600)) // not a directory
	st := store.CleanState()
	st.Phase, st.PID = store.PhaseDNSSet, 999999999 // and no DNS: nothing is changed on this machine
	require.NoError(t, store.WriteJSONAtomic(statePath, st))
	a := Args{Command: "daemon", DataDir: dir, Socket: testutil.SockPath(t), AllowUID: -1}

	err := runDaemon(context.Background(), a)
	require.ErrorContains(t, err, filepath.Join(dir, "log"))
	require.NotContains(t, err.Error(), "restoring")
	b, err := os.ReadFile(statePath)
	require.NoError(t, err)
	got := store.State{}
	require.NoError(t, json.Unmarshal(b, &got))
	require.Equal(t, store.PhaseClean, got.Phase)

	// A state that cannot be read: the failed restore is reported too.
	require.NoError(t, os.Remove(statePath))
	require.NoError(t, os.Mkdir(statePath, 0o700))
	err = runDaemon(context.Background(), a)
	require.ErrorContains(t, err, filepath.Join(dir, "log"))
	require.ErrorContains(t, err, "restoring the system failed")
}

// A second daemon on the same directories stops before doing anything:
// no startup restore, no log rotation.
func TestRunDaemon_SecondInstanceDoesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("runs only as a normal user")
	}
	dir := t.TempDir()
	data := filepath.Join(dir, "d")
	sock := testutil.SockPath(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- runDaemon(ctx, Args{Command: "daemon", DataDir: data, Socket: sock, AllowUID: os.Getuid()})
	}()
	require.Eventually(t, func() bool { _, err := os.Stat(sock); return err == nil }, 5*time.Second, 20*time.Millisecond)

	logFile := filepath.Join(data, "log", "ghostline.log")
	_, err := os.Stat(logFile)
	require.NoError(t, err)
	other := testutil.SockPath(t)
	err = runDaemon(context.Background(), Args{Command: "daemon", DataDir: data, Socket: other, AllowUID: os.Getuid()})
	require.ErrorContains(t, err, "another ghostlined is running")
	// Check the log's contents rather than file size: the first daemon's
	// background loops (update/list checks) may append to the same log file.
	logData, err := os.ReadFile(logFile)
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(string(logData), "msg=start"), "only the first daemon logged start")
	require.NotContains(t, string(logData), other, "the second instance wrote nothing")
	_, err = os.Stat(other)
	require.True(t, os.IsNotExist(err))

	cancel()
	require.NoError(t, <-done)
}
