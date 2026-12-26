//go:build !linux && !darwin

package client

import (
	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/issue"
)

// installer: no service buttons outside Linux and macOS.
type installer struct{}

func newInstaller() *installer { return &installer{} }

func (*installer) info() app.InstallInfo      { return app.InstallInfo{} }
func (*installer) platform() string           { return "" }
func (*installer) nativeWindowControls() bool { return false }
func (*installer) enrichUpdate(*app.AppInfo)  {}
func (*installer) install() error             { return &app.AppError{Code: app.CodeServiceActionUnsupported} }
func (*installer) start() error               { return &app.AppError{Code: app.CodeServiceActionUnsupported} }
func (*installer) uninstall() error           { return &app.AppError{Code: app.CodeServiceActionUnsupported} }

func (*installer) issueFields() issue.Fields { return issue.System(brand.Version, false) }
