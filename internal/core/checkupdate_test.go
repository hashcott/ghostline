package core

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

type checkerEnv struct {
	c        *updateChecker
	meta     *metaFile
	st       *updateState
	notified []string
}

func newChecker(t *testing.T, current string, latest func(context.Context) (updater.Release, error)) *checkerEnv {
	e := &checkerEnv{meta: &metaFile{path: filepath.Join(t.TempDir(), "meta.json")}, st: &updateState{}}
	e.c = &updateChecker{
		meta: e.meta, state: e.st, current: current, latest: latest,
		now:     func() time.Time { return now },
		onNewer: func(tag, url, notes string) { e.notified = append(e.notified, tag) },
	}
	return e
}

func TestCheckNow_Newer(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) {
		return updater.Release{Tag: "v0.2.2", URL: "https://example/v0.2.2"}, nil
	})
	r, err := e.c.checkNow(context.Background())
	require.NoError(t, err)
	require.Equal(t, app.UpdateCheck{Current: "0.2.1", Latest: "v0.2.2", URL: "https://example/v0.2.2", Newer: true}, r)
	m := e.meta.get()
	require.Equal(t, "v0.2.2", m.LatestTag)
	require.Equal(t, now, m.LastUpdateCheck)
	tag, _, _ := e.st.get()
	require.Equal(t, "v0.2.2", tag)
	require.Equal(t, []string{"v0.2.2"}, e.notified)
}

func TestCheckNow_UpToDate(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) {
		return updater.Release{Tag: "v0.2.1", URL: "u"}, nil
	})
	r, err := e.c.checkNow(context.Background())
	require.NoError(t, err)
	require.False(t, r.Newer)
	require.Equal(t, "v0.2.1", r.Latest)
	require.Equal(t, now, e.meta.get().LastUpdateCheck)
	require.Empty(t, e.notified)
}

func TestCheckNow_ErrorKeepsMeta(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) { return updater.Release{}, errors.New("offline") })
	require.NoError(t, store.SaveMeta(e.meta.path, store.Meta{LatestTag: "v0.2.1"}))
	_, err := e.c.checkNow(context.Background())
	require.Error(t, err)
	m := e.meta.get()
	require.Equal(t, "v0.2.1", m.LatestTag)
	require.True(t, m.LastUpdateCheck.IsZero())
}

func TestCheckNow_ConcurrentCallsFetchOnce(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) {
		calls.Add(1)
		<-release
		return updater.Release{Tag: "v0.2.2", URL: "u"}, nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := e.c.checkNow(context.Background())
			require.NoError(t, err)
			require.True(t, r.Newer)
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	require.EqualValues(t, 1, calls.Load())
}

func TestScheduled_UsesSameStateAndMeta(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) {
		return updater.Release{Tag: "v0.2.2", URL: "u"}, nil
	})
	e.c.scheduled(context.Background(), true)
	require.Equal(t, "v0.2.2", e.meta.get().LatestTag)
	require.Equal(t, []string{"v0.2.2"}, e.notified)
	// Announced once per tag.
	e.c.scheduled(context.Background(), true)
	require.Equal(t, []string{"v0.2.2"}, e.notified)
}

func TestCheckNow_WithdrawsNoticeNoLongerNewer(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) {
		return updater.Release{Tag: "v0.2.1", URL: "u"}, nil
	})
	e.st.set("v0.3.0-beta.1", "b", "") // announced on the beta channel
	_, err := e.c.checkNow(context.Background())
	require.NoError(t, err)
	tag, _, _ := e.st.get()
	require.Empty(t, tag)
	require.Equal(t, []string{""}, e.notified, "the UI is told the notice is gone")
	// Nothing to withdraw any more.
	_, _ = e.c.checkNow(context.Background())
	require.Equal(t, []string{""}, e.notified)
}

func TestScheduled_WithdrawsBetaAfterSwitchToStable(t *testing.T) {
	e := newChecker(t, "0.2.1", func(context.Context) (updater.Release, error) { return updater.Release{}, errors.New("offline") })
	require.NoError(t, store.SaveMeta(e.meta.path, store.Meta{LatestTag: "v0.3.0-beta.1", LatestURL: "b", LastUpdateCheck: now}))
	e.st.set("v0.3.0-beta.1", "b", "")
	e.c.scheduled(context.Background(), false)
	tag, _, _ := e.st.get()
	require.Empty(t, tag)
	e.c.beta = func() bool { return true }
	e.c.scheduled(context.Background(), false)
	tag, _, _ = e.st.get()
	require.Equal(t, "v0.3.0-beta.1", tag)
}

type recordEmitter struct {
	mu     sync.Mutex
	events []recordedEvent
}

type recordedEvent struct {
	name string
	data any
}

func (r *recordEmitter) Emit(name string, data any) {
	r.mu.Lock()
	r.events = append(r.events, recordedEvent{name: name, data: data})
	r.mu.Unlock()
}

func TestUpdateChecker_PropagatesNotes(t *testing.T) {
	meta := &metaFile{path: filepath.Join(t.TempDir(), "meta.json")}
	st := &updateState{}
	box := app.NewSettingsBox(filepath.Join(t.TempDir(), "settings.json"), store.DefaultSettings())
	em := &recordEmitter{}
	bus := app.NewBus(em)
	var trayTag, trayURL string
	c := newUpdateChecker(meta, st, box, bus, quietLog(), func(tag, url string) {
		trayTag, trayURL = tag, url
	})
	c.current = "0.2.1"
	c.now = func() time.Time { return now }
	c.latest = func(context.Context) (updater.Release, error) {
		return updater.Release{
			Tag:   "v0.2.2",
			URL:   "https://example/v0.2.2",
			Notes: "- Faster startup\n- Fixed DNS leak",
		}, nil
	}

	_, err := c.checkNow(context.Background())
	require.NoError(t, err)

	m := meta.get()
	require.Equal(t, "- Faster startup\n- Fixed DNS leak", m.LatestNotes)
	tag, url, notes := st.get()
	require.Equal(t, "v0.2.2", tag)
	require.Equal(t, "https://example/v0.2.2", url)
	require.Equal(t, "- Faster startup\n- Fixed DNS leak", notes)
	require.Equal(t, "v0.2.2", trayTag)
	require.Equal(t, "https://example/v0.2.2", trayURL)
	require.Len(t, em.events, 1)
	require.Equal(t, app.EventUpdate, em.events[0].name)
	require.Equal(t, app.UpdateInfo{
		Tag:   "v0.2.2",
		URL:   "https://example/v0.2.2",
		Notes: "- Faster startup\n- Fixed DNS leak",
	}, em.events[0].data)
}

func TestMeta_ReopenGUIUIDTakenOnce(t *testing.T) {
	p := testDeps(t)
	c := newCore(t, p, Options{})

	c.SetPostUpdateState(true, 501)
	m := store.LoadMeta(p.Paths.Meta)
	require.True(t, m.ReconnectAfterUpdate)
	require.Equal(t, uint32(501), m.ReopenGUIUID)

	require.Equal(t, uint32(501), c.TakeReopenGUIUID())
	require.Equal(t, uint32(0), c.TakeReopenGUIUID(), "taken once")
	require.Equal(t, uint32(0), store.LoadMeta(p.Paths.Meta).ReopenGUIUID)
	require.True(t, c.ReconnectAfterUpdate(), "reconnect flag remains intact until taken")
	require.False(t, c.ReconnectAfterUpdate(), "reconnect taken once")
}

func TestCore_UpdateAppInfoAndHelpers(t *testing.T) {
	p := testDeps(t)
	p.Paths.Portable = true
	c := newCore(t, p, Options{SelfUpdateCapable: true})
	require.True(t, c.Svc.AppInfo().SelfUpdate)
	require.False(t, c.IsConnected())
	require.Empty(t, c.AnnouncedTag())

	c.checker.announce(updater.Release{
		Tag:   "v0.9.0-beta.6",
		URL:   "https://github.com/hashcott/ghostline/releases/tag/v0.9.0-beta.6",
		Notes: "- In-app self-update",
	})
	require.Equal(t, "v0.9.0-beta.6", c.AnnouncedTag())
	info := c.Svc.AppInfo()
	require.Equal(t, "v0.9.0-beta.6", info.UpdateTag)
	require.Equal(t, "- In-app self-update", info.UpdateNotes)
	require.Equal(t, "portable", info.UpdateKind)
	require.Equal(t, "https://github.com/hashcott/ghostline/releases/download/v0.9.0-beta.6/Ghostline-0.9.0-beta.6-portable.zip", info.UpdateDownloadURL)
}
