package sysproxy

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// runCommand runs a system command with a 10 s timeout in its own process group.
func runCommand(stdin, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	// Its own process group: a terminal's Ctrl-C or hangup must not cut off
	// the command that is putting the system proxy back.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stdout.String()+stderr.String()))
	}
	return stdout.String(), nil
}

// NewMacOS returns the macOS system proxy Backend backed by /usr/sbin/networksetup
// and /usr/sbin/scutil.
func NewMacOS() Backend {
	return newMacOS(&networkSetupProxy{run: runCommand}, defaultMacOSPollInterval)
}
