// Package core builds Ghostline's logic: the orchestrator, the UI service,
// the event bus and the background loops. It has no window and no Wails:
// the Windows GUI runs it in-process, the daemon serves it over RPC.
package core

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AdguardTeam/dnsproxy/upstream"
	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/dnsserver"
	"github.com/hashcott/ghostline/internal/engine"
	"github.com/hashcott/ghostline/internal/issue"
	"github.com/hashcott/ghostline/internal/model"
	"github.com/hashcott/ghostline/internal/netid"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/scanner"
	"github.com/hashcott/ghostline/internal/secrets"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/sysdns"
	"github.com/hashcott/ghostline/internal/upstreams"
	"github.com/hashcott/ghostline/internal/watchdog"
)

type (
	upstreamT = upstream.Upstream
	netipAddr = netip.Addr
)

// builderFunc adapts a function to app.Builder.
type builderFunc func(model.Server) (upstream.Upstream, error)

func (f builderFunc) Build(s model.Server) (upstream.Upstream, error) { return f(s) }

// Options carries what the host (GUI or daemon) provides.
type Options struct {
	Platform platform.Deps
	Log      *slog.Logger
	Emitter  app.Emitter // receives every UI event
	// Remote is true when the UI runs in other processes, for other users
	// (the daemon, as root): lists may not name a local file.
	Remote bool
	// GUI hooks; nil in the daemon.
	SetMode           func(mode string)
	OnSettingsChanged func(old, n store.Settings) // after core's own handling
	OnUpdate          func(tag, url string)
	OpenFile          func(ctx context.Context, title string) (name string, data []byte, err error)
	SaveFile          func(ctx context.Context, name string, data []byte) error
	// RunInstaller starts a downloaded, verified installer and quits the
	// app; nil where the app cannot update itself (portable, Linux).
	RunInstaller func(path string) error
	// SelfUpdateCapable lets a host (e.g. the macOS daemon, which handles
	// InstallUpdate via its own RPC override) report AppInfo.SelfUpdate=true
	// even when RunInstaller is nil.
	SelfUpdateCapable bool
}

// Core is a built Ghostline.
type Core struct {
	Orch     *app.Orchestrator
	Svc      *app.Service
	Bus      *app.Bus
	Settings *app.SettingsBox

	p       platform.Deps
	paths   store.Paths
	log     *slog.Logger
	eng     *engine.Engine
	pw      *proxyWiring
	cat     *catalog
	strats  *strategyBox
	checker *updateChecker
	// retryRestore repeats a failed startup restore (see Deps.RetryRestore)
	// and reports whether it is still to be done; nil if there is none.
	retryRestore func() bool
	retryEvery   time.Duration
}

// New builds everything in the order the GUI always has: settings, state,
// the startup restore of a dead previous run, then the orchestrator and
// the service, then the rules.
func New(o Options) (*Core, error) {
	p, log := o.Platform, o.Log
	paths := p.Paths

	_, statErr := os.Stat(paths.Settings)
	freshSettings := errors.Is(statErr, fs.ErrNotExist)
	initial, settingsReset, err := store.LoadSettings(paths.Settings)
	if err != nil {
		log.Warn("settings", "path", paths.Settings, "err", err)
	}
	if freshSettings && p.Name == "darwin" {
		if !slices.Contains(initial.ProbeSites, "store.steampowered.com") {
			initial.ProbeSites = append(initial.ProbeSites, "store.steampowered.com")
		}
		initial.DPI.Engine = store.EngineSpoofDPI
		if initial.DPI.SpoofDPI.Strategy == "" {
			initial.DPI.SpoofDPI.Strategy = "s-split"
		}
	}
	box := app.NewSettingsBox(paths.Settings, initial)

	states := store.NewStateStore(paths.State, p.Lock)
	strats := newStrategyBox(paths, serverListKey(), log)
	dpiMgr := NewDPIManager(paths, p, strats.get)
	nid := p.NetID
	recoverDeps := p.Recovery(states, dpiMgr.Stop, log)

	// Safety layer 3: restore whatever a dead previous run left behind.
	startOut, startErr := watchdog.RestoreIfOrphaned(recoverDeps)
	if startErr != nil {
		log.Error("startup restore", "err", startErr)
	} else if startOut != watchdog.NothingToDo {
		log.Info("startup restore", "outcome", startOut)
	}

	cat := newCatalog(paths)
	cache, _ := scanner.LoadCache(paths.ScanCache)
	factoryFor := func() (*upstreams.Factory, error) {
		s := box.Get()
		opts := upstreams.Options{Bootstrap: s.Bootstrap, Timeout: 3 * time.Second}
		if s.FragmentDNS.Enabled {
			opts.Fragment = &upstreams.FragmentOptions{Chunks: s.FragmentDNS.Chunks, Delay: time.Duration(s.FragmentDNS.DelayMs) * time.Millisecond}
		}
		return upstreams.NewFactory(opts)
	}
	build := builderFunc(func(sv model.Server) (upstreamT, error) {
		f, err := factoryFor()
		if err != nil {
			return nil, err
		}
		return f.Build(sv)
	})
	picker := &app.ScanPicker{
		Catalog: cat.get,
		Checker: scanner.DNSChecker{Build: build.Build, Domains: func() []string { return store.TestDomains(box.Get().TestDomain) }, Timeout: 3 * time.Second},
		Cache:   cache,
		SaveCache: func(c *scanner.Cache) error {
			return scanner.SaveCache(paths.ScanCache, c)
		},
		NetKey:   nid.NetworkKey,
		Settings: box.Get,
		Now:      time.Now,
		Rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	bus := app.NewBus(o.Emitter)
	// Every full scan (connect, level change, scan all) shows live in the UI.
	picker.Watch = func(done, total int, r *scanner.Result, running bool) {
		bus.Emit(app.EventScan, app.ScanProgress{Done: done, Total: total, Result: r, Running: running})
	}
	eng := engine.New(bus.Query)
	pw := newProxyWiring(box, eng, p, bus, log)
	cw := newCertWiring(p)
	dw := &dnsWiring{eng: eng, certs: cw}
	dnsServer, certDep := certDeps(p, dw, cw)
	var svc *app.Service // assigned below; ConfirmOverride runs only after startup
	var orch *app.Orchestrator
	// restore is the startup restore, repeated. Safe beside a Connect: it runs
	// under the state lock, as Connect's own does, and leaves a state that
	// this process has written alone.
	restore := func(d watchdog.Deps) (watchdog.Outcome, error) {
		out, err := watchdog.RestoreIfOrphaned(d)
		if p.RetryRestore && err == nil && restoredDNS(out) {
			orch.ClearWarning(app.CodeRestoreFailed)
			log.Info("startup restore: warning cleared")
		}
		return out, err
	}
	orch = app.New(app.Deps{
		Platform: p.Name,
		Engine:   eng, DNS: p.DNS, DPI: dpiMgr, Safety: safety{startup: p.Startup, startWatchdog: p.StartWatchdog}, System: system{procs: p.Procs},
		Picker: picker, Scans: picker, Builder: build, Resolver: net.DefaultResolver,
		Prober: probe.Prober{
			Resolve: probeResolver(p, eng),
			Dial:    (&net.Dialer{}).DialContext, Timeout: 5 * time.Second,
		},
		Recover:      func() (watchdog.Outcome, error) { return restore(recoverDeps) },
		Sink:         bus,
		States:       states,
		Settings:     box.Get,
		SaveSettings: box.Save,
		Now:          time.Now,
		Sleep:        time.Sleep,
		Ticker: func(d time.Duration) (<-chan time.Time, func()) {
			t := time.NewTicker(d)
			return t.C, t.Stop
		},
		BlacklistPath:    paths.DPIBlacklist,
		AutoHostlistPath: paths.DPIAutoHostlist,
		Proxy:            pw,
		SysProxy:         p.SysProxy,
		Firewall:         p.Firewall,
		ConfirmOverride: func(ctx context.Context, server, pac string) bool {
			return svc != nil && app.AskOverride(ctx, svc, server, pac, 60*time.Second)
		},
		Rules: pw.holder.Load,

		DNSServer:         dnsServer,
		Certs:             certDep,
		LANAddrs:          netid.LocalLANAddrs,
		SetMITM:           pw.mitm.set,
		MITMSelfTest:      pw.mitm.selfTest,
		LeakWatch:         p.LeakWatch,
		Online:            func() bool { return online(net.Dial) },
		DefaultDPIEngine:  p.DefaultDPIEngine,
		DPIBlacklistOnly:  p.DPIBlacklistOnly,
		StrictAutotuneTLS: p.StrictAutotuneTLS,
		DPIRouteCheck:     p.DPIRouteCheck,
		DPIDNSResponse:    p.DPIDNSResponse,
		DPIStatus: func() (string, int) {
			st := dpiMgr.Status()
			return st.TUN, st.Routes
		},
	})
	if p.SetDPIUpstreamIPs != nil {
		p.SetDPIUpstreamIPs(orch.ActiveUpstreamIPs)
	}
	// A test domain most servers fail on is ignored; say so until it is fixed.
	picker.BrokenTestDomains = func(ds []string) {
		if len(ds) == 0 {
			orch.ClearWarning(app.CodeTestDomainBroken)
			return
		}
		orch.AddWarning(app.AppError{Code: app.CodeTestDomainBroken, Params: map[string]any{"domains": strings.Join(ds, ", ")}})
	}
	if settingsReset {
		orch.AddWarning(app.AppError{Code: app.CodeSettingsReset})
	}
	for _, w := range app.StartupWarnings(startOut, startErr) {
		orch.AddWarning(w)
	}

	fetcher := pw.fetcher()
	fetcher.NoFiles = o.Remote
	update := &updateState{}
	onUpdate := o.OnUpdate
	if onUpdate == nil {
		onUpdate = func(string, string) {}
	}
	checker := newUpdateChecker(&metaFile{path: paths.Meta}, update, box, bus, log, onUpdate)
	var installUpdate func(ctx context.Context) error
	if o.RunInstaller != nil {
		connected := func() bool {
			return isConnectedStatus(orch.Snapshot().Status)
		}
		emitProgress := func(p app.UpdateProgress) {
			bus.Emit(app.EventUpdateProgress, p)
		}
		installUpdate = newSelfUpdater(checker, paths, p.SecureDir, connected, o.RunInstaller, emitProgress).install
	}
	setMode := o.SetMode
	if setMode == nil {
		setMode = func(string) {}
	}
	svc = app.NewService(orch, app.ServiceDeps{
		Bus: bus, Paths: paths, Settings: box, Catalog: cat.get,
		LoadCustom: cat.loadCustom, SaveCustom: cat.saveCustom,
		ListAdapters: func() ([]sysdns.Adapter, error) { return sysdns.ListAdapters(p.DNS) },
		DNSInfo:      p.DNS.Info,
		DPIInfo:      func() app.DPIInfo { return dpiInfo(dpiMgr.Engines(), dpiMgr.Info()) },
		SysProxyInfo: p.SysProxy.Info,
		StopService:  func(name string) error { return p.Procs.StopService(name, 10*time.Second) },
		SetMode:      setMode,
		RestoreNow:   func() error { return restoreNow(states, p.DNS) },
		Info: func() app.AppInfo {
			tag, url, notes := update.get()
			info := app.AppInfo{
				Version:              brand.Version,
				Portable:             paths.Portable,
				UpdateTag:            tag,
				UpdateURL:            url,
				UpdateNotes:          notes,
				SelfUpdate:           installUpdate != nil || o.SelfUpdateCapable,
				Author:               brand.Author,
				RepoURL:              brand.RepoURL,
				Certs:                !p.NoCerts,
				DPI:                  len(dpiMgr.Engines()) > 0,
				NativeWindowControls: p.Name == "darwin",
			}
			if paths.Portable && tag != "" {
				info.UpdateKind = "portable"
				info.UpdateDownloadURL = brand.ReleaseDownloadURL(tag, brand.AppName+"-"+strings.TrimPrefix(tag, "v")+"-portable.zip")
			}
			return info
		},
		OnSettingsChanged: func(old, n store.Settings) {
			if old.StartWithWindows != n.StartWithWindows {
				err := p.Startup.SetAutostart(n.StartWithWindows)
				if err != nil {
					log.Error("autostart task", "err", err)
				}
			}
			if old.Updates.Beta != n.Updates.Beta {
				// Switching channel: find the newest release of the new one
				// now (or withdraw a beta notice) instead of in 6 hours.
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					_, _ = checker.checkNow(ctx)
				}()
			}
			if !slices.Equal(old.Bootstrap, n.Bootstrap) {
				picker.Checker = scanner.DNSChecker{Build: build.Build, Domains: func() []string { return store.TestDomains(box.Get().TestDomain) }, Timeout: 3 * time.Second}
			}
			if o.OnSettingsChanged != nil {
				o.OnSettingsChanged(old, n)
			}
		},
		LANDNSClients: func() int {
			if !orch.Snapshot().DNSServer.Running {
				return 0
			}
			return eng.ServeStats().Clients10m
		},
		Rules:           pw.holder,
		RulesPath:       paths.Rules,
		Fetcher:         fetcher,
		NoFileLists:     o.Remote,
		FragCache:       pw.frag,
		CheckTestDomain: func(d string) error { return picker.CheckDomain(context.Background(), d) },
		NetKey:          nid.NetworkKey,
		Proxy:           pw,
		LANInfo:         pw.lanInfo,
		Protect:         func(v string) (string, error) { return secrets.EncodeString(p.UserSecrets, v) },
		TestUpstream:    pw.testUpstream,
		CheckUpdate:     checker.checkNow,
		InstallUpdate:   installUpdate,
		IssueURL:        func() string { return issue.URL(brand.RepoURL, issue.System(brand.Version, paths.Portable)) },
		CheckServer: func(ctx context.Context, id string) error {
			_, err := picker.CheckOne(ctx, id)
			return err
		},
		NewSetupPage: func(files dnsserver.SetupFiles, onStop func()) app.SetupPage {
			p := dnsserver.NewSetupPage(files, time.Now)
			p.OnStop = onStop
			return p
		},
		CurrentSSID: func() string {
			ssid, err := nid.CurrentSSID()
			if err != nil {
				log.Warn("wifi name", "err", err)
			}
			return ssid
		},
		WifiNames: func() []string {
			names, err := nid.WifiNames()
			if err != nil {
				log.Warn("wifi names", "err", err)
			}
			return names
		},
		BuildUpstream: build.Build,
		PlainUpstream: plainUpstream,
		DialDirect:    dialDirect,
		ISPResolvers: func() []string {
			st, err := states.Load()
			if err != nil {
				log.Warn("core: reading state.json for the ISP resolvers failed", "err", err)
			}
			return ispResolvers(st, nid.LiveAdapters())
		},
		OpenFile: o.OpenFile,
		SaveFile: o.SaveFile,
	})
	if recovered, err := app.LoadRules(svc); err != nil || recovered {
		log.Warn("rules.json", "err", err, "recovered", recovered)
		orch.AddWarning(app.AppError{Code: app.CodeRulesParse, Params: map[string]any{"line": 0}})
	}
	var retry func() bool
	if p.RetryRestore && startErr != nil {
		quiet := recoverDeps
		quiet.Log = slog.New(slog.DiscardHandler) // the first attempt has said it all
		retry = retryRestore(startErr, log, func() error {
			out, err := restore(quiet)
			if err == nil && out != watchdog.NothingToDo {
				log.Info("startup restore", "outcome", out)
			}
			return err
		})
	}
	return &Core{Orch: orch, Svc: svc, Bus: bus, Settings: box,
		p: p, paths: paths, log: log, eng: eng, pw: pw, cat: cat, strats: strats, checker: checker, retryRestore: retry, retryEvery: 15 * time.Second}, nil
}

// Start watches the network and the system proxy (in place when Start
// returns) and runs the background loops (stats, list refreshes, update
// checks) until ctx is done. wait returns once every loop has stopped and
// the watches are removed.
func (c *Core) Start(ctx context.Context) (wait func()) {
	var stops []func()
	if stop, err := c.p.SysProxy.Watch(c.Orch.OnSysProxyChanged); err != nil {
		c.log.Warn("system proxy watch", "err", err)
	} else if stop != nil {
		stops = append(stops, stop)
	}
	if stop, err := c.p.DNS.Watch(func() {
		if c.retryRestore != nil {
			c.retryRestore()
		}
		c.Orch.OnNetworkChange(context.Background())
	}); err != nil {
		c.log.Warn("network watch", "err", err)
	} else if stop != nil {
		stops = append(stops, stop)
	}
	if c.p.WatchResume != nil {
		if stop, err := c.p.WatchResume(func() { go c.Orch.OnResume(context.Background()) }); err != nil {
			c.log.Warn("resume watch", "err", err)
		} else if stop != nil {
			stops = append(stops, stop)
		}
	}
	if c.p.WatchSessions != nil {
		if stop, err := c.p.WatchSessions(func() { go c.Orch.OnSessionNew(context.Background()) }); err != nil {
			c.log.Warn("session watch", "err", err)
		} else if stop != nil {
			stops = append(stops, stop)
		}
	}
	var wg sync.WaitGroup
	loop := func(f func()) {
		wg.Add(1)
		go func() { defer wg.Done(); f() }()
	}
	tick := func(f func(<-chan time.Time)) {
		loop(func() {
			t := time.NewTicker(time.Second)
			defer t.Stop()
			f(t.C)
		})
	}
	tick(func(ticks <-chan time.Time) { app.RunStats(c.Svc, ctx, ticks) })
	tick(func(ticks <-chan time.Time) { runProxyStats(ctx, c.pw, ticks) })
	tick(func(ticks <-chan time.Time) { runDNSServerStats(ctx, c.eng, c.Orch, c.Bus, ticks) })
	loop(func() {
		// The setting is what the user chose; the task can be gone (an
		// uninstall keeps the settings) or point at an old path. Put it right.
		if err := c.p.Startup.SetAutostart(c.Settings.Get().StartWithWindows); err != nil {
			c.log.Warn("autostart task", "err", err)
		}
	})
	if c.retryRestore != nil {
		loop(func() {
			t := time.NewTicker(c.retryEvery)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
				}
				if !c.retryRestore() {
					return
				}
			}
		})
	}
	loop(func() { runLists(ctx, c.Svc) })
	loop(func() { runUpdates(ctx, c.paths, c.Settings, c.cat, c.strats, c.checker, c.log) })
	return func() {
		wg.Wait()
		for _, stop := range stops {
			stop()
		}
	}
}

// certDeps is what the orchestrator gets for the certificate features.
// Without a certificate store both are untyped nils, which turn them off: a
// nil pointer inside an interface is not nil.
func certDeps(p platform.Deps, dw app.DNSServer, cw app.Certs) (app.DNSServer, app.Certs) {
	if p.NoCerts {
		return nil, nil
	}
	return dw, cw
}

// probeResolver returns the hostname resolver used by the post-connect and
// autotune prober. On macOS (EngineProber), probes resolve through Ghostline's
// own loopback DNS engine (IPv4 only) so SpoofDPI's selective TUN installs the
// host route before the probe dials TLS.
func probeResolver(p platform.Deps, eng *engine.Engine) func(context.Context, string) ([]netipAddr, error) {
	if p.EngineProber {
		return func(ctx context.Context, host string) ([]netipAddr, error) {
			ips, err := eng.Resolve(ctx, host)
			if err != nil {
				return nil, err
			}
			out := make([]netipAddr, 0, len(ips))
			for _, ip := range ips {
				ip = ip.Unmap()
				if ip.Is4() {
					out = append(out, ip)
				}
			}
			return out, nil
		}
	}
	return func(ctx context.Context, host string) ([]netipAddr, error) {
		return net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	}
}

// retryRestore returns a function that runs recover on each call until it
// succeeds once, never two at a time, and reports whether it still has not.
// It logs a failure that differs from the one before; first is the startup
// restore's, logged already.
func retryRestore(first error, log *slog.Logger, recover func() error) func() bool {
	var mu sync.Mutex
	pending, last := true, first.Error()
	return func() bool {
		mu.Lock()
		defer mu.Unlock()
		if !pending {
			return false
		}
		err := recover()
		pending = err != nil
		if pending && err.Error() != last {
			last = err.Error()
			log.Error("startup restore: still failing", "err", err)
		}
		return pending
	}
}

// restoredDNS reports whether recovery really put something back. With
// OwnerAlive the state is this process's, and a restore warning may come from
// a Disconnect that failed and is still true.
func restoredDNS(out watchdog.Outcome) bool {
	return out == watchdog.Restored || out == watchdog.RestoredFromCorrupt
}

// Shutdown disconnects cleanly, putting the system back as it was.
func (c *Core) Shutdown(ctx context.Context) error { return c.Orch.Disconnect(ctx) }

// restoreNow is "Restore DNS now" when there is no connection to undo: it
// restores from state.json if a run left a snapshot, otherwise it undoes
// whatever Ghostline configuration the backend still finds.
func restoreNow(states *store.StateStore, dns sysdns.Backend) error {
	st, err := states.Load()
	if err != nil {
		slog.Warn("restore now: reading state.json failed; undoing Ghostline's configuration instead", "err", err)
	}
	if err == nil && st.Phase != store.PhaseClean && !st.DNS.Empty() {
		slog.Info("restore now: restoring the DNS snapshot", "target", st.DNS.Label())
		if errs := dns.Restore(st.DNS); len(errs) > 0 {
			slog.Warn("restore now: restoring the snapshot failed", "errs", errs)
			return errs[0]
		}
		return logResetErr(states.Reset())
	}
	slog.Info("restore now: undoing Ghostline's configuration", "backend", dns.Name())
	if err := dns.RestoreDefault(); err != nil {
		slog.Warn("restore now: undoing Ghostline's configuration failed", "err", err)
		return err
	}
	return logResetErr(states.Reset())
}

func logResetErr(err error) error {
	if err != nil {
		slog.Warn("restore now: resetting state.json failed", "err", err)
	}
	return err
}

func isConnectedStatus(st app.Status) bool {
	return st == app.StatusProtected || st == app.StatusDegraded || st == app.StatusConnecting
}

// ReconnectAfterUpdate reports, once, that the previous run started an
// installer while connected: the updated app should connect again.
func (c *Core) ReconnectAfterUpdate() bool { return c.checker.takeReconnect() }

// TakeReopenGUIUID reports, once, the console UID whose GUI should be reopened
// after a daemon-driven in-app update (0 when none).
func (c *Core) TakeReopenGUIUID() uint32 { return c.checker.takeReopenGUIUID() }

// AnnouncedTag returns the currently announced newer release tag, or "".
func (c *Core) AnnouncedTag() string {
	tag, _, _ := c.checker.state.get()
	return tag
}

// IsConnected reports whether protection is currently active or connecting.
func (c *Core) IsConnected() bool {
	return isConnectedStatus(c.Orch.Snapshot().Status)
}

// SetPostUpdateState persists whether the updated app should reconnect and/or
// reopen the GUI for reopenUID on its next start.
func (c *Core) SetPostUpdateState(reconnect bool, reopenUID uint32) {
	c.checker.setPostUpdateState(reconnect, reopenUID)
}
