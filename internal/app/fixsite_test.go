package app

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

const wanted = "wanted.example"

// fixHarness is connected with every site fine except what stage says.
func fixHarness(t *testing.T, dpiOn bool, stage func(h *harness) probe.Stage) *harness {
	h := newHarness(t)
	h.settings.DPI = store.DefaultSettings().DPI
	h.settings.DPI.Engine, h.settings.DPI.Enabled = store.EngineZapret2, dpiOn
	h.prober.stage = func(site string, _ int) probe.Stage {
		if site == wanted {
			return stage(h)
		}
		return probe.StageOK
	}
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	return h
}

func always(s probe.Stage) func(*harness) probe.Stage { return func(*harness) probe.Stage { return s } }

func siteState(h *harness, host string) SiteStatus {
	for _, s := range h.o.Snapshot().Sites {
		if s.Host == host {
			return s
		}
	}
	return SiteStatus{}
}

func (h *harness) strategy() string {
	h.dpi.mu.Lock()
	defer h.dpi.mu.Unlock()
	if h.dpi.running == "" || len(h.dpi.starts) == 0 {
		return ""
	}
	return h.dpi.starts[len(h.dpi.starts)-1].plan.Strategy
}

func TestFixSite_Fine(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	h.o.FixSite(context.Background(), wanted)
	require.Equal(t, SiteFix{Site: wanted, Step: FixCheck, Outcome: "fine"}, h.o.Snapshot().Fix)
	require.Equal(t, "ok", siteState(h, wanted).State)
	require.Contains(t, h.getSettings().ProbeSites, wanted, "it is watched from now on")
	h.o.FixSite(context.Background(), wanted)
	n := 0
	for _, s := range h.getSettings().ProbeSites {
		if s == wanted {
			n++
		}
	}
	require.Equal(t, 1, n)
}

func TestFixSite_Address(t *testing.T) {
	h := fixHarness(t, true, func(h *harness) probe.Stage {
		if h.eng.SiteAddr(wanted) == goodIP {
			return probe.StageOK
		}
		return probe.StageTCP // not only TLS: a dead address is worth replacing too
	})
	h.eng.alts = []netip.Addr{badIP, goodIP}
	h.prober.at = func(_ string, ip netip.Addr, _ int) probe.Stage {
		if ip == goodIP {
			return probe.StageOK
		}
		return probe.StageTCP
	}
	h.o.FixSite(context.Background(), wanted)
	require.Equal(t, "address", h.o.Snapshot().Fix.Outcome)
	require.Equal(t, SiteStatus{Host: wanted, State: "moved", Addr: goodIP.String()}, siteState(h, wanted))
}

func TestFixSite_Bypass(t *testing.T) {
	h := fixHarness(t, true, func(h *harness) probe.Stage {
		if h.strategy() == "z-disorder" {
			return probe.StageOK
		}
		return probe.StageTLS
	})
	h.o.FixSite(context.Background(), wanted)
	fix := h.o.Snapshot().Fix
	require.Equal(t, "bypass", fix.Outcome)
	require.Equal(t, FixBypass, fix.Step)
	require.Equal(t, "z-disorder", h.getSettings().DPI.Zapret2.Strategy)
	require.Contains(t, h.getSettings().ProbeSites, wanted, "tuning must not save an older site list")
	require.Equal(t, "ok", siteState(h, wanted).State)
}

func TestFixSite_WhatCannotBeFixed(t *testing.T) {
	for name, tc := range map[string]struct {
		dpiOn  bool
		custom bool
		ruled  bool
		stage  probe.Stage
		want   string
	}{
		"dead site":          {dpiOn: true, stage: probe.StageTCP, want: "down"},
		"unknown name":       {dpiOn: true, stage: probe.StageDNS, want: "down"},
		"TLS always fails":   {dpiOn: true, stage: probe.StageTLS, want: "blocked"},
		"bypass is off":      {stage: probe.StageTLS, want: "off"},
		"custom arguments":   {dpiOn: true, custom: true, stage: probe.StageTLS, want: "blocked"},
		"the user blocks it": {dpiOn: true, ruled: true, stage: probe.StageTCP, want: "rule"},
	} {
		t.Run(name, func(t *testing.T) {
			h := fixHarness(t, tc.dpiOn, always(tc.stage))
			if tc.custom {
				h.smu.Lock()
				h.settings.DPI.Zapret2.Strategy, h.settings.DPI.Zapret2.CustomArgs = "custom", "--lua-desync=pass"
				h.smu.Unlock()
			}
			if tc.ruled {
				h.eng.ruled = wanted
			}
			before := h.getSettings().DPI
			starts := len(h.dpi.starts)
			h.o.FixSite(context.Background(), wanted)
			require.Equal(t, tc.want, h.o.Snapshot().Fix.Outcome)
			require.Equal(t, tc.want, siteState(h, wanted).State)
			require.Equal(t, before, h.getSettings().DPI, "the user's DPI settings stay")
			if tc.custom || !tc.dpiOn {
				require.Len(t, h.dpi.starts, starts, "no strategy is tried")
			}
		})
	}
}

func TestFixSite_DisconnectAndCancelClearIt(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	h.o.FixSite(ctx, wanted)
	require.Equal(t, SiteFix{}, h.o.Snapshot().Fix)
	h.o.FixSite(context.Background(), wanted)
	require.NoError(t, h.o.Disconnect(context.Background()))
	require.Equal(t, SiteFix{}, h.o.Snapshot().Fix)
	require.Empty(t, h.o.Snapshot().Sites)
}

func TestFixSite_BlacklistScopeAddsTheSite(t *testing.T) {
	for _, works := range []bool{true, false} {
		h := fixHarness(t, true, func(h *harness) probe.Stage {
			if works && h.strategy() == "z-disorder" {
				return probe.StageOK
			}
			return probe.StageTLS
		})
		list := filepath.Join(t.TempDir(), "blacklist.txt")
		require.NoError(t, os.WriteFile(list, []byte("other.example\n"), 0o644))
		h.o.d.BlacklistPath = list
		h.smu.Lock()
		h.settings.DPI.Scope = string(dpi.ScopeBlacklist)
		h.smu.Unlock()
		h.o.FixSite(context.Background(), wanted)
		b, err := os.ReadFile(list)
		require.NoError(t, err)
		if works {
			require.Equal(t, "other.example\n"+wanted+"\n", string(b))
		} else {
			require.Equal(t, "other.example\n", string(b), "nothing worked: as it was")
		}
	}
}

func TestSites_StatesFromTheRegularCheck(t *testing.T) {
	h := newHarness(t)
	h.settings.ProbeSites = []string{"ok.example", "tls.example", "dead.example", "flaky.example"}
	h.prober.stage = func(site string, call int) probe.Stage {
		switch site {
		case "tls.example":
			return probe.StageTLS
		case "dead.example":
			return probe.StageTCP
		case "flaky.example":
			if call == 1 {
				return probe.StageTLS
			}
		}
		return probe.StageOK
	}
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	require.Equal(t, []SiteStatus{{Host: "ok.example", State: "ok"}, {Host: "tls.example", State: "bad"},
		{Host: "dead.example", State: "down"}, {Host: "flaky.example", State: "ok"}}, h.o.Snapshot().Sites)
}

func TestRemoveSite(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	h.o.FixSite(context.Background(), wanted)
	h.eng.SetSiteAddr(wanted, goodIP)
	require.NoError(t, h.o.RemoveSite(wanted))
	require.NotContains(t, h.getSettings().ProbeSites, wanted)
	require.False(t, h.eng.SiteAddr(wanted).IsValid())
	require.Equal(t, SiteStatus{}, siteState(h, wanted))
}

func TestCleanSite(t *testing.T) {
	for in, want := range map[string]string{
		"Discord.com": "discord.com", " a.b-c.example. ": "a.b-c.example", "xn--bcher-kva.example": "xn--bcher-kva.example",
		"": "", "localhost": "", "1.2.3.4": "", "a..b": "", "-a.com": "", "a b.com": "", "https://a.com": "", "a.com/x": "", "a_b.com": "",
	} {
		require.Equal(t, want, cleanSite(in), in)
	}
}

func TestAutotune_KeepsTheBestDespiteADeadSite(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	h.prober.set(func(site string, _ int) probe.Stage {
		if site == "x.com" || (site == "discord.com" && h.strategy() != "z-disorder") {
			return probe.StageTLS // x.com never works
		}
		return probe.StageOK
	}, nil)
	h.o.update(func(s *Snapshot) { s.BlockedSites = []string{"discord.com", "x.com"} })
	var tried []string
	require.NoError(t, h.o.Autotune(context.Background(), func(_, p string, _, n int) {
		tried = append(tried, p)
		require.Equal(t, 3, n)
	}))
	require.Equal(t, []string{"z-split", "z-disorder", "z-fake"}, tried, "z-fake-ttl breaks sites that work")
	require.Equal(t, "z-disorder", h.strategy(), "the best one runs at the end")
	require.Equal(t, "z-disorder", h.getSettings().DPI.Zapret2.Strategy)
	require.Equal(t, []string{"x.com"}, h.o.Snapshot().BlockedSites)
}

func TestAutotune_RegionalStrategyOnlyInItsLanguage(t *testing.T) {
	for lang, want := range map[string][]string{
		"ru": {"z-split", "z-disorder", "z-fake"},
		"tr": {"z-split", "z-disorder", "z-tr-1"}, // z-tr-1 opens it: z-fake is not needed
	} {
		h := fixHarness(t, true, always(probe.StageOK))
		h.setSettings(func(s *store.Settings) { s.Language = lang })
		h.prober.set(func(site string, _ int) probe.Stage {
			if site == "discord.com" && h.strategy() != "z-tr-1" {
				return probe.StageTLS
			}
			return probe.StageOK
		}, nil)
		h.o.update(func(s *Snapshot) { s.BlockedSites = []string{"discord.com"} })
		var tried []string
		_ = h.o.Autotune(context.Background(), func(_, p string, _, _ int) { tried = append(tried, p) })
		require.Equal(t, want, tried, lang)
	}
}

func TestAutotune_NothingBetterKeepsTheOldStrategy(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	h.prober.set(func(site string, _ int) probe.Stage {
		if site == "x.com" {
			return probe.StageTLS
		}
		return probe.StageOK
	}, nil)
	h.o.update(func(s *Snapshot) { s.BlockedSites = []string{"x.com"} })
	old := h.getSettings().DPI
	require.Equal(t, CodeAutotuneNoPreset, h.o.Autotune(context.Background(), nil).(*AppError).Code)
	require.Equal(t, old, h.getSettings().DPI)
	require.Equal(t, old.Zapret2.Strategy, h.strategy())
}

func TestService_FixSite(t *testing.T) {
	h := fixHarness(t, true, always(probe.StageOK))
	s := &Service{o: h.o}
	require.Equal(t, CodeLookupBadName, s.FixSite("not a site").(*AppError).Code)
	require.NoError(t, s.FixSite("Wanted.Example"))
	require.Eventually(t, func() bool { return h.o.Snapshot().Fix.Outcome == "fine" }, time.Second, 5*time.Millisecond)
	require.Equal(t, wanted, h.o.Snapshot().Fix.Site)
	require.Eventually(t, func() bool { s.CancelFix(); return h.o.Snapshot().Fix == SiteFix{} }, time.Second, 5*time.Millisecond)
	require.NoError(t, h.o.Disconnect(context.Background()))
	require.Equal(t, CodeNotConnected, s.FixSite(wanted).(*AppError).Code)
}

func TestSaveSettings_TurkishAddsRobloxOnce(t *testing.T) {
	s := newSvc(t)
	st := store.DefaultSettings()
	require.NoError(t, s.box.Save(st))
	setLang := func(l string) []string {
		n := s.svc.GetSettings()
		n.Language = l
		require.NoError(t, s.svc.SaveSettings(n))
		return s.svc.GetSettings().ProbeSites
	}
	with := append(store.DefaultSettings().ProbeSites, "roblox.com")
	require.Equal(t, with, setLang("tr"))
	require.Equal(t, with, setLang("tr"), "not added twice")
	require.Equal(t, with, setLang("en"), "kept: the user may want it")

	st.Language, st.ProbeSites = "en", []string{"youtube.com"}
	require.NoError(t, s.box.Save(st))
	require.Equal(t, []string{"youtube.com"}, setLang("tr"), "an edited list stays")
}
