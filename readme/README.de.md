<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline-Logo">

# Ghostline

**Verschlüsseltes DNS und DPI-Umgehung mit einem Klick für Windows, Linux und macOS.**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-inactive-dark.svg"><img src="../docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-inactive-dark.svg"><img src="../docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="README.es.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/es-inactive-dark.svg"><img src="../docs/images/languages/es-inactive-light.svg" alt="Español" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/de-active-dark.svg"><img src="../docs/images/languages/de-active-light.svg" alt="Deutsch" height="32"></picture></a>
  <a href="README.ja.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ja-inactive-dark.svg"><img src="../docs/images/languages/ja-inactive-light.svg" alt="日本語" height="32"></picture></a>
  <br>
  <a href="README.ko.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ko-inactive-dark.svg"><img src="../docs/images/languages/ko-inactive-light.svg" alt="한국어" height="32"></picture></a>
  <a href="README.fr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/fr-inactive-dark.svg"><img src="../docs/images/languages/fr-inactive-light.svg" alt="Français" height="32"></picture></a>
  <a href="README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-inactive-dark.svg"><img src="../docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/de-dark.svg"><img src="../docs/images/website/de-light.svg" alt="Website &amp; Download" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline betreibt einen lokalen verschlüsselten DNS-Server (`127.0.0.1` / `::1`), der Anfragen über **DoH, DoT, DoQ oder DNSCrypt** an den schnellsten verifizierten Resolver weiterleitet. Wenn Netzwerke verschlüsselte Verbindungen durch Deep Packet Inspection (DPI) stören, kombiniert Ghostline verschlüsseltes DNS mit integrierten, hash-geprüften DPI-Bypass-Engines (**zapret2**, **GoodbyeDPI** oder selektivem **SpoofDPI**-TUN unter macOS) sowie automatischer Web-Fragmentierung. Vor allem ist es darauf ausgelegt, **Ihr ursprüngliches DNS immer wiederherzustellen** – selbst nach einem Absturz, einer Antiviren-Quarantäne oder einem Stromausfall.

> ⚖️ Durch das Herunterladen oder Nutzen von Ghostline stimmen Sie dem [Haftungsausschluss](#haftungsausschluss) und der [GPL-3.0-Lizenz](../LICENSE) zu. Ghostline wurde für Datenschutz, Sicherheit und Forschung entwickelt; Sie sind für eine rechtmäßige Nutzung selbst verantwortlich.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline-Oberfläche (Modus Einfach)">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline-Oberfläche (Modus Vollständig)">
</p>

## 📦 Installation & Aktualisierung

### Ein-Zeilen-Installation

**Windows 10 / 11 (x64)** — in PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) & macOS (Apple Silicon, macOS 26+)** — im Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Um eine bestimmte Beta-Version unter Linux oder macOS zu installieren:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Beide Skripte prüfen vor der Installation den SHA-256-Wert gegen `SHA256SUMS` ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Manueller Download

Holen Sie sich das automatisch erkannte Installationspaket auf der **[Download-Seite](https://hashcott.github.io/ghostline/)** oder wählen Sie direkt bei den **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Plattform | Paket | Hinweise |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Der Installer unterstützt 1-Klick-Updates in der App; die portable Version speichert Daten in `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Für passwortlose 1-Klick-Updates in der App nach `/Applications` ziehen |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Sonstiges Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | `sudo ./install.sh`, `makepkg -si` oder `chmod +x *.AppImage` ausführen |

### Aktualisierung

- **macOS (`/Applications/Ghostline.app`) & Windows (Installer):** Sobald eine neue Version erscheint, zeigt Ghostline ein In-App-Update-Fenster an — klicken Sie auf **Jetzt aktualisieren**, um das Update automatisch herunterzuladen, per `ed25519` + SHA-256 (+ `codesign` unter macOS) zu prüfen, zu installieren, neu zu starten und wieder zu verbinden.
- **Linux:** Das Fenster zeigt einen Button zum direkten Paket-Download sowie einen kopierbaren 1-Zeilen-Update-Befehl passend zu Ihrem Installationstyp (`.deb`, `.rpm`, `tar.gz`, `AppImage` oder `PKGBUILD`).

Vollständige Schritte zu Installation, Verifizierung, Fehlerbehebung und Deinstallation finden Sie unter **[Installation & Aktualisierung](../docs/start/install-and-update.md)**.

## ⚡ Warum Ghostline

| | Ghostline | Standard-DNS des OS | Traditionelles VPN |
| --- | --- | --- | --- |
| **Verschlüsseltes DNS** | Systemweites DoH, DoT, DoQ & DNSCrypt | Unverschlüsselter UDP-Port 53 (für ISP sichtbar & manipulierbar) | Verschlüsselt, an den VPN-Anbieter gebunden |
| **Spiele- & Download-Latenz** | **Native Geschwindigkeit** — direktes Routing (selektiver TUN unter macOS schließt `steamcontent.com` & Spiele aus) | Native Geschwindigkeit | Zusätzlicher Hop & Bandbreiten-Drosselung |
| **SNI- / DPI-Störungen** | Integriertes **zapret2**, **GoodbyeDPI**, **SpoofDPI** & Proxy-Fragmentierung | Blockiert / zurückgesetzt | Über Remote-Tunnel umgangen |
| **DNS-Sicherheitsnetz** | **5-Schicht-Wiederherstellung** unter Windows; `systemd`-/ `launchd`-Wiederherstellung unter Linux & macOS | Entfällt | Kill-Switch kann LAN/Internet aussperren |
| **Datenschutz & Kosten** | **Kostenlos, Open Source (GPL-3.0), null Telemetrie** | ISP protokolliert Anfragen | Abo & Vertrauen in den Anbieter nötig |

## ✨ Funktionen

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Server"><br><b>Intelligente Serverauswahl</b>: prüft DoH-, DoT-, DoQ- und DNSCrypt-Resolver parallel, filtert gefälschte Antworten heraus und merkt sich pro Netzwerk die schnellsten fehlerfreien Server.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI-Umgehung"><br><b>Hash-geprüfte DPI-Umgehung</b>: integriertes <b>zapret2</b> &amp; <b>GoodbyeDPI</b> (Windows/Linux) mit täglich signierten Strategien + Auto-Tuning sowie selektiver <b>SpoofDPI</b>-TUN (macOS) mit vordefinierten Gruppen (Steam, Discord, YouTube, X), damit Spiele ihren nativen Ping behalten.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Lokaler Proxy &amp; Auto-Fragmentierung</b>: HTTP/HTTPS/SOCKS4/5-Proxy mit automatischem TLS-ClientHello-Splitting, System-Proxy-Integration und WLAN-LAN-Freigabe per QR-Code.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Regeln und Listen"><br><b>Regeln &amp; Community-Listen</b>: blockieren, erlauben, Fake-DNS, fragmentieren oder über einen Upstream-Proxy leiten. Importieren Sie hosts-, AdBlock/AdGuard-, dnsmasq-, RPZ-, Clash-, v2ray-, sing-box- oder CIDR-Listen mit geplanten Updates.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS-Server"><br><b>Heimnetzwerk-LAN-DNS-Server</b> <i>(Windows &amp; Linux)</i>: teilen Sie verschlüsseltes DNS über Port 53 oder DoH mit Smartphones, Fernsehern, Konsolen und Routern in Ihrem WLAN – inklusive QR-Einrichtungsseite und iOS-Profil.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows &amp; Linux, opt-in)</i>: Domain Fronting für ausgewählte Domains hinter kompatiblen CDNs mithilfe eines eng begrenzten lokalen Zertifikats, das beim Trennen wieder entfernt wird.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS-Abfrage"><br><b>Diagnosewerkzeuge</b>: Multi-Source-DNS-Abfrage mit Poisoning-Erkennung, erweiterte Serverbewertung (Latenz, Paketverlust, DNSSEC, Werbefilterung) und DNS-Stamp-Leser/-Generator.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare-IP-Finder"><br><b>Cloudflare-Clean-IP-Finder</b>: misst reale Latenz und Download-Geschwindigkeit über Cloudflare-IP-Bereiche hinweg und wandelt saubere IPs direkt in einsatzbereite <code>ip=</code>-Regeln um.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Nie das Internet verlieren</b><br>Sichert das ursprüngliche DNS vor jeder Änderung. 5 Wiederherstellungsschichten unter Windows (sauberes Trennen, Watchdog, Wiederherstellung beim Systemstart, Anmeldeaufgabe, SYSTEM Network Guard); <code>systemd</code>- &amp; <code>launchd</code>-Wiederherstellung unter Linux &amp; macOS.</td>
<td width="50%" valign="top"><b>🚀 In-App-Updates mit 1 Klick</b><br>In-App-Update-Dialog mit Live-Fortschritt, verifiziert über <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Startet unter macOS &amp; Windows automatisch neu und verbindet wieder; unter Linux stehen direkter Download + kopierbarer 1-Zeilen-Befehl bereit.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 Sprachen &amp; RTL</b><br>Vollständige native Benutzeroberfläche sowie Tray-/Menüleisten-Lokalisierung in 14 Sprachen, darunter Vietnamesisch, Englisch, Chinesisch (Kurz-/Langzeichen), Japanisch, Koreanisch, europäische Sprachen und vollständiges arabisches RTL-Layout.</td>
<td width="50%" valign="top"><b>🔐 Kryptografisches Vertrauen</b><br>Tägliche Server- &amp; Strategielisten mit <code>ed25519</code> signiert; DNSCrypt-Resolver mit <code>minisign</code> verifiziert; integrierte DPI-Engines vor jedem Start gegen fest hinterlegte SHA-256-Hashes geprüft.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Sichere Sicherung &amp; Wiederherstellung</b><br>Exportieren Sie Einstellungen, Regeln, Listen und eigene Server in eine einzige portable JSON-Datei. Geheimnisse und gerätegebundene Werte werden nie exportiert, und Importe aktivieren niemals stillschweigend Fake SNI oder LAN-Freigabe.</td>
<td width="50%" valign="top"><b>🖥️ Modi Einfach &amp; Vollständig</b><br>Kompakte 1-Button-Ansicht „Einfach“ für den Alltag und erweiterbares Dashboard „Vollständig“ mit Echtzeit-Latenz-Sparklines, Schnellsteuerung in Tray/Menüleiste und Live-Abfrageprotokollen ausschließlich im RAM.</td>
</tr>
</table>

## 🎬 Video-Rundgang

Ein 3-minütiger kommentierter Rundgang durch Verbindung, Schutzstufen, Server, DPI-Umgehung, Proxy, Regeln, LAN-DNS + iPhone-Einrichtung, Fake SNI, Diagnosewerkzeuge und Sicherung. Klicken Sie auf die Vorschau für das vollständige Video mit Ton ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline Video-Rundgang (für das vollständige Video klicken)"></a>
</p>

## 🔒 Datenschutz

Ghostline läuft vollständig auf Ihrem Gerät — **ohne Telemetrie, ohne Benutzerkonten und ohne Analyse-Tracking**. Besuchte Domains und Proxy-Ziele werden niemals auf die Festplatte geschrieben (Live-Abfrage- und Verbindungsprotokolle verbleiben ausschließlich im RAM). Die vollständige Liste aller Netzwerkanfragen und Sicherheitsgarantien finden Sie in **[PRIVACY.md](../PRIVACY.md)**.

## 📚 Dokumentation

| Dokument | Überblick |
| --- | --- |
| [Dokumentationsindex](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Vollständige Übersicht aller Ghostline-Anleitungen und technischen Referenzen |
| [Schnellstart](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Erster Start, 1-Klick-Verbindung, Freigabe blockierter Websites und DNS-Notfallwiederherstellung |
| [Installation, Aktualisierung & Deinstallation](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Systemanforderungen, Pakete, SHA-256-Prüfung, In-App-Selbstupdate und saubere Entfernung |
| [Benutzerhandbuch](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Detaillierter Rundgang durch alle Ansichten, DPI-Umgehung, Proxy, Regeln, LAN-DNS, Fake SNI und Werkzeuge |
| [Architektur & Sicherheitsnetz](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Datenfluss, 5-Schicht-Windows- / systemd- / launchd-Wiederherstellung, Kompilierung aus dem Quellcode und Projektstruktur |
| [Plattformmatrix](../docs/platforms.md) | Maintainer-Übersicht aller OS-spezifischen Implementierungen für Windows, Linux und macOS |
| [Datenschutzrichtlinie](../PRIVACY.md) | Verpflichtung zu null Telemetrie, lokale Datenspeicherung und Prüfung signierter Listen |
| [Mitwirken](../CONTRIBUTING.md) & [Sicherheit](../SECURITY.md) | Fehler melden, Übersetzungen/PRs beitragen und Sicherheitslücken verantwortungsvoll melden |

## ⚠️ Bekannte Einschränkungen

- **macOS:** Erfordert macOS 26+ auf Apple Silicon (M1+); Fake SNI und LAN-DNS-Server sind unter macOS nicht enthalten; SpoofDPI arbeitet ausschließlich per Blacklist (IPv4), damit Spiele-Traffic außerhalb des TUN bleibt; deaktivieren Sie iCloud Private Relay oder das im Browser integrierte Secure DNS, falls Anfragen Ghostline umgehen. Das Ziehen von `Ghostline.app` in den Papierkorb entfernt den LaunchDaemon nicht — deinstallieren Sie ihn zuvor über **Einstellungen → Dienst deinstallieren**.
- **Windows:** Releases sind noch nicht Authenticode-signiert (SHA-256 prüfen und dann in SmartScreen auf *Weitere Informationen → Trotzdem ausführen* klicken); manche Antivirenprogramme melden WinDivert (fügen Sie `bin\zapret2` zu den Ausnahmen hinzu); die LAN-Freigabe erfordert ein **Privates** Netzwerkprofil.
- **Linux:** Erfordert systemd, GTK 4 und WebKitGTK 6.0 (AppImage benötigt glibc 2.39+); GNOME besitzt standardmäßig kein System-Tray; die automatische System-Proxy-Konfiguration unterstützt GNOME und KDE; Fake SNI benötigt unter Chromium/Ubuntu `libnss3-tools`.
- **LAN-DNS:** Geräte, die das DNS Ihres PCs nutzen, verlieren die Internetverbindung, sobald der PC getrennt wird oder in den Energiesparmodus wechselt (Ghostline warnt vor dem Trennen, solange LAN-Clients aktiv sind).

## ⚖️ Haftungsausschluss

Ghostline wird zu Datenschutz-, Sicherheits-, Forschungs- und Bildungszwecken bereitgestellt. Sie tragen die alleinige Verantwortung für die Einhaltung der Gesetze Ihrer Rechtsordnung sowie der Nutzungsbedingungen Ihres Netzanbieters. Ghostline liefert, empfiehlt und pflegt keine Listen von Websites, die von Behörden gesperrt wurden. Bereitstellung „wie besehen“, ohne jegliche Gewährleistung — siehe [LICENSE](../LICENSE).

## 📄 Lizenz & Danksagung

Veröffentlicht unter **[GNU GPL-3.0-only](../LICENSE)** (v0.1.0–v0.1.1 standen unter MIT). Basiert auf [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) und [Wails v3](https://v3.wails.io) und wurde inspiriert von [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Lizenzen von Drittanbietern sind in [NOTICE](../NOTICE) aufgeführt.

## 💖 Spenden

Ghostline ist kostenlos und Open Source. Bitte ziehen Sie in Betracht, zuerst die zugrunde liegenden Upstream-Projekte zu unterstützen ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Um Ghostline direkt zu unterstützen:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Mit PayPal spenden"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoins (USDT / USDC — nur BNB Smart Chain BEP20 oder Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (zum Anzeigen des QR-Codes klicken)</summary>
<br>
Mit MoMo oder einer beliebigen vietnamesischen Banking-App (VietQR / Napas 247) scannen.
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo- / VietQR-Spenden-QR-Code"></p>
</details>
