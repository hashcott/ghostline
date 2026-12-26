//go:build !darwin

package shell

import (
	"image/color"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/icon"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var statusColour = map[app.Status]color.RGBA{
	app.StatusDisconnected:  {0x3a, 0x4a, 0x44, 0xff},
	app.StatusConnecting:    {0x00, 0xd0, 0xff, 0xff},
	app.StatusDisconnecting: {0x00, 0xd0, 0xff, 0xff},
	app.StatusProtected:     {0x00, 0xff, 0xa3, 0xff},
	app.StatusDegraded:      {0xff, 0xb0, 0x20, 0xff},
	app.StatusError:         {0xff, 0x4d, 0x6d, 0xff},
}

func setTrayIcon(tray *application.SystemTray, status app.Status) {
	tray.SetIcon(icon.Ring(statusColour[status], trayIconSize()))
}

// bindTrayClicks opens the window on left-click and the menu on right-click
// (standard Windows and Linux system tray behaviour).
func bindTrayClicks(tray *application.SystemTray, show func()) {
	tray.OnClick(show)
	tray.OnRightClick(tray.OpenMenu) // works around tray menu issue #6161
}
