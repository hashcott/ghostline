//go:build linux || darwin

// Command ghostlined is Ghostline's daemon on Linux and macOS. It runs as
// root (a systemd or launchd service), owns DNS, DPI and the proxy (only DNS
// on macOS so far), and serves the GUI over the control socket; it also
// restores and exports without a GUI.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/cli"
	"github.com/hashcott/ghostline/internal/headless"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/rpc"
	"github.com/hashcott/ghostline/internal/sysinstall"
)

func main() {
	a, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "ghostlined:", err)
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	switch a.Command {
	case "session-agent":
		// Run as a user by the daemon: no lock, no log, no root setup.
		os.Exit(runSessionAgent(os.Stdin, os.Stdout))
	case "daemon":
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
		defer stop()
		if err := runDaemon(ctx, a); err != nil {
			fmt.Fprintln(os.Stderr, "ghostlined:", err)
			os.Exit(1)
		}
	case "install-system", "uninstall-system":
		os.Exit(runSystemInstall(a))
	case "restore", "remove-certs", "export":
		p, err := depsFor(a)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ghostlined:", err)
			os.Exit(1)
		}
		kind := map[string]cli.Kind{"restore": cli.KindRestore, "remove-certs": cli.KindRemoveCerts, "export": cli.KindExport}[a.Command]
		os.Exit(headless.Run(cli.Mode{Kind: kind, ExportPath: a.ExportPath}, p))
	default:
		os.Exit(runCLI(a))
	}
}

// runCLI talks to the running daemon: status, connect, disconnect.
func runCLI(a Args) int {
	socket := a.Socket
	if socket == "" {
		socket = platform.ClientSocket()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c, err := rpc.Dial(ctx, socket, brand.Version)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ghostlined:", err)
		return 1
	}
	defer c.Close()
	return command(ctx, c, a.Command, details, os.Stdout, os.Stderr)
}

// caller is an rpc.Client.
type caller interface {
	Call(ctx context.Context, method string, result any, args ...any) error
}

// command runs status, connect or disconnect on the daemon and returns the
// exit code. With details, status also prints warnings and reasons, and a
// disconnect that left Ghostline connected, because some DNS could not be put
// back, says so and fails.
func command(ctx context.Context, c caller, name string, details bool, out, errOut io.Writer) int {
	var err error
	switch name {
	case "status":
		var sn app.Snapshot
		if sn, err = snapshot(ctx, c); err == nil {
			printStatus(out, sn, details)
		}
	case "connect":
		err = c.Call(ctx, "Connect", nil)
	case "disconnect":
		if err = c.Call(ctx, "Disconnect", nil); err != nil || !details {
			break
		}
		var sn app.Snapshot
		if sn, err = snapshot(ctx, c); err == nil && sn.Status != app.StatusDisconnected {
			printStatus(errOut, sn, details)
			return 1
		}
	}
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "ghostlined:", err)
		return 1
	}
	return 0
}

func snapshot(ctx context.Context, c caller) (app.Snapshot, error) {
	var raw json.RawMessage
	var sn app.Snapshot
	err := c.Call(ctx, "GetSnapshot", &raw)
	if err == nil {
		_ = json.Unmarshal(raw, &sn) // what can be read is printed
	}
	return sn, err
}

func printStatus(w io.Writer, sn app.Snapshot, details bool) {
	_, _ = fmt.Fprintln(w, "status:", sn.Status)
	if sn.Error != nil {
		_, _ = fmt.Fprintln(w, "error:", sn.Error.Code)
	}
	if !details {
		return
	}
	for _, warning := range sn.Warnings {
		var params []string
		for _, k := range slices.Sorted(maps.Keys(warning.Params)) {
			if v := fmt.Sprint(warning.Params[k]); v != "" {
				params = append(params, k+": "+v)
			}
		}
		line := "warning: " + warning.Code
		if params != nil {
			line += " (" + strings.Join(params, ", ") + ")"
		}
		_, _ = fmt.Fprintln(w, line)
	}
	for _, reason := range sn.Reasons {
		_, _ = fmt.Fprintln(w, "reason:", reason)
	}
}

// runSystemInstall installs or removes the background service without a
// package manager (packages do this in their scripts).
func runSystemInstall(a Args) int {
	if os.Geteuid() != 0 {
		fmt.Fprintf(os.Stderr, "ghostlined: --%s needs root (sudo)\n", a.Command)
		return 1
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ghostlined:", err)
		return 1
	}
	restore := func() error { return runHeadless(a, cli.KindRestore) } // what --restore does
	// What a package's prerm runs: DNS, proxy, certificates, firewall and
	// the nftables table back as before.
	removeAll := func() error { return runHeadless(a, cli.KindRemoveCerts) }
	return systemInstall(a, sysinstall.New(self), restore, removeAll, restoreHint(self), os.Stderr)
}

// systemInstall runs install-system or uninstall-system on svc and returns
// the exit code. An install that left no daemon running restores at once,
// or DNS could stay on 127.0.0.1 until a reboot.
func systemInstall(a Args, svc sysinstall.Service, restore, removeAll func() error, hint string, errOut io.Writer) int {
	var err error
	restored := false
	if a.Command == "install-system" {
		if err = svc.Install(); errors.Is(err, sysinstall.ErrNotRunning) {
			restoreErr := restore()
			restored = restoreErr == nil
			err = errors.Join(err, restoreErr)
		}
	} else {
		err = svc.Uninstall(a.Purge, removeAll)
	}
	if err != nil {
		_, _ = fmt.Fprintln(errOut, "ghostlined:", err)
		switch {
		case restored:
			_, _ = fmt.Fprintln(errOut, "ghostlined: DNS was restored")
		case hint != "":
			_, _ = fmt.Fprintln(errOut, hint)
		}
		return 1
	}
	return 0
}

// runHeadless runs a headless mode from inside an install or uninstall.
func runHeadless(a Args, kind cli.Kind) error {
	p, err := depsFor(a)
	if err != nil {
		return err
	}
	if headless.Run(cli.Mode{Kind: kind}, p) != 0 {
		return errors.New("restoring the system failed (see above)")
	}
	return nil
}
