package app

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

var errNoLookup = errors.New("no answer")

// leakHarness is a connected harness with the leak watch on.
func leakHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.o.d.LeakWatch = true
	require.NoError(t, h.o.Connect(context.Background()))
	t.Cleanup(func() { _ = h.o.Disconnect(context.Background()) })
	return h
}

func count(h *harness, call string) int {
	n := 0
	for _, c := range h.r.list() {
		if c == call {
			n++
		}
	}
	return n
}

func leakFails(h *harness) int {
	h.o.opMu.Lock()
	defer h.o.opMu.Unlock()
	return h.o.leak.fails
}

func logCount(h *harness, code string) int {
	n := 0
	for _, e := range h.sink.events() {
		if e.Code == code {
			n++
		}
	}
	return n
}

func requireClean(t *testing.T, h *harness) {
	t.Helper()
	sn := h.o.Snapshot()
	require.Equal(t, StatusProtected, sn.Status)
	require.Empty(t, sn.Reasons)
	require.Empty(t, sn.Warnings)
}

// holdLookup blocks the next lookup until release is called (or, with
// honourCtx, until its context ends). started is closed once it is waiting.
func holdLookup(h *harness, honourCtx bool) (started chan struct{}, release func()) {
	started = make(chan struct{})
	gate := make(chan struct{})
	h.res.mu.Lock()
	h.res.hold = func(ctx context.Context) error {
		close(started)
		done := ctx.Done()
		if !honourCtx {
			done = nil
		}
		select {
		case <-gate:
			return errNoLookup
		case <-done:
			return ctx.Err()
		}
	}
	h.res.mu.Unlock()
	return started, func() { close(gate) }
}

func TestConnect_VPNOwnsDNS(t *testing.T) {
	for _, c := range []struct {
		vpn  bool
		code string
	}{{true, CodeVPNOwnsDNS}, {false, CodeVerifyLeak}} {
		t.Run(c.code, func(t *testing.T) {
			h := newHarness(t)
			h.res.err = errNoLookup
			h.dns.vpn = c.vpn
			require.Error(t, h.o.Connect(context.Background()))
			sn := h.o.Snapshot()
			require.Equal(t, StatusError, sn.Status)
			require.Equal(t, c.code, sn.Error.Code)
			require.Contains(t, h.r.list(), "dns.restore")
		})
	}
}

// macOS publishes DNS changes asynchronously: the first check of a Connect
// can come too early.
func TestConnect_LooksTwiceForALeak(t *testing.T) {
	// The first check fails; meanwhile runs during the wait, which ends if
	// it returns true.
	setup := func(t *testing.T, meanwhile func(h *harness) bool) (*harness, *[]time.Duration) {
		h := newHarness(t)
		h.o.d.LeakWatch = true
		h.res.setErr(errNoLookup)
		var waits []time.Duration
		h.o.d.AfterFunc = func(d time.Duration, f func()) func() bool {
			waits = append(waits, d)
			if meanwhile(h) {
				f()
			}
			return func() bool { return true }
		}
		return h, &waits
	}
	t.Run("second passes", func(t *testing.T) {
		h, waits := setup(t, func(h *harness) bool { h.res.setErr(nil); return true })
		require.NoError(t, h.o.Connect(context.Background()))
		t.Cleanup(func() { _ = h.o.Disconnect(context.Background()) })
		requireClean(t, h)
		require.Equal(t, []time.Duration{time.Second}, *waits)
		require.Len(t, h.res.hosts, 2)
		require.NotEqual(t, h.res.hosts[0], h.res.hosts[1], "a new name: the first answer may be cached")
		require.Zero(t, h.dns.vpnAsked)
		require.NotContains(t, h.r.list(), "dns.restore")
	})
	for code, vpn := range map[string]bool{CodeVPNOwnsDNS: true, CodeVerifyLeak: false} {
		t.Run("both fail: "+code, func(t *testing.T) {
			h, _ := setup(t, func(*harness) bool { return true })
			h.dns.vpn = vpn
			require.Error(t, h.o.Connect(context.Background()))
			require.Equal(t, code, h.o.Snapshot().Error.Code)
			require.Len(t, h.res.hosts, 2)
			require.Contains(t, h.r.list(), "dns.restore")
		})
	}
	t.Run("cancelled while waiting", func(t *testing.T) {
		h, waits := setup(t, func(h *harness) bool { h.o.Cancel(); return false })
		require.ErrorIs(t, h.o.Connect(context.Background()), context.Canceled)
		sn := h.o.Snapshot()
		require.Equal(t, StatusDisconnected, sn.Status)
		require.Nil(t, sn.Error)
		require.Len(t, *waits, 1)
		require.Len(t, h.res.hosts, 1)
		require.Contains(t, h.r.list(), "dns.restore")
		st, err := h.states.Load()
		require.NoError(t, err)
		require.Equal(t, store.PhaseClean, st.Phase)
	})
	t.Run("leak watch off", func(t *testing.T) {
		h, waits := setup(t, func(*harness) bool { return true })
		h.o.d.LeakWatch = false
		require.Error(t, h.o.Connect(context.Background()))
		require.Len(t, h.res.hosts, 1)
		require.Empty(t, *waits)
	})
}

func TestConnect_VPNOwnsDNSNotAskedWhenCheckPasses(t *testing.T) {
	h := newHarness(t)
	require.NoError(t, h.o.Connect(context.Background()))
	require.Zero(t, h.dns.vpnAsked)
}

func TestLeakWatch_TwoFailuresDegrade(t *testing.T) {
	h := newHarness(t)
	h.o.d.LeakWatch = true
	ticks := make(chan time.Time)
	h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
	require.NoError(t, h.o.Connect(context.Background()))
	t.Cleanup(func() { _ = h.o.Disconnect(context.Background()) })
	h.dns.vpn = true
	h.res.setErr(errNoLookup)

	ticks <- time.Now()
	require.Eventually(t, func() bool { return leakFails(h) == 1 }, time.Second, time.Millisecond)
	requireClean(t, h)

	ticks <- time.Now()
	require.Eventually(t, func() bool { return leakFails(h) == 2 }, time.Second, time.Millisecond)
	sn := h.o.Snapshot()
	require.Equal(t, StatusDegraded, sn.Status)
	require.Equal(t, []string{reasonDNSLeak}, sn.Reasons)
	require.Equal(t, []string{CodeVPNOwnsDNS}, warningCodes(h.o.Snapshot()))
	require.NotContains(t, h.r.list(), "dns.restore")
	require.NotContains(t, h.r.list(), "engine.stop")

	h.o.checkLeak(context.Background())
	require.Equal(t, []string{CodeVPNOwnsDNS}, warningCodes(h.o.Snapshot()))
	require.Equal(t, 1, logCount(h, CodeVPNOwnsDNS), "one log per episode")

	h.res.setErr(nil)
	h.o.checkLeak(context.Background())
	requireClean(t, h)
	require.Zero(t, leakFails(h))
}

func TestLeakWatch_WithoutVPNSaysLeak(t *testing.T) {
	h := leakHarness(t)
	h.res.setErr(errNoLookup)
	h.o.checkLeak(context.Background())
	h.o.checkLeak(context.Background())
	require.Equal(t, StatusDegraded, h.o.Snapshot().Status)
	require.Equal(t, []string{CodeVerifyLeak}, warningCodes(h.o.Snapshot()))

	// The cause changes: the new warning replaces the old one.
	h.dns.vpn = true
	h.o.checkLeak(context.Background())
	require.Equal(t, []string{CodeVPNOwnsDNS}, warningCodes(h.o.Snapshot()))
}

func TestLeakWatch_NetworkChangeChecksTwice(t *testing.T) {
	h := leakHarness(t)
	delays := make(chan time.Duration, 1)
	h.o.d.AfterFunc = func(d time.Duration, f func()) func() bool {
		delays <- d
		go f()
		return func() bool { return true }
	}
	h.res.setErr(errNoLookup)
	h.o.OnNetworkChange(context.Background())
	require.Eventually(t, func() bool { return h.o.Snapshot().Status == StatusDegraded }, time.Second, time.Millisecond)
	require.Equal(t, 3*time.Second, <-delays)
}

func TestLeakWatch_DisconnectCancelsTheRecheck(t *testing.T) {
	h := leakHarness(t)
	waiting := make(chan struct{})
	stopped := make(chan struct{})
	h.o.d.AfterFunc = func(time.Duration, func()) func() bool {
		close(waiting)
		return func() bool { close(stopped); return true }
	}
	h.res.setErr(errNoLookup)
	h.o.OnNetworkChange(context.Background())
	<-waiting
	require.NoError(t, h.o.Disconnect(context.Background()))
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("the recheck is still waiting")
	}
}

func TestLeakWatch_DisconnectClears(t *testing.T) {
	h := leakHarness(t)
	h.res.setErr(errNoLookup)
	h.o.checkLeak(context.Background())
	h.o.checkLeak(context.Background())
	require.NoError(t, h.o.Disconnect(context.Background()))
	require.Empty(t, h.o.Snapshot().Warnings)
	require.Empty(t, h.o.Snapshot().Reasons)

	h.res.setErr(nil)
	require.NoError(t, h.o.Connect(context.Background()))
	h.res.setErr(errNoLookup)
	h.o.checkLeak(context.Background())
	requireClean(t, h)
}

func TestLeakWatch_OfflineIsNotALeak(t *testing.T) {
	h := leakHarness(t)
	online := true
	h.o.d.Online = func() bool { return online }
	h.res.setErr(errNoLookup)
	h.o.checkLeak(context.Background())
	online = false
	h.o.checkLeak(context.Background())
	h.o.checkLeak(context.Background())
	requireClean(t, h)
	require.Equal(t, 1, leakFails(h))
}

func TestLeakWatch_CancelledCheckDoesNotCount(t *testing.T) {
	// A Disconnect that cannot restore DNS keeps the connection up, so a
	// check it interrupted would be visible if it were recorded.
	t.Run("interrupted", func(t *testing.T) {
		h := leakHarness(t)
		started, _ := holdLookup(h, true)
		done := make(chan struct{})
		go func() { h.o.checkLeak(context.Background()); close(done) }()
		<-started
		h.dns.restoreErr = true
		require.NoError(t, h.o.Disconnect(context.Background())) // does not wait for the lookup
		<-done
		require.Zero(t, leakFails(h))
		h.dns.restoreErr = false
	})
	t.Run("later session", func(t *testing.T) {
		h := leakHarness(t)
		started, release := holdLookup(h, false)
		done := make(chan struct{})
		go func() { h.o.checkLeak(context.Background()); close(done) }()
		<-started
		require.NoError(t, h.o.Disconnect(context.Background()))
		require.NoError(t, h.o.Connect(context.Background()))
		release()
		<-done
		require.Zero(t, leakFails(h))
	})
	// A failed swap ends the session without cancelling anything.
	t.Run("session ended by a failed swap", func(t *testing.T) {
		h := leakHarness(t)
		started, release := holdLookup(h, false)
		done := make(chan struct{})
		go func() { h.o.checkLeak(context.Background()); close(done) }()
		<-started
		h.r.mu.Lock()
		h.r.fail["engine.swap"] = true
		h.r.mu.Unlock()
		h.o.opMu.Lock()
		h.o.swapTo(context.Background(), nil)
		h.o.opMu.Unlock()
		require.NoError(t, h.o.Connect(context.Background()))
		require.Equal(t, StatusProtected, h.o.Snapshot().Status)
		release()
		<-done
		require.Zero(t, leakFails(h))
	})
}

func TestLeakWatch_OffByDefault(t *testing.T) {
	h := newHarness(t)
	ticks := make(chan time.Time)
	h.o.d.Ticker = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
	require.NoError(t, h.o.Connect(context.Background()))
	t.Cleanup(func() { _ = h.o.Disconnect(context.Background()) })

	ticks <- time.Now()
	ticks <- time.Now()
	h.o.OnNetworkChange(context.Background())
	h.o.checkLeak(context.Background())
	require.Never(t, func() bool { return count(h, "resolve") > 1 }, 50*time.Millisecond, 5*time.Millisecond)
	require.Zero(t, h.dns.vpnAsked)
}

// Two checks that overlap one outage are one failure, not two.
func TestLeakWatch_OverlappingFailuresCountOnce(t *testing.T) {
	h := newHarness(t)
	h.o.d.LeakWatch = true
	// Every reading is later than the one before: the clock on Windows is too
	// coarse to order checks this close together.
	base := time.Now()
	var reads atomic.Int64
	h.o.d.Now = func() time.Time { return base.Add(time.Duration(reads.Add(1)) * time.Millisecond) }
	require.NoError(t, h.o.Connect(context.Background()))
	t.Cleanup(func() { _ = h.o.Disconnect(context.Background()) })
	started, release := holdLookup(h, false)
	first := make(chan bool)
	go func() { first <- h.o.checkLeak(context.Background()) }()
	<-started
	h.res.setErr(errNoLookup)
	require.True(t, h.o.checkLeak(context.Background()))
	release()
	require.True(t, <-first, "still a failure for the 3 s recheck")
	require.Equal(t, 1, leakFails(h))
	requireClean(t, h)

	h.o.checkLeak(context.Background()) // started after it: counts
	require.Equal(t, StatusDegraded, h.o.Snapshot().Status)
}
