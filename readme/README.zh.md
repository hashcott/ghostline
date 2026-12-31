<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline logo">

# Ghostline

**适用于 Windows、Linux 和 macOS 的一键加密 DNS 与 DPI 绕过工具。**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-active-dark.svg"><img src="../docs/images/languages/zh-active-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-inactive-dark.svg"><img src="../docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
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

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/zh-dark.svg"><img src="../docs/images/website/zh-light.svg" alt="官网与下载" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline 在本地运行一个加密 DNS 服务器（`127.0.0.1` / `::1`），通过 **DoH、DoT、DoQ 或 DNSCrypt** 将查询转发至经过验证且速度最快的解析器。当网络通过深度包检测（DPI）干扰加密连接时，Ghostline 会将加密 DNS 与内置且经过哈希锁定的 DPI 绕过引擎（**zapret2**、**GoodbyeDPI**，或 macOS 上的 **SpoofDPI** 选择性 TUN）以及自动网页分片结合使用。最重要的是，它的设计确保**始终恢复您原有的 DNS 设置**——即使遭遇程序崩溃、杀毒软件隔离或意外断电也是如此。

> ⚖️ 下载或使用 Ghostline 即表示您同意[免责声明](#免责声明)以及 [GPL-3.0 许可证](../LICENSE)。Ghostline 专为隐私保护、安全与研究而打造；您有责任依法合规地使用本软件。

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline 简易界面">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline 完整界面">
</p>

## 📦 安装与更新

### 一键命令行安装

**Windows 10 / 11 (x64)** — 在 PowerShell 中运行：

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) 与 macOS (Apple Silicon, macOS 26+)** — 在终端中运行：

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

如需在 Linux 或 macOS 上安装指定的 Beta 版本：

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

两个脚本在安装前均会根据 `SHA256SUMS` 校验 SHA-256（[install.ps1](../site/install.ps1)、[install.sh](../site/install.sh)）。

### 手动下载

访问**[下载页面](https://hashcott.github.io/ghostline/)**自动匹配您的系统安装包，或前往 **[GitHub Releases](https://github.com/hashcott/ghostline/releases)** 自行选择：

| 平台 | 安装包 | 说明 |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | 安装版支持应用内一键更新；便携版将数据保存在 `data\` 目录 |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | 拖入 `/Applications` 即可体验免密码应用内一键更新 |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / 其他 Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | 运行 `sudo ./install.sh`、`makepkg -si` 或 `chmod +x *.AppImage` |

### 版本更新

- **macOS（`/Applications/Ghostline.app`）与 Windows（安装版）：** 有新版本发布时，Ghostline 会弹出应用内更新提示——点击**立即更新**即可自动完成下载、校验 `ed25519` + SHA-256（macOS 还会验证 `codesign`）、安装、重启并自动重连。
- **Linux：** 更新弹窗会提供直接下载安装包按钮，以及一条根据您安装方式（`.deb`、`.rpm`、`tar.gz`、`AppImage` 或 `PKGBUILD`）定制的可一键复制更新命令。

完整的安装、校验、故障排查及卸载步骤请参阅 **[安装与更新](../docs/start/install-and-update.md)**。

## ⚡ 为什么选择 Ghostline

| | Ghostline | 系统默认 DNS | 传统 VPN |
| --- | --- | --- | --- |
| **加密 DNS** | 系统级 DoH、DoT、DoQ 与 DNSCrypt | UDP 53 端口明文传输（运营商可见且易被劫持篡改） | 加密传输，但绑定于 VPN 服务商 |
| **游戏与下载延迟** | **原生速度** — 直连路由（macOS 选择性 TUN 会排除 `steamcontent.com` 与游戏流量） | 原生速度 | 额外路由中转与带宽限速 |
| **SNI / DPI 干扰** | 内置 **zapret2**、**GoodbyeDPI**、**SpoofDPI** 与代理分片 | 被阻断 / 连接重置 | 通过远程隧道绕过 |
| **DNS 安全保障** | Windows 上提供 **5 层恢复机制**；Linux 与 macOS 上支持 `systemd` / `launchd` 自动恢复 | 无 | 断网锁（Kill-switch）可能导致局域网或互联网完全断连 |
| **隐私与费用** | **免费、开源（GPL-3.0）、零遥测** | 运营商记录查询日志 | 需付费订阅并信任服务商 |

## ✨ 核心功能

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="服务器"><br><b>智能服务器选择</b>：并行扫描 DoH、DoT、DoQ 和 DNSCrypt 解析器，过滤掉被污染的应答，并针对不同网络环境记住最快且健康的服务器。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI 绕过"><br><b>哈希锁定的 DPI 绕过</b>：内置 <b>zapret2</b> 与 <b>GoodbyeDPI</b>（Windows/Linux），搭配经签名的每日策略与自动调优；macOS 上提供 <b>SpoofDPI</b> 选择性 TUN，内置预设分组（Steam、Discord、YouTube、X），让游戏保持原生延迟。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="代理"><br><b>本地代理与自动分片</b>：支持 HTTP/HTTPS/SOCKS4/5 代理，具备自动 TLS ClientHello 拆分、系统代理集成，并可通过二维码在 Wi-Fi 局域网内共享。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="规则与列表"><br><b>规则与社区列表</b>：支持拦截、放行、Fake DNS、分片或经由上游代理转发。可导入 hosts、AdBlock/AdGuard、dnsmasq、RPZ、Clash、v2ray、sing-box 或 CIDR 列表并定时更新。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS 服务器"><br><b>家庭局域网 DNS 服务器</b> <i>（Windows 与 Linux）</i>：通过 53 端口或 DoH 向同一 Wi-Fi 下的手机、电视、游戏主机和路由器共享加密 DNS，提供二维码配置页及 iOS 描述文件。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>（Windows 与 Linux，需手动开启）</i>：为指定域名通过兼容 CDN 进行域前置（Domain Fronting），使用作用域严格受限的本地证书，并在断开连接时自动移除。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS 查询"><br><b>诊断工具</b>：支持带污染检测的多源 DNS 查询、高级服务器评分（延迟、丢包、DNSSEC、广告过滤）以及 DNS Stamp 解析器/生成器。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare IP 筛选"><br><b>Cloudflare 优选 IP 工具</b>：实测 Cloudflare 网段的真实延迟与下载速度，并将优质 IP 一键转换为可用的 <code>ip=</code> 规则。</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ 永不断网保障</b><br>每次修改前都会对原有 DNS 进行快照备份。Windows 上具备 5 层恢复机制（正常断开、看门狗、启动恢复、登录任务、SYSTEM 级网络守卫）；Linux 与 macOS 上提供 <code>systemd</code> 与 <code>launchd</code> 自动恢复。</td>
<td width="50%" valign="top"><b>🚀 应用内一键更新</b><br>应用内更新弹窗实时显示下载进度，通过 <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code> 校验。macOS 与 Windows 支持自动重启并重连；Linux 提供直接下载与一键复制的安装命令。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 种语言与 RTL 布局</b><br>覆盖完整原生界面与系统托盘/菜单栏本地化，支持越南语、英语、中文（简体/繁体）、日语、韩语、多种欧洲语言以及完整的阿拉伯语 RTL 布局。</td>
<td width="50%" valign="top"><b>🔐 密码学可信校验</b><br>每日服务器与策略列表使用 <code>ed25519</code> 签名；DNSCrypt 解析器使用 <code>minisign</code> 验证；内置 DPI 引擎在每次启动前均会核对锁定的 SHA-256 哈希值。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 安全备份与还原</b><br>将设置、规则、列表与自定义服务器导出为单个便携 JSON 文件。绝不导出敏感凭据与机器绑定信息，导入时也绝不会静默开启 Fake SNI 或局域网共享。</td>
<td width="50%" valign="top"><b>🖥️ 简易与完整双模式</b><br>日常使用可选择精简的单按钮「简易」视图，也可随时展开为「完整」仪表盘，查看实时延迟走势图、使用托盘/菜单栏快捷控制以及仅存放在内存中的实时查询日志。</td>
</tr>
</table>

## 🎬 视频演示

一段 3 分钟的旁白演示视频，带您了解连接、保护级别、服务器、DPI 绕过、代理、规则、局域网 DNS + iPhone 配置、Fake SNI、诊断工具及备份还原。点击预览图观看完整有声视频（[Tiếng Việt](../docs/videos/guide-vi.mp4)）。

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline 视频演示（点击观看完整视频）"></a>
</p>

## 🔒 隐私保护

Ghostline 完全在您的本地设备上运行，**无任何遥测、无需注册账号、无任何分析统计**。访问过的域名与代理目标地址绝不会写入磁盘（实时查询与连接日志仅保存在内存中）。完整的网络请求清单与安全保障请参阅 **[PRIVACY.md](../PRIVACY.md)**。

## 📚 文档导航

| 文档 | 内容概览 |
| --- | --- |
| [文档索引](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Ghostline 全部使用指南与技术参考的总目录 |
| [快速开始](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | 首次启动、一键连接、修复无法访问的网站与紧急恢复 DNS |
| [安装、更新与卸载](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | 系统要求、安装包说明、SHA-256 校验、应用内自动更新与彻底卸载 |
| [用户指南](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | 各个界面、DPI 绕过、代理、规则、局域网 DNS、Fake SNI 与工具的详细说明 |
| [架构与安全保障](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | 数据流向、Windows 5 层 / systemd / launchd 恢复机制、源码编译与项目结构 |
| [平台实现矩阵](../docs/platforms.md) | 面向维护者的 Windows、Linux、macOS 各平台差异实现对照表 |
| [隐私政策](../PRIVACY.md) | 零遥测承诺、本地数据存储与签名列表校验说明 |
| [参与贡献](../CONTRIBUTING.md) 与 [安全政策](../SECURITY.md) | 问题反馈、翻译/PR 贡献指南以及安全漏洞负责任披露流程 |

## ⚠️ 已知限制

- **macOS：** 需要 Apple Silicon（M1 及以上）并运行 macOS 26+；macOS 版不包含 Fake SNI 与局域网 DNS 服务器功能；SpoofDPI 仅采用黑名单模式（IPv4），以确保游戏流量不经过 TUN；若发现查询绕过了 Ghostline，请关闭 iCloud 专用代理（Private Relay）或浏览器内置的安全 DNS。直接将 `Ghostline.app` 拖入废纸篓不会移除 LaunchDaemon——请先通过**设置 → 卸载服务**进行卸载。
- **Windows：** 发行版暂未进行 Authenticode 代码签名（请先校验 SHA-256，并在 SmartScreen 提示中点击*更多信息 → 仍要运行*）；部分杀毒软件可能误报 WinDivert（请将 `bin\zapret2` 添加到排除项）；启用局域网共享需要将网络配置文件设为**专用**网络。
- **Linux：** 需要 systemd、GTK 4 和 WebKitGTK 6.0（AppImage 需要 glibc 2.39+）；GNOME 默认无系统托盘图标；系统代理自动配置仅支持 GNOME 与 KDE；在 Chromium / Ubuntu 上使用 Fake SNI 需要安装 `libnss3-tools`。
- **局域网 DNS：** 当主电脑断开连接或进入休眠时，使用该电脑作为 DNS 的其他设备将会断网（当有局域网客户端活跃时，Ghostline 会在断开前弹出提示）。

## ⚖️ 免责声明

Ghostline 仅用于隐私保护、安全研究及教学目的。您须自行承担遵守所在司法管辖区法律法规以及网络服务提供商条款的全部责任。Ghostline 不内置、不推荐也不维护任何被监管机构屏蔽的网站列表。本软件按“原样”提供，不附带任何明示或暗示的担保——详见 [LICENSE](../LICENSE)。

## 📄 许可证与致谢

本项目以 **[GNU GPL-3.0-only](../LICENSE)** 许可证发布（v0.1.0–v0.1.1 为 MIT 许可证）。基于 [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert) 与 [Wails v3](https://v3.wails.io) 构建，并受到 [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient) 的启发。第三方组件许可证详见 [NOTICE](../NOTICE)。

## 💖 赞助支持

Ghostline 是一款免费开源软件。请优先考虑支持其依赖的上游引擎项目（[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert)、[dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[Wails](https://wails.io)）。如需直接赞助 Ghostline：

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="通过 PayPal 赞助"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**稳定币（USDT / USDC — 仅支持 BNB Smart Chain BEP20 或 Arc 网络）：**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b>（点击展开二维码）</summary>
<br>
使用 MoMo 或任意越南银行 App（VietQR / Napas 247）扫码赞助。
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo / VietQR 赞助二维码"></p>
</details>
