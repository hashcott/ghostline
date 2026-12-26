//go:build darwin

package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/rpc"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

type fakeStager struct {
	prepareTag    string
	prepareRes    updater.StagedUpdate
	prepareErr    error
	commitCalled  bool
	commitConn    bool
	commitUID     uint32
	commitErr     error
	cancelCalled  bool
	cleanCalled   bool
}

func (f *fakeStager) Prepare(_ context.Context, tag string) (updater.StagedUpdate, error) {
	f.prepareTag = tag
	return f.prepareRes, f.prepareErr
}

func (f *fakeStager) Commit(wasConnected bool, callerUID uint32) error {
	f.commitCalled = true
	f.commitConn = wasConnected
	f.commitUID = callerUID
	return f.commitErr
}

func (f *fakeStager) Cancel()     { f.cancelCalled = true }
func (f *fakeStager) CleanStale() { f.cleanCalled = true }

type stubService struct{}

func (stubService) Ping(msg string) string { return "pong:" + msg }

func TestDarwinUpdater_WaitForPIDAndReopen(t *testing.T) {
	discardLog := slog.New(slog.NewTextHandler(io.Discard, nil))

	t.Run("waitForExit returns promptly when PID exits without SIGTERM", func(t *testing.T) {
		var checks atomic.Int32
		var termed atomic.Bool
		u := &daemonUpdater{
			log:       discardLog,
			pollEvery: 2 * time.Millisecond,
			pidAlive: func(int) bool {
				return checks.Add(1) <= 2 // alive twice, then gone
			},
			pidTerm: func(int) error {
				termed.Store(true)
				return nil
			},
			sleep: time.Sleep,
		}
		start := time.Now()
		u.waitForExit(12345, 500*time.Millisecond, 100*time.Millisecond)
		require.Less(t, time.Since(start), 250*time.Millisecond)
		require.False(t, termed.Load(), "must not send SIGTERM when PID exits on its own")
	})

	t.Run("waitForExit sends SIGTERM after timeout if PID stays alive", func(t *testing.T) {
		var termedPID atomic.Int32
		var alive atomic.Bool
		alive.Store(true)
		u := &daemonUpdater{
			log:       discardLog,
			pollEvery: 2 * time.Millisecond,
			pidAlive:  func(int) bool { return alive.Load() },
			pidTerm: func(pid int) error {
				termedPID.Store(int32(pid))
				alive.Store(false) // exits upon SIGTERM
				return nil
			},
			sleep: time.Sleep,
		}
		u.waitForExit(4242, 15*time.Millisecond, 200*time.Millisecond)
		require.Equal(t, int32(4242), termedPID.Load())
	})

	t.Run("reopenGUI runs launchctl asuser for uid > 0 and skips uid == 0", func(t *testing.T) {
		var calls [][]string
		run := func(name string, args ...string) error {
			calls = append(calls, append([]string{name}, args...))
			return nil
		}
		reopenGUIWith(0, discardLog, run, func(time.Duration) {})
		require.Empty(t, calls, "uid 0 must be skipped")

		reopenGUIWith(501, discardLog, run, func(time.Duration) {})
		require.Equal(t, [][]string{
			{"/bin/launchctl", "asuser", "501", "/usr/bin/open", "/Applications/Ghostline.app"},
		}, calls)
	})

	t.Run("reopenGUI retries briefly when WindowServer is waking", func(t *testing.T) {
		attempts := 0
		run := func(name string, args ...string) error {
			attempts++
			if attempts < 3 {
				return errors.New("windowserver waking")
			}
			return nil
		}
		reopenGUIWith(501, discardLog, run, func(time.Duration) {})
		require.Equal(t, 3, attempts)
	})
}

func TestDaemonUpdateHandler_InterceptsInternalMethods(t *testing.T) {
	discardLog := slog.New(slog.NewTextHandler(io.Discard, nil))
	st := &fakeStager{
		prepareRes: updater.StagedUpdate{
			Tag:     "v0.9.0",
			AppPath: "/Library/Application Support/Ghostline/update/Ghostline.app",
		},
	}
	stopped := make(chan struct{}, 1)
	u := &daemonUpdater{
		stager:       st,
		announcedTag: func() string { return "v0.9.0" },
		isConnected:  func() bool { return true },
		stopDaemon:   func() { stopped <- struct{}{} },
		log:          discardLog,
		waitTimeout:  10 * time.Millisecond,
		termTimeout:  10 * time.Millisecond,
		pollEvery:    time.Millisecond,
		pidAlive:     func(int) bool { return false },
		pidTerm:      func(int) error { return nil },
		sleep:        func(time.Duration) {},
	}
	h := u.wrapHandler(rpc.ServiceHandler(stubService{}))

	// Non-update methods pass through to rpc.ServiceHandler.
	raw, err := h(context.Background(), "Ping", []json.RawMessage{json.RawMessage(`"hi"`)})
	require.NoError(t, err)
	require.Equal(t, `"pong:hi"`, string(raw))

	// PrepareUpdate routes to stager.Prepare with announced tag.
	raw, err = h(context.Background(), "PrepareUpdate", nil)
	require.NoError(t, err)
	require.Equal(t, "v0.9.0", st.prepareTag)
	var got updater.StagedUpdate
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Equal(t, st.prepareRes, got)

	// CancelStagedUpdate routes to stager.Cancel.
	raw, err = h(context.Background(), "CancelStagedUpdate", nil)
	require.NoError(t, err)
	require.Equal(t, "null", string(raw))
	require.True(t, st.cancelCalled)

	// CommitUpdate failure returns error without stopping the daemon.
	st.commitErr = errors.New("disk full")
	_, err = h(context.Background(), "CommitUpdate", nil)
	require.ErrorContains(t, err, "disk full")
	select {
	case <-stopped:
		t.Fatal("stopDaemon must not be called when Commit fails")
	default:
	}
	st.commitErr = nil

	// CommitUpdate routes to stager.Commit and triggers stopDaemon asynchronously.
	raw, err = h(context.Background(), "CommitUpdate", nil)
	require.NoError(t, err)
	require.Equal(t, "null", string(raw))
	require.True(t, st.commitCalled)
	require.True(t, st.commitConn)
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("stopDaemon was not called after CommitUpdate")
	}
}
