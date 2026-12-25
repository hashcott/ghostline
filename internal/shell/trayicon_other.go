//go:build !darwin

package shell

import (
	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/icon"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func setTrayIcon(tray *application.SystemTray, status app.Status) {
	tray.SetIcon(icon.Ring(statusColour[status], trayIconSize()))
}
