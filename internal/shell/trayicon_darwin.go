package shell

import (
	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/icon"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func setTrayIcon(tray *application.SystemTray, status app.Status) {
	filled := status == app.StatusProtected || status == app.StatusDegraded
	tray.SetTemplateIcon(icon.RingTemplate(filled, trayIconSize()))
}
