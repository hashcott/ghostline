//go:build darwin

package dpi

import (
	"os"
	"os/exec"
	"path/filepath"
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
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("process was not killed when exe matched")
	}

	// Nonexistent PID is a clean no-op.
	require.NoError(t, KillProcessIfExe(99999999, "/bin/sleep"))
}
