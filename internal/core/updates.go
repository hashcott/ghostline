package core

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/brand"
	"github.com/hashcott/ghostline/internal/servers"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/updater"
)

type updateState struct {
	mu              sync.Mutex
	tag, url, notes string
}

func (u *updateState) get() (string, string, string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.tag, u.url, u.notes
}

// set records a newer release and reports whether it was not known yet.
func (u *updateState) set(tag, url, notes string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.tag == tag && u.url == url && u.notes == notes {
		return false
	}
	u.tag, u.url, u.notes = tag, url, notes
	return true
}

// releaseInterval is how often a running app asks for the latest release.
const releaseInterval = 6 * time.Hour

// releaseCheck asks for the latest release at every app start, every
// releaseInterval while running, and whenever no release is remembered yet
// (meta written by v0.1.0/0.1.1 had a recent lastUpdateCheck but no tag, so
// waiting for the interval hid new releases for up to a day). The result is
// remembered in meta so the notice survives restarts and failed checks. ok
// is false when the running version is already current, or when the
// remembered release is a pre-release and beta is off.
func releaseCheck(meta *store.Meta, now time.Time, current string, startup, beta bool, latest func() (updater.Release, error)) (updater.Release, bool) {
	if startup || meta.LatestTag == "" || now.Sub(meta.LastUpdateCheck) >= releaseInterval {
		if r, err := latest(); err == nil {
			meta.LastUpdateCheck = now
			meta.LatestTag, meta.LatestURL, meta.LatestNotes = r.Tag, r.URL, r.Notes
		}
	}
	if meta.LatestTag == "" || !updater.Newer(current, meta.LatestTag) || (!beta && updater.IsPrerelease(meta.LatestTag)) {
		return updater.Release{}, false
	}
	return updater.Release{Tag: meta.LatestTag, URL: meta.LatestURL, Notes: meta.LatestNotes}, true
}

// betaChannel reports whether pre-releases are offered: when the setting is
// on, and always on a beta build, which would otherwise hear of nothing until
// the next regular release.
func betaChannel(current string, on bool) bool { return on || updater.IsPrerelease(current) }

// newUpdateChecker wires the release check to GitHub and the UI.
func newUpdateChecker(meta *metaFile, st *updateState, box *app.SettingsBox, bus *app.Bus, log *slog.Logger, onUpdate func(tag, url string)) *updateChecker {
	client := &http.Client{Timeout: 30 * time.Second}
	beta := func() bool { return betaChannel(brand.Version, box.Get().Updates.Beta) }
	return &updateChecker{
		meta: meta, state: st, current: brand.Version, now: time.Now, beta: beta,
		latest: func(ctx context.Context) (updater.Release, error) {
			r, err := updater.Latest(ctx, client, brand.ReleasesAPI, beta())
			if err != nil {
				log.Info("update check", "code", app.CodeUpdateCheckFailed, "err", err)
			}
			return r, err
		},
		onNewer: func(tag, url, notes string) {
			bus.Emit(app.EventUpdate, app.UpdateInfo{Tag: tag, URL: url, Notes: notes})
			if onUpdate != nil {
				onUpdate(tag, url)
			}
		},
	}
}

// writePair saves a downloaded list and its signature, logging a failure.
// It reports whether both were written.
func writePair(log *slog.Logger, what, path string, data []byte, sigPath string, sig []byte) bool {
	if err := os.WriteFile(path, data, 0o644); err != nil {
		log.Warn(what+": saving the download failed", "path", path, "err", err)
		return false
	}
	if err := os.WriteFile(sigPath, sig, 0o644); err != nil {
		log.Warn(what+": saving the signature failed", "path", sigPath, "err", err)
		return false
	}
	return true
}

// runUpdates performs the background jobs: the release check (at start and
// every 6 hours), the signed server list and the DNSCrypt resolver list
// (daily). Failures are only logged.
func runUpdates(ctx context.Context, paths store.Paths, box *app.SettingsBox, cat *catalog, strats *strategyBox, checker *updateChecker, log *slog.Logger) {
	client := &http.Client{Timeout: 30 * time.Second}
	metaF := checker.meta
	tick := time.NewTicker(releaseInterval)
	defer tick.Stop()
	startup := true
	for {
		now := time.Now()
		s := box.Get()
		if s.Updates.CheckApp {
			checker.scheduled(ctx, startup)
		}
		meta := metaF.get()
		if s.Updates.UpdateServerList && updater.Due(meta.LastServerList, now) {
			if _, raw, sig, err := updater.FetchServerList(ctx, client, brand.ServerListURL, brand.ServerListSigURL, serverListKey()); err != nil {
				code := "SERVERLIST_FETCH_FAILED"
				if errors.Is(err, servers.ErrBadSignature) {
					code = app.CodeServerListBadSig
				}
				log.Info("server list", "code", code, "err", err)
			} else if writePair(log, "server list", paths.ServersRemote, raw, paths.ServersRemoteSig, sig) {
				metaF.update(func(m *store.Meta) { m.LastServerList = now })
				cat.reload()
			}
		}
		if s.Updates.UpdateServerList && updater.Due(meta.LastStrategyList, now) {
			if raw, sig, err := updater.FetchSigned(ctx, client, brand.StrategyListURL, brand.StrategyListSigURL, serverListKey()); err != nil {
				log.Info("strategy list", "code", app.CodeStrategyListInvalid, "err", err)
			} else if writePair(log, "strategy list", paths.DPIStrategies, raw, paths.DPIStrategiesSig, sig) {
				metaF.update(func(m *store.Meta) { m.LastStrategyList = now })
				strats.reload()
			}
		}
		if s.Updates.UpdateServerList && updater.Due(meta.LastDNSCrypt, now) {
			if md, sig, err := updater.FetchDNSCrypt(ctx, client, brand.DNSCryptListURLs, brand.DNSCryptMinisignKey); err != nil {
				log.Info("dnscrypt list", "err", err)
			} else if writePair(log, "dnscrypt list", paths.ServersDNSCrypt, md, paths.ServersDNSCryptSig, sig) {
				metaF.update(func(m *store.Meta) { m.LastDNSCrypt = now })
				cat.reload()
			}
		}
		startup = false
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
