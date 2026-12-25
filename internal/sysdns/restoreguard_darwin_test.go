package sysdns

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// restoreGuard sees that a root test's restore runs: from close, or on a
// signal that would end the process. Until it succeeds, a file says how to
// restore by hand.
type restoreGuard struct {
	mu             sync.Mutex // held while DNS is changed or restored
	file, recovery string
	restore        func() []RestoreError
	signals        chan os.Signal
	done           chan struct{}
}

func newRestoreGuard(file, recovery string, restore func() []RestoreError) (*restoreGuard, error) {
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

	g := &restoreGuard{file: file, recovery: recovery, restore: restore,
		signals: make(chan os.Signal, 1), done: make(chan struct{})}
	// Without this, writing to a closed terminal's pipe kills the process.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	signal.Notify(g.signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		select {
		case <-g.signals:
			g.mu.Lock() // kept: nothing may be changed after this
			errs := g.retry()
			fmt.Fprintf(os.Stderr, "interrupted; restore errors: %v\n", errs)
			if len(errs) > 0 {
				fmt.Fprintf(os.Stderr, "to put DNS back by hand (%s):\n%s\n", g.file, g.recovery)
			}
			os.Exit(1)
		case <-g.done:
		}
	}()
	return g, nil
}

// retry restores until it succeeds, a few times, and then drops the file.
func (g *restoreGuard) retry() (errs []RestoreError) {
	for i := 0; i < 5; i++ {
		if i > 0 {
			time.Sleep(500 * time.Millisecond)
		}
		if errs = g.restore(); len(errs) == 0 {
			_ = os.Remove(g.file)
			break
		}
	}
	return errs
}

// close restores at the end of a test.
func (g *restoreGuard) close() []RestoreError {
	g.mu.Lock()
	defer g.mu.Unlock()
	errs := g.retry()
	signal.Stop(g.signals)
	close(g.done)
	return errs
}

// The interrupted helper's restore writes here how many of its commands failed.
var guardMarker = flag.String("guard-marker", "", "run as the helper of TestRestoreGuard_Signals")

func TestRestoreGuard_Helper(t *testing.T) {
	if *guardMarker == "" {
		t.Skip("only run by TestRestoreGuard_Signals")
	}
	attempts, killed := 0, 0
	_, err := newRestoreGuard(*guardMarker+".recovery", "commands", func() []RestoreError {
		attempts++
		fmt.Fprintln(os.Stderr, "restoring") // nobody is reading any more
		if _, err := runCommand("", "/bin/sleep", "0.5"); err != nil {
			killed++
		} else if attempts > 1 { // the first attempt fails for another reason
			require.NoError(t, os.WriteFile(*guardMarker, []byte(fmt.Sprint(killed)), 0o600))
			return nil
		}
		return []RestoreError{{Target: "fake", Err: errors.New("not yet")}}
	})
	require.NoError(t, err)
	fmt.Println("ready")
	time.Sleep(20 * time.Second)
	t.Fatal("no signal")
}

// Signals reach a terminal's whole process group, repeatedly, and a closed
// terminal takes the output with it. The restore still has to finish.
func TestRestoreGuard_Signals(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "restored")
			cmd := exec.Command(os.Args[0], "-test.run=^TestRestoreGuard_Helper$", "-guard-marker="+marker)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			stdout, err := cmd.StdoutPipe()
			require.NoError(t, err)
			stderr, err := cmd.StderrPipe()
			require.NoError(t, err)
			require.NoError(t, cmd.Start())
			t.Cleanup(func() { _ = cmd.Process.Kill() })
			line, err := bufio.NewReader(stdout).ReadString('\n')
			require.NoError(t, err)
			require.Equal(t, "ready\n", line)
			require.NoError(t, stdout.Close())
			require.NoError(t, stderr.Close())

			for range 4 {
				_ = syscall.Kill(-cmd.Process.Pid, sig)
				time.Sleep(200 * time.Millisecond)
			}
			require.Error(t, cmd.Wait(), "it exits with a failure")
			killed, err := os.ReadFile(marker)
			require.NoError(t, err, "restored")
			require.Equal(t, "0", string(killed), "commands the signal reached")
			require.NoFileExists(t, marker+".recovery")
		})
	}
}

func TestRestoreGuard_RecoveryFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "recovery")
	failing := true
	restore := func() []RestoreError {
		if failing {
			return []RestoreError{{Target: "fake", Err: errors.New("no")}}
		}
		return nil
	}

	g, err := newRestoreGuard(file, "commands", restore)
	require.NoError(t, err)
	got, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "commands\n", string(got))
	require.NotEmpty(t, g.close())
	require.FileExists(t, file, "kept while DNS is not restored")

	failing = false
	g, err = newRestoreGuard(file, "commands", restore) // over the leftover
	require.NoError(t, err)
	require.Empty(t, g.close())
	require.NoFileExists(t, file)

	target := filepath.Join(t.TempDir(), "target")
	require.NoError(t, os.WriteFile(target, []byte("untouched"), 0o600))
	require.NoError(t, os.Symlink(target, file))
	_, err = newRestoreGuard(file, "commands", restore)
	require.Error(t, err)
	got, err = os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, "untouched", string(got))
}
