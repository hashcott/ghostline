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
	"os"
	"os/signal"
	"syscall"
	"time"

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
	switch a.Command {
	case "status":
		var sn struct {
			Status string `json:"status"`
			Error  *struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		var raw json.RawMessage
		if err := c.Call(ctx, "GetSnapshot", &raw); err != nil {
			fmt.Fprintln(os.Stderr, "ghostlined:", err)
			return 1
		}
		_ = json.Unmarshal(raw, &sn)
		fmt.Println("status:", sn.Status)
		if sn.Error != nil {
			fmt.Println("error:", sn.Error.Code)
		}
		return 0
	case "connect":
		err = c.Call(ctx, "Connect", nil)
	case "disconnect":
		err = c.Call(ctx, "Disconnect", nil)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ghostlined:", err)
		return 1
	}
	return 0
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
