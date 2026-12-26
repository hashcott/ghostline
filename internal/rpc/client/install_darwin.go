package client

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/issue"
)

const (
	darwinLaunchdLabel  = "io.github.hashcott.ghostline"
	darwinLaunchdPlist  = "/Library/LaunchDaemons/" + darwinLaunchdLabel + ".plist"
	darwinLaunchdDaemon = "/Library/Application Support/Ghostline/bin/ghostlined"
	darwinAppExecutable = "/Applications/" + brand.AppName + ".app/Contents/MacOS/" + brand.AppName
	darwinOsascriptPath = "/usr/bin/osascript"
	darwinLaunchctlPath = "/bin/launchctl"
	darwinSwVersPath    = "/usr/bin/sw_vers"
)

// installer runs the macOS service buttons via an osascript administrator
// prompt. Its system calls are fields for tests.
type installer struct {
	exists       func(string) bool
	executable   func() (string, error)
	evalSymlinks func(string) (string, error)
	run          func(name string, args ...string) error
	swVers       func() []byte
	goarch       string
	swapper      *darwinSwapper
	inFlight     atomic.Bool
}

func newInstaller() *installer {
	return &installer{
		exists:       func(p string) bool { _, err := os.Stat(p); return err == nil },
		executable:   os.Executable,
		evalSymlinks: filepath.EvalSymlinks,
		// No short timeout: the user may take time entering their password or Touch ID.
		run: func(name string, args ...string) error { return exec.Command(name, args...).Run() },
		swVers: func() []byte {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			b, _ := exec.CommandContext(ctx, darwinSwVersPath).Output()
			return b
		},
		goarch:  runtime.GOARCH,
		swapper: newDarwinSwapper(),
	}
}

func (in *installer) info() app.InstallInfo {
	var kind string
	if exe, err := in.executable(); err == nil && in.exists(filepath.Join(filepath.Dir(exe), "ghostlined")) {
		kind = "app"
	}
	unit := in.exists(darwinLaunchdPlist)
	return app.InstallInfo{Kind: kind, Unit: unit, CanUninstall: unit}
}

func (*installer) platform() string           { return "darwin" }
func (*installer) nativeWindowControls() bool { return true }

// inApplications reports whether this GUI binary resolves directly to
// /Applications/Ghostline.app/Contents/MacOS/Ghostline (after resolving symlinks).
func (in *installer) inApplications() bool {
	if in.executable == nil {
		return false
	}
	exe, err := in.executable()
	if err != nil || exe == "" {
		return false
	}
	eval := in.evalSymlinks
	if eval == nil {
		eval = filepath.EvalSymlinks
	}
	resolved, err := eval(exe)
	if err != nil {
		return false
	}
	return filepath.Clean(resolved) == darwinAppExecutable
}

// enrichUpdate adjusts SelfUpdate based on whether the GUI runs from
// /Applications/Ghostline.app and populates macOS update metadata.
func (in *installer) enrichUpdate(r *app.AppInfo) {
	if !in.inApplications() {
		r.SelfUpdate = false
	}
	if r.UpdateTag == "" {
		return
	}
	arch := in.goarch
	if arch == "" {
		arch = runtime.GOARCH
	}
	if asset := brand.InstallerAssetFor("darwin", arch, r.UpdateTag); asset != "" {
		r.UpdateDownloadURL = brand.ReleaseDownloadURL(r.UpdateTag, asset)
	}
	if r.SelfUpdate {
		r.UpdateKind = "self"
	} else {
		r.UpdateKind = "dmg-manual"
	}
}

// issueFields is this install as the bug form names it.
func (in *installer) issueFields() issue.Fields {
	return issue.Fields{
		Version:   brand.Version,
		OSVersion: issue.MacOSVersion(in.swVers()),
		Package:   issue.PkgMacOSDMG,
	}
}

// install runs the app bundle's ghostlined --install-system as root.
func (in *installer) install() error {
	exe, err := in.executable()
	if err != nil {
		return err
	}
	daemon := filepath.Join(filepath.Dir(exe), "ghostlined")
	if !in.exists(daemon) {
		return &app.AppError{Code: app.CodeServiceActionUnsupported}
	}
	cmd := shellQuote(daemon) + " --install-system"
	return in.admin(cmd, "sudo "+cmd)
}

// start enables and bootstraps the installed launchd service.
func (in *installer) start() error {
	enable := darwinLaunchctlPath + " enable system/" + darwinLaunchdLabel
	bootstrap := darwinLaunchctlPath + " bootstrap system " + darwinLaunchdPlist
	return in.admin(enable+" && "+bootstrap, "sudo "+enable+" && sudo "+bootstrap)
}

// uninstall runs the installed daemon's --uninstall-system as root.
func (in *installer) uninstall() error {
	cmd := shellQuote(darwinLaunchdDaemon) + " --uninstall-system"
	return in.admin(cmd, "sudo "+cmd)
}

// admin runs cmd through osascript's administrator prompt. The shell command
// is passed via argv so AppleScript never parses paths or quotes.
// On failure, the error carries sudoCmd for the user to run in a terminal.
func (in *installer) admin(cmd, sudoCmd string) error {
	err := in.run(darwinOsascriptPath,
		"-e", "on run argv",
		"-e", "do shell script (item 1 of argv) with administrator privileges",
		"-e", "end run",
		"--", cmd)
	if err != nil {
		return fmt.Errorf("%s: %s", app.CodePkexecFailed, sudoCmd)
	}
	return nil
}

// shellQuote wraps s in POSIX single quotes so spaces and shell metacharacters
// remain literal.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
