package core

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/updater"
)

var (
	errNoUpdate    = errors.New("no newer release is announced")
	errNotNewer    = errors.New("release is not newer than current version")
	errInstallBusy = errors.New("an update is already being installed")
)

// selfUpdater installs the announced release from the app: download the
// installer, check it against the signed SHA256SUMS, start it. The host's
// run starts the installer and quits Ghostline; the installer reopens it.
type selfUpdater struct {
	checker *updateChecker
	// dir holds the downloaded installer. It is emptied first and prepared
	// so that only administrators can write to it: the installer runs
	// elevated, and a file a normal program could swap after the check
	// would run as administrator.
	dir       string
	prepare   func(dir string) error
	byTag     func(ctx context.Context, tag string) (updater.Release, error)
	download  func(ctx context.Context, r updater.Release, dir string, onProgress updater.ProgressFunc) (string, error)
	connected func() bool
	run       func(path string) error
	emit      func(app.UpdateProgress)

	mu   sync.Mutex
	busy bool
}

// newSelfUpdater wires GitHub, the release key and the host's run.
func newSelfUpdater(checker *updateChecker, paths store.Paths, secureDir func(string) error, connected func() bool, run func(string) error, emit func(app.UpdateProgress)) *selfUpdater {
	client := &http.Client{} // the context bounds the whole download
	prepare := func(dir string) error { return os.MkdirAll(dir, 0o700) }
	if secureDir != nil {
		prepare = secureDir
	}
	return &selfUpdater{
		checker: checker,
		dir:     filepath.Join(paths.MachineDir, "update"),
		prepare: prepare,
		byTag: func(ctx context.Context, tag string) (updater.Release, error) {
			return updater.ByTag(ctx, client, brand.ReleasesAPI, tag)
		},
		download: func(ctx context.Context, r updater.Release, dir string, onProgress updater.ProgressFunc) (string, error) {
			asset := brand.InstallerAssetFor(runtime.GOOS, runtime.GOARCH, r.Tag)
			if asset == "" {
				return "", updater.ErrNoInstaller
			}
			return updater.DownloadInstallerProgress(ctx, client, r, asset, serverListKey(), dir, onProgress)
		},
		connected: connected,
		run:       run,
		emit:      emit,
	}
}

func (u *selfUpdater) notify(p app.UpdateProgress) {
	if u.emit != nil {
		u.emit(p)
	}
}

func downloadPercent(downloaded, total int64) int {
	if total <= 0 {
		return -1
	}
	if downloaded <= 0 {
		return 0
	}
	if downloaded >= total {
		return 100
	}
	pct := int(float64(downloaded) * 100 / float64(total))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// install downloads, checks and starts the installer of the announced
// release. When Ghostline is connected it remembers to connect again after
// the update.
func (u *selfUpdater) install(ctx context.Context) error {
	u.mu.Lock()
	if u.busy {
		u.mu.Unlock()
		return errInstallBusy
	}
	u.busy = true
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		u.busy = false
		u.mu.Unlock()
	}()

	tag, _, _ := u.checker.state.get()
	if tag == "" {
		u.notify(app.UpdateProgress{Stage: "error", Error: errNoUpdate.Error()})
		return errNoUpdate
	}
	fail := func(err error) error {
		u.notify(app.UpdateProgress{Stage: "error", Tag: tag, Error: err.Error()})
		return err
	}
	if !updater.Newer(u.checker.current, tag) {
		return fail(errNotNewer)
	}
	r, err := u.byTag(ctx, tag)
	if err != nil {
		return fail(err)
	}
	if !updater.Newer(u.checker.current, r.Tag) {
		return fail(errNotNewer)
	}
	tag = r.Tag
	if err := os.RemoveAll(u.dir); err != nil {
		return fail(err)
	}
	if err := u.prepare(u.dir); err != nil {
		return fail(err)
	}
	onProgress := func(stage string, downloaded, total int64) {
		p := app.UpdateProgress{
			Stage:      stage,
			Tag:        r.Tag,
			Downloaded: downloaded,
			Total:      total,
		}
		if stage == updater.StageDownloading {
			p.Percent = downloadPercent(downloaded, total)
		}
		u.notify(p)
	}
	path, err := u.download(ctx, r, u.dir, onProgress)
	if err != nil {
		u.checker.meta.update(func(m *store.Meta) { m.ReconnectAfterUpdate = false })
		return fail(err)
	}
	reconnect := u.connected()
	u.checker.meta.update(func(m *store.Meta) { m.ReconnectAfterUpdate = reconnect })
	u.notify(app.UpdateProgress{Stage: "installing", Tag: r.Tag, Percent: 100})
	if err := u.run(path); err != nil {
		u.checker.meta.update(func(m *store.Meta) { m.ReconnectAfterUpdate = false })
		return fail(err)
	}
	u.notify(app.UpdateProgress{Stage: "restarting", Tag: r.Tag, Percent: 100})
	return nil
}
