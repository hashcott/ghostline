package app

import (
	"context"
	"net/netip"
	"regexp"
	"slices"
	"strings"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/store"
)

// SiteStatus is what the last check found for one of the user's sites.
type SiteStatus struct {
	Host string `json:"host"`
	// State: "ok", "moved" (opens at Addr instead of the resolved address),
	// "bad" (fails at TLS), "down", or what FixSite ended with: "blocked",
	// "off", "rule".
	State string `json:"state"`
	Addr  string `json:"addr,omitempty"`
}

// Steps of FixSite.
const (
	FixCheck   = 1 // does it open?
	FixAddress = 2 // try its other addresses
	FixBypass  = 3 // try DPI strategies
)

// SiteFix is the progress of FixSite, or how it ended. Site is "" when none
// ran since connecting or the user closed the result.
type SiteFix struct {
	Site  string `json:"site"`
	Step  int    `json:"step"`
	Index int    `json:"index,omitempty"` // strategy being tried in FixBypass
	Total int    `json:"total,omitempty"`
	// Outcome is "" while running, then "fine", "address", "bypass", "down",
	// "blocked", "off" (DPI bypass is off) or "rule" (a user rule blocks it).
	Outcome string `json:"outcome"`
}

var siteLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// cleanSite returns the domain name in text, lowercase, or "".
func cleanSite(text string) string {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(text)), ".")
	if len(host) > 253 || !strings.Contains(host, ".") {
		return ""
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return ""
	}
	for _, l := range strings.Split(host, ".") {
		if !siteLabel.MatchString(l) {
			return ""
		}
	}
	return host
}

// FixSite finds out why host does not open and does what it can: another
// address, then another DPI strategy. host joins the user's sites. Progress
// and outcome are in the snapshot; a cancelled run leaves nothing there.
func (o *Orchestrator) FixSite(ctx context.Context, host string) {
	ctx, cancel := o.background(ctx)
	defer cancel()
	fix := SiteFix{Site: host}
	show := func(step int) {
		fix.Step = step
		o.setFix(ctx, fix)
	}
	show(FixCheck)
	o.probing.Lock()
	defer o.probing.Unlock()
	outcome := o.fixSite(ctx, host, show, func(i, n int) {
		fix.Index, fix.Total = i, n
		show(FixBypass)
	})
	if ctx.Err() != nil {
		o.ClearFix()
		return
	}
	if st := o.d.Settings(); !slices.Contains(st.ProbeSites, host) {
		st.ProbeSites = append(slices.Clone(st.ProbeSites), host)
		if err := o.d.SaveSettings(st); err != nil {
			o.logErr("dpi", CodeInternal, err)
		}
	}
	state := outcome
	switch outcome {
	case "fine", "address", "bypass":
		state = "ok"
	}
	o.setSite(o.siteStatus(host, state))
	fix.Outcome, fix.Index, fix.Total = outcome, 0, 0
	o.setFix(ctx, fix)
	o.log("dpi", "SITE_FIX", "outcome", outcome) // the name stays out of the log
}

func (o *Orchestrator) fixSite(ctx context.Context, host string, show func(step int), tuning func(i, n int)) string {
	stage := o.siteStage(ctx, host)
	switch {
	case stage == probe.StageOK:
		return "fine"
	case o.d.Engine.Blocks(host):
		return "rule"
	}
	show(FixAddress)
	if ip := o.workingAddr(ctx, host); ip.IsValid() && ctx.Err() == nil {
		o.d.Engine.SetSiteAddr(host, ip)
		warnIgnored("dns flush", o.d.DNS.Flush())
		return "address"
	}
	if stage != probe.StageTLS {
		return "down"
	}
	s := o.d.Settings()
	switch {
	case !s.DPI.Enabled:
		return "off"
	case o.dpiStrategy(s) == "custom": // the user's own arguments are not replaced
		return "blocked"
	}
	show(FixBypass)
	err := o.tune(ctx, host, func(_, _ string, i, n int) { tuning(i, n) })
	if err == nil && o.siteStage(ctx, host) == probe.StageOK {
		return "bypass"
	}
	return "blocked"
}

// dpiStrategy is the chosen strategy of the effective engine.
func (o *Orchestrator) dpiStrategy(s store.Settings) string {
	switch o.effectiveDPIEngine(s) {
	case store.EngineZapret2:
		return s.DPI.Zapret2.Strategy
	case store.EngineSpoofDPI:
		return s.DPI.SpoofDPI.Strategy
	default:
		return s.DPI.Preset
	}
}

// siteStage probes host until an attempt passes and returns the last stage.
func (o *Orchestrator) siteStage(ctx context.Context, host string) probe.Stage {
	stage := probe.StageDNS
	for range probeAttempts {
		for _, r := range o.d.Prober.ProbeAll(ctx, []string{host}) {
			stage = r.Stage
		}
		if stage == probe.StageOK || ctx.Err() != nil {
			break
		}
	}
	return stage
}

// siteStatus is state for host; a site that opens at a replacement is "moved".
func (o *Orchestrator) siteStatus(host, state string) SiteStatus {
	if ip := o.d.Engine.SiteAddr(host); state == "ok" && ip.IsValid() {
		return SiteStatus{Host: host, State: "moved", Addr: ip.String()}
	}
	return SiteStatus{Host: host, State: state}
}

// siteStates sums up the rounds of a regular check.
func (o *Orchestrator) siteStates(rounds [][]probe.Result, fixed map[string]bool) []SiteStatus {
	out := make([]SiteStatus, 0, len(rounds[0]))
	for i, r := range rounds[0] {
		state := "down"
		tls := 0
		for _, round := range rounds {
			switch {
			case round[i].Stage == probe.StageOK || fixed[r.Site]:
				state = "ok"
			case round[i].Stage == probe.StageTLS:
				tls++
			}
		}
		if state != "ok" && o.d.Engine.Blocks(r.Site) {
			state = "rule"
		}
		if state == "down" && tls == len(rounds) {
			state = "bad"
		}
		out = append(out, o.siteStatus(r.Site, state))
	}
	return out
}

func (o *Orchestrator) setSite(st SiteStatus) {
	o.update(func(s *Snapshot) {
		if s.Status != StatusProtected && s.Status != StatusDegraded {
			return
		}
		sites := slices.Clone(s.Sites)
		if i := slices.IndexFunc(sites, func(x SiteStatus) bool { return x.Host == st.Host }); i >= 0 {
			sites[i] = st
		} else {
			sites = append(sites, st)
		}
		s.Sites = sites
		if st.State == "ok" || st.State == "moved" {
			s.BlockedSites = without(s.BlockedSites, st.Host)
		}
	})
}

// setFix shows f unless ctx was cancelled or protection ended.
func (o *Orchestrator) setFix(ctx context.Context, f SiteFix) {
	o.update(func(s *Snapshot) {
		if ctx.Err() == nil && (s.Status == StatusProtected || s.Status == StatusDegraded) {
			s.Fix = f
		}
	})
}

// ClearFix forgets the shown fix.
func (o *Orchestrator) ClearFix() { o.update(func(s *Snapshot) { s.Fix = SiteFix{} }) }

// RemoveSite stops watching host and drops its replacement address.
func (o *Orchestrator) RemoveSite(host string) error {
	st := o.d.Settings()
	st.ProbeSites = without(st.ProbeSites, host)
	if err := o.d.SaveSettings(st); err != nil {
		return err
	}
	if o.d.Engine.SiteAddr(host).IsValid() {
		o.d.Engine.SetSiteAddr(host, netip.Addr{})
		warnIgnored("dns flush", o.d.DNS.Flush())
	}
	o.update(func(s *Snapshot) {
		s.Sites = slices.DeleteFunc(slices.Clone(s.Sites), func(x SiteStatus) bool { return x.Host == host })
		s.BlockedSites = without(s.BlockedSites, host)
	})
	return nil
}

// without returns a copy of list with no s.
func without(list []string, s string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(x string) bool { return x == s })
}

// FixSite starts fixing host in the background; see Orchestrator.FixSite.
func (s *Service) FixSite(host string) error {
	site := cleanSite(host)
	if site == "" {
		return appErr(CodeLookupBadName, nil)
	}
	if !s.o.connected() {
		return appErr(CodeNotConnected, nil)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fixCancel != nil {
		return appErr(CodeToolBusy, nil)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.fixCancel = cancel
	go func() {
		defer func() {
			s.mu.Lock()
			s.fixCancel = nil
			s.mu.Unlock()
			cancel()
		}()
		s.o.FixSite(ctx, site)
	}()
	return nil
}

// CancelFix stops FixSite, or closes its result.
func (s *Service) CancelFix() {
	s.mu.Lock()
	c := s.fixCancel
	s.mu.Unlock()
	if c != nil {
		c()
	}
	s.o.ClearFix()
}

// RemoveSite takes host off the user's sites.
func (s *Service) RemoveSite(host string) error { return s.o.RemoveSite(host) }

// RecheckSites runs the regular check of the user's sites now and returns
// when it is done.
func (s *Service) RecheckSites() error {
	if !s.o.connected() {
		return appErr(CodeNotConnected, nil)
	}
	s.o.probeBlocked(context.Background())
	return nil
}

// blacklistScope reports whether s bypasses DPI for listed sites only.
func blacklistScope(s store.Settings) bool { return s.DPI.Scope == string(dpi.ScopeBlacklist) }
