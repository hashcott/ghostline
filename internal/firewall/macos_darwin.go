package firewall

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const socketFilterFW = "/usr/libexec/ApplicationFirewall/socketfilterfw"

// NewMacOS manages macOS Application Firewall permissions for exe using
// /usr/libexec/ApplicationFirewall/socketfilterfw.
func NewMacOS(exe, dataDir string) Manager {
	return newMacOS(exe, dataDir, runSocketFilterFW)
}

func runSocketFilterFW(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, socketFilterFW, args...)
	// Its own process group: a terminal's Ctrl-C or hangup must not cut off
	// the command that cleans up the firewall entry.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stdout.String()+stderr.String()))
	}
	return stdout.Bytes(), nil
}
