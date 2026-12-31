package app

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/scanner"
	"github.com/hashcott/ghostline/internal/store"
)

// skipTuning are strategies auto-tune leaves out: their low-TTL fakes break
// sites that are not blocked. The user can still choose them.
var skipTuning = []string{"z-fake-ttl", "z-tr-2", "z-tr-3"}

// regional matches a strategy found on one country's networks, named after
// that country's language: auto-tune tries it only when the app speaks it.
var regional = regexp.MustCompile(`^z-([a-z]{2})-`)

// Autotune tries the configured engine's strategies lightest first and keeps
// the first one under which every test site passes the TLS stage (spec §7.2),
// or else the one that helps most sites, if it beats what ran before: one
// dead site must not spoil the rest. When zapret2 cannot start at all
// (antivirus, tampered files) it tries GoodbyeDPI's presets instead and, on
// success, switches the engine: the user asked for whatever works (zapret2
// spec §8.3).
func (o *Orchestrator) Autotune(ctx context.Context, onProgress func(engine, preset string, i, n int)) error {
	return o.tune(ctx, "", onProgress)
}

// tune is Autotune; extra, when set, is one more site known to be blocked.
func (o *Orchestrator) tune(ctx context.Context, extra string, onProgress func(engine, preset string, i, n int)) error {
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
	before := o.d.Settings()
	snap := o.Snapshot()
	sites := slices.Clone(before.ProbeSites)
	blocked := slices.DeleteFunc(snap.BlockedSites, func(s string) bool { return !slices.Contains(sites, s) })
	if extra != "" {
		blocked = append(without(blocked, extra), extra)
		sites = append(without(sites, extra), extra)
	}
	baseline := slices.Clone(blocked)
	if o.d.StrictAutotuneTLS {
		// On macOS, tuneFails also counts DNS/TCP failures so a broken TUN
		// strategy cannot look clean. Include sites that were already failing
		// before tuning so one down site does not block finding a better strategy.
		for _, st := range snap.Sites {
			if st.State != "ok" && st.State != "moved" && slices.Contains(sites, st.Host) && !slices.Contains(baseline, st.Host) {
				baseline = append(baseline, st.Host)
			}
		}
	}
	engine := o.effectiveDPIEngine(before)
	e, ok := o.d.DPI.Get(engine)
	if !ok {
		return appErr(CodeDPIStartFailed, dpi.ErrUnknownEngine, "engine", before.DPI.Engine)
	}

	// A strategy only acts on listed sites when a list is in force: always on
	// selective TUN (macOS), else with scope "blacklist". Add the sites that
	// need it, and put the exact original file back if nothing works.
	var restoreBlacklist func()
	if o.d.BlacklistPath != "" {
		switch {
		case o.d.DPIBlacklistOnly && len(blocked) > 0:
			restoreBlacklist = o.ensureAutotuneBlacklist(blocked)
		case o.d.DPIBlacklistOnly:
			restoreBlacklist = o.ensureAutotuneBlacklist(sites)
		case extra != "" && blacklistScope(before):
			restoreBlacklist = o.ensureAutotuneBlacklist([]string{extra})
		}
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
	start := func(p string) error {
		if o.d.DPI.Running() {
			o.stopDPI()
		}
		plan := o.planFor(before, engine)
		plan.Strategy, plan.Custom = p, ""
		err := o.startEngine(ctx, engine, plan)
		if err == nil {
			o.d.Sleep(dpiSettleDelay)
		}
		return err
	}

	steps, switched := tunable(e, before.Language), false
	best, bestFails, bestTLS, last := "", baseline, blocked, ""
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
		if err := start(p); err != nil {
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
					steps, i = tunable(g, before.Language), -1
					continue
				}
			}
			slog.Warn("dpi: autotune stopped", "engine", engine, "err", ae)
			giveUp()
			return ae // hash mismatch / AV: further presets will fail the same way
		}
		last = p
		fails, tlsFails := o.tuneFails(o.d.Prober.ProbeAll(ctx, sites))
		if err := ctx.Err(); err != nil {
			giveUp()
			return err
		}
		if len(fails) == 0 || len(fails) < len(bestFails) {
			best, bestFails, bestTLS = p, fails, tlsFails
		}
		if len(fails) == 0 {
			break
		}
	}
	if best == "" {
		giveUp()
		return appErr(CodeAutotuneNoPreset, nil)
	}
	if last != best {
		if err := start(best); err != nil {
			giveUp()
			return err
		}
	}

	s := o.d.Settings() // as it is now: the site list may have changed meanwhile
	s.DPI.Enabled, s.DPI.Engine = true, engine
	switch engine {
	case store.EngineZapret2:
		s.DPI.Zapret2.Strategy = best
	case store.EngineSpoofDPI:
		s.DPI.SpoofDPI.Strategy = best
	default:
		s.DPI.Preset = best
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
	states := o.Snapshot().Sites
	for i, x := range states {
		switch failed := slices.Contains(bestFails, x.Host); {
		case failed && (x.State == "ok" || x.State == "moved"):
			if slices.Contains(bestTLS, x.Host) {
				states[i] = SiteStatus{Host: x.Host, State: "bad"}
			} else {
				states[i] = SiteStatus{Host: x.Host, State: "down"}
			}
		case !failed && (x.State == "bad" || x.State == "blocked" || x.State == "off"):
			states[i] = o.siteStatus(x.Host, "ok")
		}
	}
	o.update(func(sn *Snapshot) {
		sn.DPI = DPIStatus{Enabled: true, Running: true, Engine: engine, Preset: best, TUN: tun, Routes: routes}
		sn.BlockedSites = without(bestTLS, extra)
		sn.Sites = states
	})
	o.clearReason(ReasonDPIFallback)
	if switched {
		o.log("dpi", CodeAutotuneEngineSwitched, "from", store.EngineZapret2, "to", engine, "preset", best)
	}
	o.log("ok", "AUTOTUNE_FOUND", "engine", engine, "preset", best)
	return nil
}

// tunable lists the strategies auto-tune may try when the app speaks lang.
func tunable(e dpi.Engine, lang string) []dpi.Strategy {
	return slices.DeleteFunc(slices.Clone(e.Strategies()), func(s dpi.Strategy) bool {
		m := regional.FindStringSubmatch(s.ID)
		return slices.Contains(skipTuning, s.ID) || (m != nil && m[1] != lang)
	})
}

// tuneFails lists the sites a strategy did not get through, plus the subset
// that failed specifically at TLS.
func (o *Orchestrator) tuneFails(rs []probe.Result) (fails, tls []string) {
	for _, r := range rs {
		if r.Stage == probe.StageTLS {
			tls = append(tls, r.Site)
		}
		failed := r.Stage == probe.StageTLS
		if o.d.StrictAutotuneTLS {
			failed = r.Stage != probe.StageOK && r.Stage != probe.StageHTTP
		}
		if failed {
			fails = append(fails, r.Site)
		}
	}
	return fails, tls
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
