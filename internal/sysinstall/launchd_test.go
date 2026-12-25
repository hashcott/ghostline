//go:build !windows

package sysinstall

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeCtl records the launchctl calls that change something. After Bootout
// the service stays loaded for linger more polls (forever when negative).
// Each Loaded takes the next of loadedErrs (nil: answer normally); unknown
// fails every one after them.
type fakeCtl struct {
	calls         []string
	loaded        bool
	linger        int
	stopping      bool
	bootstrapErrs []error
	loadsAnyway   bool // a failed Bootstrap still loads the service
	bootoutErr    error
	loadedErrs    []error
	unknown       error
}

func (f *fakeCtl) Loaded() (bool, error) {
	if f.stopping {
		if f.linger == 0 {
			f.loaded, f.stopping = false, false
		} else {
			f.linger--
		}
	}
	err := f.unknown
	if len(f.loadedErrs) > 0 {
		err, f.loadedErrs = f.loadedErrs[0], f.loadedErrs[1:]
	}
	if err != nil {
		return false, err
	}
	return f.loaded, nil
}

func (f *fakeCtl) Bootstrap(plist string) error {
	call := "bootstrap " + filepath.Base(plist)
	if f.loaded {
		call += " while loaded"
	}
	f.calls = append(f.calls, call)
	if len(f.bootstrapErrs) > 0 {
		err := f.bootstrapErrs[0]
		f.bootstrapErrs = f.bootstrapErrs[1:]
		f.loaded = f.loaded || (err != nil && f.loadsAnyway)
		return err
	}
	f.loaded = true
	return nil
}

func (f *fakeCtl) Bootout() error {
	f.calls = append(f.calls, "bootout")
	f.stopping = f.bootoutErr == nil
	return f.bootoutErr
}

const bootstrapCall = "bootstrap io.github.hashcott.ghostline.plist"

func newLaunchd(t *testing.T) (LaunchdInstaller, *fakeCtl, *time.Duration) {
	t.Helper()
	self := filepath.Join(t.TempDir(), "ghostlined")
	require.NoError(t, os.WriteFile(self, []byte("\xcf\xfa\xed\xfe ghostlined build"), 0o755))
	ctl, slept := &fakeCtl{}, new(time.Duration)
	return LaunchdInstaller{Root: t.TempDir(), Self: self, Ctl: ctl, Sleep: func(d time.Duration) { *slept += d }}, ctl, slept
}

func (l LaunchdInstaller) has(p string) bool {
	_, err := os.Stat(filepath.Join(l.Root, p))
	return err == nil
}

func requireMode(t *testing.T, l LaunchdInstaller, p string, mode os.FileMode) {
	t.Helper()
	fi, err := os.Stat(filepath.Join(l.Root, p))
	require.NoError(t, err)
	require.Equal(t, mode, fi.Mode().Perm(), p)
}

func TestLaunchd_Install(t *testing.T) {
	l, ctl, _ := newLaunchd(t)
	// An existing directory gets its mode back.
	require.NoError(t, os.MkdirAll(filepath.Join(l.Root, "/Library/Application Support/Ghostline/data"), 0o777))
	require.NoError(t, l.Install())

	want, err := os.ReadFile(l.Self)
	require.NoError(t, err)
	got, err := os.ReadFile(filepath.Join(l.Root, "/Library/Application Support/Ghostline/bin/ghostlined"))
	require.NoError(t, err)
	require.Equal(t, want, got)

	for p, mode := range map[string]os.FileMode{
		"/Library/Application Support/Ghostline":                    0o755,
		"/Library/Application Support/Ghostline/bin":                0o755,
		"/Library/Application Support/Ghostline/bin/ghostlined":     0o755,
		"/Library/Application Support/Ghostline/data":               0o700,
		"/Library/Logs/Ghostline":                                   0o750,
		"/var/run/ghostline":                                        0o755,
		"/Library/LaunchDaemons/io.github.hashcott.ghostline.plist": 0o644,
	} {
		requireMode(t, l, p, mode)
	}

	plist, err := os.ReadFile(filepath.Join(l.Root, "/Library/LaunchDaemons/io.github.hashcott.ghostline.plist"))
	require.NoError(t, err)
	for _, s := range []string{
		"<key>Label</key>\n\t<string>io.github.hashcott.ghostline</string>",
		"<key>ProgramArguments</key>\n\t<array>\n\t\t<string>/Library/Application Support/Ghostline/bin/ghostlined</string>\n\t\t<string>--daemon</string>\n\t</array>",
		"<key>RunAtLoad</key>\n\t<true/>",
		"<key>KeepAlive</key>\n\t<true/>",
		"<key>ExitTimeOut</key>\n\t<integer>20</integer>",
		"<key>ProcessType</key>\n\t<string>Interactive</string>",
		"<key>StandardErrorPath</key>\n\t<string>/Library/Logs/Ghostline/ghostlined.stderr.log</string>",
	} {
		require.Contains(t, string(plist), s)
	}
	require.Equal(t, []string{bootstrapCall}, ctl.calls)
}

func TestLaunchd_PlistNeverPointsAtSelf(t *testing.T) {
	l, _, _ := newLaunchd(t)
	require.NoError(t, l.Install())
	plist, err := os.ReadFile(filepath.Join(l.Root, launchdPlist))
	require.NoError(t, err)
	require.NotContains(t, string(plist), l.Self)
}

func TestLaunchd_UpdateWaitsForTheOldDaemon(t *testing.T) {
	l, ctl, slept := newLaunchd(t)
	ctl.loaded, ctl.linger = true, 3
	require.NoError(t, l.Install())
	require.Equal(t, []string{"bootout", bootstrapCall}, ctl.calls)
	require.Equal(t, 1500*time.Millisecond, *slept)
}

func TestLaunchd_UpdateGivesUp(t *testing.T) {
	l, ctl, slept := newLaunchd(t)
	ctl.loaded, ctl.linger = true, -1
	err := l.Install()
	require.Error(t, err)
	require.NotErrorIs(t, err, ErrNotRunning)
	require.Equal(t, []string{"bootout", bootstrapCall + " while loaded"}, ctl.calls)
	require.Equal(t, 30*time.Second, *slept)
}

// launchd can still be releasing the label.
func TestLaunchd_BootstrapRetries(t *testing.T) {
	l, ctl, slept := newLaunchd(t)
	busy := errors.New("busy")
	ctl.bootstrapErrs = []error{busy, busy}
	require.NoError(t, l.Install())
	require.Len(t, ctl.calls, 3)
	require.Equal(t, 2*time.Second, *slept)

	ctl.calls, ctl.loaded = nil, false
	ctl.bootstrapErrs = []error{busy, busy, busy, busy, busy, nil}
	require.ErrorIs(t, l.Install(), busy)
	require.Len(t, ctl.calls, 5)
}

func TestLaunchd_Uninstall(t *testing.T) {
	for _, purge := range []bool{false, true} {
		l, ctl, _ := newLaunchd(t)
		require.NoError(t, l.Install())
		ctl.calls = nil
		require.NoError(t, l.Uninstall(purge, func() error {
			require.True(t, l.has(launchdDaemon), "removeAll runs before anything is deleted")
			ctl.calls = append(ctl.calls, "removeAll")
			return nil
		}))
		require.Equal(t, []string{"bootout", "removeAll"}, ctl.calls)
		require.False(t, l.has(launchdPlist))
		require.False(t, l.has("/Library/Application Support/Ghostline/bin"))
		for _, p := range []string{"/Library/Application Support/Ghostline/data", "/Library/Application Support/Ghostline", "/Library/Logs/Ghostline", "/var/run/ghostline"} {
			require.Equal(t, !purge, l.has(p), "purge=%v %s", purge, p)
		}
	}
}

// Review Focus 5: DNS is not restored, so the daemon stays and goes on
// restoring.
func TestLaunchd_UninstallKeepsEverythingWhenRestoreFails(t *testing.T) {
	l, ctl, _ := newLaunchd(t)
	require.NoError(t, l.Install())
	ctl.calls = nil
	boom := errors.New("restore failed")
	require.ErrorIs(t, l.Uninstall(true, func() error { return boom }), boom)
	require.Equal(t, []string{"bootout", bootstrapCall}, ctl.calls)
	require.True(t, l.has(launchdPlist))
	require.True(t, l.has(launchdDaemon))

	busy := errors.New("busy")
	ctl.bootstrapErrs = []error{busy, busy, busy, busy, busy}
	err := l.Uninstall(true, func() error { return boom })
	require.ErrorIs(t, err, boom)
	require.ErrorIs(t, err, busy)
}

func TestLaunchd_UninstallWaitsForTheDaemon(t *testing.T) {
	l, ctl, slept := newLaunchd(t)
	require.NoError(t, l.Install())
	ctl.linger = 3
	require.NoError(t, l.Uninstall(false, func() error {
		require.False(t, ctl.loaded)
		return nil
	}))

	require.NoError(t, l.Install())
	ctl.linger, *slept, ctl.calls = -1, 0, nil
	busy := errors.New("busy")
	ctl.bootstrapErrs = []error{busy}
	called := false
	err := l.Uninstall(true, func() error { called = true; return nil })
	require.ErrorIs(t, err, busy)
	require.NotErrorIs(t, err, ErrNotRunning)
	require.Equal(t, []string{"bootout", bootstrapCall + " while loaded"}, ctl.calls)
	require.False(t, called)
	require.Equal(t, 30*time.Second, *slept)
	require.True(t, l.has(launchdPlist))
	require.True(t, l.has(launchdDaemon))
}

func TestLaunchd_RefusesSymlinks(t *testing.T) {
	for _, dir := range launchdDirs {
		l, ctl, _ := newLaunchd(t)
		link, target := filepath.Join(l.Root, dir), t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Dir(link), 0o755))
		require.NoError(t, os.Symlink(target, link))
		require.ErrorContains(t, l.Install(), "symlink", dir)
		require.Empty(t, ctl.calls)
		written, err := os.ReadDir(target)
		require.NoError(t, err)
		require.Empty(t, written, dir)
		for _, p := range []string{launchdPlist, launchdDaemon} {
			require.False(t, l.has(p), "%s: %s", dir, p)
		}
	}
}

func TestLaunchd_UninstallTwice(t *testing.T) {
	l, ctl, _ := newLaunchd(t)
	called := 0
	removeAll := func() error { called++; return nil }
	require.NoError(t, l.Uninstall(false, removeAll))
	require.NoError(t, l.Uninstall(true, removeAll))
	require.Equal(t, 2, called)
	require.Empty(t, ctl.calls)

	// Nothing installed and the restore fails: there is nothing to start.
	boom := errors.New("restore failed")
	require.ErrorIs(t, l.Uninstall(false, func() error { return boom }), boom)
	require.Empty(t, ctl.calls)
}

var launchdDirs = []string{
	"/Library/Application Support/Ghostline",
	"/Library/Application Support/Ghostline/bin",
	"/Library/Application Support/Ghostline/data",
	"/Library/Logs/Ghostline",
	"/var/run/ghostline",
}

// Its owner can change what root runs from it. bin and data are left out:
// their parent would be refused first.
func TestLaunchd_RefusesForeignDirectories(t *testing.T) {
	for _, dir := range []string{"/Library/Application Support/Ghostline", "/Library/Logs/Ghostline", "/var/run/ghostline"} {
		l, ctl, _ := newLaunchd(t)
		p := filepath.Join(l.Root, dir)
		require.NoError(t, os.MkdirAll(p, 0o700))
		// No second user in a test: expect another owner instead.
		require.ErrorContains(t, l.install(os.Geteuid()+1), p+" is owned by", dir)
		require.Empty(t, ctl.calls)
		requireMode(t, l, dir, 0o700)
		require.False(t, l.has(launchdDaemon), dir)
		require.False(t, l.has(launchdPlist), dir)
	}
}

func TestLaunchd_StaleNewFile(t *testing.T) {
	for name, plant := range map[string]func(string, string) error{"symlink": os.Symlink, "hard link": os.Link} {
		l, _, _ := newLaunchd(t)
		planted := filepath.Join(l.Root, "planted")
		require.NoError(t, os.WriteFile(planted, []byte("planted"), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Join(l.Root, launchdBin), 0o755))
		require.NoError(t, plant(planted, filepath.Join(l.Root, launchdDaemon)+".new"))
		require.NoError(t, l.Install(), name)

		got, err := os.ReadFile(planted)
		require.NoError(t, err)
		require.Equal(t, "planted", string(got), name)
		requireMode(t, l, "planted", 0o600)
		fi, err := os.Lstat(filepath.Join(l.Root, launchdDaemon))
		require.NoError(t, err)
		require.True(t, fi.Mode().IsRegular(), name)
		pi, err := os.Stat(planted)
		require.NoError(t, err)
		require.False(t, os.SameFile(fi, pi), name)
	}
}

func TestLaunchd_UnknownIsNotGone(t *testing.T) {
	unknown := errors.New("launchctl timed out")

	// Before Bootout: it may be loaded.
	l, ctl, _ := newLaunchd(t)
	ctl.loaded, ctl.loadedErrs = true, []error{unknown}
	require.NoError(t, l.Install())
	require.Equal(t, []string{"bootout", bootstrapCall}, ctl.calls)

	// While waiting: keep polling.
	ctl.calls, ctl.loadedErrs = nil, []error{nil, unknown, unknown}
	require.NoError(t, l.Install())
	require.Equal(t, []string{"bootout", bootstrapCall}, ctl.calls)

	// Never known: nothing is deleted.
	ctl.unknown = unknown
	err := l.Install()
	require.ErrorIs(t, err, unknown)
	require.NotErrorIs(t, err, ErrNotRunning)
	called := false
	require.ErrorIs(t, l.Uninstall(true, func() error { called = true; return nil }), unknown)
	require.False(t, called)
	require.True(t, l.has(launchdDaemon))
	require.True(t, l.has(launchdPlist))
}

func TestLaunchd_BootoutFails(t *testing.T) {
	l, ctl, slept := newLaunchd(t)
	require.NoError(t, l.Install())
	boom := errors.New("bootout failed")
	ctl.bootoutErr = boom
	require.ErrorIs(t, l.Uninstall(true, func() error { return nil }), boom)
	require.Equal(t, 30*time.Second, *slept)
	require.True(t, l.has(launchdDaemon))
}

func TestLaunchd_StartFails(t *testing.T) {
	busy, unknown := errors.New("busy"), errors.New("launchctl timed out")
	five := []error{busy, busy, busy, busy, busy}

	l, ctl, _ := newLaunchd(t)
	ctl.bootstrapErrs = five
	err := l.Install()
	require.ErrorIs(t, err, ErrNotRunning)
	require.ErrorIs(t, err, busy)

	// Bootstrap failed, yet the service is there.
	l, ctl, _ = newLaunchd(t)
	ctl.bootstrapErrs, ctl.loadsAnyway = []error{busy}, true
	require.NoError(t, l.Install())
	require.Equal(t, []string{bootstrapCall}, ctl.calls)

	// It may be running: not ErrNotRunning.
	l, ctl, _ = newLaunchd(t)
	ctl.bootstrapErrs = five
	ctl.loadedErrs = []error{nil, unknown, unknown, unknown, unknown, unknown}
	err = l.Install()
	require.ErrorIs(t, err, busy)
	require.NotErrorIs(t, err, ErrNotRunning)
}
