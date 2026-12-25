package shell

import (
	"sync"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type dpiFakeTray struct {
	fakeTray
	mu    sync.Mutex
	info  app.DPIInfo
	calls int
}

func (f *dpiFakeTray) DPIInfo() app.DPIInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.info
}

func (f *dpiFakeTray) setInfo(info app.DPIInfo) {
	f.mu.Lock()
	f.info = info
	f.mu.Unlock()
}

func (f *dpiFakeTray) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// A tray double-click delivers a second click while WebView2 is still being
// created for the first; the guard must drop it, not open a second window.
func TestReentryGuard_DropsNestedCall(t *testing.T) {
	var g reentryGuard
	created := 0
	open := func() {
		g.run(func() {
			created++
			g.run(func() { created++ }) // the click that arrives mid-creation
		})
	}
	open()
	require.Equal(t, 1, created)
	open() // free again once the first call returned
	require.Equal(t, 2, created)
}

func TestReentryGuard_ReleasesAfterPanic(t *testing.T) {
	var g reentryGuard
	require.Panics(t, func() { g.run(func() { panic("boom") }) })
	ran := false
	g.run(func() { ran = true })
	require.True(t, ran)
}

// If the daemon is unreachable at startup (empty settings and DPIInfo), the
// tray DPI checkbox starts hidden and appears once a live snapshot arrives
// from a daemon that reports DPI engines.
func TestUI_DPIItemAppearsWhenDaemonComesUp(t *testing.T) {
	b := &dpiFakeTray{}
	u := &ui{b: b}
	u.initDPIItem(application.NewMenu(), "DPI", store.Settings{})
	require.Equal(t, 1, b.callCount())
	require.True(t, u.dpiItem.Hidden())

	// Snapshot without Platform (not from a live daemon) does not probe.
	u.onState(app.Snapshot{Status: app.StatusDisconnected})
	require.Equal(t, 1, b.callCount())
	require.True(t, u.dpiItem.Hidden())

	// Daemon comes up with DPI engines and emits a live snapshot.
	b.setInfo(app.DPIInfo{Engines: []app.DPIEngineInfo{{ID: "zapret2", Exe: "nfqws2"}}})
	u.onState(app.Snapshot{
		Platform: "linux",
		Status:   app.StatusDisconnected,
		DPI:      app.DPIStatus{Enabled: true},
	})
	require.Eventually(t, func() bool {
		u.mu.Lock()
		defer u.mu.Unlock()
		return u.dpiKnown
	}, time.Second, 5*time.Millisecond)
	u.mu.Lock()
	hidden := u.dpiItem.Hidden()
	checked := u.dpiItem.Checked()
	u.mu.Unlock()
	require.Equal(t, 2, b.callCount())
	require.False(t, hidden)
	require.True(t, checked)

	// Once resolved, subsequent snapshots do not re-query DPIInfo.
	u.onState(app.Snapshot{Platform: "linux", Status: app.StatusProtected})
	require.Equal(t, 2, b.callCount())
}

func TestUI_DPIItemStaysHiddenWhenDaemonReportsNoEngines(t *testing.T) {
	b := &dpiFakeTray{info: app.DPIInfo{Engines: []app.DPIEngineInfo{}}}
	u := &ui{b: b}
	u.initDPIItem(application.NewMenu(), "DPI", store.Settings{})
	require.Equal(t, 1, b.callCount())
	require.True(t, u.dpiItem.Hidden())

	u.onState(app.Snapshot{Platform: "darwin", Status: app.StatusDisconnected})
	require.Eventually(t, func() bool {
		u.mu.Lock()
		defer u.mu.Unlock()
		return u.dpiKnown
	}, time.Second, 5*time.Millisecond)
	u.mu.Lock()
	hidden := u.dpiItem.Hidden()
	u.mu.Unlock()
	require.Equal(t, 2, b.callCount())
	require.True(t, hidden)

	u.onState(app.Snapshot{Platform: "darwin", Status: app.StatusProtected})
	require.Equal(t, 2, b.callCount())
}

func TestUI_DPIItemSkipsDaemonErrorSnapshotsWithPlatform(t *testing.T) {
	b := &dpiFakeTray{}
	u := &ui{b: b}
	u.initDPIItem(application.NewMenu(), "DPI", store.Settings{})
	require.Equal(t, 1, b.callCount())
	require.True(t, u.dpiItem.Hidden())

	for _, code := range []string{app.CodeDaemonUnreachable, app.CodeDaemonProtocol, app.CodeNotAuthorized} {
		u.onState(app.Snapshot{
			Platform: "linux",
			Status:   app.StatusError,
			Error:    &app.AppError{Code: code},
		})
		require.Equal(t, 1, b.callCount(), code)
		u.mu.Lock()
		known := u.dpiKnown
		hidden := u.dpiItem.Hidden()
		u.mu.Unlock()
		require.False(t, known, code)
		require.True(t, hidden, code)
	}

	b.setInfo(app.DPIInfo{Engines: []app.DPIEngineInfo{{ID: "zapret2", Exe: "nfqws2"}}})
	u.onState(app.Snapshot{
		Platform: "linux",
		Status:   app.StatusDisconnected,
		DPI:      app.DPIStatus{Enabled: true},
	})
	require.Eventually(t, func() bool {
		u.mu.Lock()
		defer u.mu.Unlock()
		return u.dpiKnown
	}, time.Second, 5*time.Millisecond)
	u.mu.Lock()
	hidden := u.dpiItem.Hidden()
	checked := u.dpiItem.Checked()
	u.mu.Unlock()
	require.Equal(t, 2, b.callCount())
	require.False(t, hidden)
	require.True(t, checked)
}
