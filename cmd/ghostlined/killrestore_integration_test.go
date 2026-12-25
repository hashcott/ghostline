//go:build (linux || darwin) && integration_root

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/sysdns"
	"github.com/hashcott/ghostline/internal/testutil"
	"github.com/stretchr/testify/require"
)

// What systemd's ExecStopPost=--restore does after a kill -9: DNS was
// pointed at Ghostline, its process is gone, and --restore puts it back.
// On macOS the restarted daemon does the same as it starts.
//
// It changes the machine's real DNS; the guard puts it back however the test
// ends. VPNs off, then, from the repository root:
//
//	CGO_ENABLED=0 go build -o ghostlined ./cmd/ghostlined
//	go test -c -tags integration_root -o /tmp/ghostline-kill.test ./cmd/ghostlined
//	sudo GHOSTLINED_BIN="$PWD/ghostlined" /tmp/ghostline-kill.test -test.v -test.run TestRoot
//
// so that root builds nothing.
func TestRoot_RestoreAfterKill(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	// Kept if the test fails: the recovery command may need it.
	dir, err := os.MkdirTemp("", "ghostline-kill")
	require.NoError(t, err)
	t.Cleanup(func() {
		if !t.Failed() {
			_ = os.RemoveAll(dir)
		}
	})
	bin := os.Getenv("GHOSTLINED_BIN") // prebuilt, so root need not run go build in a user's cache
	if bin == "" {
		bin = filepath.Join(dir, "ghostlined")
		build := exec.Command("go", "build", "-o", bin, ".")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		out, err := build.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	data := filepath.Join(dir, "data")
	require.NoError(t, os.MkdirAll(data, 0o700))
	deps, err := depsFor(Args{DataDir: dir})
	require.NoError(t, err)
	b := deps.DNS
	snap, err := b.Snapshot(sysdns.Selection{Mode: "auto"})
	require.NoError(t, err)
	// Asked of the system: a snapshot never records Ghostline's own DNS.
	if !b.StillOurs(snap).Empty() {
		t.Skipf("DNS already points at loopback, or cannot be read; if an earlier run did that, see %s", testutil.RecoveryFile)
	}
	t.Logf("original DNS: %v", snap.Servers())
	state := store.CleanState()
	state.Phase, state.PID, state.PIDStartTime, state.DNS = store.PhaseDNSSet, 999999999, time.Unix(1, 0), snap
	require.NoError(t, store.WriteJSONAtomic(filepath.Join(data, "state.json"), state))

	guard := testutil.GuardDNS(t, byHand(t, bin, dir, state), func() error {
		var errs []error
		for _, e := range b.Restore(snap) {
			errs = append(errs, e)
		}
		return errors.Join(errs...)
	})
	guard.Apply(func() { require.NoError(t, b.Apply(snap, false)) })
	require.False(t, b.StillOurs(snap).Empty())

	// Under the guard's lock and in its own process group: an interrupt lets
	// it finish, then the guard restores.
	guard.Apply(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "--restore", "--data-dir", dir)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	})

	// All before the guard's own restore: --restore did it.
	got, err := store.NewStateStore(filepath.Join(data, "state.json"), nopLock{}).Load()
	require.NoError(t, err)
	require.Equal(t, store.PhaseClean, got.Phase)
	require.True(t, b.StillOurs(snap).Empty(), "DNS is back as before")
}

// byHand is the commands that put DNS back: networksetup's on macOS; on
// Linux --restore, from a copy of the state that the test never touches.
func byHand(t *testing.T, bin, dir string, state store.State) string {
	t.Helper()
	if len(state.DNS.Services) > 0 {
		var cmds []string
		for _, s := range state.DNS.Services {
			cmds = append(cmds, testutil.SetDNSCommand(s.Name, s.Servers))
		}
		return strings.Join(cmds, "\n")
	}
	bin, err := filepath.Abs(bin)
	require.NoError(t, err)
	dir = filepath.Join(dir, "recovery")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "data"), 0o700))
	require.NoError(t, store.WriteJSONAtomic(filepath.Join(dir, "data", "state.json"), state))
	return "sudo " + testutil.ShellQuote(bin) + " --restore --data-dir " + testutil.ShellQuote(dir)
}

type nopLock struct{}

func (nopLock) Lock() error   { return nil }
func (nopLock) Unlock() error { return nil }
