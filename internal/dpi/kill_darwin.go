//go:build darwin

package dpi

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// KillProcessIfExe sends SIGKILL to pid only if the running process's
// executable path matches expectedExe (verified via /bin/ps -ww -p <pid> -o comm=,
// keeping CGO_ENABLED=0). Missing processes and mismatched PIDs are clean no-ops.
func KillProcessIfExe(pid int, expectedExe string) error {
	if pid <= 0 || expectedExe == "" {
		return nil
	}
	out, err := exec.Command("/bin/ps", "-ww", "-p", strconv.Itoa(pid), "-o", "comm=").Output()
	if err != nil {
		// Process no longer exists (or exited before ps checked it).
		return nil
	}
	actual := strings.TrimSpace(string(out))
	if actual == "" || !sameExePath(actual, expectedExe) {
		return nil
	}
	err = syscall.Kill(pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func sameExePath(actual, expected string) bool {
	if actual == expected || filepath.Clean(actual) == filepath.Clean(expected) {
		return true
	}
	ra, errA := filepath.EvalSymlinks(actual)
	re, errE := filepath.EvalSymlinks(expected)
	if errA == nil && errE == nil && ra == re {
		return true
	}
	return false
}
