# Ghostline macOS M3 (GUI & OS Integration) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `Ghostline.app` builds and runs on macOS 26+ (Apple Silicon) over `ghostlined`: native macOS titlebar buttons, template menu bar icon, GUI service install/start/uninstall via macOS admin prompt, real system proxy (`networksetup`), Application Firewall (`socketfilterfw`), network identity (`route`/`arp`/saved Wi-Fi), capability-driven hiding of unsupported pages (Fake SNI, DNS server, and DPI while M2 is deferred), and macOS wording (`en.darwin.json` / `vi.darwin.json`).

**Architecture:**
- Three real macOS backends replace the M1 `Unsupported` stubs in `internal/platform/platform_darwin.go`: `sysproxy.NewMacOS()` (`networksetup` across active non-VPN services), `firewall.NewMacOS(exe, dataDir)` (`socketfilterfw` only when enabled), and `netid.NewMacOS()` (`route`/`arp`/`networksetup`).
- `internal/shell` shares the daemon-client GUI (`client_unix.go`, `uifiles_unix.go`) between Linux and macOS, with small `_darwin.go` files for Wails macOS options (`MacTitleBarHiddenInset`, `ApplicationShouldHandleReopen`), monochrome template menu bar icon, LaunchAgent login item, and `~/Library/Application Support/Ghostline/logs`.
- `internal/rpc/client/install_darwin.go` installs, starts, updates, and uninstalls `ghostlined` via `osascript` admin prompt (arguments passed via `argv`, never string-interpolated).
- Capability flags on `app.AppInfo` (`Certs`, `DPI`, `NativeWindowControls`) drive UI visibility and window chrome without OS checks in React components; `en.darwin.json` and `vi.darwin.json` override platform wording.

**Tech Stack:** Go (go.mod 1.26.8, CI 1.27), Wails v3 (`v3.0.0-beta.27`), React/TypeScript/Vitest, macOS system tools (`/usr/sbin/networksetup`, `/usr/sbin/scutil`, `/usr/libexec/ApplicationFirewall/socketfilterfw`, `/sbin/route`, `/usr/sbin/arp`, `/usr/bin/osascript`, `/usr/bin/sw_vers`).

**Spec:** `docs/superpowers/specs/2026-12-25-ghostline-macos-design.md` (§4, §7, §8 service install/uninstall, §9, and the M3 row of §10). M4 (DMG packaging, `site/install.sh` macOS branch, signing, release CI, download page, docs) follows in a separate plan once M3 produces a working app.

## Global Constraints

- **Windows and Linux behave exactly as before.** All existing Go and frontend tests pass without regression.
- macOS 26+ on Apple Silicon. `ghostlined` continues to build with `CGO_ENABLED=0`; the GUI binary (`.`) uses cgo for Wails on macOS.
- **No new Go module or npm dependencies.**
- Shared Go code never reads `runtime.GOOS`; React components never branch on OS name (use backend capability flags and `i18n` platform bundles). Logic lives in unsuffixed files; `_darwin.go` files only call the system.
- Code shared by Linux and macOS goes in files tagged `//go:build linux || darwin`.
- Every system command runs by absolute path with a 10 s timeout. Parse output by structure (`key: value`, `(State = N)`, tab-indented lines, `** Error`), never by localised English prose.
- Paths: daemon data `/Library/Application Support/Ghostline/data`, daemon bin `/Library/Application Support/Ghostline/bin/ghostlined`, LaunchDaemon `/Library/LaunchDaemons/io.github.hashcott.ghostline.plist`, GUI logs `~/Library/Application Support/Ghostline/logs`, GUI login item `~/Library/LaunchAgents/io.github.hashcott.ghostline.gui.plist`.
- **Never** run `sudo` or mutate the development Mac's real DNS, proxy, firewall, or launchd in automated runs. Unit tests mock every system command.
- Commits: `type(scope): sentence` on branch `feat/macos`. **Never** add `Co-Authored-By` or "Generated with" trailers.

## Decisions made in this plan

- **DPI visibility while M2 is deferred (spec §2, §7):** `AppInfo.DPI` is `len(dpiMgr.Engines()) > 0` (`false` on macOS until M2 lands). When `info.dpi === false`, the Full view hides the DPI sidebar item, the tray hides the DPI checkbox, and Simple view's ProtectionLevels only offers DNS-only / Proxy / Custom (never attempting to enable a non-existent DPI engine). When M2 adds SpoofDPI to `platform_darwin.go`, `AppInfo.DPI` automatically flips to `true`.
- **`UninstallService` button placement (spec §7, §8):** Shown in Settings → Rescue panel whenever `ServiceInstall().CanUninstall` is true (macOS when the LaunchDaemon plist exists), guarded by a confirmation dialog.
- **macOS system proxy `Watch`:** Polls active services every 5 s (same pattern as `sysdns` periodic DNS re-check) and calls `onChange` when `IsOurs` flips, rather than adding a cgo `SCDynamicStore` dependency to `ghostlined`.
- **Template tray icon status:** `icon.RingTemplate(active bool, size int)` renders a monochrome black ring (44×44 for 22pt@2x): solid centre dot when protected/degraded, open ring without centre dot when disconnected/error, passed to `tray.SetTemplateIcon(...)` so macOS tints it for light and dark menu bars.

## Review Focus

1. **`networksetup` exits 0 with `** Error` or ignores a proxy change on a locked profile.** Expected: `Apply` reads back every managed service and returns an error if the proxy is not enabled at `addr`. Test: Task 1, `TestMacOSProxy_ApplyReadsBackAndFailsOnError`.
2. **User changes proxy settings manually in System Settings while connected.** Expected: `RestoreIfOurs` leaves that service's manual proxy untouched and only restores services still pointing at Ghostline. Test: Task 1, `TestMacOSProxy_RestoreIfOursKeepsUserChange`.
3. **macOS Application Firewall is turned off (`State = 0`), or `ghostlined` was already allowed before Ghostline ran.** Expected: `Add` does nothing when State = 0; `Delete` does not remove an entry Ghostline did not add. Test: Task 2, `TestMacOSFirewall_OffIsNoopAndKeepsPreexisting`.
4. **App bundle path contains spaces or quotes (e.g. `/Users/Harry's Mac/Applications/Ghostline.app`).** Expected: `osascript` receives the shell command via `argv` with single-quoted POSIX escaping, never broken or injectable AppleScript string interpolation. Test: Task 4, `TestDarwinInstaller_QuotesSpecialPath`.
5. **macOS `arp -n` prints unpadded hex bytes (`4:5f:a6:57:15:9b`) and Wi-Fi SSIDs contain spaces or emoji (`Cheese🍒`).** Expected: `NetworkKey` normalises the MAC to lowercase zero-padded `04:5f:a6:57:15:9b`; `WifiNames` preserves spaces and Unicode verbatim. Test: Task 3, `TestMacOSNetID_NormalisesMACAndPreservesUnicodeSSID`.

## What was checked before writing this

Verified on macOS 27.2.1 with read-only commands:

| Fact | Consequence |
|---|---|
| `networksetup -getwebproxy <svc>` prints `Enabled: No`, `Server: `, `Port: 0`; `-getautoproxyurl` prints `URL: (null)` and `Enabled: No`; `-getproxybypassdomains` prints one entry per line | Parse by `Key: Value` prefix; treat `(null)` as empty URL; skip localised `"There aren't any..."` sentence by checking lines with no spaces |
| `/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate` prints `Firewall is enabled. (State = 1)` | Match regex `\(State = (\d+)\)` rather than English text |
| `route -n get default` prints `gateway: <ip>` and `interface: <dev>`; `arp -n <ip>` prints `? (<ip>) at 4:5f:a6:57:15:9b on en0 ...` | Zero-pad each hex octet before passing to `scanner.NetworkKey` |
| `networksetup -listallhardwareports` lists `Hardware Port: Wi-Fi` followed by `Device: en0`; `-listpreferredwirelessnetworks en0` prints a header line then `\t<SSID>` lines | Find device by `Hardware Port:` block; keep only `\t`-prefixed lines trimmed of leading `\t` |
| Wails v3.0.0-beta.27 exposes `MacOptions.ApplicationShouldTerminateAfterLastWindowClosed`, `MacWindow.TitleBar: application.MacTitleBarHiddenInset`, `MacWindow.Appearance: application.NSAppearanceNameDarkAqua`, `SystemTray.SetTemplateIcon`, and `events.Mac.ApplicationShouldHandleReopen` | Use these exact symbols in `internal/shell/*_darwin.go` |

---

### Task 1: macOS system proxy backend (`internal/model`, `internal/sysproxy`)

**Files:**
- Modify: `internal/model/proxy.go`
- Modify: `internal/sysproxy/bypass.go`
- Create: `internal/sysproxy/macos.go`
- Create: `internal/sysproxy/macos_darwin.go`
- Create: `internal/sysproxy/macos_test.go`

**Interfaces:**
- Produces in `internal/model`: `MacOSProxy`, `MacOSServiceProxy`, `MacOSProxyEntry`, `MacOSAutoProxy`, plus `ProxySnapshot.MacOS *MacOSProxy` (`json:"macos,omitempty"`, `Backend: "macos"`).
- Produces in `internal/sysproxy`:
  - `BypassMacOS() []string` returning `[]string{"localhost", "127.0.0.0/8", "::1", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "*.local", "169.254/16"}`
  - `NewMacOS() Backend` (in `macos_darwin.go`) wired to `/usr/sbin/networksetup` and `/usr/sbin/scutil` with 10 s command timeout.

- [ ] **Step 1: Write failing tests in `internal/sysproxy/macos_test.go`**

Cover:
- `TestMacOSProxy_SnapshotAndExisting`: records web, secureweb, socks, autoproxy, and bypass for active non-VPN services (skipping disabled `(*)` and VPN services); `Existing` detects enabled proxy or PAC URL; if a service already points at `ours` (crash leftover), snapshot stores disabled state instead of `ours`.
- `TestMacOSProxy_ApplyReadsBackAndFailsOnError`: sets web, secureweb, socks, and `BypassMacOS()` on every managed service, verifies read-back; fails when `networksetup` prints `** Error` (exit 0) or read-back does not match `addr`.
- `TestMacOSProxy_RestoreIfOursKeepsUserChange`: restores services still pointing at `addr` (clearing bypass with `"Empty"` when originally empty), leaves a service alone when the user changed its server to another address, and restores when current state is unreadable.
- `TestMacOSProxy_Info`: returns `Info{Desktop: "", Supported: true}`.
- Round-trip JSON marshaling of `model.ProxySnapshot{Backend: "macos", MacOS: ...}`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/sysproxy/... ./internal/model/...`
Expected: FAIL (undefined `MacOSProxy`, `BypassMacOS`, `newMacOS`).

- [ ] **Step 3: Add `MacOSProxy` structs to `internal/model/proxy.go` and `BypassMacOS()` to `internal/sysproxy/bypass.go`**

In `internal/model/proxy.go`:
```go
type MacOSProxy struct {
	Services map[string]MacOSServiceProxy `json:"services"`
}
type MacOSServiceProxy struct {
	Web       MacOSProxyEntry `json:"web"`
	SecureWeb MacOSProxyEntry `json:"secureWeb"`
	SOCKS     MacOSProxyEntry `json:"socks"`
	AutoProxy MacOSAutoProxy  `json:"autoProxy"`
	Bypass    []string        `json:"bypass,omitempty"`
}
type MacOSProxyEntry struct {
	Enabled bool   `json:"enabled"`
	Server  string `json:"server,omitempty"`
	Port    int    `json:"port,omitempty"`
}
type MacOSAutoProxy struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url,omitempty"`
}
```
Add `MacOS *MacOSProxy` field to `ProxySnapshot`.

- [ ] **Step 4: Implement `internal/sysproxy/macos.go` and `internal/sysproxy/macos_darwin.go`**

- `macosAPI` interface (for unit tests): `ActiveServices() ([]string, error)`, `Get(service string) (model.MacOSServiceProxy, error)`, `Set(service string, host string, port int, bypass []string) error`, `Restore(service string, saved model.MacOSServiceProxy) error`.
- `newMacOS(api macosAPI, pollInterval time.Duration) Backend` in `macos.go`.
- `Watch(onChange func())`: starts a goroutine ticking every `pollInterval` (default `5 * time.Second`) that invokes `onChange` when the proxy state changes; returns `stop` closing the channel and waiting for the goroutine.
- `macos_darwin.go`: `NewMacOS() Backend` using `/usr/sbin/networksetup` and `/usr/sbin/scutil` (skipping disabled services and VPN interface types `VPN`/`IPSec`/`PPP+L2TP|PPTP`, checking `** Error` on exit 0, parsing `Enabled:`/`Server:`/`Port:`/`URL:` by prefix).

- [ ] **Step 5: Run tests to verify pass**

Run: `go test -race ./internal/sysproxy/... ./internal/model/...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/model/proxy.go internal/sysproxy/bypass.go internal/sysproxy/macos.go internal/sysproxy/macos_darwin.go internal/sysproxy/macos_test.go
git commit -m "feat(sysproxy): add macOS networksetup system proxy backend"
```

---

### Task 2: macOS Application Firewall manager (`internal/firewall`)

**Files:**
- Create: `internal/firewall/macos.go`
- Create: `internal/firewall/macos_darwin.go`
- Create: `internal/firewall/macos_test.go`

**Interfaces:**
- Produces in `internal/firewall`: `NewMacOS(exe, dataDir string) Manager` (in `macos_darwin.go`) implementing `firewall.Manager`.

- [ ] **Step 1: Write failing tests in `internal/firewall/macos_test.go`**

Cover:
- `TestMacOSFirewall_OffIsNoopAndKeepsPreexisting`:
  - When `--getglobalstate` returns `Firewall is disabled. (State = 0)`, `Add` and `Delete` do not invoke `--add`, `--unblockapp`, or `--remove`.
  - When `--getglobalstate` returns `State = 1` and `--listapps` already contains `exe` with `Allow`, `Add` records nothing to clean up and `Delete` does not call `--remove`.
- `TestMacOSFirewall_AddAndDeleteLifecycle`:
  - When `State = 1` and `exe` is not listed, `Add(port)` calls `--add <exe>` and `--unblockapp <exe>`, persists a marker file in `dataDir`, and `Delete()` calls `--remove <exe>` and removes the marker.
  - `AddNamed` / `DeleteNamed` tracks active rule names; `--remove` only runs once the last Ghostline rule is removed (and ignores `Block: true` rules).
  - `IsPublicNetwork()` returns `false, nil`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/firewall/...`
Expected: FAIL (undefined `newMacOS`).

- [ ] **Step 3: Implement `internal/firewall/macos.go` and `internal/firewall/macos_darwin.go`**

- `socketFilterFW` path: `/usr/libexec/ApplicationFirewall/socketfilterfw`, 10 s command timeout.
- Parse global state with `regexp.MustCompile(`\(State = (\d+)\)`)`; enabled when state >= 1.
- Marker file `filepath.Join(dataDir, "firewall-macos.json")` tracks `{AddedExe: bool, Rules: []string}` so cleanup survives a daemon restart.

- [ ] **Step 4: Run tests to verify pass**

Run: `go test -race ./internal/firewall/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/firewall/macos.go internal/firewall/macos_darwin.go internal/firewall/macos_test.go
git commit -m "feat(firewall): add macOS Application Firewall manager"
```

---

### Task 3: macOS network identity & Wi-Fi (`internal/netid`, `internal/platform`)

**Files:**
- Create: `internal/netid/macos.go`
- Create: `internal/netid/macos_darwin.go`
- Create: `internal/netid/macos_test.go`
- Modify: `internal/platform/platform_darwin.go`
- Modify: `internal/platform/platform_darwin_test.go`

**Interfaces:**
- Produces in `internal/netid`: `NewMacOS() Source` (in `macos_darwin.go`) implementing `netid.Source`.
- Consumes in `internal/platform/platform_darwin.go`: `sysproxy.NewMacOS()`, `firewall.NewMacOS(exe, paths.DataDir)`, `netid.NewMacOS()`.

- [ ] **Step 1: Write failing tests in `internal/netid/macos_test.go`**

Cover:
- `TestMacOSNetID_NormalisesMACAndPreservesUnicodeSSID`:
  - `route -n get default` yielding `gateway: 192.168.2.1` + `arp -n 192.168.2.1` yielding `? (192.168.2.1) at 4:5f:a6:57:15:9b on en0 ifscope [ethernet]` → `NetworkKey()` equals `scanner.NetworkKey("192.168.2.1", "04:5f:a6:57:15:9b")`.
  - `networksetup -listallhardwareports` + `-listpreferredwirelessnetworks en0` → `WifiNames()` returns `["Until I Found You", "Cheese🍒", "Bun Rieu_5G"]` (spaces and Unicode preserved, header line skipped).
- `TestMacOSNetID_CurrentSSIDUnsupported`: `CurrentSSID()` returns `errors.ErrUnsupported`.
- `TestMacOSNetID_OfflineFallback`: when `route -n get default` fails, `NetworkKey()` returns `scanner.NetworkKey("none", "none")` and `LiveAdapters()` returns nil.
- `TestMacOSNetID_LiveAdapters`: parses gateway from `route -n get default` and nameservers from `scutil --dns` resolver #1.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/netid/...`
Expected: FAIL (undefined `newMacOS`).

- [ ] **Step 3: Implement `internal/netid/macos.go` and `internal/netid/macos_darwin.go`**

- Parse `gateway:` and `interface:` from `/sbin/route -n get default`, MAC from `/usr/sbin/arp -n <gw>` via regex `at ([0-9a-fA-F:]+)` with each octet left-padded to 2 lowercase hex digits.
- Parse Wi-Fi devices from `/usr/sbin/networksetup -listallhardwareports` (`Hardware Port: Wi-Fi` or `AirPort` followed by `Device: <dev>`), then `/usr/sbin/networksetup -listpreferredwirelessnetworks <dev>`.
- `CurrentSSID()` returns `errUnsupported`.

- [ ] **Step 4: Wire `SysProxy`, `Firewall`, `NetID` in `internal/platform/platform_darwin.go`**

Update `newDarwin(exe, dataDir, logDir, runDir string)` to wire:
- `SysProxy: sysproxy.NewMacOS()`
- `Firewall: firewall.NewMacOS(exe, paths.DataDir)`
- `NetID: netid.NewMacOS()`
Update `platform_darwin_test.go` to assert `SysProxy.Info().Supported == true` and non-nil `Firewall`/`NetID`.

- [ ] **Step 5: Run tests to verify pass**

Run: `go test -race ./internal/netid/... ./internal/platform/...`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/netid/macos.go internal/netid/macos_darwin.go internal/netid/macos_test.go internal/platform/platform_darwin.go internal/platform/platform_darwin_test.go
git commit -m "feat(netid): add macOS network identity and wire darwin backends"
```

---

### Task 4: macOS GUI service install, start, uninstall & bug-report fields (`internal/app`, `internal/issue`, `internal/rpc/client`, `tools/genrpc`)

**Files:**
- Modify: `internal/app/service.go` (`InstallInfo.CanUninstall`, `Service.UninstallService() error`)
- Modify: `tools/genrpc/main.go` (add `"UninstallService"` to `defaultSkip()`)
- Regenerate: `internal/rpc/client/service_gen.go` (`go generate ./internal/rpc/client/`)
- Modify: `internal/rpc/client/install.go` (add `Service.UninstallService() error`)
- Modify: `internal/rpc/client/install_linux.go` (add `uninstall()` returning `CodeServiceActionUnsupported`)
- Modify: `internal/rpc/client/install_other.go` (change build tag to `//go:build !linux && !darwin`, add `uninstall()`)
- Create: `internal/rpc/client/install_darwin.go`
- Create: `internal/rpc/client/install_darwin_test.go`
- Modify: `internal/issue/issue.go`, `internal/issue/issue_test.go` (add `PkgMacOSDMG`, `MacOSVersion(swVers []byte) string`)

**Interfaces:**
- Produces on `app.InstallInfo`: `CanUninstall bool` (`json:"canUninstall"`).
- Produces on `app.Service` and `client.Service`: `UninstallService() error`.
- Produces in `internal/issue`: `const PkgMacOSDMG = "macOS (.dmg)"`, `func MacOSVersion(swVers []byte) string`.
- Produces in `internal/rpc/client/install_darwin.go`:
  - `info()`: `Kind: "app"` when bundled `ghostlined` sits beside `os.Executable()` (otherwise `""`), `Unit: exists("/Library/LaunchDaemons/io.github.hashcott.ghostline.plist")`, `CanUninstall: Unit`.
  - `install()`: runs `osascript` admin prompt executing `'<daemon>' --install-system`.
  - `start()`: runs `osascript` admin prompt executing `/bin/launchctl enable system/io.github.hashcott.ghostline && /bin/launchctl bootstrap system /Library/LaunchDaemons/io.github.hashcott.ghostline.plist`.
  - `uninstall()`: runs `osascript` admin prompt executing `'/Library/Application Support/Ghostline/bin/ghostlined' --uninstall-system`.

- [ ] **Step 1: Write failing tests in `internal/issue/issue_test.go` and `internal/rpc/client/install_darwin_test.go`**

Cover:
- `TestMacOSVersion`: parses `ProductName: macOS`, `ProductVersion: 27.2.1`, `BuildVersion: 26B131` → `"macOS 27.2.1 (26B131)"`.
- `TestDarwinInstaller_Info`: reports `Kind: "app"`, `Unit: false`, `CanUninstall: false` before install; `Unit: true`, `CanUninstall: true` when plist exists.
- `TestDarwinInstaller_QuotesSpecialPath`: when `os.Executable()` is `/Users/Harry's Mac/Applications/Ghostline.app/Contents/MacOS/Ghostline`, `install()` passes `osascript` arguments `["-e", "on run argv", "-e", "do shell script (item 1 of argv) with administrator privileges", "-e", "end run", "--", "'/Users/Harry'\\''s Mac/Applications/Ghostline.app/Contents/MacOS/ghostlined' --install-system"]`.
- `TestDarwinInstaller_AdminCancelReturnsCommand`: when `osascript` fails (user clicked Cancel), error starts with `PKEXEC_FAILED: sudo ...` containing the exact terminal command.
- `TestDarwinInstaller_StartAndUninstall`: verifies `launchctl` command for `start()` and `/Library/Application Support/Ghostline/bin/ghostlined --uninstall-system` for `uninstall()`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/issue/... ./internal/rpc/client/...`
Expected: FAIL.

- [ ] **Step 3: Implement `issue.MacOSVersion`, `app.Service.UninstallService`, `genrpc` update, and `install_darwin.go`**

- Update `internal/app/service.go`, `tools/genrpc/main.go`, run `go generate ./internal/rpc/client/`.
- Implement `internal/rpc/client/install_darwin.go` with injectable `exists`, `executable`, `run`, `swVers` fields matching `install_linux.go`.
- Use POSIX single-quoting helper `shellQuote(s string) string` (`'` + `strings.ReplaceAll(s, "'", `'\''`)` + `'`) and pass the shell command to `/usr/bin/osascript` via `argv` (`on run argv / do shell script (item 1 of argv) with administrator privileges / end run`).

- [ ] **Step 4: Run tests to verify pass**

Run: `go test -race ./internal/issue/... ./internal/app/... ./internal/rpc/client/... ./tools/genrpc/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/app/service.go tools/genrpc/main.go internal/rpc/client/ internal/issue/
git commit -m "feat(client): add macOS service install, start and uninstall via admin prompt"
```

---

### Task 5: macOS GUI shell, native window, template menu bar icon & login item (`internal/icon`, `internal/shell`, `tools/depcheck`)

**Files:**
- Modify: `internal/icon/icon.go`, `internal/icon/icon_test.go` (add `RingTemplate(filled bool, size int) []byte`)
- Rename: `internal/shell/client_linux.go` → `internal/shell/client_unix.go` (`//go:build linux || darwin`)
- Rename: `internal/shell/uifiles_linux.go` → `internal/shell/uifiles_unix.go` (`//go:build linux || darwin`)
- Rename: `internal/shell/uifiles_linux_test.go` → `internal/shell/uifiles_unix_test.go` (`//go:build linux || darwin`)
- Create: `internal/shell/log_linux.go`, `internal/shell/log_darwin.go`
- Create: `internal/shell/preflight_darwin.go`, `internal/shell/winopts_darwin.go`, `internal/shell/iconsize_darwin.go`, `internal/shell/placement_darwin.go`, `internal/shell/autostart_darwin.go`, `internal/shell/autostart_darwin_test.go`
- Create: `internal/shell/window_darwin.go`, `internal/shell/window_other.go` (platform `WebviewWindowOptions` helper: native macOS traffic lights + `MacTitleBarHiddenInset` + `NSAppearanceNameDarkAqua` on darwin; `Frameless: true` on Windows/Linux)
- Create: `internal/shell/trayicon_darwin.go`, `internal/shell/trayicon_other.go` (`setTrayIcon(tray, status)` uses `SetTemplateIcon(icon.RingTemplate(...))` on darwin, `SetIcon(icon.Ring(...))` elsewhere)
- Modify: `internal/shell/ui.go` (use `applyWindowPlatformOptions(&opts)` and `setTrayIcon(u.tray, status)`; omit tray DPI checkbox when `u.b.DPIInfo().Engines` is empty; attach `events.Mac.ApplicationShouldHandleReopen` via `onAppReady` hook)
- Modify: `internal/shell/tray.go`, `internal/shell/settingscache.go` (add `DPIInfo() app.DPIInfo` to `trayBackend`)
- Modify: `tools/depcheck/rules.go` (add `{GOOS: "darwin", Pkg: ".", ...}` forbidding Windows & Linux-only packages)

**Interfaces:**
- Produces in `internal/icon`: `RingTemplate(filled bool, size int) []byte`.
- Produces in `internal/shell`: full darwin build of `.` (`go build .` succeeds on macOS once `frontend/dist` exists).
- Login item plist path: `~/Library/LaunchAgents/io.github.hashcott.ghostline.gui.plist`, Label `io.github.hashcott.ghostline.gui`, `ProgramArguments: [exe, "--autostart"]`, `RunAtLoad: true`.

- [ ] **Step 1: Write failing tests in `internal/icon/icon_test.go` and `internal/shell/autostart_darwin_test.go`**

Cover:
- `TestRingTemplate`: decodes PNG at 44×44; opaque pixels are pure black `(0,0,0)`; centre pixel is opaque when `filled == true` and transparent when `filled == false`.
- `TestSyncAutostartDarwin`: writes valid XML plist with XML-escaped executable path when `on == true`, skips rewrite when unchanged, removes file cleanly when `on == false`, ignores `settings.Version == 0`.
- `TestWinOptsDarwin`: `applyPlatformOptions` sets `Mac.ApplicationShouldTerminateAfterLastWindowClosed = false`.

- [ ] **Step 2: Run tests to verify failure**

Run: `go test ./internal/icon/... ./internal/shell/...`
Expected: FAIL (missing darwin shell files & `RingTemplate`).

- [ ] **Step 3: Implement `icon.RingTemplate` and darwin shell files**

- Split `clientLog()` out of `client_unix.go` into `log_linux.go` (`~/.config/ghostline/logs`) and `log_darwin.go` (`~/Library/Application Support/Ghostline/logs`).
- In `window_darwin.go`: set `opts.Frameless = false`, `opts.Mac.TitleBar = application.MacTitleBarHiddenInset`, `opts.Mac.Appearance = application.NSAppearanceNameDarkAqua`.
- In `winopts_darwin.go`: set `opts.Mac.ApplicationShouldTerminateAfterLastWindowClosed = false`; register `events.Mac.ApplicationShouldHandleReopen` in `onAppReady` to call `ui.show()`.
- In `iconsize_darwin.go`: `trayIconSize() = 44`.
- In `placement_darwin.go`: `windowScale` returns `1` (macOS coordinates are logical points); `centre` calls `w.Center()`.
- In `ui.go`: skip adding `dpiItem` when `len(u.b.DPIInfo().Engines) == 0` (guard `u.dpiItem != nil` in `onState` and `relabel`).
- In `tools/depcheck/rules.go`: add `{GOOS: "darwin", Pkg: ".", Forbid: []string{mod + "/internal/winutil", mod + "/assets/goodbyedpi", mod + "/assets/zapret2", "golang.org/x/sys/windows", "github.com/google/nftables", "github.com/godbus/dbus", mod + "/internal/session"}, Why: "Windows and Linux-only code must not reach the macOS app"}`.

- [ ] **Step 4: Run tests and depcheck**

Run: `go test -race ./internal/icon/... ./internal/shell/... ./tools/depcheck/... && go run ./tools/depcheck`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/icon/ internal/shell/ tools/depcheck/rules.go
git commit -m "feat(shell): support macOS window, template menu bar icon and login item"
```

---

### Task 6: Capability-driven UI hiding, native titlebar layout, macOS i18n, Uninstall Service button & CI (`internal/app`, `internal/core`, `frontend/`, `.github/workflows/ci.yml`)

**Files:**
- Modify: `internal/app/service.go` (`AppInfo`: add `Certs bool`, `DPI bool`, `NativeWindowControls bool`)
- Modify: `internal/core/core.go` (populate `Certs: !p.NoCerts`, `DPI: len(dpiMgr.Engines()) > 0`, `NativeWindowControls: p.Name == "darwin"` in `AppInfo`)
- Create: `frontend/src/i18n/en.darwin.json`, `frontend/src/i18n/vi.darwin.json`
- Modify: `frontend/src/i18n/index.ts`, `frontend/src/i18n/en.json`, `frontend/src/i18n/vi.json`, `frontend/src/i18n/platform.test.ts`, `frontend/src/i18n/parity.test.ts`
- Modify: `frontend/src/components/neon/TitleBar.tsx`, `frontend/src/components/neon/TitleBar.module.css`
- Modify: `frontend/src/modes/full/FullView.tsx`
- Modify: `frontend/src/modes/full/pages/Overview.tsx`
- Modify: `frontend/src/modes/full/pages/Settings.tsx`
- Modify: `frontend/src/modes/simple/ProtectionLevels.tsx`
- Modify: `frontend/src/components/ConnectError.tsx`, `frontend/src/components/ServiceOutdated.tsx`
- Create: `frontend/src/modes/full/capabilities.test.tsx`
- Modify: `.github/workflows/ci.yml` (`macos` job builds full app + frontend + `go test ./...` + `depcheck`)

**Interfaces:**
- Produces on `app.AppInfo`:
  - `Certs bool` (`json:"certs"`)
  - `DPI bool` (`json:"dpi"`)
  - `NativeWindowControls bool` (`json:"nativeWindowControls"`)
- Produces in `en.json`/`vi.json`: new base keys `settings.uninstallService`, `settings.uninstallServiceConfirm`, `settings.uninstalled`, `errors.DPI_VPN_ACTIVE.message`, `errors.DPI_ROUTE_FAILED.message`, `errors.DPI_ENGINE_CRASHED.message`.
- Produces in `en.darwin.json`/`vi.darwin.json`: macOS wording for `settings.startWithWindows`, `settings.closeToTray`, `errors.PKEXEC_FAILED.message`, `errors.SYSPROXY_FAILED.message`, `errors.SYSPROXY_RESTORE_FAILED.*`, `errors.DAEMON_UNREACHABLE.action`, `proxy.lan.public`, `settings.backup.warn.flag_off.startWithWindows`.

- [ ] **Step 1: Write failing frontend tests in `frontend/src/modes/full/capabilities.test.tsx` and `frontend/src/i18n/platform.test.ts`**

Cover:
- `capabilities.test.tsx`:
  - When `info = { certs: false, dpi: false, nativeWindowControls: true }`:
    - `FullView` omits `DNS server` and `DPI bypass` from the sidebar; `ProxyPage` hides the `Fake SNI` tab and renders `Proxy` directly; `Overview` omits `DNS server` and `Fake SNI` rows; `Settings` hides the Certificates panel.
    - `TitleBar` hides the custom minimise (`—`) and close (`✕`) buttons and adds the native-controls inset class.
    - `ProtectionLevels` hides the DPI-only/DPI-based presets or adapts cleanly without calling `SetDPIEnabled(true)`.
  - When `info = { certs: true, dpi: true, nativeWindowControls: false }` (or `info === null`): every page, tab, and button renders identically to Windows/Linux.
  - When `ServiceInstall()` returns `{ kind: "app", unit: true, canUninstall: true }`: `ConnectError` shows Start/Update buttons for `kind: "app"`; `Settings` shows the "Uninstall service" button and calls `Service.UninstallService()` after confirmation.
- `platform.test.ts`:
  - `darwin` bundles have identical keys in `vi` and `en`, every key exists in base `en.json`/`vi.json`, and no override mentions `Windows|Defender|WinDivert|svchost|Hyper-V|pkexec|systemd`.
  - `applyPlatform("darwin")` replaces Windows wording for `errors.SYSPROXY_FAILED.message` and `settings.closeToTray`.

- [ ] **Step 2: Run tests to verify failure**

Run: `cd frontend && npm test -- --run`
Expected: FAIL.

- [ ] **Step 3: Add `AppInfo` capability fields in Go and update frontend components + i18n**

- In `internal/app/service.go` and `internal/core/core.go`: add `Certs`, `DPI`, `NativeWindowControls` to `AppInfo` (treat `info?.certs !== false` and `info?.dpi !== false` in React so tests mocking partial `AppInfo` stay green without touching existing test mocks!).
- Register `darwin: { vi: viDarwin, en: enDarwin }` in `frontend/src/i18n/index.ts`.
- Update `TitleBar.tsx` / `TitleBar.module.css` (`padding-left: 76px` on `.top` when `nativeControls` is true, omit `—` and `✕` buttons).
- Update `FullView.tsx`, `Overview.tsx`, `Settings.tsx`, `ProtectionLevels.tsx`, `ConnectError.tsx`, `ServiceOutdated.tsx`.
- Update `.github/workflows/ci.yml` `macos` job to install Node 24 + `wails3`, generate bindings, build frontend, run `go vet ./...`, `go test ./...`, `go run ./tools/depcheck`, `golangci-lint` on `./...`, and `go build -o /dev/null .` alongside the existing daemon & root smoke steps.

- [ ] **Step 4: Run all Go and frontend tests**

Run: `go test ./... && cd frontend && npm test -- --run`
Expected: PASS (all Go packages including `internal/shell`, all frontend test files).

- [ ] **Step 5: Commit**

```bash
git add internal/app/ internal/core/ frontend/ .github/workflows/ci.yml
git commit -m "feat(ui): add capability-driven macOS layout, darwin i18n and service uninstall"
```
