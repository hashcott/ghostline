//go:build linux || darwin

package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/cli"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/rpc/client"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// runClient is the Unix GUI (Linux and macOS): a window and tray over
// ghostlined. The frontend talks to client.Service, which forwards every
// call to the daemon; the daemon's events come back and are re-emitted to
// it.
func runClient(o Options) error {
	log, logw := clientLog()
	defer logw.Close()
	slog.SetDefault(log)
	log.Info("start", "version", brand.Version, "socket", platform.ClientSocket())

	ui := &ui{log: log}
	var settings *settingsCache
	svc, conn := client.New(platform.ClientSocket(), log, func(mode string) {
		settings.setMode(mode)
		ui.setMode(mode)
	})
	defer conn.Close()
	settings = newSettingsCache(svc)
	ui.b = settings
	info := svc.AppInfo()
	ui.setSelfUpdate(info.SelfUpdate)
	var needsInfoRefresh atomic.Bool
	needsInfoRefresh.Store(info.RepoURL == "")
	autostart := func(s store.Settings) {
		if err := applyAutostart(s, os.Getenv, os.Executable); err != nil {
			log.Warn("autostart entry", "err", err)
		}
	}
	autostart(settings.GetSettings())
	ui.saveFullWindow = func(w, h int) {
		go func() {
			if err := settings.saveFullWindow(w, h); err != nil {
				log.Warn("saving the window size", "err", err)
			}
		}()
	}

	var wapp *application.App
	em := &emitter{}
	conn.OnEvent(func(name string, data json.RawMessage) {
		switch name {
		case "settings": // language, proxy or start with the system changed
			var n store.Settings
			if json.Unmarshal(data, &n) == nil {
				settings.set(n)
				autostart(n)
			}
			ui.onLanguage()
			return
		case app.EventUpdate:
			var u app.UpdateInfo
			if json.Unmarshal(data, &u) == nil {
				ui.onUpdate(u.Tag, u.URL)
			}
		case app.EventState:
			var sn app.Snapshot
			if json.Unmarshal(data, &sn) == nil {
				if isDaemonErrorSnapshot(sn) {
					needsInfoRefresh.Store(true)
				} else if sn.Platform != "" && needsInfoRefresh.Swap(false) {
					go func() {
						if info := svc.AppInfo(); info.RepoURL != "" {
							ui.setSelfUpdate(info.SelfUpdate)
							_, _ = settings.refresh() // it had no answer either
						} else {
							needsInfoRefresh.Store(true)
						}
					}()
				}
			}
		}
		if v, ok := decodeEvent(name, data); ok {
			em.Emit(name, v)
		}
	})
	saveFile := saveFileHandler(func(name string) (string, error) {
		return wapp.Dialog.SaveFile().SetFilename(name).PromptForSingleSelection()
	})
	openFile := openFileHandler(func(title string) (string, error) {
		return wapp.Dialog.OpenFile().SetTitle(title).AddFilter("Ghostline backup (*.json)", "*.json").PromptForSingleSelection()
	})
	conn.OnUI(func(_ context.Context, kind string, args []json.RawMessage) (any, error) {
		switch kind {
		case "saveFile":
			return saveFile(args)
		case "openFile":
			return openFile(args)
		}
		return nil, fmt.Errorf("unknown ui call %q", kind)
	})

	opts := application.Options{
		Name:        brand.AppName,
		Description: "Secure DNS client",
		Services:    []application.Service{application.NewService(svc)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(o.Assets)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               brand.SingleInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { ui.show() },
		},
	}
	applyPlatformOptions(&opts, nil)
	wapp = application.New(opts)
	em.app = wapp
	ui.app = wapp
	conn.SetQuit(func() {
		time.AfterFunc(300*time.Millisecond, func() {
			if wapp != nil {
				wapp.Quit()
			}
		})
	})
	onAppReady(wapp, ui)
	if o.Mode.Kind != cli.KindAutostart {
		// Opened once the toolkit is up, through show(), which centres it:
		// a window created before Run is centred by Wails alone, off-screen
		// with display scaling on Linux (see centre).
		wapp.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { ui.show() })
	}
	ui.createTray()
	em.onState = ui.onState
	if err := wapp.Run(); err != nil {
		fatalBox(err)
		return fmt.Errorf("shell: %w", err)
	}
	return nil
}
