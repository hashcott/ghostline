<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline logo">

# Ghostline

**適用於 Windows、Linux 與 macOS 的一鍵加密 DNS 及 DPI 繞過工具。**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-inactive-dark.svg"><img src="../docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-active-dark.svg"><img src="../docs/images/languages/zh-TW-active-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="README.es.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/es-inactive-dark.svg"><img src="../docs/images/languages/es-inactive-light.svg" alt="Español" height="32"></picture></a>
  <a href="README.de.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/de-inactive-dark.svg"><img src="../docs/images/languages/de-inactive-light.svg" alt="Deutsch" height="32"></picture></a>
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

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/zh-TW-dark.svg"><img src="../docs/images/website/zh-TW-light.svg" alt="官網與下載" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline 會在本地執行加密 DNS 伺服器（`127.0.0.1` / `::1`），透過 **DoH、DoT、DoQ 或 DNSCrypt** 將查詢轉發至經過驗證且速度最快的解析器。當網路透過深度封包檢測（DPI）干擾加密連線時，Ghostline 會將加密 DNS 與內建且經過雜湊鎖定的 DPI 繞過引擎（**zapret2**、**GoodbyeDPI**，或 macOS 上的 **SpoofDPI** 選擇性 TUN）以及自動網頁分片結合使用。更重要的是，其架構設計確保**始終還原您原本的 DNS 設定**——即使發生程式當機、防毒軟體隔離或意外斷電亦然。

> ⚖️ 下載或使用 Ghostline 即表示您同意[免責聲明](#免責聲明)與 [GPL-3.0 授權條款](../LICENSE)。Ghostline 專為隱私、安全與研究用途而建置；您須自行承擔依法合規使用之責任。

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline 簡易介面">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline 完整介面">
</p>

## 📦 安裝與更新

### 一行指令安裝

**Windows 10 / 11 (x64)** — 於 PowerShell 中執行：

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) 與 macOS (Apple Silicon, macOS 26+)** — 於終端機中執行：

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

若要在 Linux 或 macOS 上安裝指定的 Beta 版本：

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

兩個腳本在安裝前皆會依據 `SHA256SUMS` 驗證 SHA-256（[install.ps1](../site/install.ps1)、[install.sh](../site/install.sh)）。

### 手動下載

前往**[下載頁面](https://hashcott.github.io/ghostline/)**自動偵測適合您系統的安裝程式，或從 **[GitHub Releases](https://github.com/hashcott/ghostline/releases)** 自行挑選：

| 平台 | 安裝套件 | 備註 |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | 安裝版支援應用程式內一鍵更新；可攜版會將資料儲存在 `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | 拖曳至 `/Applications` 即可使用免密碼的應用程式內一鍵更新 |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / 其他 Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | 執行 `sudo ./install.sh`、`makepkg -si` 或 `chmod +x *.AppImage` |

### 版本更新

- **macOS（`/Applications/Ghostline.app`）與 Windows（安裝版）：** 當有新版本發布時，Ghostline 會顯示應用程式內更新提示——點擊**立即更新**即可自動下載、驗證 `ed25519` + SHA-256（macOS 另會驗證 `codesign`）、安裝、重新啟動並自動重新連線。
- **Linux：** 更新彈窗會提供套件直接下載按鈕，以及一行依您的安裝類型（`.deb`、`.rpm`、`tar.gz`、`AppImage` 或 `PKGBUILD`）量身打造的可複製更新指令。

完整的安裝、驗證、疑難排解與解除安裝步驟請參閱 **[安裝與更新](../docs/start/install-and-update.md)**。

## ⚡ 為什麼選擇 Ghostline

| | Ghostline | 系統預設 DNS | 傳統 VPN |
| --- | --- | --- | --- |
| **加密 DNS** | 全系統層級 DoH、DoT、DoQ 與 DNSCrypt | UDP 連接埠 53 明文傳輸（ISP 可見且易遭偽造劫持） | 加密傳輸，但受限於 VPN 服務商 |
| **遊戲與下載延遲** | **原生速度** — 直接路由（macOS 選擇性 TUN 會排除 `steamcontent.com` 與遊戲流量） | 原生速度 | 額外節點中轉與頻寬限速 |
| **SNI / DPI 干擾** | 內建 **zapret2**、**GoodbyeDPI**、**SpoofDPI** 與代理分片 | 遭到封鎖 / 連線重設 | 透過遠端通道繞過 |
| **DNS 安全防護網** | Windows 提供 **5 層還原機制**；Linux 與 macOS 支援 `systemd` / `launchd` 自動還原 | 無 | 斷網保護（Kill-switch）可能導致區網或網際網路完全斷線 |
| **隱私與費用** | **免費、開源（GPL-3.0）、零遙測** | ISP 記錄查詢紀錄 | 需付費訂閱並信任服務商 |

## ✨ 功能特色

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="伺服器"><br><b>智慧伺服器挑選</b>：平行掃描 DoH、DoT、DoQ 與 DNSCrypt 解析器，過濾遭污染的回應，並為每個網路環境記住最快且健康的伺服器。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI 繞過"><br><b>雜湊鎖定 DPI 繞過</b>：內建 <b>zapret2</b> 與 <b>GoodbyeDPI</b>（Windows/Linux），搭配簽署的每日策略與自動調校；macOS 提供 <b>SpoofDPI</b> 選擇性 TUN 與預設群組（Steam、Discord、YouTube、X），讓遊戲維持原生延遲。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="代理伺服器"><br><b>本地代理與自動分片</b>：支援 HTTP/HTTPS/SOCKS4/5 代理伺服器，具備自動 TLS ClientHello 分割、系統代理整合，並可透過 QR Code 在 Wi-Fi 區網內分享。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="規則與清單"><br><b>規則與社群清單</b>：可設定封鎖、放行、Fake DNS、分片或經由上游代理路由。支援匯入 hosts、AdBlock/AdGuard、dnsmasq、RPZ、Clash、v2ray、sing-box 或 CIDR 清單並定期自動更新。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS 伺服器"><br><b>家庭區網 DNS 伺服器</b> <i>（Windows 與 Linux）</i>：透過連接埠 53 或 DoH 將加密 DNS 分享給同一 Wi-Fi 下的手機、電視、遊戲主機與路由器，並附帶 QR 設定頁面與 iOS 描述檔。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>（Windows 與 Linux，手動啟用）</i>：為指定網域透過相容 CDN 進行網域前置（Domain Fronting），使用範圍嚴格受限的本地憑證，並於中斷連線時自動移除。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS 查詢"><br><b>診斷工具</b>：支援具污染偵測的多來源 DNS 查詢、進階伺服器評分（延遲、掉包率、DNSSEC、廣告過濾）以及 DNS Stamp 解析／建立工具。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare IP 搜尋"><br><b>Cloudflare 乾淨 IP 搜尋工具</b>：實測 Cloudflare IP 網段的真實延遲與下載速度，並將乾淨 IP 直接轉換為可用的 <code>ip=</code> 規則。</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ 永不斷線保障</b><br>每次變更前皆會為原始 DNS 建立快照。Windows 提供 5 層還原機制（正常中斷、監看程式、開機還原、登入工作、SYSTEM 網路守衛）；Linux 與 macOS 則提供 <code>systemd</code> 與 <code>launchd</code> 還原機制。</td>
<td width="50%" valign="top"><b>🚀 應用程式內一鍵更新</b><br>應用程式內更新彈窗即時顯示進度，透過 <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code> 進行驗證。macOS 與 Windows 支援自動重啟並重新連線；Linux 則提供直接下載與一鍵複製的更新指令。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 種語言與 RTL 版面</b><br>完整的原生介面與系統匣／選單列在地化，涵蓋越南語、英語、中文（簡體／繁體）、日語、韓語、多款歐洲語言，以及完整的阿拉伯語 RTL 介面配置。</td>
<td width="50%" valign="top"><b>🔐 密碼學信任機制</b><br>每日伺服器與策略清單採用 <code>ed25519</code> 簽章；DNSCrypt 解析器經由 <code>minisign</code> 驗證；內建 DPI 引擎於每次啟動前均會核對鎖定的 SHA-256 雜湊值。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 安全備份與還原</b><br>將設定、規則、清單與自訂伺服器匯出為單一可攜式 JSON 檔案。絕不匯出敏感憑證與機器綁定數值，且匯入時絕不會靜默啟用 Fake SNI 或區網分享。</td>
<td width="50%" valign="top"><b>🖥️ 簡易與完整雙模式</b><br>日常使用可切換至精簡的單一按鈕「簡易」檢視，亦可隨時展開為「完整」儀表板，查看即時延遲走勢圖、使用系統匣／選單列快速控制，以及僅存於記憶體中的即時查詢紀錄。</td>
</tr>
</table>

## 🎬 影片導覽

一段 3 分鐘的旁白導覽，帶您了解連線、防護等級、伺服器、DPI 繞過、代理、規則、區網 DNS + iPhone 設定、Fake SNI、診斷工具與備份功能。點擊預覽圖即可觀看完整有聲影片（[Tiếng Việt](../docs/videos/guide-vi.mp4)）。

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline 影片導覽（點擊觀看完整影片）"></a>
</p>

## 🔒 隱私權

Ghostline 完全在您的裝置上本機執行，**無任何遙測、無須帳號、無任何分析追蹤**。造訪過的網域與代理目的地絕不會寫入磁碟（即時查詢與連線紀錄僅保留於記憶體中）。完整的網路請求清單與安全性保證請參閱 **[PRIVACY.md](../PRIVACY.md)**。

## 📚 說明文件

| 文件 | 內容概覽 |
| --- | --- |
| [文件索引](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | 所有 Ghostline 使用指南與技術參考的完整目錄 |
| [快速入門](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | 初次啟動、一鍵連線、修復遭封鎖的網站以及緊急還原 DNS |
| [安裝、更新與解除安裝](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | 系統需求、安裝套件、SHA-256 驗證、應用程式內自動更新與完整移除 |
| [使用手冊](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | 各個畫面、DPI 繞過、代理、規則、區網 DNS、Fake SNI 與診斷工具詳解 |
| [架構與安全防護網](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | 資料流向、Windows 5 層 / systemd / launchd 還原機制、從原始碼建置與專案結構 |
| [平台矩陣](../docs/platforms.md) | 供維護者參考的 Windows、Linux 與 macOS 各作業系統實作對照表 |
| [隱私權政策](../PRIVACY.md) | 零遙測承諾、本機資料儲存與簽章清單驗證說明 |
| [參與貢獻](../CONTRIBUTING.md) 與 [安全性政策](../SECURITY.md) | 如何回報錯誤、貢獻翻譯／PR 以及負責任地揭露安全性漏洞 |

## ⚠️ 已知限制

- **macOS：** 需要 Apple Silicon（M1 以上）與 macOS 26+；macOS 版本未包含 Fake SNI 與區網 DNS 伺服器；SpoofDPI 僅採用黑名單模式（IPv4），以確保遊戲流量不經過 TUN；若查詢繞過了 Ghostline，請停用 iCloud 私密轉送（Private Relay）或瀏覽器內建的安全 DNS。直接將 `Ghostline.app` 拖入垃圾桶並不會移除 LaunchDaemon——請先透過**設定 → 解除安裝服務**進行移除。
- **Windows：** 發行版本尚未進行 Authenticode 簽署（請先驗證 SHA-256，再於 SmartScreen 中點擊*更多資訊 → 仍要執行*）；部分防毒軟體會誤報 WinDivert（請將 `bin\zapret2` 加入排除清單）；區網分享需要將網路設定檔設為**私人**網路。
- **Linux：** 需要 systemd、GTK 4 與 WebKitGTK 6.0（AppImage 需要 glibc 2.39+）；GNOME 預設沒有系統匣；系統代理自動設定支援 GNOME 與 KDE；在 Chromium／Ubuntu 上使用 Fake SNI 需要安裝 `libnss3-tools`。
- **區網 DNS：** 當主電腦中斷連線或進入睡眠時，使用該電腦 DNS 的裝置將會斷網（當有區網用戶端連線時，Ghostline 會在中斷連線前跳出提示）。

## ⚖️ 免責聲明

Ghostline 僅供隱私保護、安全研究與教育用途。您須自行承擔遵守所在司法管轄區法律及網路服務供應商條款的所有責任。Ghostline 不隨附、不推薦亦不維護任何遭主管機關封鎖的網站清單。本軟體依「現況」提供，不附帶任何形式之擔保——詳見 [LICENSE](../LICENSE)。

## 📄 授權與致謝

本專案依據 **[GNU GPL-3.0-only](../LICENSE)** 授權釋出（v0.1.0–v0.1.1 採用 MIT 授權）。建置於 [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert) 與 [Wails v3](https://v3.wails.io) 之上，並受 [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient) 啟發。第三方授權條款列於 [NOTICE](../NOTICE)。

## 💖 贊助支持

Ghostline 為免費且開源的軟體。請優先考慮支持其所依賴的上游引擎專案（[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert)、[dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[Wails](https://wails.io)）。若想直接贊助 Ghostline：

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="透過 PayPal 贊助"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**穩定幣（USDT / USDC — 僅限 BNB Smart Chain BEP20 或 Arc 網路）：**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b>（點擊顯示 QR Code）</summary>
<br>
使用 MoMo 或任何越南銀行 App（VietQR / Napas 247）掃碼贊助。
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo / VietQR 贊助 QR Code"></p>
</details>
