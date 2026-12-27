# Install, Update & Uninstall

[← Documentation Index](../README.md) · [Tiếng Việt](../vi/start/install-and-update.md)

## System Requirements

| Platform | Minimum Requirements |
| --- | --- |
| **Windows** | Windows 10 / 11 (x64), Administrator privileges |
| **Linux** | x86_64 with `systemd`, GTK 4, WebKitGTK 6.0 (AppImage requires glibc 2.39+: Ubuntu 24.04+, Debian 13+, Fedora 40+) |
| **macOS** | macOS 26+ on Apple Silicon (M1 or newer; Intel Macs are not supported), Administrator privileges |

---

## Windows

### Install
Run in PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

Or download from [GitHub Releases](https://github.com/hashcott/ghostline/releases):
- **`ghostline-amd64-installer.exe`** — full installer (installs WebView2 if missing; supports 1-click in-app updates).
- **`Ghostline-<version>-portable.zip`** — portable build keeping all data in a `data\` folder next to `ghostline.exe`.

Verify checksum:

```powershell
Get-FileHash .\ghostline-amd64-installer.exe -Algorithm SHA256
```

> [!NOTE]
> Releases are not Authenticode-signed yet. After verifying SHA-256, click **More info → Run anyway** in Windows SmartScreen. If an antivirus blocks `zapret2` (WinDivert), Ghostline falls back to GoodbyeDPI and shows the `bin\zapret2` path to exclude.

### Update
- **Installer build:** when a newer version is available, an in-app **Update Modal** opens automatically. Click **Update Now** to download with live progress, verify `ed25519`-signed `SHA256SUMS.sig` + SHA-256, install silently (`/S /UPDATE`), restart, and reconnect automatically if previously protected.
- **Portable build:** the modal provides a direct download link for the new `.zip` — unzip over your existing folder (`data\` is preserved).

### Uninstall
Use **Settings → Apps → Installed apps → Ghostline → Uninstall** (installer) or disconnect and delete the folder (portable).

---

## macOS 14+ (Apple Silicon & Intel)

### Install
Run in Terminal (recommended):

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

For a specific beta build:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Or download **`Ghostline-<version>-macos-arm64.dmg`** (Apple Silicon) or **`Ghostline-<version>-macos-amd64.dmg`** (Intel) from [GitHub Releases](https://github.com/hashcott/ghostline/releases), verify with `shasum -a 256 -c SHA256SUMS --ignore-missing`, and drag `Ghostline.app` into `/Applications`. While builds are ad-hoc signed, if macOS blocks a browser-downloaded DMG, open **System Settings → Privacy & Security → Open Anyway**.

### Update (1-Click In-App)
When `Ghostline.app` lives in `/Applications` and `ghostlined` is running:
1. Ghostline automatically displays the in-app **Update Modal** whenever a newer version is available (or click **Update to v…** in the menu bar).
2. Click **Update Now**:
   - `ghostlined` downloads the `.dmg` from GitHub, verifies `ed25519` `SHA256SUMS.sig`, SHA-256, anti-downgrade version check, and `codesign --verify --deep --strict`.
   - The GUI atomically swaps `/Applications/Ghostline.app` (falling back to a one-time macOS administrator prompt only if `/Applications/Ghostline.app` permissions block direct replacement), and `ghostlined` atomically upgrades itself and restarts cleanly via `launchd KeepAlive`.
   - Ghostline automatically reopens the new version and reconnects if it was previously protected.

*(If you run `Ghostline.app` from outside `/Applications`, the modal provides a direct DMG download button and reminds you to move the app into `/Applications` for 1-click updates.)*

### Uninstall
> [!IMPORTANT]
> Dragging `Ghostline.app` to Trash does **not** remove the background LaunchDaemon.

First click **Uninstall service** in **Settings**, or run:

```bash
sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge
```

Then move `/Applications/Ghostline.app` to Trash. (`--uninstall-system` restores DNS, system proxy, and Application Firewall rules first; `--purge` also removes `/Library/Application Support/Ghostline`, `/Library/Logs/Ghostline`, and `/var/run/ghostline`.)

---

## Linux (x86_64)

### Install
Run in Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

For a specific beta build:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Or install manually from [GitHub Releases](https://github.com/hashcott/ghostline/releases) (verify with `sha256sum -c SHA256SUMS --ignore-missing`):

| Distribution | Package | Command |
| --- | --- | --- |
| Ubuntu 24.04+, Debian 13+ | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| Fedora 41+ | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| Arch / Manjaro / CachyOS | `ghostline-<ver>-linux-amd64.tar.gz` or `PKGBUILD` | Unpack & `sudo ./install.sh`, or `makepkg -si` |
| Other distros | `Ghostline-<ver>-x86_64.AppImage` | `chmod +x` and run; click **Install service** in-app |

To allow another non-admin user to control `ghostline.service`: `sudo usermod -aG ghostline <user>` and log in again.

### Update
When a newer release is available, Ghostline's in-app **Update Modal** detects your install type (`.deb`, `.rpm`, `tar.gz`, `AppImage`, or `PKGBUILD`), provides a **direct download button**, and gives you a **1-line copyable command** to paste into your terminal.

### Uninstall
- **Debian / Ubuntu:** `sudo apt remove ghostline` (`apt purge` also removes settings)
- **Fedora:** `sudo dnf remove ghostline`
- **Arch (`PKGBUILD`):** `sudo pacman -R ghostline-bin`
- **`tar.gz` / one-line Arch install:** `sudo /usr/local/lib/ghostline/uninstall.sh --purge`
- **AppImage:** `sudo /var/lib/ghostline/bin/ghostlined --uninstall-system --purge`, then delete the `.AppImage` file.
