package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/probe"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

func macOSHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.dpi.missing = map[string]bool{
		store.EngineGoodbyeDPI: true,
		store.EngineZapret2:    true,
	}
	h.o.d.Platform = "darwin"
	h.o.d.DefaultDPIEngine = store.EngineSpoofDPI
	h.o.d.DPIBlacklistOnly = true
	h.o.d.StrictAutotuneTLS = true
	h.o.d.BlacklistPath = filepath.Join(t.TempDir(), "dpi-blacklist.txt")
	h.setSettings(func(s *store.Settings) {
		s.DPI.Engine = store.EngineSpoofDPI
		s.DPI.SpoofDPI.Strategy = "s-split"
		s.DPI.Scope = "all"
		s.ProbeSites = []string{"youtube.com", "discord.com", "x.com", "store.steampowered.com"}
	})
	return h
}

func TestStartDPI_UsesPlatformDefaultEngine(t *testing.T) {
	// macOS: settings naming zapret2 or goodbyedpi start spoofdpi without failing.
	for _, saved := range []string{store.EngineZapret2, store.EngineGoodbyeDPI} {
		h := macOSHarness(t)
		h.setSettings(func(s *store.Settings) { s.DPI.Engine = saved })
		require.NoError(t, h.o.Connect(context.Background()))
		require.NoError(t, h.o.SetDPIEnabled(context.Background(), true))
		require.Equal(t, store.EngineSpoofDPI, h.dpi.lastStart().engine)
		require.Equal(t, "s-split", h.dpi.lastStart().plan.Strategy)
		require.True(t, h.o.Snapshot().DPI.Running)
	}

	// Windows/Linux (DefaultDPIEngine == ""): missing goodbyedpi still falls back to zapret2.
	h := newHarness(t)
	h.dpi.missing = map[string]bool{store.EngineGoodbyeDPI: true}
	h.setSettings(func(s *store.Settings) { s.DPI.Engine = store.EngineGoodbyeDPI })
	require.NoError(t, h.o.Connect(context.Background()))
	require.NoError(t, h.o.SetDPIEnabled(context.Background(), true))
	require.Equal(t, store.EngineZapret2, h.dpi.lastStart().engine)

	// Linux (goodbyedpi not registered): zapret2 AV/hash failure does NOT attempt goodbyedpi fallback.
	h2 := newHarness(t)
	h2.dpi.missing = map[string]bool{store.EngineGoodbyeDPI: true}
	h2.dpi.failOn = map[string]error{store.EngineZapret2: dpi.ErrBlockedByAV}
	h2.setSettings(func(s *store.Settings) { s.DPI.Engine = store.EngineZapret2 })
	require.NoError(t, h2.o.Connect(context.Background()))
	err := h2.o.SetDPIEnabled(context.Background(), true)
	requireCode(t, err, CodeDPIBlockedByAV)
	require.Len(t, h2.dpi.starts, 1)
}

func TestStartDPI_BlacklistOnlyIgnoresScopeWithoutMutatingSettings(t *testing.T) {
	h := macOSHarness(t)
	h.setSettings(func(s *store.Settings) { s.DPI.Scope = "all" })
	require.NoError(t, h.o.Connect(context.Background()))
	require.NoError(t, h.o.SetDPIEnabled(context.Background(), true))

	st := h.dpi.lastStart()
	require.Equal(t, store.EngineSpoofDPI, st.engine)
	require.Equal(t, dpi.ScopeBlacklist, st.plan.Scope)
	require.Equal(t, h.o.d.BlacklistPath, st.plan.Blacklist)
	require.Equal(t, "all", h.getSettings().DPI.Scope, "settings scope must not be mutated")
}

func TestStartDPI_MapsVPNActiveAndRouteFailed(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code string
	}{
		{"vpn active", dpi.ErrVPNActive, CodeDPIVPNActive},
		{"route failed", dpi.ErrRouteFailed, CodeDPIRouteFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := macOSHarness(t)
			h.dpi.failOn = map[string]error{store.EngineSpoofDPI: tc.err}
			require.NoError(t, h.o.Connect(context.Background()))

			err := h.o.SetDPIEnabled(context.Background(), true)
			requireCode(t, err, tc.code)

			sn := h.o.Snapshot()
			require.Equal(t, StatusProtected, sn.Status, "DNS must remain protected")
			require.False(t, sn.DPI.Running)
			require.NotNil(t, sn.DPI.Error)
			require.Equal(t, tc.code, sn.DPI.Error.Code)
		})
	}
}

func TestAutotune_StrictTLSRejectsDNSAndTCPFailures(t *testing.T) {
	h := macOSHarness(t)
	require.NoError(t, h.o.Connect(context.Background()))

	h.prober.setStage(func(site string, _ int) probe.Stage {
		if !h.dpi.Running() {
			return probe.StageTLS
		}
		switch h.dpi.lastStart().plan.Strategy {
		case "s-split":
			return probe.StageDNS
		case "s-disorder":
			return probe.StageTCP
		case "s-fake":
			if site == "youtube.com" {
				return probe.StageHTTP
			}
			return probe.StageOK
		default:
			return probe.StageTLS
		}
	})

	var tried []string
	err := h.o.Autotune(context.Background(), func(engine, preset string, _, _ int) {
		tried = append(tried, engine+":"+preset)
	})
	require.NoError(t, err)
	require.Equal(t, []string{"spoofdpi:s-split", "spoofdpi:s-disorder", "spoofdpi:s-fake"}, tried)

	s := h.getSettings()
	require.True(t, s.DPI.Enabled)
	require.Equal(t, store.EngineSpoofDPI, s.DPI.Engine)
	require.Equal(t, "s-fake", s.DPI.SpoofDPI.Strategy)
	require.Equal(t, "s-fake", h.o.Snapshot().DPI.Preset)
}

func TestAutotune_AddsGroupAndRestoresBlacklistOnFailureOrCancel(t *testing.T) {
	t.Run("failure restores exact prior blacklist", func(t *testing.T) {
		h := macOSHarness(t)
		prior := "youtube.com\n# keep comment\n"
		require.NoError(t, os.WriteFile(h.o.d.BlacklistPath, []byte(prior), 0o644))

		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == "store.steampowered.com" {
				return probe.StageTLS
			}
			return probe.StageOK
		})
		require.NoError(t, h.o.Connect(context.Background()))
		require.Eventually(t, func() bool {
			return len(h.o.Snapshot().BlockedSites) == 1 && h.o.Snapshot().BlockedSites[0] == "store.steampowered.com"
		}, time.Second, 5*time.Millisecond)

		var sawSteamDuringProbe bool
		h.prober.setStage(func(site string, _ int) probe.Stage {
			b, _ := os.ReadFile(h.o.d.BlacklistPath)
			if strings.Contains(string(b), "steampowered.com") && strings.Contains(string(b), "steamcommunity.com") {
				sawSteamDuringProbe = true
			}
			return probe.StageTLS
		})

		err := h.o.Autotune(context.Background(), nil)
		requireCode(t, err, CodeAutotuneNoPreset)
		require.True(t, sawSteamDuringProbe, "steam group domains must be temporarily added before probing")

		after, err := os.ReadFile(h.o.d.BlacklistPath)
		require.NoError(t, err)
		require.Equal(t, prior, string(after), "blacklist must be restored to exact prior content on failure")
	})

	t.Run("cancel restores exact prior blacklist", func(t *testing.T) {
		h := macOSHarness(t)
		prior := "discord.com"
		require.NoError(t, os.WriteFile(h.o.d.BlacklistPath, []byte(prior), 0o644))
		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == "store.steampowered.com" {
				return probe.StageTLS
			}
			return probe.StageOK
		})
		require.NoError(t, h.o.Connect(context.Background()))
		require.Eventually(t, func() bool {
			return len(h.o.Snapshot().BlockedSites) == 1
		}, time.Second, 5*time.Millisecond)

		ctx, cancel := context.WithCancel(context.Background())
		h.prober.setStage(func(site string, _ int) probe.Stage {
			cancel()
			return probe.StageTLS
		})

		require.Error(t, h.o.Autotune(ctx, nil))
		after, err := os.ReadFile(h.o.d.BlacklistPath)
		require.NoError(t, err)
		require.Equal(t, prior, string(after), "blacklist must be restored to exact prior content on cancel")
	})

	t.Run("success keeps added group domains", func(t *testing.T) {
		h := macOSHarness(t)
		prior := "youtube.com\n"
		require.NoError(t, os.WriteFile(h.o.d.BlacklistPath, []byte(prior), 0o644))
		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == "store.steampowered.com" {
				return probe.StageTLS
			}
			return probe.StageOK
		})
		require.NoError(t, h.o.Connect(context.Background()))
		require.Eventually(t, func() bool {
			return len(h.o.Snapshot().BlockedSites) == 1
		}, time.Second, 5*time.Millisecond)

		h.prober.setStage(func(site string, _ int) probe.Stage {
			if h.dpi.Running() && h.dpi.lastStart().plan.Strategy == "s-disorder" {
				return probe.StageOK
			}
			return probe.StageTLS
		})

		require.NoError(t, h.o.Autotune(context.Background(), nil))
		after, err := os.ReadFile(h.o.d.BlacklistPath)
		require.NoError(t, err)
		txt := string(after)
		require.Contains(t, txt, "youtube.com")
		require.Contains(t, txt, "steampowered.com")
		require.Contains(t, txt, "steamcommunity.com")
		require.Contains(t, txt, "s.team")
	})
}

func TestDPI_NetworkChangeAndVPNLifecycle(t *testing.T) {
	h := macOSHarness(t)
	var mu sync.Mutex
	curIface, curGW, curVPN := "en0", "192.168.1.1", false
	h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
		mu.Lock()
		defer mu.Unlock()
		return curIface, curGW, curVPN, nil
	}
	h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })
	require.NoError(t, h.o.Connect(context.Background()))
	require.True(t, h.dpi.Running())
	require.Len(t, h.dpi.starts, 1)

	// 1. Default interface/gw unchanged -> DPI.Start NOT called again.
	h.o.OnNetworkChange(context.Background())
	require.Len(t, h.dpi.starts, 1)

	// 2. Default gw changed -> DPI restarts.
	mu.Lock()
	curGW = "10.0.0.1"
	mu.Unlock()
	h.o.OnNetworkChange(context.Background())
	require.Len(t, h.dpi.starts, 2)
	require.True(t, h.dpi.Running())

	// 2b. Default interface changed -> DPI restarts.
	mu.Lock()
	curIface = "en1"
	mu.Unlock()
	h.o.OnNetworkChange(context.Background())
	require.Len(t, h.dpi.starts, 3)
	require.True(t, h.dpi.Running())

	// 3. VPN takes default route mid-session -> DPI stops, DPI.Error == CodeDPIVPNActive, status stays protected.
	mu.Lock()
	curIface, curGW, curVPN = "utun4", "", true
	mu.Unlock()
	h.o.OnNetworkChange(context.Background())
	require.False(t, h.dpi.Running())
	sn := h.o.Snapshot()
	require.Equal(t, StatusProtected, sn.Status)
	require.NotNil(t, sn.DPI.Error)
	require.Equal(t, CodeDPIVPNActive, sn.DPI.Error.Code)

	// 4. VPN disconnects -> DPI starts automatically and DPI.Error clears.
	mu.Lock()
	curIface, curGW, curVPN = "en0", "192.168.1.1", false
	mu.Unlock()
	h.o.OnNetworkChange(context.Background())
	require.True(t, h.dpi.Running())
	require.Len(t, h.dpi.starts, 4)
	sn = h.o.Snapshot()
	require.Equal(t, StatusProtected, sn.Status)
	require.True(t, sn.DPI.Running)
	require.Nil(t, sn.DPI.Error)
}

func TestDPI_ResumeRestartsSelectiveTUN(t *testing.T) {
	h := macOSHarness(t)
	h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })
	require.NoError(t, h.o.Connect(context.Background()))
	require.True(t, h.dpi.Running())
	require.Len(t, h.dpi.starts, 1)

	h.o.OnResume(context.Background())
	require.Len(t, h.dpi.starts, 2)
	require.True(t, h.dpi.Running())
}

func TestDPI_CrashRestartLimit3In10Min(t *testing.T) {
	sh := newSvc(t)
	sh.dpi.missing = map[string]bool{
		store.EngineGoodbyeDPI: true,
		store.EngineZapret2:    true,
	}
	sh.o.d.Platform = "darwin"
	sh.o.d.DefaultDPIEngine = store.EngineSpoofDPI
	sh.o.d.DPIBlacklistOnly = true
	sh.o.d.BlacklistPath = sh.paths.DPIBlacklist

	var ckMu sync.Mutex
	curTime := time.Unix(1000, 0)
	advance := func(d time.Duration) time.Time {
		ckMu.Lock()
		defer ckMu.Unlock()
		curTime = curTime.Add(d)
		return curTime
	}
	sh.o.d.Now = func() time.Time {
		ckMu.Lock()
		defer ckMu.Unlock()
		return curTime
	}
	ticks := make(chan time.Time)
	sh.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }

	st := sh.box.Get()
	st.DPI.Enabled = true
	st.DPI.Engine = store.EngineSpoofDPI
	st.DPI.SpoofDPI.Strategy = "s-split"
	require.NoError(t, sh.box.Save(st))

	require.NoError(t, sh.o.Connect(context.Background()))
	require.True(t, sh.dpi.Running())
	require.Len(t, sh.dpi.starts, 1)

	// 3 crashes within 10 minutes -> restarted each time.
	for i := 1; i <= 3; i++ {
		sh.dpi.setRunning("")
		ticks <- advance(2 * time.Minute)
		wantStarts := 1 + i
		require.Eventually(t, func() bool {
			sh.dpi.mu.Lock()
			defer sh.dpi.mu.Unlock()
			return len(sh.dpi.starts) == wantStarts && sh.dpi.running == store.EngineSpoofDPI
		}, time.Second, 5*time.Millisecond, "crash %d should restart", i)
	}

	// 4th crash within 10 minutes -> stops retrying, sets CodeDPICrashed, keeps s.DPI.Enabled == true.
	sh.dpi.setRunning("")
	ticks <- advance(2 * time.Minute)
	require.Eventually(t, func() bool {
		sn := sh.o.Snapshot()
		return sn.DPI.Error != nil && sn.DPI.Error.Code == CodeDPICrashed
	}, time.Second, 5*time.Millisecond)
	require.False(t, sh.dpi.Running())
	require.Len(t, sh.dpi.starts, 4)
	require.True(t, sh.box.Get().DPI.Enabled, "settings must keep DPI enabled")

	// Another tick does not restart while crash-locked.
	ticks <- advance(time.Minute)
	require.Never(t, func() bool {
		sh.dpi.mu.Lock()
		defer sh.dpi.mu.Unlock()
		return len(sh.dpi.starts) > 4
	}, 50*time.Millisecond, 5*time.Millisecond)

	// RetryDPI resets counter and starts again.
	require.NoError(t, sh.svc.RetryDPI())
	require.True(t, sh.dpi.Running())
	require.Len(t, sh.dpi.starts, 5)
	require.Nil(t, sh.o.Snapshot().DPI.Error)

	require.NoError(t, sh.o.Disconnect(context.Background()))
}

func TestSaveDPIBlacklist_AllowsEmptyOnBlacklistOnly(t *testing.T) {
	// Windows/Linux (DPIBlacklistOnly == false): refuses empty.
	sWin := newSvc(t)
	requireCode(t, sWin.svc.SaveDPIBlacklist(""), CodeDPIBlacklistEmpty)

	// macOS (DPIBlacklistOnly == true): allows empty and refreshes DPI lists.
	sMac := newSvc(t)
	sMac.o.d.DPIBlacklistOnly = true
	require.NoError(t, sMac.svc.SaveDPIBlacklist(""))
	got, err := sMac.svc.GetDPIBlacklist()
	require.NoError(t, err)
	require.Equal(t, "", got)
}

func TestRunStats_SyncsDPIStatusTUNAndRoutes(t *testing.T) {
	sh := newSvc(t)
	var mu sync.Mutex
	tun, routes := "utun5", 3
	sh.o.d.DPIStatus = func() (string, int) {
		mu.Lock()
		defer mu.Unlock()
		return tun, routes
	}
	sh.o.d.DefaultDPIEngine = store.EngineSpoofDPI
	sh.o.d.DPIBlacklistOnly = true
	st := sh.box.Get()
	st.DPI.Enabled = true
	st.DPI.Engine = store.EngineSpoofDPI
	st.DPI.SpoofDPI.Strategy = "s-split"
	require.NoError(t, sh.box.Save(st))

	require.NoError(t, sh.o.Connect(context.Background()))
	require.Equal(t, "utun5", sh.o.Snapshot().DPI.TUN)
	require.Equal(t, 3, sh.o.Snapshot().DPI.Routes)

	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go RunStats(sh.svc, ctx, ticks)

	mu.Lock()
	routes = 12
	mu.Unlock()
	ticks <- time.Now()
	require.Eventually(t, func() bool {
		return sh.o.Snapshot().DPI.Routes == 12
	}, time.Second, 5*time.Millisecond)
}

func TestSaveSettings_SpoofDPICustomValidation(t *testing.T) {
	sh := newSvc(t)
	sh.o.d.DPIBlacklistOnly = true
	st := sh.box.Get()
	st.DPI.Engine = store.EngineSpoofDPI
	st.DPI.SpoofDPI.Strategy = "custom"
	st.DPI.SpoofDPI.CustomArgs = "--listen-addr 0.0.0.0"
	requireCode(t, sh.svc.SaveSettings(st), CodeDPICustomRejected)

	st.DPI.SpoofDPI.CustomArgs = "--desync-tls-disorder"
	require.NoError(t, sh.svc.SaveSettings(st))
}
