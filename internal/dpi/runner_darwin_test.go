//go:build darwin

package dpi

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDarwinRunner_CapturesUTUNAndDrainsPipe(t *testing.T) {
	dir := t.TempDir()
	doneFile := filepath.Join(dir, "drained")

	// Print ANSI-colored server started line, then emit >100 KB (more than macOS
	// 64 KB pipe buffer), then create doneFile to prove writes did not block, and
	// wait until killed.
	script := `
printf '\033[32mINF\033[0m 12:00:00 \033[1mserver started on utun9;\033[0m\n'
dd if=/dev/zero bs=1024 count=128 2>/dev/null | tr '\0' 'A'
printf '\n'
touch "$1"
exec /bin/sleep 30
`
	utunCh := make(chan string, 1)
	r := NewDarwinRunner(func(name string) {
		select {
		case utunCh <- name:
		default:
		}
	})

	proc, err := r.Start("/bin/sh", []string{"-c", script, "sh", doneFile}, dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = proc.Kill() })

	select {
	case got := <-utunCh:
		require.Equal(t, "utun9", got)
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for utun callback")
	}

	// Verify >100 KB pipe output was drained without blocking the child.
	require.Eventually(t, func() bool {
		_, err := os.Stat(doneFile)
		return err == nil
	}, 3*time.Second, 20*time.Millisecond, "child should not block writing >100 KB to pipe")

	// Verify child shares parent process group (no Setpgid: true).
	parentPGID, err := syscall.Getpgid(os.Getpid())
	require.NoError(t, err)
	childPGID, err := syscall.Getpgid(proc.PID())
	require.NoError(t, err)
	require.Equal(t, parentPGID, childPGID, "child must share daemon process group")

	require.False(t, proc.Exited())
	require.NoError(t, proc.Kill())
	require.Eventually(t, proc.Exited, 3*time.Second, 20*time.Millisecond)
	// Calling Kill again after Wait() has reaped the process must succeed (os.ErrProcessDone -> nil).
	require.NoError(t, proc.Kill())
}

func TestDarwinRunner_StaleUTUNCallbackIgnored(t *testing.T) {
	dir := t.TempDir()
	fifo1 := filepath.Join(dir, "fifo1")
	ready1 := filepath.Join(dir, "ready1")
	done1 := filepath.Join(dir, "done1")
	require.NoError(t, syscall.Mkfifo(fifo1, 0o600))

	t.Cleanup(func() {
		// Unblock lingering subshell if the test fails early.
		if f, err := os.OpenFile(fifo1, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			_, _ = f.WriteString("cleanup\n")
			_ = f.Close()
		}
	})

	var mu sync.Mutex
	var seen []string
	utunCh := make(chan string, 4)
	r := NewDarwinRunner(func(name string) {
		mu.Lock()
		seen = append(seen, name)
		mu.Unlock()
		utunCh <- name
	})

	// Launch 1 spawns a background subshell that inherits stdout (the runner's pipe),
	// signals ready1 once forked, and waits on fifo1 before printing a delayed
	// "server started on utun1;" line.
	script1 := `(touch "$3"; read _ < "$1"; printf 'server started on utun1;\n'; touch "$2") & exec /bin/sleep 30`
	proc1, err := r.Start("/bin/sh", []string{"-c", script1, "sh", fifo1, done1, ready1}, dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = proc1.Kill() })

	require.Eventually(t, func() bool {
		_, err := os.Stat(ready1)
		return err == nil
	}, 3*time.Second, 10*time.Millisecond, "launch 1 subshell should fork before kill")

	// Kill launch 1 and wait for its direct PID to exit (subshell still holds pipe open).
	require.NoError(t, proc1.Kill())
	require.Eventually(t, proc1.Exited, 3*time.Second, 20*time.Millisecond)

	// Launch 2 starts and reports utun2.
	script2 := `printf 'server started on utun2;\n'; exec /bin/sleep 30`
	proc2, err := r.Start("/bin/sh", []string{"-c", script2}, dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = proc2.Kill() })

	select {
	case got := <-utunCh:
		require.Equal(t, "utun2", got)
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for launch 2 utun callback")
	}

	// Now let launch 1's lingering subshell emit its delayed utun1 line and exit.
	f, err := os.OpenFile(fifo1, os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString("go\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	require.Eventually(t, func() bool {
		_, err := os.Stat(done1)
		return err == nil
	}, 3*time.Second, 20*time.Millisecond, "launch 1 subshell should emit delayed line and finish")

	// Give drainDarwinOutput a moment to process the delayed line and close EOF.
	select {
	case extra := <-utunCh:
		t.Fatalf("unexpected stale utun callback: %q", extra)
	case <-time.After(150 * time.Millisecond):
	}

	mu.Lock()
	require.Equal(t, []string{"utun2"}, seen)
	mu.Unlock()

	require.NoError(t, proc2.Kill())
	require.Eventually(t, proc2.Exited, 3*time.Second, 20*time.Millisecond)
	require.NoError(t, proc2.Kill())
}

func TestKillProcessIfExe(t *testing.T) {
	cmd := exec.Command("/bin/sleep", "30")
	require.NoError(t, cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	pid := cmd.Process.Pid

	// Wrong executable path must NOT kill the process.
	require.NoError(t, KillProcessIfExe(pid, "/nonexistent/spoofdpi"))
	select {
	case err := <-done:
		t.Fatalf("process was killed despite mismatched exe: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	// Matching executable path MUST kill the process.
	require.NoError(t, KillProcessIfExe(pid, "/bin/sleep"))
	select {
	case err := <-done:
		require.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("process was not killed when exe matched")
	}

	// Nonexistent PID is a clean no-op.
	require.NoError(t, KillProcessIfExe(99999999, "/bin/sleep"))
}
