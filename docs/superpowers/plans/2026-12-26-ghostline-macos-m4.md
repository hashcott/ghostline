# Ghostline macOS M4 (Packaging, One-Line Install, Release CI, Site & Docs) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Package Ghostline for macOS 26+ (Apple Silicon) as `Ghostline-<ver>-macos-arm64.dmg` (ad-hoc or Developer ID signed/notarized), add the macOS branch to `site/install.sh` (sharing the single one-line install command with Linux), publish the DMG in `release.yml` + signed `SHA256SUMS`, and update the download site, bug form, and documentation.

**Architecture:**
- `build/darwin/` adds `Info.plist.tmpl`, `package.sh` (signing + notarization + DMG assembly), and `Taskfile.yml` (included from root `Taskfile.yml` as `darwin`). `Ghostline.app` bundles `Contents/MacOS/Ghostline`, `Contents/MacOS/ghostlined`, `Contents/Resources/appicon.icns`, and `Contents/Info.plist`.
- `site/install.sh` branches on `uname -s` (`Linux` vs `Darwin`), keeping all shared helpers (`say`, `fail`, `get`, version resolution, `SHA256SUMS` parsing) inside `main()` called on the last line so a truncated download runs nothing.
- `.github/workflows/release.yml` adds a `macos` job (`macos-26`) and includes `*.dmg` in `publish`'s signed `SHA256SUMS`; `.github/workflows/ci.yml` packages a `0.0.0-ci` DMG and runs `build/darwin/ci/install_test.sh` on macOS runners.
- `site/index.html`, `.github/ISSUE_TEMPLATE/bug.yml`, `docs/platforms.md`, `README.md`, `README.vi.md`, `docs/user-guide.md`, `docs/huong-dan-su-dung.md`, and `docs/release-checklist.md` document macOS installation, Gatekeeper handling, and service uninstallation.

**Tech Stack:** POSIX `sh`, Bash, Taskfile v3 (`wails3 task`), macOS built-in tools (`hdiutil`, `ditto`, `codesign`, `xcrun notarytool`, `sips`, `iconutil`, `plutil`, `sw_vers`, `sysctl`, `shasum`), GitHub Actions (`macos-26`), HTML/JS (`site/index.html`).

**Spec:** `docs/superpowers/specs/2026-12-25-ghostline-macos-design.md` (§8, §8.1, §9, and the M4 row of §10) and `docs/superpowers/specs/2026-12-25-ghostline-one-line-install-design.md`.

## Global Constraints

- **Windows and Linux packaging, install scripts, and CI behave exactly as before.** `build/linux/ci/install_test.sh` passes on Linux and macOS.
- macOS 26+ on Apple Silicon (including shells running under Rosetta, detected via `sysctl -n hw.optional.arm64`).
- **No new Go module or npm dependencies**, and no Homebrew requirement for users or packaging scripts.
- Release asset name: `Ghostline-<ver>-macos-arm64.dmg` containing `Ghostline.app` (with `Contents/MacOS/ghostlined` inside) and an `Applications` symlink.
- `site/install.sh` stays POSIX `sh` (`#!/bin/sh`, `set -eu`), English messages, everything inside functions with `main "$@"` on the last line, supports `GHOSTLINE_RELEASES_URL` and `GHOSTLINE_VERSION`, verifies `SHA256SUMS`, copies `Ghostline.app` out of the DMG before swapping `/Applications/Ghostline.app`, calls `sudo` once only for `ghostlined --install-system` (telling the user why beforehand), and keeps the installed app even if the user declines `sudo`.
- Signing supports both: Apple Developer ID (`APPLE_SIGNING_IDENTITY` + optional notarization secrets) and ad-hoc (`codesign --force --sign -`) when secrets are absent.
- **Never** run `sudo` or modify `/Applications` or `/Library/LaunchDaemons` on the development Mac in tests.
- Commits: `type(scope): sentence` on branch `feat/macos`. **Never** add `Co-Authored-By` or "Generated with" trailers.

## Decisions made in this plan

- **Icon generation without Wails CLI dependency:** `build/darwin/Taskfile.yml` builds `appicon.icns` from `build/appicon.png` with macOS's built-in `sips` + `iconutil`, so `darwin:package` works cleanly both with `wails3 task` and standalone `task`.
- **Test hook for `/Applications`:** `site/install.sh` honors `GHOSTLINE_TEST_APPS` (default `/Applications`) alongside `GHOSTLINE_TEST_ROOT` so `build/darwin/ci/install_test.sh` tests real DMG mounting (`hdiutil`) and atomic app replacement into a temp directory without `sudo` or touching `/Applications`.
- **Safe atomic app swap:** Copy `Ghostline.app` from mounted DMG to `$apps/.Ghostline.app.new.$$` via `ditto` first; only after `ditto` succeeds, move existing `$apps/Ghostline.app` to `$apps/.Ghostline.app.old.$$`, move `.new` into `$apps/Ghostline.app`, then remove `.old` (restoring `.old` if the final `mv` fails).

## Review Focus

1. **Shell running under Rosetta (`uname -m` returns `x86_64` on Apple Silicon).** Expected: `site/install.sh` checks `sysctl -n hw.optional.arm64` and accepts Apple Silicon under Rosetta, while refusing genuine Intel Macs (`hw.optional.arm64 != 1`). Test: Task 2, `build/darwin/ci/install_test.sh` (`rosetta` and `intel mac`).
2. **DMG copy fails mid-way during an update.** Expected: existing `/Applications/Ghostline.app` stays completely intact and the staging copy + mounted DMG are cleaned up by the exit trap. Test: Task 2, `build/darwin/ci/install_test.sh` (`copy failure keeps existing app`).
3. **User declines `sudo` or has no `sudo` on macOS.** Expected: `Ghostline.app` remains installed in `/Applications`, exit code is 0, and output explains how to install the background service from the app window. Test: Task 2, `build/darwin/ci/install_test.sh` (`sudo declined keeps app`).
4. **Release does not yet contain a macOS DMG (e.g. `latest` is v0.8.1 before v0.9.0 stable).** Expected: `site/install.sh` reports clearly that version X has no macOS release yet and mentions `GHOSTLINE_VERSION` for beta builds; `site/index.html` falls back gracefully when the latest stable release lacks a `.dmg`. Test: Task 2 (`no macos asset`) & Task 3 (`site/index.html` asset guard).
5. **Pre-release tag in `Info.plist` (`0.9.0-beta.1`).** Expected: `CFBundleShortVersionString` uses the numeric `X.Y.Z` prefix (`0.9.0`) while `CFBundleVersion` carries the full version or valid plist string so `plutil -lint` and macOS LaunchServices accept it cleanly. Test: Task 1, `build/darwin/package_test.sh`.

---

### Task 1: macOS `.app` bundle, signing/notarization, DMG packaging & CI/Release workflows (`build/darwin/`, `Taskfile.yml`, `.github/workflows/`)

**Files:**
- Create: `build/darwin/Info.plist.tmpl`
- Create: `build/darwin/package.sh`
- Create: `build/darwin/Taskfile.yml`
- Create: `build/darwin/package_test.sh`
- Modify: `Taskfile.yml` (include `darwin: ./build/darwin/Taskfile.yml`)
- Modify: `.github/workflows/release.yml` (add `macos` job, include `macos` in `publish` and `*.dmg` in `SHA256SUMS`)
- Modify: `.github/workflows/ci.yml` (`macos` job runs `package_test.sh`, builds `Ghostline-0.0.0-ci-macos-arm64.dmg`, and verifies DMG contents)

**Interfaces:**
- Produces: `wails3 task darwin:package VERSION=<ver>` → `bin/Ghostline-<ver>-macos-arm64.dmg` containing `Ghostline.app` (`Contents/MacOS/Ghostline`, `Contents/MacOS/ghostlined`, `Contents/Resources/appicon.icns`, `Contents/Info.plist`) + `Applications` symlink.
- Produces: `build/darwin/package.sh` supporting env vars `APPLE_SIGNING_IDENTITY` (empty = ad-hoc `--sign -`) and optional notarization (`APPLE_NOTARY_APPLE_ID`, `APPLE_NOTARY_TEAM_ID`, `APPLE_NOTARY_PASSWORD`).

- [ ] **Step 1: Write failing test script `build/darwin/package_test.sh`**

Cover:
- Renders `Info.plist.tmpl` with both `0.9.0` and `0.9.0-beta.1` and validates with `/usr/bin/plutil -lint` (verifying `CFBundleIdentifier == io.github.hashcott.ghostline`, `LSMinimumSystemVersion == 26.0`, `CFBundleShortVersionString == 0.9.0`).
- Runs `build/darwin/package.sh` against tiny dummy executables (`Ghostline`, `ghostlined`) and `build/appicon.png` in a temp output dir (ad-hoc mode), verifies `Ghostline-<ver>-macos-arm64.dmg` is created, mounts it read-only with `hdiutil attach -nobrowse -readonly`, asserts `Ghostline.app/Contents/MacOS/Ghostline`, `Ghostline.app/Contents/MacOS/ghostlined`, `Ghostline.app/Contents/Resources/appicon.icns`, `Ghostline.app/Contents/Info.plist`, and `Applications` symlink exist, verifies `codesign --verify --deep --strict` passes, and detaches cleanly in a `trap`.

- [ ] **Step 2: Run test to verify failure**

Run: `bash build/darwin/package_test.sh`
Expected: FAIL (missing `Info.plist.tmpl` / `package.sh`).

- [ ] **Step 3: Implement `build/darwin/Info.plist.tmpl`, `build/darwin/package.sh`, `build/darwin/Taskfile.yml`, and update `Taskfile.yml`, `.github/workflows/release.yml`, `.github/workflows/ci.yml`**

- `Info.plist.tmpl`: XML plist with `@SHORT_VERSION@` (`${version%%-*}`), `@VERSION@`, `io.github.hashcott.ghostline`, `Ghostline`, `appicon`, `LSMinimumSystemVersion: 26.0`, `NSHighResolutionCapable: true`.
- `package.sh`: builds `.icns` via `sips` + `iconutil`, assembles `Ghostline.app`, signs `ghostlined` first then `Ghostline.app` (`--options runtime --timestamp` when `APPLE_SIGNING_IDENTITY` is set, else `--sign -`), creates compressed UDZO DMG via `hdiutil create`, optionally signs and notarizes + staples the DMG when notarization env vars are set.
- `release.yml`: add `macos` job (`needs: ci`, `runs-on: macos-26`, Go 1.27, Node 24, `wails3@v3.0.0-beta.27`, `npm ci`, `wails3 generate bindings -clean=true -ts -i`, `npm run build`, `wails3 task darwin:package VERSION="${GITHUB_REF_NAME#v}"`, optional Developer ID certificate import when `secrets.APPLE_SIGNING_CERT_P12` is set, upload `bin/*-macos-arm64.dmg` as artifact `macos`). Update `publish` to `needs: [windows, linux, macos]`, download `"{windows,linux,macos}"`, and include `*.dmg` in `SHA256SUMS`.
- `ci.yml`: add `bash build/darwin/package_test.sh` and `wails3 task darwin:package VERSION=0.0.0-ci` + `hdiutil` content verification to `macos` job.

- [ ] **Step 4: Run verification**

Run: `bash build/darwin/package_test.sh`
Expected: PASS (all checks ok, no mounted volumes or temp dirs left behind).

- [ ] **Step 5: Commit**

```bash
git add build/darwin/Info.plist.tmpl build/darwin/package.sh build/darwin/Taskfile.yml build/darwin/package_test.sh Taskfile.yml .github/workflows/release.yml .github/workflows/ci.yml
git commit -m "feat(macos): add app bundle, DMG packaging and release workflow job"
```

---

### Task 2: macOS branch of `site/install.sh` & test suites (`site/install.sh`, `build/linux/ci/install_test.sh`, `build/darwin/ci/install_test.sh`, `.github/workflows/ci.yml`)

**Files:**
- Modify: `site/install.sh`
- Modify: `build/linux/ci/install_test.sh` (update the old `mac` test case so it stays consistent with macOS support)
- Create: `build/darwin/ci/install_test.sh`
- Modify: `.github/workflows/ci.yml` (`macos` job runs `bash build/darwin/ci/install_test.sh` and `bash build/linux/ci/install_test.sh`)

**Interfaces:**
- Produces in `site/install.sh`:
  - `Darwin` branch sharing `site`, `say`, `fail`, `has`, `as_root`, `get`, `resolve_version`, `sha256_file` (`sha256sum` on Linux, `shasum -a 256` fallback on macOS).
  - Test env overrides: `GHOSTLINE_RELEASES_URL`, `GHOSTLINE_VERSION`, `GHOSTLINE_TEST_ROOT`, `GHOSTLINE_TEST_APPS` (default `/Applications`).

- [ ] **Step 1: Write failing tests in `build/darwin/ci/install_test.sh` and update `build/linux/ci/install_test.sh`**

Cover in `build/darwin/ci/install_test.sh` (piped into `sh` with trailing `# end of the script` padding, matching `build/linux/ci/install_test.sh` style):
- `fresh install` (macOS 26.0, `arm64`, real `hdiutil`-built dummy DMG served from `file://` or stubbed `hdiutil`, verifies `Ghostline.app` installed into `$tmp/apps`, `sudo` called once with `.../Ghostline.app/Contents/MacOS/ghostlined --install-system`, output explains why password is needed).
- `update over existing app` (pre-existing `$tmp/apps/Ghostline.app` replaced cleanly with new version).
- `rosetta` (`uname -m` returns `x86_64` while `sysctl -n hw.optional.arm64` returns `1` → accepted and installs arm64 DMG).
- `intel mac` (`uname -m` returns `x86_64`, `hw.optional.arm64` returns `0` → refused with clear Apple Silicon message).
- `macos 15 too old` (`sw_vers -productVersion` returns `15.4` → refused with macOS 26+ message).
- `no macos asset` (`SHA256SUMS` has no `-macos-arm64.dmg` → fails clearly mentioning `GHOSTLINE_VERSION` for beta).
- `bad hash` (corrupted DMG → fails with `checksum mismatch`, existing app untouched).
- `copy failure keeps existing app` (`ditto` fails mid-copy → fails, pre-existing `Ghostline.app` untouched, no `.new`/`.old` staging dirs left behind, DMG detached).
- `sudo declined keeps app` (`sudo` returns non-zero → exits 0, `Ghostline.app` stays installed, output tells user to install the service from the Ghostline window).
- `cut halfway` and `cut before the last line` (does nothing).
- `real hdiutil round-trip` (when running on real Darwin, creates a real tiny DMG with `hdiutil create`, installs from `file://` with real `hdiutil attach`/`detach` + real `ditto` into `$tmp/apps`, stubbing only `sudo`!).

- [ ] **Step 2: Run tests to verify failure**

Run: `bash build/darwin/ci/install_test.sh`
Expected: FAIL (`site/install.sh` still rejects `Darwin`).

- [ ] **Step 3: Implement the `Darwin` branch in `site/install.sh` and wire `install_test.sh` into `.github/workflows/ci.yml`**

- Refactor `main()` cleanly into `install_linux` and `install_macos` helper functions (called from `main()` on the last line; POSIX `sh` only, `sh -n site/install.sh` clean).
- On `Darwin`:
  - Check `sw_vers -productVersion` major version >= 26.
  - Check `uname -m = arm64` OR `sysctl -n hw.optional.arm64 = 1`.
  - Check `curl` present.
  - Resolve version (`GHOSTLINE_VERSION` or `$releases/latest`), download `SHA256SUMS`, match `-macos-arm64.dmg`, download DMG, verify SHA-256 via `shasum -a 256` (or `sha256sum`).
  - Attach DMG read-only at `$tmp/mnt` with `trap` calling `hdiutil detach "$tmp/mnt" -quiet >/dev/null 2>&1 || true; rm -rf "$tmp"` (and cleaning any `.new` staging dir on error).
  - Copy `$tmp/mnt/Ghostline.app` to `$apps/.Ghostline.app.new.$$` via `ditto`, atomically swap with `$apps/Ghostline.app` (backup to `.old.$$`, move `.new.$$` to `Ghostline.app`, remove `.old.$$`, restore `.old.$$` if swap fails).
  - Detach DMG before running `sudo`.
  - Print explanation why administrator password is needed, then run `sudo "$apps/Ghostline.app/Contents/MacOS/ghostlined" --install-system </dev/null` (or direct when `id -u = 0`). If `sudo` fails, print clear guidance that the app is installed in `$apps/Ghostline.app` and can install the service from its window, and exit 0.

- [ ] **Step 4: Run both Linux and macOS install test suites + POSIX syntax check**

Run: `sh -n site/install.sh && bash build/linux/ci/install_test.sh && bash build/darwin/ci/install_test.sh`
Expected: PASS (all cases `ok`, exit 0).

- [ ] **Step 5: Commit**

```bash
git add site/install.sh build/linux/ci/install_test.sh build/darwin/ci/install_test.sh .github/workflows/ci.yml
git commit -m "feat(install): add macOS one-line install branch to site/install.sh"
```

---

### Task 3: Download page (`site/index.html`) & GitHub bug report form (`.github/ISSUE_TEMPLATE/bug.yml`)

**Files:**
- Modify: `site/index.html`
- Modify: `.github/ISSUE_TEMPLATE/bug.yml`

**Interfaces:**
- `site/index.html` supports `os === "mac"` in hero button, `#run` one-line command toggle (`Windows` / `macOS` / `Linux`), macOS 3-step install section (including Gatekeeper *Privacy & Security* guidance for browser-downloaded DMG), `ROWS` entry for `-macos-arm64.dmg`, and launchd note in recovery section.

- [ ] **Step 1: Update `site/index.html` (both VI and EN)**

- Add `<button type="button" data-os="mac">macOS</button>` in `#run`.
- Add `mac: "curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh"` to `RUN`; set initial `runOs = os === "linux" ? "linux" : os === "mac" ? "mac" : "win"`.
- Update `T.vi` and `T.en`:
  - `getMac`: `"Tải cho macOS"` / `"Download for macOS"`
  - `metaMac`: `"macOS 26 trở lên, Apple Silicon. Miễn phí, mã nguồn mở."` / `"macOS 26+, Apple Silicon. Free and open source."`
  - `metaOther`: update to `"Windows, Linux và macOS"` / `"Windows, Linux and macOS"`.
  - `how.mac`: `"Hoặc dán vào Terminal:"` / `"Or paste this into Terminal:"`.
  - `macSteps`: step 1 open DMG and drag `Ghostline.app` to Applications; step 2 Gatekeeper guidance (*Privacy & Security* → *Open Anyway* if macOS warns about an unsigned download from a browser) + open Ghostline and install background service when prompted; step 3 press the power button.
  - `backLinux` (keep key for simplicity, update copy): mention both Linux `systemd` and macOS `launchd`.
  - `rows.macos`: `["macOS 26+ (Apple Silicon)", "File .dmg — kéo Ghostline.app vào Applications."]` / `["macOS 26+ (Apple Silicon)", ".dmg image — drag Ghostline.app to Applications."]`.
- Add `["macos", (n) => n.endsWith("-macos-arm64.dmg")]` to `ROWS`; set `recRow = os === "win" ? "installer" : os === "mac" ? "macos" : pkg`.
- In `render()`:
  - When `os === "mac"`: if `release` has a `-macos-arm64.dmg` asset, wire `#get` directly to its URL with `t.getMac` and version+size in `#meta`; if latest stable does not yet include a `.dmg`, point `#get` to `#all` (or beta link visible right below) with `t.metaMac`.
  - Apply `t.macSteps` when `os === "mac"`; hide `#av` when `os === "linux" || os === "mac"`.

- [ ] **Step 2: Update `.github/ISSUE_TEMPLATE/bug.yml`**

- Add `macOS: sw_vers` to `os-version` description & placeholder.
- Add `macOS (.dmg)` to `package` description (matching `issue.PkgMacOSDMG = "macOS (.dmg)"`).

- [ ] **Step 3: Verify JS syntax and HTML integrity**

Run: `node -e 'const fs=require("fs"),h=fs.readFileSync("site/index.html","utf8"),m=h.match(/<script>([\s\S]*?)<\/script>/); if(!m) process.exit(1); new Function(m[1]); console.log("site/index.html inline JS syntax OK")'`
Expected: `site/index.html inline JS syntax OK`.

- [ ] **Step 4: Commit**

```bash
git add site/index.html .github/ISSUE_TEMPLATE/bug.yml
git commit -m "feat(site): add macOS download, one-line install and bug form option"
```

---

### Task 4: Documentation (`docs/platforms.md`, `README.md`, `README.vi.md`, `docs/user-guide.md`, `docs/huong-dan-su-dung.md`, `docs/release-checklist.md`)

**Files:**
- Modify: `docs/platforms.md`
- Modify: `README.md`
- Modify: `README.vi.md`
- Modify: `docs/user-guide.md`
- Modify: `docs/huong-dan-su-dung.md`
- Modify: `docs/release-checklist.md`

**Interfaces:**
- Exact macOS install command: `curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh` (and `GHOSTLINE_VERSION=<ver>` for beta).
- Exact macOS uninstall command: Settings → Uninstall service / Gỡ dịch vụ, or `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge` (explicitly noting that dragging `Ghostline.app` to Trash does NOT remove the LaunchDaemon).

- [ ] **Step 1: Update `docs/platforms.md`**

Add a **macOS** column covering every row (data paths, `flock`, `networksetup` DNS, `AF_ROUTE` + periodic re-read, clock-skew wake detection, `networksetup` system proxy, `certstore.Unsupported`, `socketfilterfw`, DPI deferred until M2, `launchd` LaunchDaemon + LaunchAgent, DMG packaging in `build/darwin/`, `osascript` admin prompt service buttons, `filekey`, `route`/`arp`/`networksetup` netid, `sysctl`/`lsof` procs, native `MacTitleBarHiddenInset` + template menu bar icon, `depcheck` darwin rules) and list `_darwin.go` files & macOS tests.

- [ ] **Step 2: Update `README.md` & `README.vi.md`**

- Update subtitle, Platform badge (`Windows 10/11 x64 | Linux x86_64 | macOS 26+ arm64`), and add macOS download badge/anchor.
- Add **macOS (Apple Silicon, macOS 26+)** subsection under Install: one-line `curl | sh` command (plus `GHOSTLINE_VERSION=...` note for beta), DMG drag-to-Applications option with Gatekeeper *Privacy & Security* note, update (re-run the command), and uninstall (Settings → Uninstall service or `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge`, noting Trash alone leaves the LaunchDaemon running).
- Update Features & Known limitations accurately: macOS supports encrypted DNS, leak verification (including mid-session VPN detection), local & system proxy, rules/lists, and diagnostic tools; DPI bypass (M2), Fake SNI, and LAN DNS server are not available on macOS in this initial release; iCloud Private Relay / browser DoH bypass system DNS.

- [ ] **Step 3: Update `docs/user-guide.md`, `docs/huong-dan-su-dung.md`, and `docs/release-checklist.md`**

- Add macOS installation, update, Gatekeeper, and uninstall instructions to both user guides (matching `README.md` / `README.vi.md`).
- Add a **Kiểm tra thủ công macOS** section and macOS one-line install checklist items to `docs/release-checklist.md` (covering spec §9: Apple Silicon macOS 26+, `curl | sh` fresh install + update + declined sudo, Gatekeeper on browser-downloaded DMG, Connect/Disconnect + `kill -9` recovery + reboot recovery, VPN detection, system proxy + Application Firewall, uninstall cleanly removes LaunchDaemon & restores DNS).

- [ ] **Step 4: Verify no broken links or formatting issues**

Run: `git diff --check`
Expected: empty output, exit 0.

- [ ] **Step 5: Commit**

```bash
git add docs/platforms.md README.md README.vi.md docs/user-guide.md docs/huong-dan-su-dung.md docs/release-checklist.md
git commit -m "docs(macos): document macOS installation, platform architecture and release checklist"
```
