# Architecture, DNS Safety Net & Building from Source

[← Documentation Index](README.md) · [Tiếng Việt](vi/architecture.md)

## How Ghostline Works

```text
apps ──► system DNS ──► 127.0.0.1:53 (Ghostline / dnsproxy) ──► DoH · DoT · DoQ · DNSCrypt
         (Windows DNS client, NetworkManager,     │
          systemd-resolved, resolv.conf,          │
          or macOS networksetup)                  │
            zapret2 / GoodbyeDPI (Windows & Linux) or SpoofDPI selective TUN (macOS) dodges SNI filtering
```

- **Windows:** single elevated process (`ghostline.exe`) owns the Wails UI, local DNS engine, proxy, DPI engines, and safety net.
- **Linux & macOS:** privilege-separated two-process model:
  - **`ghostlined`** (root `systemd` service on Linux, `launchd` LaunchDaemon on macOS) owns system DNS, proxy, DPI (`zapret2` on Linux, `SpoofDPI` selective TUN on macOS), and verified update staging.
  - **`Ghostline` GUI** runs as your normal desktop user and communicates over a Unix control socket authenticated by kernel peer credentials (`SO_PEERCRED` on Linux, `LOCAL_PEERCRED` + `LOCAL_PEERPID` on macOS). Closing the window never stops protection.

## Multi-Layer DNS Safety Net

Before modifying system DNS, Ghostline writes an atomic snapshot (`state.json`) of the original settings.

### Windows (5 layers)
1. **Clean disconnect:** normal shutdown path.
2. **Watchdog process:** separate `--watchdog` process restores DNS within seconds if the app exits abnormally.
3. **Startup restore:** recovers any leftover snapshot on next launch.
4. **Logon recovery task:** `Ghostline Recovery` scheduled task runs `--restore` after a crash or power cut.
5. **Network Guard (SYSTEM):** while connected, `Ghostline Network Guard` runs a standalone PowerShell script as `SYSTEM` every minute, at boot, and right after Microsoft Defender acts on a threat—restoring DNS and system proxy from `state.json` even if `ghostline.exe` was quarantined.

### Linux & macOS
`systemd` (`ExecStopPost=--restore`) and `launchd` (`KeepAlive` + `ExitTimeOut` + `SIGTERM`/startup recovery) act as the OS-level watchdog, restoring DNS cleanly on disconnect, daemon stop, `kill -9`, or power loss.

## Project Layout

| Path | Responsibility |
| --- | --- |
| `internal/app` | Connection orchestrator, health checks, DPI, proxy, rules, and service API |
| `internal/core` | Shared backend below the UI (in-process on Windows, inside `ghostlined` on Linux/macOS) |
| `internal/platform` | Single OS wiring entry point (`platform_windows.go`, `platform_linux.go`, `platform_darwin.go`) |
| `internal/engine` | Local encrypted DNS server built on AdGuard `dnsproxy` |
| `internal/sysdns` | System DNS adapters (Win32/netsh, NetworkManager/systemd-resolved/resolv.conf, macOS `networksetup`/`scutil`) |
| `internal/dpi` | Bundled hash-pinned DPI engines (`zapret2`, `GoodbyeDPI`, `SpoofDPI`), WinDivert/nftables/selective TUN routing |
| `internal/updater` | Signed release checks, `ed25519` `SHA256SUMS.sig` verification, progress streaming, macOS root staging |
| `cmd/ghostlined`, `internal/rpc` | Linux/macOS root daemon, Unix socket RPC with kernel peer credentials, and client proxy |
| `internal/shell` | Wails v3 window, tray/menu bar, OS autostart, and typed event bridge |
| `frontend/` | React 19 + TypeScript + Zustand UI with 14-language i18next locales (including Arabic RTL) |
| `tools/` | Codegen and build guards (`genrpc`, `genicons`, `genlangbar`, `genservers`, `depcheck`, `sizecheck`) |

For a complete file-by-file OS mapping, see **[Platform Implementation Matrix](platforms.md)**.

## Building from Source

**Prerequisites:** Go 1.27+, Node.js 24, [Wails v3](https://v3.wails.io) `v3.0.0-beta.27`, and [NSIS](https://nsis.sourceforge.io) (for Windows installers).

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.27
```

- **Windows:** `wails3 build` · `wails3 package` · `wails3 task windows:portable`
- **Linux** (needs GTK 4, WebKitGTK 6.0 dev libs, `squashfs-tools`): `wails3 task linux:build` · `wails3 task linux:package VERSION=0.9.0`
- **macOS** (Apple Silicon, Xcode Command Line Tools): `wails3 task darwin:build` · `wails3 task darwin:package VERSION=0.9.0`

### Running Tests

```bash
go test ./...
cd frontend && npm test
```

Root / Administrator integration tests (modify live system DNS/DPI and restore):
- **Windows (Admin):** `go test -tags integration ./internal/sysdns/... ./internal/startup/...`
- **Linux (root):** `sudo -E env "PATH=$PATH" go test -tags integration_root ./internal/sysdns/ ./internal/dpi/ ./cmd/ghostlined/`
- **macOS (root):** build `ghostlined` with `CGO_ENABLED=0` and run `-tags integration_root` binaries for `internal/sysdns`, `internal/dpi`, and `cmd/ghostlined`.

Before tagging a release (`v*`), follow **[Release Checklist](release-checklist.md)**.
