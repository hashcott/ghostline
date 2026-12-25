package sysinstall

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// New installs on this machine, from self.
func New(self string) Service {
	return LaunchdInstaller{Root: "/", Self: self, Ctl: execLaunchctl{}, Sleep: time.Sleep}
}

type execLaunchctl struct{}

func launchctl(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "/bin/launchctl", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Loaded reads print's exit status: 113 is "could not find service".
func (execLaunchctl) Loaded() (bool, error) {
	err := launchctl("print", "system/"+launchdLabel)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 113 {
		return false, nil
	}
	return err == nil, err
}

// Bootstrap enables first: launchd refuses a service disabled earlier.
func (execLaunchctl) Bootstrap(plist string) error {
	if err := launchctl("enable", "system/"+launchdLabel); err != nil {
		return err
	}
	return launchctl("bootstrap", "system", plist)
}

func (execLaunchctl) Bootout() error { return launchctl("bootout", "system/"+launchdLabel) }
