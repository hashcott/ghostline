package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/store"
)

const (
	dpiCrashLimit  = 3
	dpiCrashWindow = 10 * time.Minute
)

// dpiState tracks DPI engine lifecycle (route watching, VPN pausing, crash
// restart rate limiting). Guarded by Orchestrator.opMu.
type dpiState struct {
	expectRunning bool
	routeKnown    bool
	routeIface    string
	routeGW       string
	routePending  bool
	vpnPaused     bool
	crashTimes    []time.Time
	crashLocked   bool
}

// isFatalDPIErr reports errors that will not resolve on automatic retry
// (antivirus quarantine, hash mismatch, unsupported kernel, driver busy).
func isFatalDPIErr(err error) bool {
	var ae *AppError
	if !errors.As(err, &ae) {
		return false
	}
	switch ae.Code {
	case CodeDPIBlockedByAV, CodeDPIHashMismatch, CodeDPIKernelUnsupported, CodeDPIDriverBusy:
		return true
	}
	return false
}

// dpiErr maps dpi errors to UI codes.
func dpiErr(err error, engine string) *AppError {
	code := CodeDPIStartFailed
	switch {
	case errors.Is(err, dpi.ErrHashMismatch):
		code = CodeDPIHashMismatch
	case errors.Is(err, dpi.ErrBlockedByAV):
		code = CodeDPIBlockedByAV
	case errors.Is(err, dpi.ErrDriverInUse):
		code = CodeDPIDriverBusy
	case errors.Is(err, dpi.ErrKernelUnsupported):
		code = CodeDPIKernelUnsupported
	case errors.Is(err, dpi.ErrVPNActive):
		code = CodeDPIVPNActive
	case errors.Is(err, dpi.ErrRouteFailed):
		code = CodeDPIRouteFailed
	}
	return appErr(code, err, "engine", engine)
}

func (o *Orchestrator) defaultDPIEngine() string {
	if o.d.DefaultDPIEngine != "" {
		return o.d.DefaultDPIEngine
	}
	return store.EngineZapret2
}

func (o *Orchestrator) effectiveDPIEngine(s store.Settings) string {
	engine := s.DPI.Engine
	if _, ok := o.d.DPI.Get(engine); !ok {
		// Settings from another OS (e.g. a Windows backup on Linux or macOS).
		return o.defaultDPIEngine()
	}
	return engine
}

func (o *Orchestrator) dpiStatus() (string, int) {
	if o.d.DPIStatus == nil {
		return "", 0
	}
	return o.d.DPIStatus()
}

func (o *Orchestrator) syncDPIStatus() {
	if o.d.DPIStatus == nil {
		return
	}
	tun, routes := o.d.DPIStatus()
	o.update(func(sn *Snapshot) {
		if sn.DPI.Running {
			sn.DPI.TUN, sn.DPI.Routes = tun, routes
		}
	})
}

func (o *Orchestrator) recordCurrentRoute() {
	if o.d.DPIRouteCheck == nil {
		return
	}
	iface, gw, isVPN, err := o.d.DPIRouteCheck()
	if err == nil && !isVPN {
		o.dpi.routeKnown = true
		o.dpi.routeIface = iface
		o.dpi.routeGW = gw
	}
}

// planFor is what engine runs under settings s. A zapret2 or spoofdpi strategy
// that is no longer in the list falls back to the first one.
func (o *Orchestrator) planFor(s store.Settings, engine string) dpi.Plan {
	p := dpi.Plan{Scope: dpi.Scope(s.DPI.Scope)}
	if o.d.DPIBlacklistOnly {
		p.Scope = dpi.ScopeBlacklist
	}
	if p.Scope == dpi.ScopeBlacklist {
		p.Blacklist = o.d.BlacklistPath // the file may not exist with scope "all"
	}
	switch engine {
	case store.EngineZapret2:
		p.Strategy, p.Custom = s.DPI.Zapret2.Strategy, s.DPI.Zapret2.CustomArgs
		if s.DPI.Zapret2.AutoHostlist {
			p.AutoHostlist = o.d.AutoHostlistPath
		}
	case store.EngineSpoofDPI:
		p.Strategy, p.Custom = s.DPI.SpoofDPI.Strategy, s.DPI.SpoofDPI.CustomArgs
	default:
		p.Strategy, p.Custom = s.DPI.Preset, s.DPI.CustomArgs
		return p
	}
	if p.Strategy != "custom" {
		if e, ok := o.d.DPI.Get(engine); ok {
			list := e.Strategies()
			known := false
			for _, st := range list {
				known = known || st.ID == p.Strategy
			}
			if !known && len(list) > 0 {
				if p.Strategy != "" {
					o.log("dpi", "DPI_STRATEGY_RESET", "from", p.Strategy, "to", list[0].ID)
				}
				p.Strategy = list[0].ID
			}
		}
	}
	return p
}

// startEngine starts one engine and records it in state.json.
func (o *Orchestrator) startEngine(ctx context.Context, engine string, p dpi.Plan) error {
	if o.d.DPIBlacklistOnly && p.Blacklist != "" {
		if _, err := os.Stat(p.Blacklist); errors.Is(err, fs.ErrNotExist) {
			if dir := filepath.Dir(p.Blacklist); dir != "" {
				if info, derr := os.Stat(dir); derr == nil && info.IsDir() {
					_ = os.WriteFile(p.Blacklist, nil, 0o644)
				}
			}
		}
	}
	pid, err := o.d.DPI.Start(ctx, engine, p)
	if err != nil {
		return dpiErr(err, engine)
	}
	o.recordDPI(true, pid, engine)
	return nil
}

// startDPI starts the configured engine. A zapret2 that is blocked or
// tampered with is replaced by GoodbyeDPI for this run only (when GoodbyeDPI
// is installed): the settings keep zapret2, so the next start tries it again
// (spec §8.1).
func (o *Orchestrator) startDPI(ctx context.Context, s store.Settings) error {
	engine := o.effectiveDPIEngine(s)
	p := o.planFor(s, engine)
	err := o.startEngine(ctx, engine, p)
	if err == nil {
		o.dpi.expectRunning = true
		o.dpi.routePending = false
		o.dpi.vpnPaused = false
		o.dpi.crashLocked = false
		o.recordCurrentRoute()
		tun, routes := o.dpiStatus()
		o.update(func(sn *Snapshot) {
			sn.DPI = DPIStatus{Enabled: true, Running: true, Engine: engine, Preset: p.Strategy, TUN: tun, Routes: routes}
		})
		o.clearReason(ReasonDPIFallback)
		o.log("dpi", "DPI_STARTED", "engine", engine, "preset", p.Strategy)
		return nil
	}
	first := err.(*AppError)
	if engine == store.EngineZapret2 && (first.Code == CodeDPIBlockedByAV || first.Code == CodeDPIHashMismatch) {
		if _, ok := o.d.DPI.Get(store.EngineGoodbyeDPI); ok {
			fb := o.planFor(s, store.EngineGoodbyeDPI)
			if ferr := o.startEngine(ctx, store.EngineGoodbyeDPI, fb); ferr == nil {
				o.dpi.expectRunning = true
				o.dpi.routePending = false
				o.dpi.vpnPaused = false
				o.dpi.crashLocked = false
				o.update(func(sn *Snapshot) {
					sn.DPI = DPIStatus{Enabled: true, Running: true, Engine: store.EngineGoodbyeDPI, Preset: fb.Strategy, Fallback: true}
				})
				o.addReason(ReasonDPIFallback)
				o.log("dpi", CodeDPIFallback, "from", store.EngineZapret2, "to", store.EngineGoodbyeDPI, "cause", first.Code)
				return nil
			} else {
				slog.Warn("dpi: fallback engine failed to start", "engine", store.EngineGoodbyeDPI, "err", ferr, "cause", first)
			}
		}
	}
	if first.Code == CodeDPIVPNActive {
		o.dpi.vpnPaused = true
		o.dpi.routePending = false
		o.dpi.routeKnown = false
	} else if isFatalDPIErr(first) {
		o.dpi.routePending = false
		o.dpi.expectRunning = false
	}
	o.update(func(sn *Snapshot) {
		sn.DPI.Running, sn.DPI.Engine, sn.DPI.Fallback = false, "", false
		sn.DPI.TUN, sn.DPI.Routes = "", 0
		sn.DPI.Error = &AppError{Code: first.Code, Params: maps.Clone(first.Params)}
	})
	return first
}

// stopDPI stops the engine and forgets a fallback. The snapshot says so
// at once: a restart takes seconds and the UI must not keep showing the
// engine being stopped.
func (o *Orchestrator) stopDPI() {
	warnIgnored("dpi stop", o.d.DPI.Stop())
	o.recordDPI(false, 0, "")
	o.dpi.expectRunning = false
	o.update(func(sn *Snapshot) {
		sn.DPI.Running, sn.DPI.Engine, sn.DPI.Preset, sn.DPI.Fallback = false, "", "", false
		sn.DPI.TUN, sn.DPI.Routes, sn.DPI.Error = "", 0, nil
	})
	o.clearReason(ReasonDPIFallback)
}

func (o *Orchestrator) handleDPIVPN(s store.Settings) {
	wasPaused := o.dpi.vpnPaused
	wasRunning := o.d.DPI.Running()
	if wasRunning {
		o.stopDPI()
	}
	o.dpi.vpnPaused = true
	o.dpi.routePending = false
	o.dpi.routeKnown = false
	if wasPaused && !wasRunning {
		if err := o.Snapshot().DPI.Error; err != nil && err.Code == CodeDPIVPNActive {
			return
		}
	}
	engine := o.effectiveDPIEngine(s)
	ae := appErr(CodeDPIVPNActive, dpi.ErrVPNActive, "engine", engine)
	o.update(func(sn *Snapshot) {
		sn.DPI.Running, sn.DPI.Engine, sn.DPI.Fallback = false, "", false
		sn.DPI.TUN, sn.DPI.Routes = "", 0
		sn.DPI.Error = &AppError{Code: ae.Code, Params: maps.Clone(ae.Params)}
	})
	if !wasPaused {
		o.logAppErr("dpi", ae)
	}
}

func (o *Orchestrator) markDPIRetryPending(err error) {
	if o.dpi.vpnPaused || isFatalDPIErr(err) {
		o.dpi.routePending = false
		o.dpi.expectRunning = false
		return
	}
	o.dpi.expectRunning = true
	if o.d.DPIRouteCheck != nil {
		o.dpi.routePending = true
	}
}

// resumeDPI refreshes selective TUN DPI after wake from sleep. If DPI was
// running, it restarts so stale utun/routes are rebuilt; if DPI was stopped
// due to a VPN, a transient route error, or an exit during sleep, it
// reconciles against the current route.
func (o *Orchestrator) resumeDPI(ctx context.Context) {
	if !o.d.DPIBlacklistOnly && o.d.DPIRouteCheck == nil {
		return
	}
	o.opMu.Lock()
	defer o.opMu.Unlock()
	if !o.connected() {
		return
	}
	s := o.d.Settings()
	if !s.DPI.Enabled || o.dpi.crashLocked {
		return
	}
	if o.d.DPI.Running() {
		o.stopDPI()
		o.dpi.routeKnown = false
		if err := o.startDPI(ctx, s); err != nil {
			o.markDPIRetryPending(err)
			o.logCodedErr("dpi", err)
		}
		return
	}
	if o.d.DPIRouteCheck != nil {
		if o.dpi.expectRunning {
			o.dpi.routePending = true
		}
		o.reconcileDPIRouteLocked(ctx, s)
		return
	}
	if o.dpi.expectRunning || o.dpi.routePending {
		if err := o.startDPI(ctx, s); err != nil {
			o.markDPIRetryPending(err)
			o.logCodedErr("dpi", err)
		}
	}
}

// reconcileDPIRoute checks the default IPv4 route on network changes (macOS
// selective TUN): stops DPI if a VPN took the default route, resumes DPI when
// the VPN disconnects or a transient route failure clears, and restarts DPI
// only when the default interface or gateway actually changed. Callers hold opMu.
func (o *Orchestrator) reconcileDPIRoute(ctx context.Context) {
	s := o.d.Settings()
	if !s.DPI.Enabled {
		return
	}
	o.reconcileDPIRouteLocked(ctx, s)
}

// reconcileDPIRouteLocked checks DPIRouteCheck and reports whether a VPN or
// route transition was handled (so health ticks do not treat it as a crash).
// Callers hold opMu.
func (o *Orchestrator) reconcileDPIRouteLocked(ctx context.Context, s store.Settings) bool {
	if o.d.DPIRouteCheck == nil {
		return false
	}
	iface, gw, isVPN, err := o.d.DPIRouteCheck()
	if err != nil {
		slog.Warn("dpi: checking default route failed", "err", err)
		return false
	}
	if isVPN {
		o.handleDPIVPN(s)
		return true
	}
	if o.dpi.vpnPaused {
		o.dpi.vpnPaused = false
		if o.dpi.crashLocked {
			return true
		}
		if err := o.startDPI(ctx, s); err != nil {
			o.markDPIRetryPending(err)
			o.logCodedErr("dpi", err)
		}
		return true
	}
	if !o.d.DPI.Running() {
		if o.dpi.routePending && !o.dpi.crashLocked {
			if err := o.startDPI(ctx, s); err != nil {
				o.markDPIRetryPending(err)
				o.logCodedErr("dpi", err)
			}
			return true
		}
		return false
	}
	if o.dpi.routeKnown && o.dpi.routeIface == iface && o.dpi.routeGW == gw {
		return false
	}
	o.stopDPI()
	o.dpi.routeKnown = false
	if err := o.startDPI(ctx, s); err != nil {
		o.markDPIRetryPending(err)
		o.logCodedErr("dpi", err)
	}
	return true
}

// checkDPIHealth monitors selective TUN routes/VPN transitions and restarts an
// unexpectedly exited DPI engine up to 3 times within 10 minutes. It is a
// no-op on platforms that do not opt into selective TUN lifecycle management
// (Windows/Linux).
func (o *Orchestrator) checkDPIHealth(ctx context.Context, now time.Time) {
	if !o.d.DPIBlacklistOnly && o.d.DPIRouteCheck == nil {
		return
	}
	ctx, cancel := o.background(ctx)
	defer cancel()
	o.opMu.Lock()
	defer o.opMu.Unlock()
	if !o.connected() {
		return
	}
	s := o.d.Settings()
	if !s.DPI.Enabled {
		return
	}
	if o.reconcileDPIRouteLocked(ctx, s) {
		return
	}
	if o.dpi.vpnPaused || o.dpi.crashLocked || o.dpi.routePending || !o.dpi.expectRunning || o.d.DPI.Running() {
		return
	}
	recent := o.dpi.crashTimes[:0]
	for _, t := range o.dpi.crashTimes {
		if now.Sub(t) < dpiCrashWindow {
			recent = append(recent, t)
		}
	}
	o.dpi.crashTimes = recent
	if len(o.dpi.crashTimes) >= dpiCrashLimit {
		o.stopDPI()
		o.dpi.crashLocked = true
		engine := o.effectiveDPIEngine(s)
		ae := appErr(CodeDPICrashed, nil, "engine", engine)
		o.update(func(sn *Snapshot) {
			sn.DPI.Error = &AppError{Code: ae.Code, Params: maps.Clone(ae.Params)}
		})
		o.logAppErr("dpi", ae)
		return
	}
	o.dpi.crashTimes = append(o.dpi.crashTimes, now)
	o.stopDPI()
	if err := o.startDPI(ctx, s); err != nil {
		if !o.dpi.vpnPaused && !isFatalDPIErr(err) {
			o.dpi.expectRunning = true
		}
		o.logCodedErr("dpi", err)
	}
}

func (o *Orchestrator) connected() bool {
	st := o.Snapshot().Status
	return st == StatusProtected || st == StatusDegraded
}

// RestartDPI restarts a running engine so new options or a new blacklist
// take effect, with the configured engine (so a fallback retries zapret2).
// It does nothing when no engine is running.
func (o *Orchestrator) RestartDPI(ctx context.Context) error {
	return o.restartDPI(ctx, o.d.Settings(), nil)
}

// RetryDPI clears crash backoff and restarts (or starts, if enabled and
// stopped after a crash or error) the configured DPI engine.
func (o *Orchestrator) RetryDPI(ctx context.Context) error {
	o.opMu.Lock()
	defer o.opMu.Unlock()
	o.dpi.crashTimes = nil
	o.dpi.crashLocked = false
	o.dpi.vpnPaused = false
	o.dpi.routePending = false
	if !o.connected() {
		return nil
	}
	s := o.d.Settings()
	if !s.DPI.Enabled && !o.d.DPI.Running() {
		return nil
	}
	if o.d.DPI.Running() {
		o.stopDPI()
	}
	return o.startDPI(ctx, s)
}

// ChangeDPI restarts a running engine under the new settings n. If n fails
// to start, the engine is started again under prev, so an option the engine
// refuses never leaves DPI off; the caller puts prev back in the settings.
func (o *Orchestrator) ChangeDPI(ctx context.Context, n, prev store.Settings) error {
	return o.restartDPI(ctx, n, &prev)
}

func (o *Orchestrator) restartDPI(ctx context.Context, s store.Settings, prev *store.Settings) error {
	o.opMu.Lock()
	defer o.opMu.Unlock()
	if !o.d.DPI.Running() {
		return nil
	}
	o.stopDPI()
	err := o.startDPI(ctx, s)
	if err == nil {
		return nil
	}
	slog.Warn("dpi: restart failed", "err", err)
	if prev != nil {
		perr := o.startDPI(ctx, *prev)
		if perr == nil {
			return err
		}
		slog.Warn("dpi: restart with the previous options failed", "err", perr)
	}
	o.update(func(sn *Snapshot) { sn.DPI.Running, sn.DPI.Engine, sn.DPI.Fallback = false, "", false })
	return err
}

// RewriteZapret2File runs write while a running zapret2 is stopped (it keeps
// its own copy of the auto-detected list and would write it back), then
// starts DPI again if it was running and Ghostline is still connected.
func (o *Orchestrator) RewriteZapret2File(ctx context.Context, write func() error) error {
	o.opMu.Lock()
	defer o.opMu.Unlock()
	stopped := o.d.DPI.Engine() == store.EngineZapret2
	if stopped {
		o.stopDPI() // copies the engine's list out first
	}
	err := write()
	if err != nil {
		slog.Warn("dpi: rewriting a zapret2 file failed", "err", err)
	}
	if !stopped || !o.connected() {
		if stopped {
			o.update(func(sn *Snapshot) { sn.DPI.Running, sn.DPI.Engine, sn.DPI.Fallback = false, "", false })
		}
		return err
	}
	if serr := o.startDPI(ctx, o.d.Settings()); serr != nil {
		slog.Warn("dpi: restart after a list rewrite failed", "err", serr)
		o.update(func(sn *Snapshot) { sn.DPI.Running, sn.DPI.Engine, sn.DPI.Fallback = false, "", false })
		return serr
	}
	return err
}

// RefreshDPILists hands a new blacklist to a running engine that re-reads
// it by itself, and restarts any other engine.
func (o *Orchestrator) RefreshDPILists(ctx context.Context) error {
	if e, ok := o.d.DPI.Get(o.d.DPI.Engine()); ok && e.HotReloadsLists() {
		if err := o.d.DPI.RefreshLists(o.planFor(o.d.Settings(), e.ID())); err != nil {
			return err
		}
		o.syncDPIStatus()
		return nil
	}
	return o.RestartDPI(ctx)
}

// SetDPIEnabled turns the DPI engine on or off. While disconnected it only
// saves the setting; enabled DPI starts on the next connect.
func (o *Orchestrator) SetDPIEnabled(ctx context.Context, on bool) error {
	o.opMu.Lock()
	defer o.opMu.Unlock()
	s := o.d.Settings()
	if on && o.connected() && !o.d.DPI.Running() {
		o.dpi.crashTimes = nil
		o.dpi.crashLocked = false
		o.dpi.vpnPaused = false
		o.dpi.routePending = false
		// Starting takes seconds; say "enabled" now so snapshots emitted
		// meanwhile don't flip the UI switch back.
		o.update(func(sn *Snapshot) { sn.DPI.Enabled = true })
		if err := o.startDPI(ctx, s); err != nil {
			slog.Warn("dpi: start failed", "err", err)
			o.update(func(sn *Snapshot) { sn.DPI.Enabled = s.DPI.Enabled })
			return err
		}
	}
	if !on {
		o.dpi = dpiState{}
		if o.d.DPI.Running() {
			o.stopDPI()
			o.log("dpi", "DPI_STOPPED")
		} else {
			o.update(func(sn *Snapshot) { sn.DPI.Error = nil })
		}
	}
	s.DPI.Enabled = on
	if err := o.d.SaveSettings(s); err != nil {
		return err
	}
	o.update(func(sn *Snapshot) {
		sn.DPI.Enabled = on
		sn.DPI.Running = o.d.DPI.Running()
		if !sn.DPI.Running {
			sn.DPI.Engine, sn.DPI.Fallback, sn.DPI.TUN, sn.DPI.Routes = "", false, "", 0
		}
	})
	return nil
}
