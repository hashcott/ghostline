package app

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/probe"
	"github.com/stretchr/testify/require"
)

// hung is one of the default test sites.
const hung = "discord.com"

var badIP, goodIP = netip.MustParseAddr("8.8.8.1"), netip.MustParseAddr("8.8.8.2")

// hungHarness has hung hang at TLS unless the engine answers an address in ok.
func hungHarness(t *testing.T, ok func(netip.Addr) bool) *harness {
	h := newHarness(t)
	h.prober.at = func(_ string, ip netip.Addr, _ int) probe.Stage {
		if ok(ip) {
			return probe.StageOK
		}
		return probe.StageTLS
	}
	h.prober.stage = func(site string, _ int) probe.Stage {
		if site == hung && !ok(h.eng.SiteAddr(hung)) {
			return probe.StageTLS
		}
		return probe.StageOK
	}
	h.eng.alts = []netip.Addr{badIP, goodIP}
	return h
}

func timesLogged(h *harness, code string) (n int) {
	for _, e := range h.sink.events() {
		if e.Code == code {
			n++
		}
	}
	return n
}

func waitProbed(t *testing.T, h *harness) {
	t.Helper()
	require.Eventually(t, func() bool { return h.o.Snapshot().Probed }, 2*time.Second, 5*time.Millisecond)
}

func TestSiteAddr_HangingSiteMovesToAWorkingAddress(t *testing.T) {
	h := hungHarness(t, func(ip netip.Addr) bool { return ip == goodIP })
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	require.Equal(t, goodIP, h.eng.SiteAddr(hung))
	require.Empty(t, h.o.Snapshot().BlockedSites)
	require.Equal(t, 1, timesLogged(h, "SITES_REROUTED"))
	require.Zero(t, timesLogged(h, "SITES_BLOCKED"))
	require.Contains(t, h.r.list(), "dns.flush", "the system must not keep the old answer")
}

func TestSiteAddr_NoWorkingAddressIsStillBlocked(t *testing.T) {
	h := hungHarness(t, func(netip.Addr) bool { return false })
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	require.False(t, h.eng.SiteAddr(hung).IsValid())
	require.Equal(t, []string{hung}, h.o.Snapshot().BlockedSites)
	require.Zero(t, timesLogged(h, "SITES_REROUTED"))
}

func TestSiteAddr_AnAddressMustPassTwice(t *testing.T) {
	h := hungHarness(t, func(netip.Addr) bool { return false })
	h.prober.at = func(_ string, _ netip.Addr, call int) probe.Stage {
		if call == 1 {
			return probe.StageOK
		}
		return probe.StageTLS
	}
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	require.False(t, h.eng.SiteAddr(hung).IsValid())
}

// A replacement that stops working, at whatever stage, is replaced or dropped.
func TestSiteAddr_RecheckReplacesOrDropsADeadAddress(t *testing.T) {
	h := newHarness(t)
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	h.eng.SetSiteAddr(hung, badIP)
	working := goodIP
	h.prober.set(func(site string, _ int) probe.Stage {
		if site == hung && h.eng.SiteAddr(hung) == badIP {
			return probe.StageTCP
		}
		return probe.StageOK
	}, func(_ string, ip netip.Addr, _ int) probe.Stage {
		if ip == working {
			return probe.StageOK
		}
		return probe.StageTCP
	})
	h.eng.alts = []netip.Addr{badIP, goodIP}
	h.o.probeBlocked(context.Background())
	require.Equal(t, goodIP, h.eng.SiteAddr(hung))

	h.eng.SetSiteAddr(hung, badIP)
	working = netip.Addr{}
	h.o.probeBlocked(context.Background())
	require.False(t, h.eng.SiteAddr(hung).IsValid())
	require.Empty(t, h.o.Snapshot().BlockedSites, "a TCP failure is not DPI")
}

func TestSiteAddr_NothingChangesAfterDisconnect(t *testing.T) {
	h := hungHarness(t, func(ip netip.Addr) bool { return ip == goodIP })
	h.o.probeBlocked(context.Background())
	require.False(t, h.eng.SiteAddr(hung).IsValid())
	require.Zero(t, timesLogged(h, "SITES_REROUTED"))
	require.Zero(t, timesLogged(h, "SITES_BLOCKED"))
}

func TestSiteAddr_RecheckedEveryFiveMinutes(t *testing.T) {
	h := newHarness(t)
	ticks := make(chan time.Time)
	h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
	require.NoError(t, h.o.Connect(context.Background()))
	waitProbed(t, h)
	n := h.prober.count()
	at := time.Unix(1000, 0)
	for range 9 {
		at = at.Add(healthInterval)
		ticks <- at
	}
	require.Never(t, func() bool { return h.prober.count() > n }, 50*time.Millisecond, 5*time.Millisecond)
	ticks <- at.Add(healthInterval)
	require.Eventually(t, func() bool { return h.prober.count() == n+probeAttempts }, time.Second, 5*time.Millisecond)
	require.NoError(t, h.o.Disconnect(context.Background()))
}

// A DNS server that filters a site, or fails, must not decide for the others.
func TestSiteAddr_NameOneServerDoesNotResolve(t *testing.T) {
	lost := func(t *testing.T) *harness {
		h := hungHarness(t, func(ip netip.Addr) bool { return ip == goodIP })
		h.prober.stage = func(site string, _ int) probe.Stage {
			if site == hung && h.eng.SiteAddr(hung) != goodIP {
				return probe.StageDNS
			}
			return probe.StageOK
		}
		return h
	}
	t.Run("the regular check asks the others", func(t *testing.T) {
		h := lost(t)
		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)
		require.Equal(t, goodIP, h.eng.SiteAddr(hung))
		require.Equal(t, SiteStatus{Host: hung, State: "moved", Addr: goodIP.String()}, siteState(h, hung))
	})
	t.Run("so does fixing it", func(t *testing.T) {
		h := lost(t)
		h.eng.alts = nil
		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)
		require.Equal(t, "down", siteState(h, hung).State, "no server knows it")
		h.eng.alts = []netip.Addr{goodIP}
		h.o.FixSite(context.Background(), hung)
		require.Equal(t, "address", h.o.Snapshot().Fix.Outcome)
		require.Equal(t, goodIP, h.eng.SiteAddr(hung))
	})
	t.Run("a site the user blocks is left alone", func(t *testing.T) {
		h := lost(t)
		h.eng.ruled = hung
		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)
		require.False(t, h.eng.SiteAddr(hung).IsValid())
		require.Equal(t, "rule", siteState(h, hung).State)
		require.Zero(t, timesLogged(h, "SITES_REROUTED"))
	})
}
