//go:build !windows

package sysinstall

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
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

	// The plist's ExitTimeOut gives a stopping daemon 20 s before launchd
	// kills it; launchd's own default is too short to restore DNS.
	stopTimeout = 30 * time.Second
	stopPoll    = 500 * time.Millisecond
)

// Service installs and removes the background service.
type Service interface {
	Install() error
	Uninstall(purge bool, removeAll func() error) error
}

// ErrNotRunning: Install stopped the old service, or had none, and could not
// start the new one, so nobody is there to restore DNS.
var ErrNotRunning = errors.New("sysinstall: the service is not running")

// Launchctl is what an install asks of launchd about the service.
type Launchctl interface {
	Loaded() (bool, error) // an error: unknown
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
func (l LaunchdInstaller) Install() error { return l.install(os.Geteuid()) }

// install is Install for the user who must own the directories: root.
func (l LaunchdInstaller) install(uid int) error {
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
		if err := checkDir(l.path(d.path), uid); err != nil {
			return err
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
	notRunning, err := l.start()
	if notRunning {
		return fmt.Errorf("%w: %w", ErrNotRunning, err)
	}
	return err
}

// checkDir refuses a directory that is a symlink or that uid does not own:
// taking it over would keep whatever its owner put there. A missing one is
// fine.
func checkDir(path string, uid int) error {
	fi, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return err
	case fi.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("sysinstall: %s is a symlink", path)
	}
	if owner := int(fi.Sys().(*syscall.Stat_t).Uid); owner != uid {
		return fmt.Errorf("sysinstall: %s is owned by user %d, not %d", path, owner, uid)
	}
	return nil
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
			_, startErr := l.start()
			return errors.Join(err, startErr)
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
// returns while it is still restoring DNS. Only a clear "not loaded" counts
// as gone. On a timeout it bootstraps once, in case the daemon went away at
// the last moment, and still fails.
func (l LaunchdInstaller) stop() error {
	if loaded, err := l.Ctl.Loaded(); err == nil && !loaded {
		return nil
	}
	// A failed bootout matters only if the service stays loaded.
	bootoutErr := l.Ctl.Bootout()
	for waited := time.Duration(0); ; waited += stopPoll {
		loaded, err := l.Ctl.Loaded()
		if err == nil && !loaded {
			return nil
		}
		if waited >= stopTimeout {
			return errors.Join(fmt.Errorf("sysinstall: %s did not stop within %s", launchdLabel, stopTimeout),
				err, bootoutErr, l.Ctl.Bootstrap(l.path(launchdPlist)))
		}
		l.Sleep(stopPoll)
	}
}

// start bootstraps the service, retrying because launchd can still be
// releasing the label. A failed bootstrap that leaves it loaded is success;
// notRunning says it is surely not loaded.
func (l LaunchdInstaller) start() (notRunning bool, err error) {
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			l.Sleep(time.Second)
		}
		if err = l.Ctl.Bootstrap(l.path(launchdPlist)); err == nil {
			return false, nil
		}
		loaded, loadedErr := l.Ctl.Loaded()
		if loadedErr == nil && loaded {
			return false, nil
		}
		notRunning = loadedErr == nil
	}
	return notRunning, err
}
