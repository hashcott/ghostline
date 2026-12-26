//go:build linux

package main

import (
	"log/slog"

	"github.com/hashcott/ghostline/internal/core"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/rpc"
)

type daemonUpdater struct{}

func selfUpdateCapable(Args) bool { return false }

func newDaemonUpdater(Args, platform.Deps, *core.Core, func(), *slog.Logger) *daemonUpdater {
	return nil
}

func (*daemonUpdater) cleanStale() {}

func (*daemonUpdater) wrapHandler(base rpc.Handler) rpc.Handler { return base }

func reopenGUI(uint32, *slog.Logger) {}
