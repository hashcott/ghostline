//go:build linux || darwin

package testutil

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The interrupted helper's restore writes here how many of its commands failed.
var guardMarker = flag.String("guard-marker", "", "run as the helper of TestRestoreGuard_Signals")

func TestRestoreGuard_Helper(t *testing.T) {
	if *guardMarker == "" {
		t.Skip("only run by TestRestoreGuard_Signals")
	}
	attempts, killed := 0, 0
	_, err := newRestoreGuard(*guardMarker+".recovery", "commands", func() error {
		attempts++
		fmt.Fprintln(os.Stderr, "restoring") // nobody is reading any more
		// In its own process group, as a restore's commands must be.
		sleep := exec.Command("/bin/sleep", "0.5")
		sleep.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		if err := sleep.Run(); err != nil {
			killed++
		} else if attempts > 1 { // the first attempt fails for another reason
			require.NoError(t, os.WriteFile(*guardMarker, []byte(fmt.Sprint(killed)), 0o600))
			return nil
		}
		return errors.New("not yet")
	})
	require.NoError(t, err)
	fmt.Println("ready")
	time.Sleep(20 * time.Second)
	t.Fatal("no signal")
}

// Signals reach a terminal's whole process group, repeatedly, and a closed
// terminal takes the output with it. The restore still has to finish.
func TestRestoreGuard_Signals(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGQUIT} {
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

// The helper of TestRestoreGuard_NextTest: dir holds what stands for the
// DNS and the recovery file of two tests in a row.
var guardDir = flag.String("guard-dir", "", "run as the helper of TestRestoreGuard_NextTest")

func TestRestoreGuard_NextTestHelper(t *testing.T) {
	if *guardDir == "" {
		t.Skip("only run by TestRestoreGuard_NextTest")
	}
	file := filepath.Join(*guardDir, "recovery")
	set := func(name, value string) {
		require.NoError(t, os.WriteFile(filepath.Join(*guardDir, name), []byte(value), 0o600))
	}
	first, err := newRestoreGuard(file, "first", func() error {
		fmt.Println("restoring first")
		time.Sleep(time.Second)
		set("first", "restored")
		return nil
	})
	require.NoError(t, err)
	require.NoError(t, first.close())

	second, err := newRestoreGuard(file, "second", func() error {
		set("second", "restored")
		return nil
	})
	require.NoError(t, err)
	second.Apply(func() { set("second", "loopback") })
	fmt.Println("applied second")
	time.Sleep(20 * time.Second)
	t.Fatal("no signal")
}

// An interrupt that arrives in one test must not leave the next one's DNS
// on loopback, nor take away its recovery file.
func TestRestoreGuard_NextTest(t *testing.T) {
	for name, signalAt := range map[string]string{
		"signal during the first test's close": "restoring first\n",
		"signal during the second test":        "applied second\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(os.Args[0], "-test.run=^TestRestoreGuard_NextTestHelper$", "-guard-dir="+dir)
			stdout, err := cmd.StdoutPipe()
			require.NoError(t, err)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			require.NoError(t, cmd.Start())
			t.Cleanup(func() { _ = cmd.Process.Kill() })
			out := bufio.NewReader(stdout)
			for line := ""; line != signalAt; {
				line, err = out.ReadString('\n')
				require.NoError(t, err)
			}
			require.NoError(t, cmd.Process.Signal(os.Interrupt))
			_, _ = io.Copy(io.Discard, out)
			require.Error(t, cmd.Wait(), "it exits with a failure")

			second, err := os.ReadFile(filepath.Join(dir, "second"))
			if !errors.Is(err, os.ErrNotExist) { // it got to Apply
				require.NoError(t, err)
				require.Equal(t, "restored", string(second))
				require.Contains(t, stderr.String(), "interrupted; DNS was restored\n")
			}
			require.NoFileExists(t, filepath.Join(dir, "recovery"))
		})
	}
}

func TestRestoreGuard_RecoveryFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "recovery")
	failing := true
	restore := func() error {
		if failing {
			return errors.New("no")
		}
		return nil
	}

	g, err := newRestoreGuard(file, "commands", restore)
	require.NoError(t, err)
	got, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, "commands\n", string(got))
	require.Error(t, g.close())
	require.FileExists(t, file, "kept while DNS is not restored")

	failing = false
	g, err = newRestoreGuard(file, "commands", restore) // over the leftover
	require.NoError(t, err)
	require.NoError(t, g.close())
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

// The shell must hand networksetup the service's name as it is.
func TestSetDNSCommand(t *testing.T) {
	require.Equal(t, "sudo /usr/sbin/networksetup -setdnsservers 'Wi-Fi' Empty", SetDNSCommand("Wi-Fi", nil))
	name := `Bob's "Dock" $(echo no) LAN`
	line := strings.TrimPrefix(SetDNSCommand(name, []string{"1.1.1.1", "::2"}), "sudo /usr/sbin/networksetup ")
	out, err := exec.Command("/bin/sh", "-c", `printf '%s\n' `+line).Output()
	require.NoError(t, err)
	require.Equal(t, "-setdnsservers\n"+name+"\n1.1.1.1\n::2\n", string(out))
}
