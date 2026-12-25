//go:build linux || darwin

package testutil

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// RecoveryFile says how to put DNS back by hand while a root test has it
// changed.
var RecoveryFile = filepath.Join(os.TempDir(), "ghostline-dns-recovery.txt")

// ShellQuote quotes s for a shell, which then expands nothing in it.
func ShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// SetDNSCommand is the shell command that gives a macOS network service
// these DNS servers; none is "not set".
func SetDNSCommand(service string, servers []string) string {
	if len(servers) == 0 {
		servers = []string{"Empty"}
	}
	return "sudo /usr/sbin/networksetup -setdnsservers " + ShellQuote(service) + " " + strings.Join(servers, " ")
}

// GuardDNS runs restore when the test ends, also when it is interrupted.
// recovery is what to run by hand if that fails.
func GuardDNS(t testing.TB, recovery string, restore func() error) *RestoreGuard {
	t.Helper()
	g, err := newRestoreGuard(RecoveryFile, recovery, restore)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("to put DNS back by hand (also in %s until it is restored):\n%s", RecoveryFile, recovery)
	t.Cleanup(func() {
		if err := g.close(); err != nil {
			t.Errorf("RESTORE FAILED: %v\nput DNS back by hand (%s):\n%s", err, RecoveryFile, recovery)
		}
	})
	return g
}

// RestoreGuard sees that a root test's restore runs: from close, or on a
// signal that would end the process. Until it succeeds, a file says how to
// restore by hand.
type RestoreGuard struct {
	file, recovery string
	restore        func() error
}

// One lock and one signal handler for every test: a signal that arrives in
// one test must act on whichever guard owns the DNS when it gets the lock.
var (
	guardMu      sync.Mutex    // held while DNS is changed or restored
	guardCurrent *RestoreGuard // not yet restored; guarded by guardMu
	guardSignals sync.Once
)

func watchSignals() {
	signals := make(chan os.Signal, 1)
	// Without this, writing to a closed terminal's pipe kills the process.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	go func() {
		<-signals
		guardMu.Lock() // kept: nothing may be changed after this
		if g := guardCurrent; g == nil {
			fmt.Fprintln(os.Stderr, "interrupted; nothing to restore")
		} else if err := g.retry(); err != nil {
			fmt.Fprintf(os.Stderr, "interrupted; RESTORE FAILED: %v\nput DNS back by hand (%s):\n%s\n", err, g.file, g.recovery)
		} else {
			fmt.Fprintln(os.Stderr, "interrupted; DNS was restored")
		}
		os.Exit(1)
	}()
}

func newRestoreGuard(file, recovery string, restore func() error) (*RestoreGuard, error) {
	guardSignals.Do(watchSignals)
	guardMu.Lock()
	defer guardMu.Unlock()
	// Removing and creating anew never writes through a symlink.
	if info, err := os.Lstat(file); err == nil && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", file)
	}
	if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	// Root's umask must not hide it from the user who ran sudo.
	_, werr := fmt.Fprintln(f, recovery)
	if err := errors.Join(f.Chmod(0o644), werr, f.Close()); err != nil {
		return nil, err
	}
	guardCurrent = &RestoreGuard{file: file, recovery: recovery, restore: restore}
	return guardCurrent, nil
}

// retry restores until it succeeds, a few times, and then drops the file.
// The caller holds guardMu.
func (g *RestoreGuard) retry() (err error) {
	for i := 0; i < 5; i++ {
		if i > 0 {
			time.Sleep(500 * time.Millisecond)
		}
		if err = g.restore(); err == nil {
			_ = os.Remove(g.file)
			guardCurrent = nil
			break
		}
	}
	return err
}

// Apply changes DNS, never in the middle of a restore; an interrupt waits
// for it.
func (g *RestoreGuard) Apply(change func()) {
	guardMu.Lock()
	defer guardMu.Unlock()
	change()
}

// close restores at the end of a test.
func (g *RestoreGuard) close() error {
	guardMu.Lock()
	defer guardMu.Unlock()
	return g.retry()
}
