package core

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/updater"
	"github.com/stretchr/testify/require"
)

type selfUpdateEnv struct {
	u         *selfUpdater
	checker   *checkerEnv
	ran       []string
	runErr    error
	connected bool
	progress  []app.UpdateProgress
}

func newSelfUpdate(t *testing.T) *selfUpdateEnv {
	e := &selfUpdateEnv{checker: newChecker(t, "0.2.1", nil)}
	dir := filepath.Join(t.TempDir(), "update")
	e.u = &selfUpdater{
		checker: e.checker.c,
		dir:     dir,
		prepare: func(string) error { return nil },
		byTag: func(_ context.Context, tag string) (updater.Release, error) {
			return updater.Release{Tag: tag}, nil
		},
		download: func(_ context.Context, r updater.Release, d string, onProgress updater.ProgressFunc) (string, error) {
			if onProgress != nil {
				onProgress(updater.StageVerifying, 0, 0)
				onProgress(updater.StageDownloading, 100, 100)
			}
			return filepath.Join(d, "setup-"+r.Tag+".exe"), nil
		},
		connected: func() bool { return e.connected },
		run: func(path string) error {
			e.ran = append(e.ran, path)
			return e.runErr
		},
		emit: func(p app.UpdateProgress) {
			e.progress = append(e.progress, p)
		},
	}
	return e
}

func TestInstall_RunsTheAnnouncedRelease(t *testing.T) {
	e := newSelfUpdate(t)
	e.connected = true
	e.checker.st.set("v0.2.2", "u", "")
	require.NoError(t, e.u.install(context.Background()))
	require.Equal(t, []string{filepath.Join(e.u.dir, "setup-v0.2.2.exe")}, e.ran)
	require.True(t, e.checker.meta.get().ReconnectAfterUpdate)
	require.True(t, e.checker.c.takeReconnect())
	require.False(t, e.checker.c.takeReconnect(), "taken once")
}

func TestInstall_NotConnectedDoesNotReconnect(t *testing.T) {
	e := newSelfUpdate(t)
	e.checker.st.set("v0.2.2", "u", "")
	require.NoError(t, e.u.install(context.Background()))
	require.False(t, e.checker.meta.get().ReconnectAfterUpdate)
}

func TestInstall_NoNotice(t *testing.T) {
	e := newSelfUpdate(t)
	require.Error(t, e.u.install(context.Background()))
	require.Empty(t, e.ran)
}

func TestInstall_DownloadFailsNothingRuns(t *testing.T) {
	e := newSelfUpdate(t)
	e.connected = true
	e.checker.st.set("v0.2.2", "u", "")
	e.u.download = func(context.Context, updater.Release, string, updater.ProgressFunc) (string, error) {
		return "", updater.ErrChecksum
	}
	require.ErrorIs(t, e.u.install(context.Background()), updater.ErrChecksum)
	require.Empty(t, e.ran)
	require.False(t, e.checker.meta.get().ReconnectAfterUpdate)
}

func TestInstall_RunFailsClearsReconnect(t *testing.T) {
	e := newSelfUpdate(t)
	e.connected = true
	e.checker.st.set("v0.2.2", "u", "")
	e.runErr = errors.New("blocked")
	require.Error(t, e.u.install(context.Background()))
	require.False(t, e.checker.meta.get().ReconnectAfterUpdate)
}

func TestInstall_OneAtATime(t *testing.T) {
	e := newSelfUpdate(t)
	e.checker.st.set("v0.2.2", "u", "")
	started, release := make(chan struct{}), make(chan struct{})
	e.u.download = func(_ context.Context, r updater.Release, d string, _ updater.ProgressFunc) (string, error) {
		close(started)
		<-release
		return filepath.Join(d, "x.exe"), nil
	}
	done := make(chan error)
	go func() { done <- e.u.install(context.Background()) }()
	<-started
	require.ErrorIs(t, e.u.install(context.Background()), errInstallBusy)
	close(release)
	require.NoError(t, <-done)
}

func TestInstall_EmitsProgressStages(t *testing.T) {
	e := newSelfUpdate(t)
	e.checker.st.set("v0.2.2", "u", "")
	e.u.download = func(_ context.Context, r updater.Release, d string, onProgress updater.ProgressFunc) (string, error) {
		onProgress(updater.StageVerifying, 0, 0)
		onProgress(updater.StageDownloading, 0, 200)
		onProgress(updater.StageDownloading, 50, 200)
		onProgress(updater.StageDownloading, 128, -1)
		onProgress(updater.StageDownloading, 200, 200)
		return filepath.Join(d, "setup-"+r.Tag+".exe"), nil
	}
	require.NoError(t, e.u.install(context.Background()))
	require.Equal(t, []app.UpdateProgress{
		{Stage: "verifying", Tag: "v0.2.2", Downloaded: 0, Total: 0, Percent: 0},
		{Stage: "downloading", Tag: "v0.2.2", Downloaded: 0, Total: 200, Percent: 0},
		{Stage: "downloading", Tag: "v0.2.2", Downloaded: 50, Total: 200, Percent: 25},
		{Stage: "downloading", Tag: "v0.2.2", Downloaded: 128, Total: -1, Percent: -1},
		{Stage: "downloading", Tag: "v0.2.2", Downloaded: 200, Total: 200, Percent: 100},
		{Stage: "installing", Tag: "v0.2.2", Percent: 100},
		{Stage: "restarting", Tag: "v0.2.2", Percent: 100},
	}, e.progress)
}

func TestInstall_RejectsDowngrade(t *testing.T) {
	for _, tc := range []struct {
		name      string
		announced string
		fetched   string
	}{
		{name: "older announced tag", announced: "v0.2.0", fetched: "v0.2.0"},
		{name: "equal announced tag", announced: "v0.2.1", fetched: "v0.2.1"},
		{name: "spoofed older release from byTag", announced: "v0.2.2", fetched: "v0.2.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newSelfUpdate(t)
			e.checker.st.set(tc.announced, "u", "")
			e.u.byTag = func(_ context.Context, _ string) (updater.Release, error) {
				return updater.Release{Tag: tc.fetched}, nil
			}
			downloadCalled := false
			e.u.download = func(context.Context, updater.Release, string, updater.ProgressFunc) (string, error) {
				downloadCalled = true
				return "", nil
			}
			err := e.u.install(context.Background())
			require.Error(t, err)
			require.False(t, downloadCalled, "download must not be called for non-newer tag")
			require.Empty(t, e.ran, "run must not be called for non-newer tag")
			require.NotEmpty(t, e.progress)
			last := e.progress[len(e.progress)-1]
			require.Equal(t, "error", last.Stage)
			require.NotEmpty(t, last.Error)
		})
	}
}

func TestInstall_ErrorEmitsErrorProgress(t *testing.T) {
	e := newSelfUpdate(t)
	e.connected = true
	e.checker.meta.update(func(m *store.Meta) { m.ReconnectAfterUpdate = true })
	e.checker.st.set("v0.2.2", "u", "")
	e.u.download = func(_ context.Context, _ updater.Release, _ string, onProgress updater.ProgressFunc) (string, error) {
		onProgress(updater.StageVerifying, 0, 0)
		return "", updater.ErrChecksum
	}
	err := e.u.install(context.Background())
	require.ErrorIs(t, err, updater.ErrChecksum)
	require.False(t, e.checker.meta.get().ReconnectAfterUpdate)
	require.Equal(t, []app.UpdateProgress{
		{Stage: "verifying", Tag: "v0.2.2", Percent: 0},
		{Stage: "error", Tag: "v0.2.2", Error: updater.ErrChecksum.Error()},
	}, e.progress)
}
