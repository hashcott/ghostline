package client

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/issue"
	"github.com/hashcott/ghostline/internal/sysinstall"
	"github.com/stretchr/testify/require"
)

type recRun struct {
	calls [][]string
	err   error
}

func (r *recRun) run(name string, args ...string) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return r.err
}

func testInstaller(t *testing.T, env map[string]string, exe string, exists ...string) (*installer, *recRun) {
	t.Helper()
	r := &recRun{}
	return &installer{
		getenv:     func(k string) string { return env[k] },
		exists:     func(p string) bool { _, err := os.Stat(p); return err == nil || contains(exists, p) },
		osRelease:  func() []byte { return []byte("ID=arch\n") },
		executable: func() (string, error) { return exe, nil },
		run:        r.run,
	}, r
}

func TestIssueFields_NameThePackage(t *testing.T) {
	in, _ := testInstaller(t, map[string]string{"APPIMAGE": "/home/u/Ghostline.AppImage"}, "/tmp/.mount/usr/bin/ghostline")
	in.osRelease = func() []byte { return []byte("ID=fedora\nPRETTY_NAME=\"Fedora Linux 41\"\n") }
	f := in.issueFields()
	require.Equal(t, "Fedora Linux 41", f.OSVersion)
	require.Equal(t, issue.PkgAppImage, f.Package)
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if x == y {
			return true
		}
	}
	return false
}

func TestInstaller_Info(t *testing.T) {
	in, _ := testInstaller(t, map[string]string{"APPIMAGE": "/h/G.AppImage"}, "/x", sysinstall.SelfUnit)
	require.Equal(t, app.InstallInfo{Kind: "appimage", Unit: true}, in.info())
}

// Root cannot read the AppImage's FUSE mount: the daemon is copied to the
// runtime directory first.
func TestInstaller_AppImageCopiesThenPkexec(t *testing.T) {
	appdir, runtime := t.TempDir(), t.TempDir()
	src := filepath.Join(appdir, "usr", "lib", "ghostline", "ghostlined")
	require.NoError(t, os.MkdirAll(filepath.Dir(src), 0o755))
	require.NoError(t, os.WriteFile(src, []byte("daemon"), 0o755))
	in, r := testInstaller(t, map[string]string{"APPIMAGE": "/h/G.AppImage", "APPDIR": appdir, "XDG_RUNTIME_DIR": runtime}, filepath.Join(appdir, "usr", "bin", "ghostline"))
	require.NoError(t, in.install())
	require.Len(t, r.calls, 1)
	dst := r.calls[0][1]
	require.Equal(t, runtime, filepath.Dir(filepath.Dir(dst)), "in the runtime directory")
	got, err := os.ReadFile(dst)
	require.NoError(t, err)
	require.Equal(t, "daemon", string(got))
	fi, _ := os.Stat(dst)
	require.Equal(t, os.FileMode(0o755), fi.Mode().Perm())
	require.Equal(t, [][]string{{"pkexec", dst, "--install-system"}}, r.calls)
}

func TestInstaller_TarballUsesItsDaemon(t *testing.T) {
	root := t.TempDir()
	daemon := filepath.Join(root, "lib", "ghostline", "ghostlined")
	require.NoError(t, os.MkdirAll(filepath.Dir(daemon), 0o755))
	require.NoError(t, os.WriteFile(daemon, []byte("d"), 0o755))
	in, r := testInstaller(t, nil, filepath.Join(root, "bin", "ghostline"))
	require.NoError(t, in.install())
	require.Equal(t, [][]string{{"pkexec", daemon, "--install-system"}}, r.calls)

	in, r = testInstaller(t, nil, filepath.Join(t.TempDir(), "ghostline"))
	err := in.install()
	require.ErrorContains(t, err, app.CodeServiceInstallManual)
	require.Empty(t, r.calls)
}

func TestInstaller_StartService(t *testing.T) {
	in, r := testInstaller(t, nil, "/usr/bin/ghostline", sysinstall.PackageUnit)
	require.NoError(t, in.start())
	require.Equal(t, [][]string{{"pkexec", "systemctl", "enable", "--now", "ghostline.service"}}, r.calls)
}

// Review Focus 5: dismissed, wrong password or no polkit agent.
func TestInstaller_PkexecFailureSaysWhatToRun(t *testing.T) {
	in, r := testInstaller(t, nil, "/usr/bin/ghostline", sysinstall.PackageUnit)
	r.err = &exec.ExitError{}
	err := in.start()
	require.True(t, strings.HasPrefix(err.Error(), app.CodePkexecFailed+": sudo systemctl enable --now ghostline.service"), err.Error())
	r.err = errors.New(`exec: "pkexec": executable file not found in $PATH`)
	require.ErrorContains(t, in.start(), app.CodePkexecFailed)
}

// Review I4: without XDG_RUNTIME_DIR the daemon is staged in a new
// private directory, never a fixed path in /tmp that another local user
// could create first and swap the binary in before pkexec runs it.
func TestInstaller_AppImageWithoutRuntimeDirUsesPrivateTemp(t *testing.T) {
	appdir, tmp := t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", tmp)
	src := filepath.Join(appdir, "usr", "lib", "ghostline", "ghostlined")
	require.NoError(t, os.MkdirAll(filepath.Dir(src), 0o755))
	require.NoError(t, os.WriteFile(src, []byte("daemon"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "ghostline-install"), 0o777), "planted by someone else")
	in, r := testInstaller(t, map[string]string{"APPIMAGE": "/h/G.AppImage", "APPDIR": appdir}, filepath.Join(appdir, "usr", "bin", "ghostline"))
	require.NoError(t, in.install())
	require.Len(t, r.calls, 1)
	dst := r.calls[0][1]
	require.NotEqual(t, filepath.Join(tmp, "ghostline-install", "ghostlined"), dst)
	fi, err := os.Stat(filepath.Dir(dst))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), fi.Mode().Perm())
	got, err := os.ReadFile(dst)
	require.NoError(t, err)
	require.Equal(t, "daemon", string(got))
}

func TestLinuxClient_UnreachableCapabilities(t *testing.T) {
	s, conn := New(filepath.Join(t.TempDir(), "missing.sock"), quiet(), nil)
	defer conn.Close()

	info := s.AppInfo()
	require.False(t, info.NativeWindowControls)
	require.True(t, info.Certs)
	require.True(t, info.DPI)
	require.Equal(t, brand.Version, info.Version)

	sn := s.GetSnapshot()
	require.Equal(t, app.StatusError, sn.Status)
	require.Equal(t, app.CodeDaemonUnreachable, sn.Error.Code)
	require.Equal(t, "linux", sn.Platform)
}

func TestLinuxAppInfo_UpdateCommandAndDownloadURL(t *testing.T) {
	cases := []struct {
		name        string
		env         map[string]string
		exists      []string
		bins        []string
		osRelease   string
		tag         string
		releaseURL  string
		wantKind    string
		wantCmd     string
		wantDownURL string
	}{
		{
			name:        "deb stable",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"apt-get"},
			osRelease:   "ID=ubuntu\n",
			tag:         "v0.9.0",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
			wantKind:    "deb",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0/ghostline_0.9.0_amd64.deb",
		},
		{
			name:        "deb prerelease",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"apt-get"},
			osRelease:   "ID=debian\n",
			tag:         "v0.9.0-beta.6",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
			wantKind:    "deb",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=0.9.0-beta.6 sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/ghostline_0.9.0.beta.6_amd64.deb",
		},
		{
			name:        "rpm stable",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"dnf"},
			osRelease:   "ID=fedora\n",
			tag:         "v0.9.0",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
			wantKind:    "rpm",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0/ghostline-0.9.0-1.x86_64.rpm",
		},
		{
			name:        "rpm prerelease",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"dnf"},
			osRelease:   "ID=fedora\n",
			tag:         "v0.9.0-beta.6",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
			wantKind:    "rpm",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=0.9.0-beta.6 sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/ghostline-0.9.0.beta.6-1.x86_64.rpm",
		},
		{
			name:        "tarball stable",
			bins:        []string{"apt-get"},
			osRelease:   "ID=ubuntu\n",
			tag:         "v0.9.0",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
			wantKind:    "tarball",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0/ghostline-0.9.0-linux-amd64.tar.gz",
		},
		{
			name:        "tarball prerelease",
			bins:        []string{"pacman"},
			osRelease:   "ID=arch\n",
			tag:         "v0.9.0-beta.6",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
			wantKind:    "tarball",
			wantCmd:     "curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=0.9.0-beta.6 sh",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/ghostline-0.9.0-beta.6-linux-amd64.tar.gz",
		},
		{
			name:        "appimage stable",
			env:         map[string]string{"APPIMAGE": "/home/u/Ghostline.AppImage"},
			osRelease:   "ID=ubuntu\n",
			tag:         "v0.9.0",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
			wantKind:    "appimage",
			wantCmd:     "chmod +x Ghostline-0.9.0-x86_64.AppImage",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0/Ghostline-0.9.0-x86_64.AppImage",
		},
		{
			name:        "appimage prerelease",
			env:         map[string]string{"APPIMAGE": "/home/u/Ghostline.AppImage"},
			osRelease:   "ID=fedora\n",
			tag:         "v0.9.0-beta.6",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
			wantKind:    "appimage",
			wantCmd:     "chmod +x Ghostline-0.9.0-beta.6-x86_64.AppImage",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/Ghostline-0.9.0-beta.6-x86_64.AppImage",
		},
		{
			name:        "aur packaged",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"pacman"},
			osRelease:   "ID=arch\n",
			tag:         "v0.9.0",
			releaseURL:  "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
			wantKind:    "aur",
			wantCmd:     "makepkg -si",
			wantDownURL: "https://github.com/hashcott/ghostline/releases/tag/v0.9.0",
		},
		{
			name:        "no announced update",
			exists:      []string{sysinstall.PackageUnit},
			bins:        []string{"apt-get"},
			osRelease:   "ID=ubuntu\n",
			tag:         "",
			wantKind:    "",
			wantCmd:     "",
			wantDownURL: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in, _ := testInstaller(t, tc.env, "/usr/bin/ghostline", tc.exists...)
			in.osRelease = func() []byte { return []byte(tc.osRelease) }
			in.has = func(bin string) bool { return contains(tc.bins, bin) }

			info := app.AppInfo{
				Version:   "0.8.0",
				UpdateTag: tc.tag,
				UpdateURL: tc.releaseURL,
			}
			in.enrichUpdate(&info)
			require.False(t, info.SelfUpdate)
			require.Equal(t, tc.wantKind, info.UpdateKind)
			require.Equal(t, tc.wantCmd, info.UpdateCommand)
			require.Equal(t, tc.wantDownURL, info.UpdateDownloadURL)
		})
	}
}
