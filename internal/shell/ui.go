package shell

import (
	"log/slog"
	"sync"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// emitter forwards events to Wails and lets the shell watch state changes.
type emitter struct {
	app     *application.App
	onState func(app.Snapshot)
}

func (e *emitter) Emit(name string, data any) {
	if e.app != nil {
		e.app.Event.Emit(name, data)
	}
	if name == app.EventState && e.onState != nil {
		if s, ok := data.(app.Snapshot); ok {
			e.onState(s)
		}
	}
}

const (
	simpleW, simpleH   = 380, 580
	minFullW, minFullH = 900, 600
)

type ui struct {
	app *application.App
	b   trayBackend
	log *slog.Logger
	// saveFullWindow remembers the full interface's size. It runs on the
	// main thread, so it must not wait for the daemon.
	saveFullWindow func(w, h int)
	onShow         func(url string, forceFull bool, event string, data any) // test hook; nil in production

	mu sync.Mutex
	// win is the open window, nil while Ghostline sits in the tray. Only
	// touched on the main thread (or before the app runs).
	win          *application.WebviewWindow
	showing      reentryGuard // main thread only, like win
	tray         *application.SystemTray
	statusItem   *application.MenuItem
	connItem     *application.MenuItem
	dpiItem      *application.MenuItem
	proxyItem    *application.MenuItem
	checkItem    *application.MenuItem
	openItem     *application.MenuItem
	settingsItem *application.MenuItem
	quitItem     *application.MenuItem
	updItem      *application.MenuItem
	lastState    app.Status
	lastFakeSNI  bool
	lastDPI      bool
	dpiKnown     bool // true once the daemon has answered with DPI capability
	dpiChecking  bool // prevents concurrent DPIInfo probes
	updTag       string // newer release, "" if none
	// selfUpdate: the window can install the release in-app (Windows
	// installer builds and macOS /Applications installs), so the tray item
	// uses the install label instead of the external-link label.
	selfUpdate bool
}

// createWindow opens the main window. Closing it to the tray destroys it
// (and its WebView2 processes, ~150 MB) rather than hiding it; show()
// creates a new one.
func (u *ui) createWindow() {
	u.createWindowWithURL("/", false)
}

func (u *ui) createWindowWithURL(url string, forceFull bool) {
	// The initial size must match the saved mode: resizing a window that
	// has not been shown yet is ignored.
	s := u.b.GetSettings()
	opts := application.WebviewWindowOptions{
		Name:                "main",
		Title:               brand.AppName,
		Width:               simpleW,
		Height:              simpleH,
		DisableResize:       true,
		MaximiseButtonState: application.ButtonDisabled,
		BackgroundColour:    application.NewRGB(5, 7, 10),
		URL:                 url,
	}
	applyWindowPlatformOptions(&opts)
	if forceFull || s.Mode == store.ModeFull {
		opts.Width, opts.Height = max(s.FullWindow.Width, minFullW), max(s.FullWindow.Height, minFullH)
		opts.MinWidth, opts.MinHeight = minFullW, minFullH
		opts.DisableResize = false
	}
	w := u.app.Window.NewWithOptions(opts)
	u.win = w
	w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		if u.b.GetSettings().CloseToTray {
			if u.win == w {
				u.win = nil // let it close; the tray stays
			}
			return
		}
		u.app.Quit()
	})
}

// showWith brings the window up, creating it at url if it was closed to the
// tray, or showing it and emitting event (when non-empty).
func (u *ui) showWith(url string, forceFull bool, event string, data any) {
	if u.onShow != nil {
		u.onShow(url, forceFull, event, data)
		return
	}
	application.InvokeSync(func() {
		u.showing.run(func() {
			if u.win == nil {
				u.createWindowWithURL(url, forceFull)
				u.win.Show()
				centre(u.win)
			} else {
				u.win.Show()
				if event != "" {
					u.app.Event.Emit(event, data)
				}
			}
			u.win.Focus()
		})
	})
}

// show brings the window up, creating it if it was closed to the tray.
// Creating it pumps messages while WebView2 starts, so the second click of
// a tray double-click lands here again before u.win is set; showing drops
// it rather than opening a second window.
func (u *ui) show() { u.showWith("/", false, "", nil) }

// openSettings brings the window up and navigates straight to the Settings
// page in Full mode.
func (u *ui) openSettings() { u.showWith("/#settings", true, "ui:navigate", "settings") }

// showUpdate brings the window up and opens the in-app update modal.
func (u *ui) showUpdate() { u.showWith("/#update", false, "ui:showUpdate", true) }

// reentryGuard drops a call made while an earlier one is still running on
// the same thread.
type reentryGuard struct{ busy bool }

func (g *reentryGuard) run(fn func()) {
	if g.busy {
		return
	}
	g.busy = true
	defer func() { g.busy = false }()
	fn()
}

// setMode resizes the window while keeping its centre in place.
func (u *ui) setMode(mode string) {
	application.InvokeSync(func() { u.resize(mode) })
}

func (u *ui) resize(mode string) {
	if u.win == nil {
		return
	}
	x, y := u.win.Position()
	w0, h0 := u.win.Size()
	scale := windowScale(u.win)
	s := u.b.GetSettings()
	w, h := simpleW, simpleH
	if mode == store.ModeFull {
		w, h = max(s.FullWindow.Width, minFullW), max(s.FullWindow.Height, minFullH)
		u.win.SetResizable(true)
		u.win.SetMinSize(minFullW, minFullH)
	} else {
		if w0 >= minFullW { // remember the full-interface size
			u.saveFullWindow(w0, h0)
		}
		u.win.SetMinSize(simpleW, simpleH)
		u.win.SetResizable(false)
	}
	u.win.SetSize(w, h)
	u.win.SetPosition(recentred(x, y, w0, h0, w, h, scale))
}

func (u *ui) createTray() {
	u.tray = u.app.SystemTray.New()
	setTrayIcon(u.tray, app.StatusDisconnected)
	s := u.b.GetSettings()
	tt := trayText(s.Language)
	u.tray.SetTooltip(brand.AppName + " · " + tt.status[app.StatusDisconnected])
	menu := application.NewMenu()
	u.statusItem = menu.Add(tt.statusLabel(app.StatusDisconnected)).SetEnabled(false)
	menu.AddSeparator()
	u.openItem = menu.Add(tt.open).OnClick(func(*application.Context) { u.show() })
	u.settingsItem = menu.Add(tt.settings).OnClick(func(*application.Context) { u.openSettings() })
	menu.AddSeparator()
	u.connItem = menu.Add(tt.connect).OnClick(func(*application.Context) {
		go func() {
			if err := trayToggle(u.b, func(n int) bool { return u.confirmDisconnect(tt, n) }); err != nil {
				u.log.Warn("tray: connect or disconnect failed", "err", err)
			}
		}()
	})
	u.initDPIItem(menu, tt.dpi, s)
	u.proxyItem = menu.Add(tt.proxyLabel(s.Proxy.Enabled)).OnClick(func(*application.Context) {
		go func() {
			on := !u.b.GetSettings().Proxy.Enabled
			if err := u.b.SetProxyEnabled(on); err != nil {
				u.log.Warn("tray: switching the proxy failed", "on", on, "err", err)
			}
			u.onLanguage()
		}()
	})
	menu.AddSeparator()
	u.initUpdateItem(menu)
	u.checkItem = menu.Add(tt.checkUpdate).OnClick(func(*application.Context) { go u.checkUpdate() })
	menu.Add("Ghostline " + brand.Version).SetEnabled(false)
	menu.AddSeparator()
	u.quitItem = menu.Add(tt.quit).OnClick(func(*application.Context) { u.app.Quit() })
	u.tray.SetMenu(menu)
	bindTrayClicks(u.tray, u.show)
}

func (u *ui) initUpdateItem(menu *application.Menu) func() {
	click := func() { u.showUpdate() }
	u.updItem = menu.Add("").SetHidden(true).OnClick(func(*application.Context) { click() })
	return click
}

func (u *ui) initDPIItem(menu *application.Menu, label string, s store.Settings) {
	hasDPI := len(u.b.DPIInfo().Engines) > 0
	u.mu.Lock()
	u.dpiKnown = s.Version != 0 || hasDPI
	u.lastDPI = s.DPI.Enabled
	u.dpiItem = menu.AddCheckbox(label, s.DPI.Enabled).SetHidden(!hasDPI)
	u.mu.Unlock()
	u.dpiItem.OnClick(func(c *application.Context) {
		on := c.IsChecked()
		go func() {
			if err := u.b.SetDPIEnabled(on); err != nil {
				u.log.Warn("tray: switching DPI bypass failed", "on", on, "err", err)
				u.mu.Lock()
				u.dpiItem.SetChecked(!on)
				u.mu.Unlock()
			}
		}()
	})
}

func isDaemonErrorSnapshot(s app.Snapshot) bool {
	if s.Status != app.StatusError || s.Error == nil {
		return false
	}
	switch s.Error.Code {
	case app.CodeDaemonUnreachable, app.CodeDaemonProtocol, app.CodeNotAuthorized:
		return true
	}
	return false
}

func (u *ui) checkDPI(s app.Snapshot) {
	if s.Platform == "" || isDaemonErrorSnapshot(s) || u.b == nil {
		return
	}
	u.mu.Lock()
	if u.dpiItem == nil || u.dpiKnown || u.dpiChecking {
		u.mu.Unlock()
		return
	}
	u.dpiChecking = true
	u.mu.Unlock()
	go u.resolveDPI()
}

func (u *ui) resolveDPI() {
	hasDPI := len(u.b.DPIInfo().Engines) > 0
	u.mu.Lock()
	if u.dpiItem != nil {
		u.dpiItem.SetHidden(!hasDPI)
		if hasDPI {
			u.dpiItem.SetChecked(u.lastDPI)
		}
	}
	u.dpiKnown = true
	u.dpiChecking = false
	u.mu.Unlock()
}

func (u *ui) onState(s app.Snapshot) {
	u.mu.Lock()
	changed := s.Status != u.lastState || s.FakeSNI.Active != u.lastFakeSNI
	u.lastState = s.Status
	u.lastFakeSNI = s.FakeSNI.Active
	u.lastDPI = s.DPI.Enabled
	u.mu.Unlock()
	u.checkDPI(s)
	if !changed || u.tray == nil {
		return
	}
	setTrayIcon(u.tray, s.Status)
	u.relabel(s.Status)
	u.mu.Lock()
	if u.dpiItem != nil {
		u.dpiItem.SetChecked(s.DPI.Enabled)
	}
	u.mu.Unlock()
}

// relabel applies the current language to the tray (also called when the
// language setting changes).
func (u *ui) relabel(status app.Status) {
	if u.tray == nil {
		return
	}
	tt := trayText(u.b.GetSettings().Language)
	u.mu.Lock()
	tag := u.updTag
	fakeSNI := u.lastFakeSNI
	selfUpdate := u.selfUpdate
	u.mu.Unlock()
	if u.updItem != nil {
		if tag != "" {
			label := tt.updateLabel(tag)
			if selfUpdate {
				label = tt.installLabel(tag)
			}
			u.updItem.SetLabel(label).SetHidden(false)
		} else {
			u.updItem.SetHidden(true) // withdrawn (channel switched to stable)
		}
	}
	u.tray.SetTooltip(tt.tooltip(status, tag, fakeSNI))
	if u.statusItem != nil {
		u.statusItem.SetLabel(tt.statusLabel(status))
	}
	if u.connItem != nil {
		if status == app.StatusProtected || status == app.StatusDegraded {
			u.connItem.SetLabel(tt.disconnect)
		} else {
			u.connItem.SetLabel(tt.connect)
		}
	}
	if u.dpiItem != nil {
		u.dpiItem.SetLabel(tt.dpi)
	}
	if u.proxyItem != nil {
		u.proxyItem.SetLabel(tt.proxyLabel(u.b.GetSettings().Proxy.Enabled))
	}
	if u.checkItem != nil {
		u.checkItem.SetLabel(tt.checkUpdate)
	}
	if u.openItem != nil {
		u.openItem.SetLabel(tt.open)
	}
	if u.settingsItem != nil {
		u.settingsItem.SetLabel(tt.settings)
	}
	if u.quitItem != nil {
		u.quitItem.SetLabel(tt.quit)
	}
}

// setSelfUpdate records whether the UI supports in-app self-update and
// refreshes the tray update item label if it changed.
func (u *ui) setSelfUpdate(on bool) {
	u.mu.Lock()
	changed := u.selfUpdate != on
	u.selfUpdate = on
	st := u.lastState
	u.mu.Unlock()
	if changed {
		if st == "" {
			st = app.StatusDisconnected
		}
		u.relabel(st)
	}
}

// onLanguage re-labels the tray after a language change.
func (u *ui) onLanguage() {
	u.mu.Lock()
	st := u.lastState
	u.mu.Unlock()
	if st == "" {
		st = app.StatusDisconnected
	}
	u.relabel(st)
}

// onUpdate shows a newer release in the tray menu and tooltip.
func (u *ui) onUpdate(tag, _ string) {
	u.mu.Lock()
	u.updTag = tag
	st := u.lastState
	u.mu.Unlock()
	if st == "" {
		st = app.StatusDisconnected
	}
	u.relabel(st)
}

// checkUpdate is the tray's "Check for updates": a newer release shows up
// through onUpdate (menu item + tooltip); otherwise the tooltip says so.
func (u *ui) checkUpdate() {
	if u.b == nil || u.tray == nil {
		return
	}
	r, err := u.b.CheckUpdateNow()
	if err == nil && r.Newer {
		return
	}
	tt := trayText(u.b.GetSettings().Language)
	msg := tt.upToDate + " (" + brand.Version + ")"
	if err != nil {
		u.log.Warn("tray: update check failed", "err", err)
		msg = tt.checkFailed
	}
	u.tray.SetTooltip(brand.AppName + " · " + msg)
	time.AfterFunc(10*time.Second, u.onLanguage) // back to the status tooltip
}

// confirmDisconnect asks before a tray disconnect while n LAN devices use
// this PC's DNS: they lose the internet with it. Shutdown and Quit do not
// ask.
func (u *ui) confirmDisconnect(tt trayStrings, n int) bool {
	if u.app == nil {
		return true
	}
	ok := false
	d := u.app.Dialog.Question().SetTitle(brand.AppName).SetMessage(tt.disconnectAsk(n))
	// Windows shows a system Yes/No box and matches callbacks by these
	// labels; the buttons themselves are in the OS language.
	d.AddButton("Yes").OnClick(func() { ok = true })
	no := d.AddButton("No")
	d.SetDefaultButton(no).SetCancelButton(no).Show()
	return ok
}
