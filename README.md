<div align="center">

<img src="build/appicon.png" width="104" height="104" alt="Ghostline logo">

# Ghostline

**One-click encrypted DNS and DPI bypass for Windows, Linux, and macOS.**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/en-active-dark.svg"><img src="docs/images/languages/en-active-light.svg" alt="English" height="32"></picture></a>
  <a href="README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/vi-inactive-dark.svg"><img src="docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="readme/README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/zh-inactive-dark.svg"><img src="docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="readme/README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/zh-TW-inactive-dark.svg"><img src="docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="readme/README.es.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/es-inactive-dark.svg"><img src="docs/images/languages/es-inactive-light.svg" alt="Español" height="32"></picture></a>
  <a href="readme/README.de.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/de-inactive-dark.svg"><img src="docs/images/languages/de-inactive-light.svg" alt="Deutsch" height="32"></picture></a>
  <a href="readme/README.ja.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/ja-inactive-dark.svg"><img src="docs/images/languages/ja-inactive-light.svg" alt="日本語" height="32"></picture></a>
  <br>
  <a href="readme/README.ko.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/ko-inactive-dark.svg"><img src="docs/images/languages/ko-inactive-light.svg" alt="한국어" height="32"></picture></a>
  <a href="readme/README.fr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/fr-inactive-dark.svg"><img src="docs/images/languages/fr-inactive-light.svg" alt="Français" height="32"></picture></a>
  <a href="readme/README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/ru-inactive-dark.svg"><img src="docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="readme/README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/tr-inactive-dark.svg"><img src="docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="readme/README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/pt-BR-inactive-dark.svg"><img src="docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="readme/README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/uk-inactive-dark.svg"><img src="docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="readme/README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/ar-inactive-dark.svg"><img src="docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/website/en-dark.svg"><img src="docs/images/website/en-light.svg" alt="Website & Download" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline runs a local encrypted DNS server (`127.0.0.1` / `::1`) forwarding queries over **DoH, DoT, DoQ, or DNSCrypt** to the fastest verified resolver. When networks interfere with encrypted connections via deep packet inspection (DPI), Ghostline pairs encrypted DNS with bundled, hash-pinned DPI bypass engines (**zapret2**, **GoodbyeDPI**, or **SpoofDPI** selective TUN on macOS) and automatic web fragmentation. Above all, it is engineered to **always restore your original DNS**, even after a crash, antivirus quarantine, or power loss.

> ⚖️ By downloading or using Ghostline you agree to the [Disclaimer](#disclaimer) and the [GPL-3.0 license](LICENSE). Ghostline is built for privacy, security, and research; you are responsible for using it lawfully.

<p align="center">
  <img src="docs/screenshots/simple-en.png" height="360" alt="Ghostline Simple interface">
  &nbsp;
  <img src="docs/screenshots/overview-en.png" height="360" alt="Ghostline Full interface">
</p>

## 📦 Install & Update

### One-line install

**Windows 10 / 11 (x64)** — in PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) & macOS 14+ (Apple Silicon & Intel)** — in Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

To install a specific beta release on Linux or macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Both scripts verify SHA-256 against `SHA256SUMS` before installing ([install.ps1](site/install.ps1), [install.sh](site/install.sh)).

### Manual downloads

Get the auto-detected installer on the **[Download page](https://hashcott.github.io/ghostline/)** or pick from **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Platform | Package | Notes |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Installer supports 1-click in-app updates; portable keeps data in `data\` |
| **macOS 14+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Drag to `/Applications` for 1-click passwordless in-app updates |
| **macOS 14+ (Intel x86_64)** | `Ghostline-<ver>-macos-amd64.dmg` | Drag to `/Applications` for 1-click passwordless in-app updates |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Other Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Run `sudo ./install.sh`, `makepkg -si`, or `chmod +x *.AppImage` |

### Updating

- **macOS (`/Applications/Ghostline.app`) & Windows (installer):** when a new release arrives, Ghostline shows an in-app update popup — click **Update Now** to download, verify `ed25519` + SHA-256 (+ `codesign` on macOS), install, restart, and auto-reconnect automatically.
- **Linux:** the popup shows a direct package download button plus a 1-line copyable update command tailored to your install type (`.deb`, `.rpm`, `tar.gz`, `AppImage`, or `PKGBUILD`).

Full installation, verification, troubleshooting, and uninstall steps live in **[Install & Update](docs/start/install-and-update.md)**.

## ⚡ Why Ghostline

| | Ghostline | Default OS DNS | Traditional VPN |
| --- | --- | --- | --- |
| **Encrypted DNS** | System-wide DoH, DoT, DoQ & DNSCrypt | Plaintext UDP port 53 (ISP-visible & spoofable) | Encrypted, tied to VPN provider |
| **Game & download latency** | **Native speed** — direct routing (selective TUN on macOS excludes `steamcontent.com` & games) | Native speed | Extra hop & bandwidth throttle |
| **SNI / DPI interference** | Built-in **zapret2**, **GoodbyeDPI**, **SpoofDPI**, & proxy fragmentation | Blocked / reset | Bypassed via remote tunnel |
| **DNS safety net** | **5-layer recovery** on Windows; `systemd` / `launchd` restore on Linux & macOS | N/A | Kill-switch can lock out LAN/internet |
| **Privacy & cost** | **Free, open-source (GPL-3.0), zero telemetry** | ISP logs queries | Subscription & provider trust |

## ✨ Features

<table>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/servers-en.png" alt="Servers"><br><b>Smart Server Picker</b>: scans DoH, DoT, DoQ, and DNSCrypt resolvers in parallel, filters out poisoned answers, and remembers the fastest healthy servers per network.</td>
<td width="50%" valign="top"><img src="docs/screenshots/dpi-en.png" alt="DPI bypass"><br><b>Hash-Pinned DPI Bypass &amp; 1-Click Site Fix</b>: paste a link in <b>+ Add a site you want to open</b> and Ghostline tries alternate server addresses and bypass strategies automatically. Bundled <b>zapret2</b> &amp; <b>GoodbyeDPI</b> (Windows/Linux) and <b>SpoofDPI</b> selective TUN (macOS) with preset groups (Steam, Discord, YouTube, X) so games stay at native ping.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Local Proxy &amp; Auto-Fragmentation</b>: HTTP/HTTPS/SOCKS4/5 proxy with automatic TLS ClientHello splitting, system proxy integration, and Wi-Fi LAN sharing via QR code.</td>
<td width="50%" valign="top"><img src="docs/screenshots/rules-en.png" alt="Rules and lists"><br><b>Rules &amp; Community Lists</b>: block, allow, fake DNS, fragment, or route via upstream proxy. Import hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box, or CIDR lists with scheduled updates.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/dnsserver-en.png" alt="DNS server"><br><b>Home LAN DNS Server</b> <i>(Windows &amp; Linux)</i>: share encrypted DNS with phones, TVs, consoles, and routers on your Wi-Fi via port 53 or DoH, complete with a QR setup page and iOS profile.</td>
<td width="50%" valign="top"><img src="docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows &amp; Linux, opt-in)</i>: domain fronting for chosen domains behind compatible CDNs using a tightly scoped local cert removed on disconnect.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/lookup-en.png" alt="DNS Lookup"><br><b>Diagnostic Tools</b>: multi-source DNS lookup with poisoning detection, advanced server grader (latency, loss, DNSSEC, ad filtering), and DNS stamp reader/builder.</td>
<td width="50%" valign="top"><img src="docs/screenshots/cfscan-en.png" alt="Cloudflare IP finder"><br><b>Cloudflare Clean-IP Finder</b>: measures real latency and download speed across Cloudflare ranges and turns clean IPs into ready-to-use <code>ip=</code> rules.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Never Lose Internet</b><br>Snapshots original DNS before every change. 5 recovery layers on Windows (clean disconnect, watchdog, startup restore, logon task, SYSTEM Network Guard); <code>systemd</code> &amp; <code>launchd</code> recovery on Linux &amp; macOS.</td>
<td width="50%" valign="top"><b>🚀 1-Click In-App Updates</b><br>In-app update modal with live progress, verified via <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Auto-restarts &amp; reconnects on macOS &amp; Windows; provides direct download + 1-line copy command on Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 Languages &amp; RTL</b><br>Full native UI and tray/menu bar localization across 14 languages including Vietnamese, English, Chinese (Simplified/Traditional), Japanese, Korean, European languages, and full Arabic RTL layout.</td>
<td width="50%" valign="top"><b>🔐 Cryptographic Trust</b><br>Daily server &amp; strategy lists signed with <code>ed25519</code>; DNSCrypt resolvers verified with <code>minisign</code>; bundled DPI engines verified against pinned SHA-256 hashes before every launch.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Safe Backup &amp; Restore</b><br>Export settings, rules, lists, and custom servers to one portable JSON file. Secrets and machine-bound values are never exported, and imports never silently enable Fake SNI or LAN sharing.</td>
<td width="50%" valign="top"><b>🖥️ Simple &amp; Full Modes</b><br>Compact 1-button Simple view for daily use and expandable Full dashboard with real-time latency sparklines, tray/menu bar quick controls, and live RAM-only query logs.</td>
</tr>
</table>

## 🎬 Video Walkthrough

A 3-minute narrated tour covering connect, protection levels, servers, DPI bypass, proxy, rules, LAN DNS + iPhone setup, Fake SNI, diagnostic tools, and backup. Click the preview for the full video with sound ([Tiếng Việt](docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="docs/videos/guide-en.mp4"><img src="docs/videos/guide-en.webp" width="720" alt="Ghostline video walkthrough (click for full video)"></a>
</p>

## 🔒 Privacy

Ghostline runs entirely on your device with **no telemetry, no accounts, and no analytics**. Visited domains and proxy destinations are never written to disk (live query and connection logs stay in RAM only). See **[PRIVACY.md](PRIVACY.md)** for the complete list of network requests and security guarantees.

## 📚 Documentation

| Document | Overview |
| --- | --- |
| [Documentation Index](docs/README.md) ([Tiếng Việt](docs/vi/README.md)) | Full map of all Ghostline guides and technical references |
| [Quick Start](docs/start/quick-start.md) ([Tiếng Việt](docs/vi/start/quick-start.md)) | First launch, 1-click connect, fixing blocked sites, and emergency DNS restore |
| [Install, Update & Uninstall](docs/start/install-and-update.md) ([Tiếng Việt](docs/vi/start/install-and-update.md)) | System requirements, packages, SHA-256 verification, in-app self-update, and clean removal |
| [User Guide](docs/user-guide.md) ([Tiếng Việt](docs/huong-dan-su-dung.md)) | Detailed walkthrough of every screen, DPI bypass, proxy, rules, LAN DNS, Fake SNI, and tools |
| [Architecture & Safety Net](docs/architecture.md) ([Tiếng Việt](docs/vi/architecture.md)) | Data flow, 5-layer Windows / systemd / launchd recovery, build from source, and project layout |
| [Platform Matrix](docs/platforms.md) | Maintainer map of every OS-specific implementation across Windows, Linux, and macOS |
| [Privacy Policy](PRIVACY.md) | Zero-telemetry commitment, local data storage, and signed list verification |
| [Contributing](CONTRIBUTING.md) & [Security](SECURITY.md) | How to report bugs, contribute translations/PRs, and responsibly disclose vulnerabilities |

## ⚠️ Known Limitations

- **macOS:** requires macOS 14 (Sonoma) or newer on Apple Silicon or Intel (`x86_64`); Fake SNI and LAN DNS server are not included on macOS; SpoofDPI is blacklist-only (IPv4) so game traffic stays off the TUN; disable iCloud Private Relay / browser built-in Secure DNS if queries bypass Ghostline. Dragging `Ghostline.app` to Trash does not remove the LaunchDaemon — uninstall via **Settings → Uninstall service** first.
- **Windows:** releases are not yet Authenticode-signed (verify SHA-256, then click *More info → Run anyway* in SmartScreen); some antivirus tools flag WinDivert (add `bin\zapret2` to exclusions); LAN sharing requires a **Private** network profile.
- **Linux:** requires systemd, GTK 4, and WebKitGTK 6.0 (AppImage needs glibc 2.39+); GNOME has no default tray; system proxy auto-config supports GNOME and KDE; Fake SNI on Chromium/Ubuntu needs `libnss3-tools`.
- **LAN DNS:** devices using your PC's DNS lose internet when the PC disconnects or sleeps (Ghostline prompts before disconnecting when LAN clients are active).

## ⚖️ Disclaimer

Ghostline is provided for privacy, security, research, and educational purposes. You are solely responsible for complying with the laws of your jurisdiction and your network provider's terms. Ghostline does not ship, recommend, or maintain lists of sites blocked by authorities. Provided "as is", without warranty of any kind — see [LICENSE](LICENSE).

## 📄 License & Credits

Released under **[GNU GPL-3.0-only](LICENSE)** (v0.1.0–v0.1.1 were MIT). Built on [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), and [Wails v3](https://v3.wails.io), and inspired by [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Third-party licenses are listed in [NOTICE](NOTICE).

## 💖 Donate

Ghostline is free and open-source. Please consider supporting the upstream engines it relies on first ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). To support Ghostline directly:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Donate with PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoins (USDT / USDC — BNB Smart Chain BEP20 or Arc only):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (click to show QR code)</summary>
<br>
Scan with MoMo or any Vietnamese banking app (VietQR / Napas 247).
<p align="center"><img src="docs/donate-momo.png" width="240" alt="MoMo / VietQR donation QR code"></p>
</details>
