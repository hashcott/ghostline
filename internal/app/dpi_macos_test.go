package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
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

func TestDPI_TransientRouteFailureOnResumeAndNetworkSwitchRecovers(t *testing.T) {
	t.Run("wake before Wi-Fi associates recovers on network change", func(t *testing.T) {
		h := macOSHarness(t)
		var mu sync.Mutex
		curIface, curGW, curVPN := "en0", "192.168.1.1", false
		var curRouteErr error
		h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			return curIface, curGW, curVPN, curRouteErr
		}
		var ckMu sync.Mutex
		curTime := time.Unix(1000, 0)
		h.o.d.Now = func() time.Time { ckMu.Lock(); defer ckMu.Unlock(); return curTime }
		ticks := make(chan time.Time)
		h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }

		h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })
		require.NoError(t, h.o.Connect(context.Background()))
		require.True(t, h.dpi.Running())
		require.Len(t, h.dpi.starts, 1)

		// Wake fires before Wi-Fi has a default route: restart fails transiently with ErrRouteFailed.
		mu.Lock()
		curRouteErr = errors.New("no default route")
		mu.Unlock()
		h.dpi.mu.Lock()
		h.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrRouteFailed}
		h.dpi.mu.Unlock()

		h.o.OnResume(context.Background())
		require.False(t, h.dpi.Running())
		sn := h.o.Snapshot()
		require.NotNil(t, sn.DPI.Error)
		require.Equal(t, CodeDPIRouteFailed, sn.DPI.Error.Code)
		require.Len(t, h.dpi.starts, 2)

		// Health ticks while still offline must not burn crash budget or set CodeDPICrashed.
		for i := 0; i < 5; i++ {
			ckMu.Lock()
			curTime = curTime.Add(time.Minute)
			ts := curTime
			ckMu.Unlock()
			ticks <- ts
		}
		require.Never(t, func() bool {
			sn := h.o.Snapshot()
			return sn.DPI.Error != nil && sn.DPI.Error.Code == CodeDPICrashed
		}, 50*time.Millisecond, 5*time.Millisecond)

		// Wi-Fi finishes associating -> OnNetworkChange recovers DPI automatically.
		mu.Lock()
		curRouteErr = nil
		curIface, curGW, curVPN = "en0", "192.168.1.1", false
		mu.Unlock()
		h.dpi.mu.Lock()
		h.dpi.failOn = nil
		h.dpi.mu.Unlock()

		h.o.OnNetworkChange(context.Background())
		require.True(t, h.dpi.Running())
		require.Len(t, h.dpi.starts, 3)
		sn = h.o.Snapshot()
		require.True(t, sn.DPI.Running)
		require.Nil(t, sn.DPI.Error)

		require.NoError(t, h.o.Disconnect(context.Background()))
	})

	t.Run("mid-roam route failure recovers on next network change", func(t *testing.T) {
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
		require.Len(t, h.dpi.starts, 1)

		// Gateway changes mid-roam and startDPI transiently fails with ErrRouteFailed.
		mu.Lock()
		curGW = "10.0.0.1"
		mu.Unlock()
		h.dpi.mu.Lock()
		h.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrRouteFailed}
		h.dpi.mu.Unlock()

		h.o.OnNetworkChange(context.Background())
		require.False(t, h.dpi.Running())
		require.NotNil(t, h.o.Snapshot().DPI.Error)
		require.Equal(t, CodeDPIRouteFailed, h.o.Snapshot().DPI.Error.Code)

		// Route settles -> next network change automatically starts DPI and clears error.
		h.dpi.mu.Lock()
		h.dpi.failOn = nil
		h.dpi.mu.Unlock()

		h.o.OnNetworkChange(context.Background())
		require.True(t, h.dpi.Running())
		require.Len(t, h.dpi.starts, 3)
		require.Nil(t, h.o.Snapshot().DPI.Error)
	})

	t.Run("resume reconciles dropped VPN and exited process", func(t *testing.T) {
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

		// VPN comes up before sleep -> DPI paused.
		mu.Lock()
		curIface, curGW, curVPN = "utun4", "", true
		mu.Unlock()
		h.o.OnNetworkChange(context.Background())
		require.False(t, h.dpi.Running())
		require.Equal(t, CodeDPIVPNActive, h.o.Snapshot().DPI.Error.Code)

		// VPN drops during sleep -> OnResume restarts DPI even though it was not running.
		mu.Lock()
		curIface, curGW, curVPN = "en0", "192.168.1.1", false
		mu.Unlock()
		h.o.OnResume(context.Background())
		require.True(t, h.dpi.Running())
		require.Nil(t, h.o.Snapshot().DPI.Error)

		// Process dies during sleep -> OnResume restarts it.
		h.dpi.setRunning("")
		h.o.OnResume(context.Background())
		require.True(t, h.dpi.Running())
	})
}

func TestDPI_CrashRestartGatedAndSkipsFatalErrors(t *testing.T) {
	t.Run("Windows/Linux health ticks do not auto-restart stopped DPI", func(t *testing.T) {
		h := newHarness(t)
		h.setSettings(func(s *store.Settings) {
			s.DPI.Enabled = true
			s.DPI.Engine = store.EngineZapret2
		})
		ticks := make(chan time.Time)
		h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }

		require.NoError(t, h.o.Connect(context.Background()))
		require.True(t, h.dpi.Running())
		require.Len(t, h.dpi.starts, 1)

		// Simulate unexpected exit on Windows/Linux (DPIBlacklistOnly == false, DPIRouteCheck == nil).
		h.dpi.setRunning("")
		ticks <- time.Now().Add(time.Minute)
		ticks <- time.Now().Add(2 * time.Minute)
		require.Never(t, func() bool {
			h.dpi.mu.Lock()
			defer h.dpi.mu.Unlock()
			return len(h.dpi.starts) > 1
		}, 50*time.Millisecond, 5*time.Millisecond)
		require.Nil(t, h.o.Snapshot().DPI.Error)
		require.NoError(t, h.o.Disconnect(context.Background()))
	})

	t.Run("fatal error on crash restart stops retrying and preserves error code", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			code string
		}{
			{dpi.ErrBlockedByAV, CodeDPIBlockedByAV},
			{dpi.ErrHashMismatch, CodeDPIHashMismatch},
			{dpi.ErrKernelUnsupported, CodeDPIKernelUnsupported},
			{dpi.ErrDriverInUse, CodeDPIDriverBusy},
		} {
			t.Run(tc.code, func(t *testing.T) {
				h := macOSHarness(t)
				var ckMu sync.Mutex
				curTime := time.Unix(1000, 0)
				advance := func(d time.Duration) time.Time {
					ckMu.Lock()
					defer ckMu.Unlock()
					curTime = curTime.Add(d)
					return curTime
				}
				h.o.d.Now = func() time.Time { ckMu.Lock(); defer ckMu.Unlock(); return curTime }
				ticks := make(chan time.Time)
				h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
				h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })

				require.NoError(t, h.o.Connect(context.Background()))
				require.Len(t, h.dpi.starts, 1)

				// Process exits and restart fails with a fatal non-transient error.
				h.dpi.setRunning("")
				h.dpi.mu.Lock()
				h.dpi.failOn = map[string]error{store.EngineSpoofDPI: tc.err}
				h.dpi.mu.Unlock()

				ticks <- advance(time.Minute)
				require.Eventually(t, func() bool {
					sn := h.o.Snapshot()
					return sn.DPI.Error != nil && sn.DPI.Error.Code == tc.code
				}, time.Second, 5*time.Millisecond)
				require.Len(t, h.dpi.starts, 2)

				// Further ticks must not retry or overwrite the fatal error with CodeDPICrashed.
				for i := 0; i < 4; i++ {
					ticks <- advance(time.Minute)
				}
				require.Never(t, func() bool {
					h.dpi.mu.Lock()
					n := len(h.dpi.starts)
					h.dpi.mu.Unlock()
					sn := h.o.Snapshot()
					return n > 2 || sn.DPI.Error == nil || sn.DPI.Error.Code != tc.code
				}, 50*time.Millisecond, 5*time.Millisecond)

				require.NoError(t, h.o.Disconnect(context.Background()))
			})
		}
	})

	t.Run("crash limit still applies when DPIRouteCheck is configured", func(t *testing.T) {
		h := macOSHarness(t)
		h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
			return "en0", "192.168.1.1", false, nil
		}
		var ckMu sync.Mutex
		curTime := time.Unix(1000, 0)
		advance := func(d time.Duration) time.Time {
			ckMu.Lock()
			defer ckMu.Unlock()
			curTime = curTime.Add(d)
			return curTime
		}
		h.o.d.Now = func() time.Time { ckMu.Lock(); defer ckMu.Unlock(); return curTime }
		ticks := make(chan time.Time)
		h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
		h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })

		require.NoError(t, h.o.Connect(context.Background()))
		require.Len(t, h.dpi.starts, 1)

		for i := 1; i <= 3; i++ {
			h.dpi.setRunning("")
			ticks <- advance(2 * time.Minute)
			want := 1 + i
			require.Eventually(t, func() bool {
				h.dpi.mu.Lock()
				defer h.dpi.mu.Unlock()
				return len(h.dpi.starts) == want && h.dpi.running == store.EngineSpoofDPI
			}, time.Second, 5*time.Millisecond)
		}

		h.dpi.setRunning("")
		ticks <- advance(2 * time.Minute)
		require.Eventually(t, func() bool {
			sn := h.o.Snapshot()
			return sn.DPI.Error != nil && sn.DPI.Error.Code == CodeDPICrashed
		}, time.Second, 5*time.Millisecond)
		require.Len(t, h.dpi.starts, 4)

		require.NoError(t, h.o.Disconnect(context.Background()))
	})

	t.Run("fatal error during routePending or resumeDPI clears retry loop", func(t *testing.T) {
		// Case A: transient ErrRouteFailed sets routePending, then next reconcile hits fatal ErrHashMismatch.
		h := macOSHarness(t)
		var mu sync.Mutex
		curGW := "192.168.1.1"
		h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			return "en0", curGW, false, nil
		}
		var ckMu sync.Mutex
		curTime := time.Unix(1000, 0)
		advance := func(d time.Duration) time.Time {
			ckMu.Lock()
			defer ckMu.Unlock()
			curTime = curTime.Add(d)
			return curTime
		}
		h.o.d.Now = func() time.Time { ckMu.Lock(); defer ckMu.Unlock(); return curTime }
		ticks := make(chan time.Time)
		h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
		h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })

		require.NoError(t, h.o.Connect(context.Background()))
		require.Len(t, h.dpi.starts, 1)

		// Trigger routePending via transient ErrRouteFailed on gateway switch.
		mu.Lock()
		curGW = "10.0.0.1"
		mu.Unlock()
		h.dpi.mu.Lock()
		h.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrRouteFailed}
		h.dpi.mu.Unlock()
		h.o.OnNetworkChange(context.Background())
		require.Len(t, h.dpi.starts, 2)
		require.Equal(t, CodeDPIRouteFailed, h.o.Snapshot().DPI.Error.Code)

		// Next network change hits fatal ErrHashMismatch -> must clear routePending and stop retrying.
		h.dpi.mu.Lock()
		h.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrHashMismatch}
		h.dpi.mu.Unlock()
		h.o.OnNetworkChange(context.Background())
		require.Len(t, h.dpi.starts, 3)
		require.Equal(t, CodeDPIHashMismatch, h.o.Snapshot().DPI.Error.Code)

		// Subsequent network changes and 30s health ticks must NOT loop on startDPI.
		h.o.OnNetworkChange(context.Background())
		for i := 0; i < 3; i++ {
			ticks <- advance(30 * time.Second)
		}
		require.Never(t, func() bool {
			h.dpi.mu.Lock()
			defer h.dpi.mu.Unlock()
			return len(h.dpi.starts) > 3
		}, 50*time.Millisecond, 5*time.Millisecond)
		require.Equal(t, CodeDPIHashMismatch, h.o.Snapshot().DPI.Error.Code)
		require.NoError(t, h.o.Disconnect(context.Background()))

		// Case B: process exits during sleep, OnResume sets routePending and hits fatal ErrBlockedByAV.
		h2 := macOSHarness(t)
		h2.o.d.DPIRouteCheck = func() (string, string, bool, error) {
			return "en0", "192.168.1.1", false, nil
		}
		var ckMu2 sync.Mutex
		curTime2 := time.Unix(2000, 0)
		h2.o.d.Now = func() time.Time { ckMu2.Lock(); defer ckMu2.Unlock(); return curTime2 }
		ticks2 := make(chan time.Time)
		h2.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks2, func() {} }
		h2.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })

		require.NoError(t, h2.o.Connect(context.Background()))
		require.Len(t, h2.dpi.starts, 1)

		h2.dpi.setRunning("")
		h2.dpi.mu.Lock()
		h2.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrBlockedByAV}
		h2.dpi.mu.Unlock()

		h2.o.OnResume(context.Background())
		require.Len(t, h2.dpi.starts, 2)
		require.Equal(t, CodeDPIBlockedByAV, h2.o.Snapshot().DPI.Error.Code)

		h2.o.OnNetworkChange(context.Background())
		for i := 0; i < 3; i++ {
			ckMu2.Lock()
			curTime2 = curTime2.Add(30 * time.Second)
			ts := curTime2
			ckMu2.Unlock()
			ticks2 <- ts
		}
		require.Never(t, func() bool {
			h2.dpi.mu.Lock()
			defer h2.dpi.mu.Unlock()
			return len(h2.dpi.starts) > 2
		}, 50*time.Millisecond, 5*time.Millisecond)
		require.Equal(t, CodeDPIBlockedByAV, h2.o.Snapshot().DPI.Error.Code)
		require.NoError(t, h2.o.Disconnect(context.Background()))
	})
}

func TestAutotune_CancelDuringLastStrategyStartReturnsCanceledAndRestoresBlacklist(t *testing.T) {
	h := macOSHarness(t)
	prior := "discord.com\n"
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

	total := len(spoofdpi.New().Strategies())
	require.Greater(t, total, 1)

	ctx, cancel := context.WithCancel(context.Background())
	var attempts int
	h.dpi.onStart = func() {
		attempts++
		if attempts == total {
			cancel()
			h.dpi.mu.Lock()
			h.dpi.startE = context.Canceled
			h.dpi.mu.Unlock()
		}
	}
	h.prober.setStage(func(string, int) probe.Stage { return probe.StageTLS })

	err := h.o.Autotune(ctx, nil)
	require.ErrorIs(t, err, context.Canceled)
	var ae *AppError
	require.False(t, errors.As(err, &ae), "must return context.Canceled, not AppError (%v)", err)
	require.Equal(t, total, attempts)

	after, rerr := os.ReadFile(h.o.d.BlacklistPath)
	require.NoError(t, rerr)
	require.Equal(t, prior, string(after), "blacklist must be restored on cancel during last strategy Start")
}

func TestDPI_ConnectTimeRouteFailureRecoversOnNetworkChange(t *testing.T) {
	h := macOSHarness(t)
	h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
		return "en0", "192.168.1.1", false, nil
	}
	h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })
	h.dpi.failOn = map[string]error{store.EngineSpoofDPI: dpi.ErrRouteFailed}

	require.NoError(t, h.o.Connect(context.Background()))
	require.False(t, h.dpi.Running())
	require.NotNil(t, h.o.Snapshot().DPI.Error)
	require.Equal(t, CodeDPIRouteFailed, h.o.Snapshot().DPI.Error.Code)

	h.dpi.mu.Lock()
	h.dpi.failOn = nil
	h.dpi.mu.Unlock()

	h.o.OnNetworkChange(context.Background())
	require.True(t, h.dpi.Running())
	require.Nil(t, h.o.Snapshot().DPI.Error)
}

func TestDPI_HandleDPIVPNSkipsRedundantUpdates(t *testing.T) {
	h := macOSHarness(t)
	h.o.d.DPIRouteCheck = func() (string, string, bool, error) {
		return "utun4", "", true, nil
	}
	h.setSettings(func(s *store.Settings) { s.DPI.Enabled = true })
	require.NoError(t, h.o.Connect(context.Background()))

	// First network change pauses DPI under VPN and emits DPI_VPN_ACTIVE.
	h.o.OnNetworkChange(context.Background())
	require.False(t, h.dpi.Running())
	require.Equal(t, CodeDPIVPNActive, h.o.Snapshot().DPI.Error.Code)

	beforeSnaps := len(h.sink.snapshots())
	// Repeated checks while VPN remains active must not emit redundant snapshots.
	h.o.OnNetworkChange(context.Background())
	h.o.OnNetworkChange(context.Background())
	require.Equal(t, beforeSnaps, len(h.sink.snapshots()))
}

func TestFixSite_MacOSSelectiveTUN_AddsGroupAndFixesWithDownSite(t *testing.T) {
	t.Run("fixes blocked site even when another watched site is down", func(t *testing.T) {
		h := macOSHarness(t)
		prior := "youtube.com\n"
		require.NoError(t, os.WriteFile(h.o.d.BlacklistPath, []byte(prior), 0o644))
		h.setSettings(func(s *store.Settings) {
			s.DPI.Enabled = true
			s.ProbeSites = []string{"youtube.com", "down.example"}
		})
		h.prober.setStage(func(site string, _ int) probe.Stage {
			switch site {
			case "down.example":
				return probe.StageDNS
			case "store.steampowered.com":
				b, _ := os.ReadFile(h.o.d.BlacklistPath)
				if h.dpi.Running() && h.strategy() == "s-disorder" && strings.Contains(string(b), "steampowered.com") {
					return probe.StageOK
				}
				return probe.StageTLS
			default:
				return probe.StageOK
			}
		})

		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)
		require.Equal(t, "down", siteState(h, "down.example").State)
		require.Empty(t, h.o.Snapshot().BlockedSites)

		h.o.FixSite(context.Background(), "store.steampowered.com")
		require.Equal(t, "bypass", h.o.Snapshot().Fix.Outcome)
		require.Equal(t, "ok", siteState(h, "store.steampowered.com").State)
		require.Equal(t, "down", siteState(h, "down.example").State)
		require.Empty(t, h.o.Snapshot().BlockedSites, "a down site must not be reported as TLS-blocked")
		require.Equal(t, "s-disorder", h.getSettings().DPI.SpoofDPI.Strategy)
		require.Contains(t, h.getSettings().ProbeSites, "store.steampowered.com")

		after, err := os.ReadFile(h.o.d.BlacklistPath)
		require.NoError(t, err)
		require.Contains(t, string(after), "steampowered.com")
		require.Contains(t, string(after), "steamcommunity.com")
	})

	t.Run("restores exact prior blacklist when nothing works", func(t *testing.T) {
		h := macOSHarness(t)
		prior := "youtube.com\n# keep\n"
		require.NoError(t, os.WriteFile(h.o.d.BlacklistPath, []byte(prior), 0o644))
		h.setSettings(func(s *store.Settings) {
			s.DPI.Enabled = true
			s.ProbeSites = []string{"youtube.com"}
		})
		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == wanted {
				return probe.StageTLS
			}
			return probe.StageOK
		})

		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)

		h.o.FixSite(context.Background(), wanted)
		require.Equal(t, "blocked", h.o.Snapshot().Fix.Outcome)

		after, err := os.ReadFile(h.o.d.BlacklistPath)
		require.NoError(t, err)
		require.Equal(t, prior, string(after))
	})
}

func TestFixSite_MacOSUsesEffectiveEngineForCustomCheck(t *testing.T) {
	t.Run("imported zapret2 custom strategy does not block tuning spoofdpi", func(t *testing.T) {
		h := macOSHarness(t)
		h.setSettings(func(s *store.Settings) {
			s.DPI.Enabled = true
			s.DPI.Engine = store.EngineZapret2
			s.DPI.Zapret2.Strategy = "custom"
			s.DPI.Zapret2.CustomArgs = "--lua-desync=pass"
			s.DPI.SpoofDPI.Strategy = "s-split"
			s.ProbeSites = []string{"youtube.com"}
		})
		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == wanted && h.strategy() != "s-disorder" {
				return probe.StageTLS
			}
			return probe.StageOK
		})

		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)

		h.o.FixSite(context.Background(), wanted)
		require.Equal(t, "bypass", h.o.Snapshot().Fix.Outcome)
		require.Equal(t, store.EngineSpoofDPI, h.getSettings().DPI.Engine)
		require.Equal(t, "s-disorder", h.getSettings().DPI.SpoofDPI.Strategy)
	})

	t.Run("spoofdpi custom strategy is preserved even when saved engine is zapret2", func(t *testing.T) {
		h := macOSHarness(t)
		h.setSettings(func(s *store.Settings) {
			s.DPI.Enabled = true
			s.DPI.Engine = store.EngineZapret2
			s.DPI.SpoofDPI.Strategy = "custom"
			s.DPI.SpoofDPI.CustomArgs = "--desync-tls-disorder"
			s.ProbeSites = []string{"youtube.com"}
		})
		h.prober.setStage(func(site string, _ int) probe.Stage {
			if site == wanted {
				return probe.StageTLS
			}
			return probe.StageOK
		})

		require.NoError(t, h.o.Connect(context.Background()))
		waitProbed(t, h)

		startsBefore := len(h.dpi.starts)
		h.o.FixSite(context.Background(), wanted)
		require.Equal(t, "blocked", h.o.Snapshot().Fix.Outcome)
		require.Len(t, h.dpi.starts, startsBefore, "custom spoofdpi arguments must not be replaced")
	})
}
