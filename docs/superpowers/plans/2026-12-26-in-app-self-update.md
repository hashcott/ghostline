# In-App Self-Update & Update Modal Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a unified in-app update modal (big full-width `↑ CẬP NHẬT NGAY` CTA, `×`-only dismiss that re-shows next session) with 1-click passwordless macOS self-update (split daemon staging/commit + GUI `/Applications` swap with `osascript` `EPERM` fallback), live download progress on macOS and Windows, and package-aware download + copyable command hints on Linux across all 14 languages.

**Architecture:** Extend `internal/updater`, `internal/core`, `internal/app`, and `internal/rpc` to carry release notes, typed `update:progress` events, kernel-verified peer UID/PID, and a 2-phase macOS daemon staging/commit flow (`PrepareUpdate` → GUI atomic `/Applications/Ghostline.app` swap → `CommitUpdate` → clean quit + `launchd KeepAlive` respawn + `launchctl asuser` reopen). The frontend calls the single existing `Service.InstallUpdate()` binding on both macOS and Windows, renders `UpdateModal` once `terms === "accepted"`, and uses `AppInfo()` metadata for Linux/portable manual download + copyable update commands.

**Tech Stack:** Go 1.27, Wails v3, React 19 + TypeScript + Zustand + Vitest + i18next (14 locales), macOS `diskutil`/`hdiutil`/`ditto`/`codesign`/`launchctl`/`osascript`.

**Spec:** [docs/superpowers/specs/2026-12-26-in-app-self-update-design.md](../specs/2026-12-26-in-app-self-update-design.md)

## Global Constraints

- Zero new Go or npm dependencies (no Sparkle, Squirrel, or external packages); keep Windows `ghostline.exe` within CI `sizecheck -max 5`.
- Daemon downloads exclusively from `brand.ReleasesAPI`, requires valid `ed25519` `SHA256SUMS.sig` (`serverListKey()`), exact version tag match in `SHA256SUMS`, `updater.Newer(current, tag)` anti-downgrade check, byte-for-byte SHA-256 match, and `codesign --verify --deep --strict` on macOS.
- Root download directory is `0700`; macOS verified staging directory (`/Library/Application Support/Ghostline/update`) is `root:wheel` `0755` (read-only to non-root); daemon installs `ghostlined` exclusively from its own root staging directory, never from `/Applications`.
- Reject symlinks on `/Applications` and `/Applications/Ghostline.app` (`os.Lstat`); reopen target is always the fixed constant `/Applications/Ghostline.app`, never read from `meta.json` or RPC.
- Update modal has NO "Later" or "Skip this version" buttons—only `×` (and `Esc` while idle), with dismissal stored strictly in in-memory Zustand state (never `settings.json` or `localStorage`).
- Update checks and `UpdateModal` stay daemon-driven (`terms === "accepted"` only; never shown over `<ServiceError />` / `<Terms />`).
- All 14 locales (`vi`, `en`, `zh`, `zh-TW`, `ru`, `es`, `de`, `ja`, `ko`, `fr`, `tr`, `pt-BR`, `uk`, `ar`) must pass `parity.test.ts` and support RTL (`ar`).
- Never run `sudo` or mutate the host Mac in tests; inject all OS commands/paths via struct fields so unit tests run cleanly as non-root.
- Never include `Co-Authored-By:` or "Generated with" trailers in commit messages; leave untracked `.taste-skill/` untouched.

## Review Focus

1. **Chunked / unknown `Content-Length` download (`Total == -1`)**: GitHub CDN redirects or proxies may omit `Content-Length`; progress reporting must emit `Total: -1, Percent: -1` without divide-by-zero or >100% overflow, and the UI must render an indeterminate bar with downloaded MB only (pinned in Task 1 & Task 7).
2. **Release `body` containing HTML/script tags, markdown links, or huge walls of text**: `SummarizeNotes` must strip markdown/HTML syntax, cap to 6 plain-text lines / 600 chars, and `UpdateModal` must render plain text nodes only—never `dangerouslySetInnerHTML` (pinned in Task 1 & Task 7).
3. **`CommitUpdate` fails after GUI swapped `/Applications/Ghostline.app`**: GUI must immediately roll back `/Applications/.Ghostline.app.old.<pid>` to `/Applications/Ghostline.app`, must NOT call `onQuit()`, and must surface the error in the modal (pinned in Task 5).
4. **User closes modal with `×`, switches channel / receives a NEWER tag (or clicks tray update item)**: modal must immediately reopen on `ui:showUpdate` or when `update.tag` changes to a newer tag, while staying hidden if the same tag re-emits during the same window session (pinned in Task 7).
5. **Pre-release tag formatting for Linux `install.sh` and asset URLs**: `site/install.sh` expects `GHOSTLINE_VERSION` **without** leading `v` (e.g. `0.9.0-beta.6`), and `.deb`/`.rpm` replace `-` with `~` (e.g. `ghostline_0.9.0~beta.6_amd64.deb` vs `ghostline_0.9.0.beta.5_amd64.deb`—check `release.yml` uses `tr - '~'` or actual asset name from `Release.Assets` so URLs never 404!) (pinned in Task 5).

---

### Task 1: Release notes summary, OS asset resolver & download progress (`internal/brand`, `internal/updater`)

**Files:**
- Modify: `internal/brand/brand.go`
- Modify: `internal/updater/release.go`
- Modify: `internal/updater/installer.go`
- Test: `internal/updater/updater_test.go`, `internal/updater/installer_test.go`

**Interfaces:**
- Consumes: existing `updater.Release`, `updater.FetchSigned`, `brand.RepoURL`, `brand.InstallerAsset`
- Produces:
  - `brand.InstallerAssetFor(goos, goarch, tag string) string`
  - `brand.ReleaseDownloadURL(tag, asset string) string`
  - `updater.Release.Notes string` (populated from GitHub API `body` via `updater.SummarizeNotes(body string) string`)
  - `updater.DownloadStage` (`StageVerifying`, `StageDownloading`) and `updater.ProgressFunc func(stage string, downloaded, total int64)`
  - `updater.DownloadInstallerProgress(ctx context.Context, c *http.Client, r updater.Release, asset string, pub ed25519.PublicKey, dir string, onProgress updater.ProgressFunc) (string, error)`

- [ ] **Step 1: Write failing tests in `internal/updater/updater_test.go` and `internal/updater/installer_test.go`**

Add tests asserting:
- `TestSummarizeNotes`: parses bullet lines (`-`, `*`, `•`), strips markdown bold/code/links (`[text](url)` → `text`) and HTML tags (`<b>`, `<script>`), caps at 6 non-empty lines and ≤600 runes, returns `""` for empty input.
- `TestLatest_PopulatesNotes`: GitHub release JSON containing `"body": "## What's Changed\n- Fix **DNS**\n- Add [macOS](https://x)\n"` sets `Release.Notes` via `SummarizeNotes`.
- `TestInstallerAssetFor`: `("windows", "amd64", "v0.9.0-beta.6")` → `"ghostline-amd64-installer.exe"`; `("darwin", "arm64", "v0.9.0-beta.6")` → `"Ghostline-0.9.0-beta.6-macos-arm64.dmg"`; unsupported OS/arch → `""`.
- `TestDownloadInstallerProgress_ReportsStagesAndBytes`: records calls with `("verifying", 0, 0)`, then `("downloading", n, total)` ending with `n == int64(len(body))`; verifies `signedSum` accepts macOS-only `SHA256SUMS` containing `Ghostline-0.3.0-macos-arm64.dmg`.
- `TestDownloadInstallerProgress_UnknownContentLength` *(Review Focus #1)*: serves installer with `Transfer-Encoding: chunked` (no `Content-Length` header via `http.Flusher`); asserts `total == -1` and final `downloaded == int64(len(body))` with no panic.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/updater/...`
Expected: FAIL (missing `SummarizeNotes`, `InstallerAssetFor`, `DownloadInstallerProgress`, `Release.Notes`).

- [ ] **Step 3: Implement in `internal/brand/brand.go`, `internal/updater/release.go`, `internal/updater/installer.go`**

- In `internal/brand/brand.go`: add `InstallerAssetFor(goos, goarch, tag string) string` and `ReleaseDownloadURL(tag, asset string) string` (`RepoURL + "/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(asset)`).
- In `internal/updater/release.go`: add `Notes string` (`json:"notes,omitempty"`) to `Release`, `Body string` (`json:"body"`) to `apiRelease`, populate `Notes: SummarizeNotes(a.Body)` in `apiRelease.release()`, and implement `SummarizeNotes(body string) string` (skips `#` heading lines, strips HTML tags and markdown link/emphasis syntax, takes up to 6 lines, truncates safely at ≤600 runes).
- In `internal/updater/installer.go`:
  - Add `StageVerifying = "verifying"`, `StageDownloading = "downloading"`, and `type ProgressFunc func(stage string, downloaded, total int64)`.
  - Add `"-"+ver+"-macos-"` to `marks` in `signedSum`.
  - Implement `DownloadInstallerProgress(...)` calling `onProgress(StageVerifying, 0, 0)` before `FetchSigned`, and wrapping `resp.Body` with a counting reader that invokes `onProgress(StageDownloading, downloaded, total)` throttled to every ≥100ms or ≥1% change plus a final call on EOF (`total = resp.ContentLength`, `-1` if unknown). Keep `DownloadInstaller(...)` delegating with `nil`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/brand/... ./internal/updater/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/brand/brand.go internal/updater/release.go internal/updater/installer.go internal/updater/updater_test.go internal/updater/installer_test.go
git commit -m "feat(updater): add release notes summary, macOS asset helper, and download progress"
```

---

### Task 2: Update metadata, `update:progress` event & `core` progress/reopen wiring (`internal/store`, `internal/app`, `internal/core`)

**Files:**
- Modify: `internal/store/meta.go`
- Modify: `internal/app/events.go`
- Modify: `internal/app/service.go`
- Modify: `internal/core/updates.go`
- Modify: `internal/core/checkupdate.go`
- Modify: `internal/core/selfupdate.go`
- Modify: `internal/core/core.go`
- Test: `internal/core/selfupdate_test.go`, `internal/core/updates_test.go`, `internal/core/checkupdate_test.go`

**Interfaces:**
- Consumes: Task 1's `updater.Release.Notes`, `updater.DownloadInstallerProgress`, `brand.InstallerAssetFor`, `brand.ReleaseDownloadURL`
- Produces:
  - `store.Meta.LatestNotes string`, `store.Meta.ReopenGUIUID uint32`
  - `app.EventUpdateProgress = "update:progress"` and `app.UpdateProgress{Stage, Tag string; Downloaded, Total int64; Percent int; Error string}`
  - `app.UpdateInfo.Notes string`
  - `app.AppInfo` fields: `UpdateNotes string`, `UpdateDownloadURL string`, `UpdateCommand string`, `UpdateKind string`
  - `core.Options.SelfUpdateCapable bool` (allows daemon on macOS to report `SelfUpdate: true` even when `RunInstaller == nil`)
  - `(*core.Core).TakeReopenGUIUID() uint32`, `(*core.Core).AnnouncedTag() string`, `(*core.Core).IsConnected() bool`, `(*core.Core).SetPostUpdateState(reconnect bool, reopenUID uint32)`

- [ ] **Step 1: Write failing tests in `internal/core/selfupdate_test.go` and `internal/core/checkupdate_test.go`**

Add tests asserting:
- `TestInstall_EmitsProgressStages`: successful `selfUpdater.install` emits `EventUpdateProgress` in order `verifying` → `downloading` (with percent 0..100 or -1 when `total < 0`) → `installing` → `restarting`.
- `TestInstall_RejectsDowngrade`: if announced `tag` is `<= current` (e.g. `v0.2.0` vs `0.2.1`), `install` returns error, emits `error` stage, and never calls `download` or `run`.
- `TestInstall_ErrorEmitsErrorProgress`: failed download emits `EventUpdateProgress{Stage: "error", Error: ...}` and clears `ReconnectAfterUpdate`.
- `TestMeta_ReopenGUIUIDTakenOnce`: `SetPostUpdateState(true, 501)` persists both fields to `meta.json`; `TakeReopenGUIUID()` returns `501` once and `0` on the second call.
- `TestUpdateChecker_PropagatesNotes`: `checkNow` saves `LatestNotes` in `meta.json`, stores it in `updateState`, and emits `UpdateInfo{Tag, URL, Notes}`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/core/...`
Expected: FAIL (missing `UpdateProgress`, `Notes`, `ReopenGUIUID`, `emit` progress).

- [ ] **Step 3: Implement across `internal/store`, `internal/app`, `internal/core`**

- `internal/store/meta.go`: add `LatestNotes string` (`json:"latestNotes,omitempty"`) and `ReopenGUIUID uint32` (`json:"reopenGuiUid,omitempty"`).
- `internal/app/events.go`: add `EventUpdateProgress = "update:progress"`, `UpdateProgress` struct, and `Notes string` (`json:"notes,omitempty"`) on `UpdateInfo`.
- `internal/app/service.go`: add `UpdateNotes`, `UpdateDownloadURL`, `UpdateCommand`, `UpdateKind` (`json:"...,omitempty"`) to `AppInfo`.
- `internal/core/updates.go` & `checkupdate.go`: store `notes` in `updateState`, persist `LatestNotes` in `meta.json`, include `Notes` in `EventUpdate` payload, and add `takeReopenGUIUID()` / `setPostUpdateState(reconnect bool, reopenUID uint32)` on `updateChecker`.
- `internal/core/selfupdate.go`: accept optional `emit func(app.UpdateProgress)`, enforce `updater.Newer(u.checker.current, r.Tag)` before preparing dir/downloading, call `DownloadInstallerProgress` forwarding `verifying`/`downloading` (computing `Percent` as `-1` when `total <= 0`, clamped `0..100` otherwise), emit `installing` before `u.run(path)`, `restarting` after `u.run` returns `nil`, and `error` on failure.
- `internal/core/core.go`: wire `bus.Emit(app.EventUpdateProgress, p)` into `newSelfUpdater`, populate `AppInfo.UpdateNotes`, `AppInfo.SelfUpdate = installUpdate != nil || o.SelfUpdateCapable`, and for Windows portable builds (`paths.Portable && tag != ""`) set `UpdateKind = "portable"` and `UpdateDownloadURL = brand.ReleaseDownloadURL(tag, "Ghostline-"+strings.TrimPrefix(tag, "v")+"-portable.zip")`. Expose `TakeReopenGUIUID()`, `AnnouncedTag()`, `IsConnected()`, and `SetPostUpdateState(reconnect bool, reopenUID uint32)` on `*Core`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/store/... ./internal/app/... ./internal/core/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/store/meta.go internal/app/events.go internal/app/service.go internal/core/updates.go internal/core/checkupdate.go internal/core/selfupdate.go internal/core/core.go internal/core/selfupdate_test.go internal/core/checkupdate_test.go internal/core/updates_test.go
git commit -m "feat(core): stream update progress events, carry release notes, and persist ReopenGUIUID"
```

---

### Task 3: Kernel-verified peer UID & PID on Unix RPC (`internal/rpc`)

**Files:**
- Modify: `internal/rpc/peer_darwin.go`
- Modify: `internal/rpc/peer_linux.go`
- Modify: `internal/rpc/peer_unix.go`
- Modify: `internal/rpc/peer_other.go`
- Modify: `internal/rpc/server.go`
- Test: `internal/rpc/peer_unix_test.go`, `internal/rpc/rpc_test.go`

**Interfaces:**
- Consumes: existing `rpc.Server`, `rpc.AllowGroups`, `golang.org/x/sys/unix`
- Produces:
  - `rpc.Peer` struct (`UID uint32; PID int; Valid bool`)
  - `rpc.CallerUID(ctx context.Context) (uint32, bool)`
  - `rpc.CallerPID(ctx context.Context) (int, bool)`

- [ ] **Step 1: Write failing tests in `internal/rpc/peer_unix_test.go` and `internal/rpc/rpc_test.go`**

Add tests asserting:
- `TestCallerPeer_FromUnixSocket`: connect a real Unix domain socket client to `rpc.Server`; inside the handler, `rpc.CallerUID(ctx)` returns `(uint32(os.Geteuid()), true)` and `rpc.CallerPID(ctx)` returns `(os.Getpid(), true)`.
- `TestCallerPeer_MissingOnNonUnixConn`: on an in-memory `net.Pipe()` connection, `rpc.CallerUID(ctx)` and `rpc.CallerPID(ctx)` return `(0, false)`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/rpc/...`
Expected: FAIL (missing `CallerUID`, `CallerPID`).

- [ ] **Step 3: Implement kernel peer credential propagation in `internal/rpc`**

- `internal/rpc/peer_darwin.go`: add `peerCred(fd int) (Peer, error)` reading `LOCAL_PEERCRED` (`cred.Uid`) and `LOCAL_PEERPID` (`unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)`).
- `internal/rpc/peer_linux.go`: add `peerCred(fd int) (Peer, error)` reading `SO_PEERCRED` (`cred.Uid`, `int(cred.Pid)`).
- `internal/rpc/peer_unix.go`: add `connPeer(c net.Conn) (Peer, bool)` using `(*net.UnixConn).SyscallConn()`; reuse `peerCred` inside `AllowGroups`.
- `internal/rpc/peer_other.go`: add `connPeer(net.Conn) (Peer, bool)` returning `(Peer{}, false)`.
- `internal/rpc/server.go`: store `peer Peer` on `sconn` in `handle()`, and expose `CallerUID(ctx)` / `CallerPID(ctx)` reading from `connKey{}` on `ctx`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/rpc/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/rpc/peer_darwin.go internal/rpc/peer_linux.go internal/rpc/peer_unix.go internal/rpc/peer_other.go internal/rpc/server.go internal/rpc/peer_unix_test.go internal/rpc/rpc_test.go
git commit -m "feat(rpc): expose kernel-verified caller UID and PID in handler context"
```

---

### Task 4: macOS daemon staging, commit, clean restart & GUI reopen (`internal/updater/apply_darwin.go`, `cmd/ghostlined`)

**Files:**
- Create: `internal/updater/apply_darwin.go`
- Create: `internal/updater/apply_darwin_test.go`
- Create: `cmd/ghostlined/update_darwin.go`
- Create: `cmd/ghostlined/update_other.go`
- Create: `cmd/ghostlined/update_darwin_test.go`
- Modify: `cmd/ghostlined/daemon.go`

**Interfaces:**
- Consumes: Task 1 (`brand.InstallerAssetFor`, `updater.ByTag`, `updater.DownloadInstallerProgress`, `updater.Newer`), Task 2 (`app.UpdateProgress`, `Core.AnnouncedTag`, `Core.IsConnected`, `Core.SetPostUpdateState`, `Core.ReconnectAfterUpdate`, `Core.TakeReopenGUIUID`, `core.Options.SelfUpdateCapable`), Task 3 (`rpc.CallerUID`, `rpc.CallerPID`)
- Produces:
  - `updater.StagedUpdate{Tag string; AppPath string}` (JSON `tag`, `appPath`)
  - `updater.DarwinStager` with `Prepare(ctx, tag string) (StagedUpdate, error)`, `Commit(wasConnected bool, callerUID uint32) error`, `Cancel()`, `CleanStale()`
  - Daemon internal RPC methods intercepted in `cmd/ghostlined/daemon.go` (darwin non-`--data-dir` only): `"PrepareUpdate"`, `"CommitUpdate"`, `"CancelStagedUpdate"`

- [ ] **Step 1: Write failing tests in `internal/updater/apply_darwin_test.go` and `cmd/ghostlined/update_darwin_test.go`**

Add tests asserting:
- `TestDarwinStager_PrepareAndCommit`: mocks `byTag`, `download`, `attachDMG`, `detachDMG`, `ditto`, `codesignVerify`; verifies download dir is created `0700`, staging dir `/update` is created `0755`, `Ghostline.app/Contents/{MacOS/Ghostline,MacOS/ghostlined,Info.plist}` validated, `codesignVerify` called, DMG detached & `.dmg` removed, `Commit` copies `ghostlined` **strictly from staging** via atomic temp+rename (`0755`) to `daemonDst`, cleans staging, calls `savePostUpdate(true, 501)`, emits `verifying` → `downloading` → `installing` → `restarting`.
- `TestDarwinStager_RejectsDowngradeAndSymlinks`: rejects `tag <= current` before downloading; rejects a DMG whose `Ghostline.app/Contents/MacOS/ghostlined` is a symlink; leaves `daemonDst` untouched on `codesignVerify` failure and cleans staging.
- `TestDarwinStager_CommitRequiresPrepared`: calling `Commit` without `Prepare` (or after `Cancel`) returns error without touching `daemonDst`.
- `TestDarwinUpdater_WaitForPIDAndReopen`: verifies `waitForExit` returns promptly when target PID exits, sends `SIGTERM` after timeout if still alive; verifies `reopenGUI(501)` runs `/bin/launchctl asuser 501 /usr/bin/open /Applications/Ghostline.app` and skips when `uid == 0`.
- `TestDaemonUpdateHandler_InterceptsInternalMethods`: verifies `"PrepareUpdate"`, `"CommitUpdate"`, `"CancelStagedUpdate"` route to the macOS updater while other methods pass through to `rpc.ServiceHandler`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/updater/... ./cmd/ghostlined/...`
Expected: FAIL (missing `DarwinStager`, `StagedUpdate`, `update_darwin.go`).

- [ ] **Step 3: Implement `internal/updater/apply_darwin.go` and `cmd/ghostlined/update_{darwin,other}.go` + `daemon.go`**

- `internal/updater/apply_darwin.go` (`//go:build darwin`):
  - Implement `DarwinStager` with injectable hooks (`DownloadDir`, `StageDir`, `DaemonDst`, `CurrentVersion`, `ByTag`, `Download`, `AttachDMG`, `DetachDMG`, `Ditto`, `CodesignVerify`, `Emit`, `SavePostUpdate`).
  - Default `attachDMG` prefers `/usr/sbin/diskutil image attach --mountOptions nobrowse --readOnly --mountPoint <mnt> <dmg>` (when `diskutil image attach --help` succeeds) and falls back to `/usr/bin/hdiutil attach -nobrowse -readonly -mountpoint <mnt> <dmg>`.
  - Validate `Ghostline.app` bundle layout with `os.Lstat` (reject symlinks on app dir, `Contents`, `Contents/MacOS`, `Ghostline`, `ghostlined`, `Info.plist`).
  - `Commit` writes `ghostlined` atomically (`tmp` in same dir + `Sync()` + `Chmod(0o755)` + `Rename`) strictly from `StageDir/Ghostline.app/Contents/MacOS/ghostlined`, deletes `StageDir`, calls `SavePostUpdate(wasConnected, callerUID)`, emits `restarting`.
  - `CleanStale()` removes leftover `DownloadDir` and `StageDir` on daemon startup.
- `cmd/ghostlined/update_darwin.go` (`//go:build darwin`):
  - Wire `newDaemonUpdater` only when `a.DataDir == ""` (production launchd layout: `DownloadDir = <DataDir>/update-dl` `0700`, `StageDir = /Library/Application Support/Ghostline/update` `0755`, `DaemonDst = /Library/Application Support/Ghostline/bin/ghostlined`).
  - Wrap `rpc.Handler` to handle `"PrepareUpdate"`, `"CommitUpdate"`, `"CancelStagedUpdate"`. On `"CommitUpdate"` success, spawn goroutine waiting up to 5s for `rpc.CallerPID(ctx)` to exit (with 1 `SIGTERM` + 2s fallback if still alive), then invoke `stopDaemon()` so `runDaemon` cleanly disconnects DNS/DPI, closes socket, exits `0` (`launchd KeepAlive` respawns new binary).
  - Add `reopenGUI(uid uint32, log *slog.Logger)` calling `/bin/launchctl asuser <uid> /usr/bin/open /Applications/Ghostline.app` (with 3 brief retries if WindowServer is waking).
- `cmd/ghostlined/update_other.go` (`//go:build linux`): no-op stubs (`selfUpdateCapable = false`, pass-through handler, no-op reopen).
- `cmd/ghostlined/daemon.go`: pass `SelfUpdateCapable` into `core.Options`, run `CleanStale()` on startup, and after `srv.Serve(l)` starts:
  - Check `afterUpdate := c.ReconnectAfterUpdate()` alongside `StartWithWindows && AutoConnect` so `ghostlined` reconnects automatically after an update while connected.
  - Check `if uid := c.TakeReopenGUIUID(); uid > 0 { go reopenGUI(uid, log) }`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/updater/... ./cmd/ghostlined/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/updater/apply_darwin.go internal/updater/apply_darwin_test.go cmd/ghostlined/update_darwin.go cmd/ghostlined/update_other.go cmd/ghostlined/update_darwin_test.go cmd/ghostlined/daemon.go
git commit -m "feat(darwin): add daemon-side verified update staging, atomic daemon swap, and GUI reopen"
```

---

### Task 5: macOS GUI atomic `/Applications` swap (`EPERM` fallback) & Linux update commands (`internal/rpc/client`, `tools/genrpc`)

**Files:**
- Modify: `tools/genrpc/main.go`
- Regenerate: `internal/rpc/client/service_gen.go`
- Create: `internal/rpc/client/update_darwin.go`
- Create: `internal/rpc/client/update_other.go`
- Create: `internal/rpc/client/update_darwin_test.go`
- Modify: `internal/rpc/client/install_darwin.go`
- Modify: `internal/rpc/client/install_linux.go`
- Modify: `internal/rpc/client/service.go`
- Test: `internal/rpc/client/install_darwin_test.go`, `internal/rpc/client/install_linux_test.go`, `internal/rpc/client/update_darwin_test.go`

**Interfaces:**
- Consumes: Task 1 (`brand.InstallerAssetFor`, `brand.ReleaseDownloadURL`), Task 4 (`"PrepareUpdate"`, `"CommitUpdate"`, `"CancelStagedUpdate"`, `updater.StagedUpdate`)
- Produces:
  - `client.New(socket string, log *slog.Logger, onMode func(mode string), onQuit func()) (*Service, *Conn)` (or `(*Service).SetQuit(fn func())` to keep existing `client.New` callers/tests untouched—prefer `SetQuit(fn func())` for minimal churn!)
  - Hand-written `(*client.Service).InstallUpdate() error` (registered with Wails binding ID `1641376359`)
  - Enriched `(*client.Service).AppInfo() app.AppInfo` with macOS `/Applications` check (`SelfUpdate`, `UpdateKind: "self"|"dmg-manual"`, `UpdateDownloadURL`) and Linux `UpdateKind` (`deb`/`rpm`/`tarball`/`appimage`/`aur`), `UpdateDownloadURL`, `UpdateCommand`

- [ ] **Step 1: Write failing tests in `internal/rpc/client/update_darwin_test.go`, `install_darwin_test.go`, `install_linux_test.go`**

Add tests asserting:
- `TestDarwinSwap_DirectSuccessAndCommit`: mocks `PrepareUpdate` → `ditto` → `codesignVerify` → atomic `rename` (old→backup, new→target) → `CommitUpdate` → remove backup → calls `onQuit()`.
- `TestDarwinSwap_CommitFailsRollsBackApp` *(Review Focus #3)*: `CommitUpdate` returns error after swap succeeded → asserts backup is renamed back to `/Applications/Ghostline.app`, `onQuit` is NOT called, error is returned.
- `TestDarwinSwap_EPERMFallsBackToOsascript`: direct `rename`/`ditto` fails with `os.ErrPermission` (`syscall.EPERM`) → invokes `osascript` admin fallback with staged path, then calls `CommitUpdate` and `onQuit()`. If `osascript` is canceled by user, calls `CancelStagedUpdate`, does NOT call `CommitUpdate` or `onQuit()`.
- `TestDarwinSwap_RejectsSymlinkTarget`: `/Applications/Ghostline.app` is a symlink → aborts, calls `CancelStagedUpdate`, returns error.
- `TestDarwinAppInfo_OutsideApplicationsDisablesSelfUpdate`: exe at `/Volumes/Ghostline/Ghostline.app/Contents/MacOS/Ghostline` → `SelfUpdate == false`, `UpdateKind == "dmg-manual"`, `UpdateDownloadURL` points to `Ghostline-<ver>-macos-arm64.dmg`; exe at `/Applications/Ghostline.app/Contents/MacOS/Ghostline` (with daemon `SelfUpdate: true`) → `SelfUpdate == true`, `UpdateKind == "self"`.
- `TestLinuxAppInfo_UpdateCommandAndDownloadURL` *(Review Focus #5)*:
  - `deb` stable `v0.9.0` → `UpdateKind: "deb"`, `UpdateCommand: "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh"`, `UpdateDownloadURL` uses `ghostline_0.9.0_amd64.deb`.
  - `deb` prerelease `v0.9.0-beta.6` → `UpdateCommand: "GHOSTLINE_VERSION=0.9.0-beta.6 curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh"`, `UpdateDownloadURL` uses `ghostline_0.9.0.beta.6_amd64.deb` (matching `release.yml` deb naming: check `build/linux/Taskfile.yml` before asserting!).
  - `rpm`, `tarball`, `appimage` (`chmod +x Ghostline-<ver>-x86_64.AppImage`), `aur` (`makepkg -si`) all produce exact expected `UpdateKind`, `UpdateCommand`, `UpdateDownloadURL`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/rpc/client/...`
Expected: FAIL (missing `update_darwin.go`, `SetQuit`, enriched `AppInfo`).

- [ ] **Step 3: Implement and regenerate `service_gen.go`**

- Inspect `build/linux/Taskfile.yml` / `.github/workflows/release.yml` to verify exact `.deb` and `.rpm` pre-release filename patterns (`v0.9.0-beta.5` produced `ghostline_0.9.0.beta.5_amd64.deb` and `ghostline-0.9.0.beta.5-1.x86_64.rpm`) and encode the exact helper in `install_linux.go`.
- `tools/genrpc/main.go`: add `"InstallUpdate": true` to `defaultSkip()`.
- Run `go generate ./internal/rpc/client/` to regenerate `internal/rpc/client/service_gen.go` (preserving `RegisterBindingMethodID((*Service).InstallUpdate, 1641376359)`).
- `internal/rpc/client/service.go`: add `onQuit func()` + `SetQuit(fn func())`, add `InstallUpdate() error` delegating to `s.installUpdate()`, and call `s.inst.enrichUpdate(&r)` in `AppInfo()`.
- `internal/rpc/client/update_darwin.go` (`//go:build darwin`): implement `installUpdate()` (calls `PrepareUpdate` → `swapAppBundle` with symlink check, `ditto`, `codesign --verify --deep --strict`, atomic swap, `osascript` fallback on `errors.Is(err, os.ErrPermission)` / `syscall.EPERM` / `syscall.EACCES` → `CommitUpdate` with rollback on error → cleanup backup → `onQuit()`).
- `internal/rpc/client/update_other.go` (`//go:build !darwin`): `installUpdate()` forwards to `s.call(context.Background(), "InstallUpdate", nil)`.
- `internal/rpc/client/install_darwin.go`: add `inApplications()` (using `filepath.EvalSymlinks`) and `enrichUpdate(r *app.AppInfo)`.
- `internal/rpc/client/install_linux.go`: add `enrichUpdate(r *app.AppInfo)` detecting `deb`/`rpm`/`tarball`/`appimage`/`aur` (via `in.info()` + `has("apt-get")`/`has("dnf")`/`has("pacman")` injectable on `installer`) and setting `UpdateKind`, `UpdateDownloadURL`, `UpdateCommand`.

- [ ] **Step 4: Run tests and verify generated code is clean**

Run: `go generate ./internal/rpc/client/ && go test -race -v ./internal/rpc/client/... ./tools/genrpc/...`
Expected: PASS, and `git diff internal/rpc/client/service_gen.go` has no further changes on a second `go generate`.

- [ ] **Step 5: Commit**

```bash
git add tools/genrpc/main.go internal/rpc/client/
git commit -m "feat(client): add macOS atomic app swap with osascript fallback and Linux update metadata"
```

---

### Task 6: Shell event registration, tray `ui:showUpdate` & macOS clean quit (`internal/shell`)

**Files:**
- Modify: `internal/shell/events.go`
- Modify: `internal/shell/eventdecode.go`
- Modify: `internal/shell/ui.go`
- Modify: `internal/shell/client_unix.go`
- Test: `internal/shell/eventdecode_test.go`, `internal/shell/tray_test.go`

**Interfaces:**
- Consumes: Task 2 (`app.EventUpdateProgress`, `app.UpdateProgress`), Task 5 (`(*client.Service).SetQuit`)
- Produces:
  - Wails registered event `"update:progress"` (`app.UpdateProgress`) and frontend signal `"ui:showUpdate"` (plus URL hash `/#update` when creating a new window)

- [ ] **Step 1: Write failing tests in `internal/shell/eventdecode_test.go` and `internal/shell/tray_test.go`**

Add/update tests asserting:
- `TestDecodeEvent_CoversEveryRegisteredEvent`: includes `"EventUpdateProgress": app.EventUpdateProgress`, expects `17` registered events, decodes `"update:progress"` to `app.UpdateProgress`.
- `TestTray_UpdateClickTriggersShowUpdate`: verifies `updItem` label uses `tt.updateLabel(tag)` / `tt.installLabel(tag)` and clicking `updItem` invokes the window-open + `ui:showUpdate` path instead of calling `Browser.OpenURL` directly.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test -v ./internal/shell/...`
Expected: FAIL (missing `EventUpdateProgress` registration / decoder).

- [ ] **Step 3: Implement in `internal/shell`**

- `internal/shell/events.go`: register `application.RegisterEvent[app.UpdateProgress](app.EventUpdateProgress)`.
- `internal/shell/eventdecode.go`: add `app.EventUpdateProgress: dec[app.UpdateProgress]`.
- `internal/shell/ui.go`: add `showUpdate()` (mirrors `openSettings()`—if `u.win == nil` calls `createWindowWithURL("/#update", false)` + `Show()` + `centre()`, else `Show()` + `u.app.Event.Emit("ui:showUpdate", true)` + `Focus()`), and wire `u.updItem.OnClick` to call `u.showUpdate()` on all platforms.
- `internal/shell/client_unix.go`: wire `svc.SetQuit(func() { time.AfterFunc(300*time.Millisecond, func() { if wapp != nil { wapp.Quit() } }) })` and initialize `ui.selfUpdate` from `svc.AppInfo().SelfUpdate` (updating on daemon reconnect if needed).

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test -race -v ./internal/shell/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/shell/events.go internal/shell/eventdecode.go internal/shell/eventdecode_test.go internal/shell/ui.go internal/shell/client_unix.go internal/shell/tray_test.go
git commit -m "feat(shell): register update:progress event, open UpdateModal from tray, and wire macOS quit"
```

---

### Task 7: Frontend `UpdateModal`, store/bridge wiring & `UpdateAction` refactor (`frontend/src`)

**Files:**
- Modify: `frontend/src/app/api.ts`
- Modify: `frontend/src/app/store.ts`
- Modify: `frontend/src/app/bridge.ts`
- Modify: `frontend/src/app/format.ts`
- Create: `frontend/src/components/UpdateModal.tsx`
- Create: `frontend/src/components/UpdateModal.module.css`
- Modify: `frontend/src/components/UpdateAction.tsx`
- Modify: `frontend/src/App.tsx`
- Test: `frontend/src/components/UpdateModal.test.tsx`, `frontend/src/app/bridge.test.ts`, and update any existing `UpdateAction` click expectations in `frontend/src/modes/full/pages/checkupdate.test.tsx` or `frontend/src/modes/simple/SimpleView.test.tsx`

**Interfaces:**
- Consumes: Task 2 (`AppInfo` fields, `UpdateInfo.Notes`, `UpdateProgress`), Task 6 (`"update:progress"`, `"ui:showUpdate"`, `/#update` hash)
- Produces:
  - `<UpdateModal />` rendered in `App.tsx` when `terms === "accepted"`
  - Store actions `openUpdateModal()`, `dismissUpdateModal()`, `setUpdateProgress(p)` (strictly in-memory—never `localStorage`)
  - Refactored `<UpdateAction />` opening `UpdateModal` on click (no `window.confirm`)

- [ ] **Step 1: Write failing Vitest tests in `frontend/src/components/UpdateModal.test.tsx` and `frontend/src/app/bridge.test.ts`**

Add tests asserting:
- Auto-opens when `update` exists and `terms === "accepted"`, does NOT open when `terms !== "accepted"`.
- Has big primary CTA (`updateModal.updateNow`), has `×` close button, has NO "Later" or "Skip" button; clicking `×` closes it without writing anything to `localStorage`; remounting (simulating next window session) shows it again.
- Re-opens immediately when `"ui:showUpdate"` fires or when a newer `update.tag` arrives *(Review Focus #4)*, while staying closed if the same tag re-emits.
- Renders plain-text notes safely even if notes contain `<img src=x onerror=alert(1)>` *(Review Focus #2)*.
- Progress state: clicking primary CTA calls `Service.InstallUpdate()`, locks/hides `×` and ignores `Esc`, displays percent + MB on known `total`, and renders indeterminate progress bar + downloaded MB when `total === -1` *(Review Focus #1)*.
- Error state: rejected `InstallUpdate()` or `stage === "error"` shows error box, full-width Retry CTA, and manual GitHub download button, and re-enables `×`.
- Linux / manual (`selfUpdate: false`): shows detected package badge, full-width Download button calling `Browser.OpenURL(downloadUrl || url)`, and copyable command box (when `command` present) or `/Applications` hint (when `kind === "dmg-manual"`).
- `bridge.test.ts`: handles `"update:progress"`, `"ui:showUpdate"`, and initial `#update` hash.

- [ ] **Step 2: Run Vitest to verify tests fail**

Run: `cd frontend && npx vitest run src/components/UpdateModal.test.tsx src/app/bridge.test.ts`
Expected: FAIL (missing `UpdateModal`, store actions, bridge handlers).

- [ ] **Step 3: Implement frontend store, bridge, `UpdateModal`, `UpdateAction`, and `App.tsx`**

- `frontend/src/app/api.ts`: export `UpdateProgress` from `../../bindings/github.com/hashcott/ghostline/internal/app/models`.
- `frontend/src/app/store.ts`: add `updateProgress: UpdateProgress | null`, `updateModalDismissedTag: string | null`, `updateModalOpen: boolean`, `setUpdateProgress`, `openUpdateModal`, `dismissUpdateModal`; in `setUpdate(u)` reset `updateModalDismissedTag` if `u?.tag` differs from the dismissed tag.
- `frontend/src/app/bridge.ts`: subscribe to `"update:progress"` and `"ui:showUpdate"`; handle initial `#update` hash (calling `openUpdateModal()` and stripping hash via `history.replaceState`). When `"update"` arrives with a new tag, also trigger `refreshInfo()` so Linux/macOS enriched `UpdateDownloadURL` & `UpdateCommand` stay in sync!
- `frontend/src/app/format.ts`: extend `useUpdate()` to return `{ tag, url, notes, downloadUrl, command, kind } | null`.
- `frontend/src/components/UpdateModal.tsx` + `UpdateModal.module.css`:
  - Neon terminal centered modal (`#070d12`, cyan corner brackets via `--corners`, responsive for 380px Simple and Full mode, logical CSS properties for RTL).
  - Implements all 4 states cleanly: Ready (`↑ CẬP NHẬT NGAY` + subtext), Progress (bar + 3 steps + MB), Error (error box + Retry + manual GitHub button), Manual/Linux (Download CTA + `CopyButton` command box / macOS `/Applications` hint).
  - Plain-text bullet rendering (`notes.split("\n")`)—never `dangerouslySetInnerHTML`.
- `frontend/src/components/UpdateAction.tsx`: replace `window.confirm` with `useGhost((s) => s.openUpdateModal)()` so clicking Update in SimpleView or Settings opens `UpdateModal`.
- `frontend/src/App.tsx`: render `{terms === "accepted" && <UpdateModal />}`.

- [ ] **Step 4: Run Vitest to verify tests pass**

Run: `cd frontend && npx vitest run`
Expected: PASS (note: `parity.test.ts` may fail until Task 8 adds keys to all 14 locales; add `en.json` + `vi.json` keys in Task 7 or run targeted tests first and full `parity.test.ts` in Task 8—keep `en.json` and `vi.json` keys added here if `UpdateModal.test.tsx` renders translated text, then finish the other 12 locales in Task 8).

- [ ] **Step 5: Commit**

```bash
git add frontend/src/app/api.ts frontend/src/app/store.ts frontend/src/app/bridge.ts frontend/src/app/bridge.test.ts frontend/src/app/format.ts frontend/src/components/UpdateModal.tsx frontend/src/components/UpdateModal.module.css frontend/src/components/UpdateModal.test.tsx frontend/src/components/UpdateAction.tsx frontend/src/App.tsx frontend/src/i18n/en.json frontend/src/i18n/vi.json
git commit -m "feat(ui): add UpdateModal with live progress, Linux copy command, and single-click CTA"
```

---

### Task 8: 14-language translations & full repository verification (`frontend/src/i18n`)

**Files:**
- Modify: `frontend/src/i18n/{zh,zh-TW,ru,es,de,ja,ko,fr,tr,pt-BR,uk,ar}.json`
- Test: `frontend/src/i18n/parity.test.ts`

**Interfaces:**
- Consumes: exact `updateModal.*` keys introduced in `frontend/src/i18n/en.json` and `vi.json` in Task 7
- Produces: 100% key and `{{placeholder}}` parity across all 14 locales

- [ ] **Step 1: Verify `parity.test.ts` fails for the 12 locales missing new `updateModal.*` keys**

Run: `cd frontend && npx vitest run src/i18n/parity.test.ts`
Expected: FAIL listing missing `updateModal.*` keys in the 12 locales.

- [ ] **Step 2: Translate all new `updateModal.*` keys into the 12 remaining locales**

Update `zh.json`, `zh-TW.json`, `ru.json`, `es.json`, `de.json`, `ja.json`, `ko.json`, `fr.json`, `tr.json`, `pt-BR.json`, `uk.json`, `ar.json` preserving every `{{tag}}`, `{{current}}`, `{{percent}}`, `{{downloaded}}`, `{{total}}`, `{{pkg}}` placeholder verbatim and using natural technical phrasing in each language (with proper Arabic RTL phrasing in `ar.json`).

- [ ] **Step 3: Run full verification suite across Go & frontend**

Run:
```bash
go generate ./internal/rpc/client/ && git diff --exit-code internal/rpc/client/service_gen.go && go vet ./internal/... ./cmd/... ./tools/... && go test -race ./internal/... ./cmd/... ./tools/... && (cd frontend && npx vitest run)
```
Expected: ALL Go vet, Go race tests, generated-code check, and ALL Vitest files (including `parity.test.ts` and `UpdateModal.test.tsx`) PASS with 0 failures.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/i18n/
git commit -m "feat(i18n): add UpdateModal translations across all 14 languages"
```
