package shell

import (
	"github.com/hashcott/ghostline/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// applyPlatformOptions keeps Ghostline running in the menu bar when its
// window closes to the tray; the WindowClosing hook quits when "close to
// tray" is off.
func applyPlatformOptions(opts *application.Options, _ *app.Orchestrator) {
	opts.Mac.ApplicationShouldTerminateAfterLastWindowClosed = false
}

// onAppReady re-opens the main window when the user clicks the Dock icon
// while Ghostline is sitting in the menu bar.
func onAppReady(wapp *application.App, ui *ui) {
	wapp.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
		ui.show()
	})
}
