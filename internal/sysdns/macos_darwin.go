package sysdns

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hashcott/ghostline/internal/netwatch"
)

// runCommand is networkSetup's real runFunc.
func runCommand(stdin, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stdout.String()+stderr.String()))
	}
	return stdout.String(), nil
}

// NewMacOS returns the backend for macOS's network services.
func NewMacOS() Backend {
	n := &networkSetup{run: runCommand}
	// The route socket sees links and addresses, the poll sees DNS changed
	// by hand or by a VPN. Both can see one change, so they share a debounce.
	watch := netwatch.Combine(netwatch.Watch, netwatch.Poll(5*time.Second, func() (string, error) {
		out, err := n.scutilDNS()
		return dnsFingerprint(out), err
	}))
	return newServices(n, time.Sleep, func(onChange func()) (func(), error) {
		trigger, stopDebounce := netwatch.Debounce(netwatch.Delay, onChange)
		stop, err := watch(trigger)
		if err != nil {
			return nil, err
		}
		return func() {
			stop()
			stopDebounce()
		}, nil
	})
}
