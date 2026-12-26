package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/scanner"
	"github.com/hashcott/ghostline/internal/store"
)

// Autotune tries the configured engine's strategies lightest first and keeps
// the first one under which every blocked site passes the TLS stage (spec
// §7.2). When zapret2 cannot start at all (antivirus, tampered files) it
// tries GoodbyeDPI's presets instead and, on success, switches the engine:
// the user asked for whatever works (zapret2 spec §8.3).
func (o *Orchestrator) Autotune(ctx context.Context, onProgress func(engine, preset string, i, n int)) error {
	// Probing goes through Ghostline's DNS, so it only means something
	// while connected.
	if !o.connected() {
		return appErr(CodeNotConnected, nil)
	}
	ctx, cancel := o.background(ctx)
	defer cancel()
	o.mu.Lock()
	bg := o.bgCtx // cancelled by Disconnect
	o.mu.Unlock()
	o.opMu.Lock()
	defer o.opMu.Unlock()
	s := o.d.Settings()
	before := s
	sites := o.Snapshot().BlockedSites
	if len(sites) == 0 {
		sites = s.ProbeSites
	}
	engine := o.effectiveDPIEngine(s)
	e, ok := o.d.DPI.Get(engine)
	if !ok {
		return appErr(CodeDPIStartFailed, dpi.ErrUnknownEngine, "engine", s.DPI.Engine)
	}

	// On selective TUN (macOS), temporarily add the domain groups covering any
	// unrouted probe sites so SpoofDPI actually intercepts them during probing.
	// Restore the exact original file if autotune fails or is cancelled.
	var restoreBlacklist func()
	if o.d.DPIBlacklistOnly && o.d.BlacklistPath != "" {
		restoreBlacklist = o.ensureAutotuneBlacklist(sites)
	}

	// giveUp leaves DPI as auto-tune found it: running the saved engine and
	// strategy again, unless DPI was off or Disconnect is tearing down.
	giveUp := func() {
		o.stopDPI()
		if restoreBlacklist != nil {
			restoreBlacklist()
		}
		if !before.DPI.Enabled || bg.Err() != nil || !o.connected() {
			return
		}
		if err := o.startDPI(context.Background(), before); err != nil {
			o.logCodedErr("dpi", err)
		}
	}

	steps, switched := e.Strategies(), false
	for i := 0; i < len(steps); i++ {
		p := steps[i].ID
		if err := ctx.Err(); err != nil {
			giveUp()
			return err
		}
		if onProgress != nil {
			onProgress(engine, p, i+1, len(steps))
		}
		o.log("dpi", "AUTOTUNE_TRY", "engine", engine, "preset", p)
		if o.d.DPI.Running() {
			o.stopDPI()
		}
		plan := o.planFor(s, engine)
		plan.Strategy, plan.Custom = p, ""
		if err := o.startEngine(ctx, engine, plan); err != nil {
			if cerr := ctx.Err(); cerr != nil {
				giveUp()
				return cerr
			}
			ae := err.(*AppError)
			switch {
			case ae.Code == CodeDPIStartFailed:
				continue
			case engine == store.EngineZapret2 && i == 0:
				if g, ok := o.d.DPI.Get(store.EngineGoodbyeDPI); ok {
					engine, switched = store.EngineGoodbyeDPI, true
					steps, i = g.Strategies(), -1
					continue
				}
			}
			slog.Warn("dpi: autotune stopped", "engine", engine, "err", ae)
			giveUp()
			return ae // hash mismatch / AV: further presets will fail the same way
		}
		o.d.Sleep(dpiSettleDelay)
		results := o.d.Prober.ProbeAll(ctx, sites)
		if err := ctx.Err(); err != nil {
			giveUp()
			return err
		}
		ok := true
		for _, r := range results {
			if o.d.StrictAutotuneTLS {
				if r.Stage != probe.StageOK && r.Stage != probe.StageHTTP {
					ok = false
				}
			} else if r.Stage == probe.StageTLS {
				ok = false
			}
		}
		if !ok {
			continue
		}
		s.DPI.Enabled, s.DPI.Engine = true, engine
		switch engine {
		case store.EngineZapret2:
			s.DPI.Zapret2.Strategy = p
		case store.EngineSpoofDPI:
			s.DPI.SpoofDPI.Strategy = p
		default:
			s.DPI.Preset = p
		}
		if err := o.d.SaveSettings(s); err != nil {
			slog.Warn("dpi: saving the autotune result failed", "err", err)
			return err
		}
		o.dpi.expectRunning = true
		o.dpi.routePending = false
		o.dpi.vpnPaused = false
		o.dpi.crashTimes = nil
		o.dpi.crashLocked = false
		o.recordCurrentRoute()
		tun, routes := o.dpiStatus()
		o.update(func(sn *Snapshot) {
			sn.DPI = DPIStatus{Enabled: true, Running: true, Engine: engine, Preset: p, TUN: tun, Routes: routes}
			sn.BlockedSites = nil
		})
		o.clearReason(ReasonDPIFallback)
		if switched {
			o.log("dpi", CodeAutotuneEngineSwitched, "from", store.EngineZapret2, "to", engine, "preset", p)
		}
		o.log("ok", "AUTOTUNE_FOUND", "engine", engine, "preset", p)
		return nil
	}
	giveUp()
	return appErr(CodeAutotuneNoPreset, nil)
}

// ensureAutotuneBlacklist appends domains for any probe site not currently
// covered by the selective TUN blacklist (using the site's SpoofDPI domain
// group when known, otherwise the site itself). If modified, it returns a
// restore callback that puts the exact prior file back.
func (o *Orchestrator) ensureAutotuneBlacklist(sites []string) func() {
	path := o.d.BlacklistPath
	orig, err := os.ReadFile(path)
	hadFile := true
	if errors.Is(err, fs.ErrNotExist) {
		hadFile = false
		orig = nil
	} else if err != nil {
		slog.Warn("dpi: reading blacklist before autotune failed", "err", err)
		return nil
	}

	entries := parseBlacklistSet(string(orig))
	var toAdd []string
	addDomain := func(d string) {
		d = normalizeBlacklistDomain(d)
		if d == "" {
			return
		}
		if _, exists := entries[d]; exists {
			return
		}
		entries[d] = struct{}{}
		toAdd = append(toAdd, d)
	}
	for _, site := range sites {
		norm := normalizeBlacklistDomain(site)
		if norm == "" || domainCoveredByBlacklist(norm, entries) {
			continue
		}
		if g, ok := spoofdpi.GroupForDomain(norm); ok {
			for _, d := range g.Domains {
				addDomain(d)
			}
		} else {
			addDomain(norm)
		}
	}
	if len(toAdd) == 0 {
		return nil
	}

	var b strings.Builder
	b.Write(orig)
	if len(orig) > 0 && orig[len(orig)-1] != '\n' {
		b.WriteByte('\n')
	}
	for _, d := range toAdd {
		b.WriteString(d)
		b.WriteByte('\n')
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		slog.Warn("dpi: creating blacklist directory for autotune failed", "err", err)
		return nil
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		slog.Warn("dpi: writing temporary autotune blacklist failed", "err", err)
		return nil
	}
	return func() {
		if hadFile {
			warnIgnored("restore autotune blacklist", os.WriteFile(path, orig, 0o644))
			return
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			warnIgnored("remove temporary autotune blacklist", err)
		}
	}
}

func normalizeBlacklistDomain(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, ".")
	return strings.ToLower(s)
}

func parseBlacklistSet(text string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if d := normalizeBlacklistDomain(line); d != "" {
			out[d] = struct{}{}
		}
	}
	return out
}

func domainCoveredByBlacklist(domain string, entries map[string]struct{}) bool {
	for cur := domain; ; {
		if _, ok := entries[cur]; ok {
			return true
		}
		idx := strings.IndexByte(cur, '.')
		if idx < 0 {
			return false
		}
		cur = cur[idx+1:]
	}
}

// Rescan runs a full scan of all servers.
func (o *Orchestrator) Rescan(ctx context.Context, onProgress func(done, total int, r scanner.Result)) ([]scanner.Result, error) {
	if o.d.Scans == nil {
		return nil, errors.New("app: no scanner")
	}
	return o.d.Scans.Rescan(ctx, onProgress)
}

// ScanResults returns the last scan for the current network.
func (o *Orchestrator) ScanResults() []scanner.Result {
	if o.d.Scans == nil {
		return nil
	}
	return o.d.Scans.Results()
}
