package sysinstall

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The macOS install: the daemon is copied out of the app to launchdDaemon
// and runs as a launchd service. Nothing on these paths may be replaceable
// by a non-root user: launchd runs the daemon as root.

// The plist repeats launchdLabel, launchdDaemon and launchdLogs.
//
//go:embed ghostline.plist.tmpl
var plistTemplate []byte

const (
	launchdLabel   = "io.github.hashcott.ghostline"
	launchdPlist   = "/Library/LaunchDaemons/" + launchdLabel + ".plist"
	launchdSupport = "/Library/Application Support/Ghostline"
	launchdBin     = launchdSupport + "/bin"
	launchdData    = launchdSupport + "/data"
	launchdDaemon  = launchdBin + "/ghostlined"
	launchdLogs    = "/Library/Logs/Ghostline"
	launchdRun     = "/var/run/ghostline"

	// launchd gives a stopping daemon 20 s (ExitTimeOut) before killing it.
	stopTimeout = 30 * time.Second
	stopPoll    = 500 * time.Millisecond
)

// Service installs and removes the background service.
type Service interface {
	Install() error
	Uninstall(purge bool, removeAll func() error) error
}

// Launchctl is what an install asks of launchd about the service.
type Launchctl interface {
	Loaded() bool
	Bootstrap(plist string) error
	Bootout() error
}

// LaunchdInstaller installs from Self (the running ghostlined) under Root
// ("/" outside tests).
type LaunchdInstaller struct {
	Root, Self string
	Ctl        Launchctl
	Sleep      func(time.Duration)
}

func (l LaunchdInstaller) path(p string) string { return filepath.Join(l.Root, p) }

// Install copies the daemon, writes the plist and starts the service; a
// loaded service is stopped first, so running it again is the update.
func (l LaunchdInstaller) Install() error {
	dirs := []struct {
		path string
		mode os.FileMode
	}{
		{launchdSupport, 0o755},
		{launchdBin, 0o755},
		{launchdData, 0o700},
		{launchdLogs, 0o750},
		{launchdRun, 0o755},
	}
	// All checked before anything is written.
	for _, d := range dirs {
		if fi, err := os.Lstat(l.path(d.path)); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("sysinstall: %s is a symlink", l.path(d.path))
		}
	}
	// Read whole first: Self may be the installed copy itself.
	bin, err := os.ReadFile(l.Self)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		p := l.path(d.path)
		if err := os.MkdirAll(p, d.mode); err != nil {
			return err
		}
		if err := os.Chmod(p, d.mode); err != nil {
			return err
		}
		// Owned by whoever installs, which is root. Windows (tests only)
		// has no user IDs.
		if uid := os.Geteuid(); uid >= 0 {
			if err := os.Chown(p, uid, -1); err != nil {
				return err
			}
		}
	}
	if err := writeVerified(l.path(launchdDaemon), bin, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path(launchdPlist)), 0o755); err != nil {
		return err
	}
	if err := writeVerified(l.path(launchdPlist), plistTemplate, 0o644); err != nil {
		return err
	}
	if err := l.stop(); err != nil {
		return err
	}
	return l.start()
}

// Uninstall stops the service (it disconnects and restores), restores
// whatever is left (removeAll), then removes the plist and the installed
// daemon; purge also removes the data and the logs. When the restore fails
// nothing is removed and the service is started again, to go on restoring.
func (l LaunchdInstaller) Uninstall(purge bool, removeAll func() error) error {
	if err := l.stop(); err != nil {
		return err
	}
	if err := removeAll(); err != nil {
		if _, statErr := os.Stat(l.path(launchdPlist)); statErr == nil {
			return errors.Join(err, l.start())
		}
		return err
	}
	if err := os.Remove(l.path(launchdPlist)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	remove := []string{launchdBin}
	if purge {
		remove = []string{launchdSupport, launchdLogs, launchdRun}
	}
	for _, d := range remove {
		if err := os.RemoveAll(l.path(d)); err != nil {
			return err
		}
	}
	return nil
}

// stop unloads the service and waits for the daemon to be gone: bootout
// returns while it is still restoring DNS.
func (l LaunchdInstaller) stop() error {
	if !l.Ctl.Loaded() {
		return nil
	}
	// A failed bootout matters only if the service stays loaded.
	err := l.Ctl.Bootout()
	for waited := time.Duration(0); l.Ctl.Loaded(); waited += stopPoll {
		if waited >= stopTimeout {
			return errors.Join(fmt.Errorf("sysinstall: %s is still loaded after %s", launchdLabel, stopTimeout), err)
		}
		l.Sleep(stopPoll)
	}
	return nil
}

// start bootstraps the service, retrying because launchd can still be
// releasing the label.
func (l LaunchdInstaller) start() error {
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			l.Sleep(time.Second)
		}
		if err = l.Ctl.Bootstrap(l.path(launchdPlist)); err == nil {
			return nil
		}
	}
	return err
}
