package client

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/issue"
	"github.com/hashcott/ghostline/internal/rpc"
	"github.com/hashcott/ghostline/internal/testutil"
	"github.com/stretchr/testify/require"
)

type darwinRecRun struct {
	calls [][]string
	err   error
}

func (r *darwinRecRun) run(name string, args ...string) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return r.err
}

func testDarwinInstaller(t *testing.T, exe string, exists ...string) (*installer, *darwinRecRun) {
	t.Helper()
	r := &darwinRecRun{}
	return &installer{
		exists:     func(p string) bool { return slices.Contains(exists, p) },
		executable: func() (string, error) { return exe, nil },
		run:        r.run,
		swVers:     func() []byte { return []byte("ProductName:\tmacOS\nProductVersion:\t27.2.1\nBuildVersion:\t26B131\n") },
	}, r
}

func TestDarwinInstaller_Info(t *testing.T) {
	const (
		exe    = "/Applications/Ghostline.app/Contents/MacOS/Ghostline"
		daemon = "/Applications/Ghostline.app/Contents/MacOS/ghostlined"
		plist  = "/Library/LaunchDaemons/io.github.hashcott.ghostline.plist"
	)

	in, _ := testDarwinInstaller(t, exe, daemon)
	require.Equal(t, app.InstallInfo{Kind: "app", Unit: false, CanUninstall: false}, in.info())

	in, _ = testDarwinInstaller(t, exe, daemon, plist)
	require.Equal(t, app.InstallInfo{Kind: "app", Unit: true, CanUninstall: true}, in.info())

	in, _ = testDarwinInstaller(t, exe)
	require.Equal(t, app.InstallInfo{Kind: "", Unit: false, CanUninstall: false}, in.info())

	in, _ = testDarwinInstaller(t, exe, plist)
	require.Equal(t, app.InstallInfo{Kind: "", Unit: true, CanUninstall: true}, in.info())
}

func TestDarwinInstaller_QuotesSpecialPath(t *testing.T) {
	const (
		exe    = "/Users/Harry's Mac/Applications/Ghostline.app/Contents/MacOS/Ghostline"
		daemon = "/Users/Harry's Mac/Applications/Ghostline.app/Contents/MacOS/ghostlined"
	)
	in, r := testDarwinInstaller(t, exe, daemon)
	require.NoError(t, in.install())
	require.Equal(t, [][]string{{
		"/usr/bin/osascript",
		"-e", "on run argv",
		"-e", "do shell script (item 1 of argv) with administrator privileges",
		"-e", "end run",
		"--",
		`'/Users/Harry'\''s Mac/Applications/Ghostline.app/Contents/MacOS/ghostlined' --install-system`,
	}}, r.calls)
}

func TestDarwinInstaller_InstallMissingDaemonUnsupported(t *testing.T) {
	in, r := testDarwinInstaller(t, "/Applications/Ghostline.app/Contents/MacOS/Ghostline")
	err := in.install()
	require.ErrorContains(t, err, app.CodeServiceActionUnsupported)
	require.Empty(t, r.calls)
}

func TestDarwinInstaller_InstallExecutableError(t *testing.T) {
	in, r := testDarwinInstaller(t, "")
	boom := errors.New("no executable")
	in.executable = func() (string, error) { return "", boom }
	require.ErrorIs(t, in.install(), boom)
	require.Empty(t, r.calls)
}

func TestDarwinInstaller_AdminCancelReturnsCommand(t *testing.T) {
	const (
		exe    = "/Users/Harry's Mac/Applications/Ghostline.app/Contents/MacOS/Ghostline"
		daemon = "/Users/Harry's Mac/Applications/Ghostline.app/Contents/MacOS/ghostlined"
	)
	in, r := testDarwinInstaller(t, exe, daemon)
	r.err = &exec.ExitError{}
	err := in.install()
	want := app.CodePkexecFailed + `: sudo '/Users/Harry'\''s Mac/Applications/Ghostline.app/Contents/MacOS/ghostlined' --install-system`
	require.True(t, strings.HasPrefix(err.Error(), want), err.Error())

	err = in.start()
	wantStart := app.CodePkexecFailed + ": sudo /bin/launchctl enable system/io.github.hashcott.ghostline && sudo /bin/launchctl bootstrap system /Library/LaunchDaemons/io.github.hashcott.ghostline.plist"
	require.EqualError(t, err, wantStart)

	err = in.uninstall()
	wantUninstall := app.CodePkexecFailed + ": sudo '/Library/Application Support/Ghostline/bin/ghostlined' --uninstall-system"
	require.True(t, strings.HasPrefix(err.Error(), wantUninstall), err.Error())
}

func TestDarwinInstaller_StartAndUninstall(t *testing.T) {
	in, r := testDarwinInstaller(t, "/Applications/Ghostline.app/Contents/MacOS/Ghostline")
	require.NoError(t, in.start())
	require.NoError(t, in.uninstall())
	require.Equal(t, [][]string{
		{
			"/usr/bin/osascript",
			"-e", "on run argv",
			"-e", "do shell script (item 1 of argv) with administrator privileges",
			"-e", "end run",
			"--",
			"/bin/launchctl enable system/io.github.hashcott.ghostline && /bin/launchctl bootstrap system /Library/LaunchDaemons/io.github.hashcott.ghostline.plist",
		},
		{
			"/usr/bin/osascript",
			"-e", "on run argv",
			"-e", "do shell script (item 1 of argv) with administrator privileges",
			"-e", "end run",
			"--",
			"'/Library/Application Support/Ghostline/bin/ghostlined' --uninstall-system",
		},
	}, r.calls)
}

func TestDarwinInstaller_IssueFields(t *testing.T) {
	in, _ := testDarwinInstaller(t, "/Applications/Ghostline.app/Contents/MacOS/Ghostline")
	f := in.issueFields()
	require.Equal(t, "macOS 27.2.1 (26B131)", f.OSVersion)
	require.Equal(t, issue.PkgMacOSDMG, f.Package)
}

func TestDarwinClient_UnreachableCapabilities(t *testing.T) {
	s, conn := New(filepath.Join(t.TempDir(), "missing.sock"), quiet(), nil)
	defer conn.Close()

	info := s.AppInfo()
	require.True(t, info.NativeWindowControls)
	require.False(t, info.Certs)
	require.False(t, info.DPI)
	require.Equal(t, brand.Version, info.Version)

	sn := s.GetSnapshot()
	require.Equal(t, app.StatusError, sn.Status)
	require.Equal(t, app.CodeDaemonUnreachable, sn.Error.Code)
	require.Equal(t, "darwin", sn.Platform)
}

func TestDarwinAppInfo_OutsideApplicationsDisablesSelfUpdate(t *testing.T) {
	daemonInfo := app.AppInfo{
		Version:    "0.9.0-beta.5",
		UpdateTag:  "v0.9.0-beta.6",
		UpdateURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
		SelfUpdate: true,
	}
	sock := testutil.SockPath(t)
	l, err := net.Listen("unix", sock)
	require.NoError(t, err)
	srv := rpc.NewServer(func(_ context.Context, method string, _ []json.RawMessage) (json.RawMessage, error) {
		require.Equal(t, "AppInfo", method)
		return json.Marshal(daemonInfo)
	}, "0.9.0-beta.5", func(net.Conn) error { return nil }, quiet())
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()

	const wantDMG = "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/Ghostline-0.9.0-beta.6-macos-arm64.dmg"

	t.Run("outside /Applications disables self-update", func(t *testing.T) {
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()
		s.inst.goarch = "arm64"
		s.inst.executable = func() (string, error) {
			return "/Volumes/Ghostline/Ghostline.app/Contents/MacOS/Ghostline", nil
		}
		s.inst.evalSymlinks = func(p string) (string, error) { return p, nil }

		info := s.AppInfo()
		require.False(t, info.SelfUpdate)
		require.Equal(t, "dmg-manual", info.UpdateKind)
		require.Equal(t, wantDMG, info.UpdateDownloadURL)
	})

	t.Run("inside /Applications keeps self-update", func(t *testing.T) {
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()
		s.inst.goarch = "arm64"
		s.inst.executable = func() (string, error) {
			return "/Applications/Ghostline.app/Contents/MacOS/Ghostline", nil
		}
		s.inst.evalSymlinks = func(p string) (string, error) { return p, nil }

		info := s.AppInfo()
		require.True(t, info.SelfUpdate)
		require.Equal(t, "self", info.UpdateKind)
		require.Equal(t, wantDMG, info.UpdateDownloadURL)
	})

	t.Run("symlinked /Applications/Ghostline.app disables self-update", func(t *testing.T) {
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()
		s.inst.goarch = "arm64"
		s.inst.executable = func() (string, error) {
			return "/Applications/Ghostline.app/Contents/MacOS/Ghostline", nil
		}
		s.inst.evalSymlinks = func(string) (string, error) {
			return "/Volumes/Ghostline/Ghostline.app/Contents/MacOS/Ghostline", nil
		}

		info := s.AppInfo()
		require.False(t, info.SelfUpdate)
		require.Equal(t, "dmg-manual", info.UpdateKind)
		require.Equal(t, wantDMG, info.UpdateDownloadURL)
	})

	t.Run("daemon SelfUpdate false forces dmg-manual even in /Applications", func(t *testing.T) {
		daemonInfo.SelfUpdate = false
		defer func() { daemonInfo.SelfUpdate = true }()
		s, conn := New(sock, quiet(), nil)
		defer conn.Close()
		s.inst.goarch = "arm64"
		s.inst.executable = func() (string, error) {
			return "/Applications/Ghostline.app/Contents/MacOS/Ghostline", nil
		}
		s.inst.evalSymlinks = func(p string) (string, error) { return p, nil }

		info := s.AppInfo()
		require.False(t, info.SelfUpdate)
		require.Equal(t, "dmg-manual", info.UpdateKind)
		require.Equal(t, wantDMG, info.UpdateDownloadURL)
	})
}
