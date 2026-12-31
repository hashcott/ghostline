<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline ロゴ">

# Ghostline

**Windows、Linux、macOS向けのワンクリック暗号化DNS＆DPI回避ツール**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-inactive-dark.svg"><img src="../docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-inactive-dark.svg"><img src="../docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="README.es.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/es-inactive-dark.svg"><img src="../docs/images/languages/es-inactive-light.svg" alt="Español" height="32"></picture></a>
  <a href="README.de.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/de-inactive-dark.svg"><img src="../docs/images/languages/de-inactive-light.svg" alt="Deutsch" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ja-active-dark.svg"><img src="../docs/images/languages/ja-active-light.svg" alt="日本語" height="32"></picture></a>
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

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/ja-dark.svg"><img src="../docs/images/website/ja-light.svg" alt="公式サイト・ダウンロード" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostlineはローカルで暗号化DNSサーバー（`127.0.0.1` / `::1`）を起動し、**DoH、DoT、DoQ、またはDNSCrypt**を通じて検証済みの最速リゾルバーへクエリを転送します。ディープパケットインスペクション（DPI）によって暗号化通信が妨害されるネットワークでは、暗号化DNSに加え、ハッシュ検証済みで同梱されているDPI回避エンジン（**zapret2**、**GoodbyeDPI**、またはmacOSの選択的TUNを用いた**SpoofDPI**）と自動Webフラグメンテーションを組み合わせて動作します。何よりも、クラッシュやウイルス対策ソフトによる隔離、停電が発生した後でも**必ず元のDNS設定を復元できる**ように設計されています。

> ⚖️ Ghostlineをダウンロードまたは使用することで、[免責事項](#免責事項)および[GPL-3.0ライセンス](../LICENSE)に同意したものとみなされます。Ghostlineはプライバシー保護、セキュリティ、および研究を目的として開発されており、法令を遵守して使用する責任は利用者本人に帰属します。

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline シンプル画面">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline フル画面">
</p>

## 📦 インストールとアップデート

### 1行コマンドでインストール

**Windows 10 / 11 (x64)** — PowerShellで実行:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) ＆ macOS (Apple Silicon, macOS 26+)** — ターミナルで実行:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

LinuxまたはmacOSで特定のベータ版をインストールする場合:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

どちらのスクリプトもインストール前に`SHA256SUMS`と照合してSHA-256ハッシュを検証します（[install.ps1](../site/install.ps1)、[install.sh](../site/install.sh)）。

### 手動ダウンロード

自動判定インストーラーは **[ダウンロードページ](https://hashcott.github.io/ghostline/)** から取得するか、**[GitHub Releases](https://github.com/hashcott/ghostline/releases)** からお選びください:

| プラットフォーム | パッケージ | 備考 |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | インストーラー版はアプリ内ワンクリック更新に対応。ポータブル版は`data\`にデータを保存 |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | `/Applications`へドラッグするとパスワード不要のアプリ内ワンクリック更新が可能 |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / その他のLinux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | `sudo ./install.sh`、`makepkg -si`、または`chmod +x *.AppImage`を実行 |

### アップデート方法

- **macOS（`/Applications/Ghostline.app`）＆ Windows（インストーラー版）:** 新しいリリースが公開されるとアプリ内にアップデートポップアップが表示されます。**今すぐアップデート**をクリックすると、ダウンロード、`ed25519`＋SHA-256（macOSではさらに`codesign`）の検証、インストール、再起動、自動再接続までが一貫して行われます。
- **Linux:** ポップアップにパッケージの直接ダウンロードボタンと、インストール形式（`.deb`、`.rpm`、`tar.gz`、`AppImage`、`PKGBUILD`）に合わせたコピー可能な1行のアップデートコマンドが表示されます。

インストール、検証、トラブルシューティング、アンインストールの詳細な手順は **[インストールとアップデート](../docs/start/install-and-update.md)** をご覧ください。

## ⚡ Ghostlineが選ばれる理由

| | Ghostline | OS標準のDNS | 従来のVPN |
| --- | --- | --- | --- |
| **暗号化DNS** | システム全体でDoH、DoT、DoQ、DNSCryptに対応 | 平文のUDPポート53（ISPから閲覧・改ざん可能） | 暗号化されるがVPN事業者に依存 |
| **ゲーム・ダウンロードの遅延** | **ネイティブ速度** — 直接ルーティング（macOSの選択的TUNでは`steamcontent.com`やゲームを除外） | ネイティブ速度 | 中継ホップの増加・帯域制限 |
| **SNI / DPI による妨害** | **zapret2**、**GoodbyeDPI**、**SpoofDPI**およびプロキシ分割を内蔵 | 遮断・リセット | リモートトンネル経由で回避 |
| **DNSセーフティネット** | Windowsでは**5層の復元機構**、Linux・macOSでは`systemd` / `launchd`による復元 | なし | キルスイッチでLANやネットが遮断される場合あり |
| **プライバシーとコスト** | **無料・オープンソース（GPL-3.0）・テレメトリ一切なし** | ISPがクエリを記録 | サブスクリプション契約と事業者への信頼が必要 |

## ✨ 主な機能

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="サーバー"><br><b>スマートサーバー選択</b>: DoH、DoT、DoQ、DNSCryptリゾルバーを並列スキャンし、汚染（ポイズニング）された応答を除外して、ネットワークごとに最も高速で健全なサーバーを記憶します。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI回避"><br><b>ハッシュ検証済みDPI回避</b>: 署名付きの日次戦略と自動調整に対応した<b>zapret2</b>＆<b>GoodbyeDPI</b>（Windows/Linux）を同梱。macOSではSteam・Discord・YouTube・X向けのプリセットグループを備えた<b>SpoofDPI</b>選択的TUNにより、ゲームのPing値をネイティブのまま維持します。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="プロキシ"><br><b>ローカルプロキシ＆自動フラグメンテーション</b>: TLS ClientHello自動分割、システムプロキシ連携、QRコードによるWi-Fi LAN共有に対応したHTTP/HTTPS/SOCKS4/5プロキシを提供します。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="ルールとリスト"><br><b>ルール＆コミュニティリスト</b>: ブロック、許可、Fake DNS、フラグメント、上流プロキシ経由のルーティングを設定可能。hosts、AdBlock/AdGuard、dnsmasq、RPZ、Clash、v2ray、sing-box、CIDR形式のリストを取り込み、定期更新できます。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNSサーバー"><br><b>家庭内LAN DNSサーバー</b> <i>（Windows＆Linux）</i>: ポート53またはDoH経由で、同じWi-Fi上のスマートフォン、テレビ、ゲーム機、ルーターに暗号化DNSを共有できます。QRセットアップページやiOSプロファイルも生成可能です。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>（Windows＆Linux、オプトイン）</i>: 切断時に自動削除される厳密にスコープされたローカル証明書を用い、対応CDN配下の指定ドメインに対してドメインフロンティングを行います。</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS Lookup"><br><b>診断ツール</b>: 汚染検出機能付きのマルチソースDNSルックアップ、高機能サーバー評価ツール（遅延、パケットロス、DNSSEC、広告フィルタリング）、およびDNSスタンプの読み取り・生成ツールを搭載。</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare IPファインダー"><br><b>Cloudflare クリーンIPファインダー</b>: CloudflareのIPレンジ全体で実際の遅延とダウンロード速度を測定し、クリーンなIPをそのまま使える<code>ip=</code>ルールに変換します。</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ インターネット接続を失わない設計</b><br>変更前に必ず元のDNS設定をスナップショット保存します。Windowsでは5層の復元機構（正常切断、ウォッチドッグ、起動時復元、ログオンタスク、SYSTEM Network Guard）、LinuxとmacOSでは<code>systemd</code>および<code>launchd</code>による復元を備えています。</td>
<td width="50%" valign="top"><b>🚀 アプリ内ワンクリック更新</b><br>リアルタイムの進捗表示付きアップデートモーダルを搭載し、<code>ed25519</code>による<code>SHA256SUMS.sig</code>、SHA-256、および<code>codesign</code>で検証します。macOSとWindowsでは自動で再起動・再接続され、Linuxでは直接ダウンロードとコピー可能な1行コマンドを案内します。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14言語＆RTL対応</b><br>ベトナム語、英語、中国語（簡体字・繁体字）、日本語、韓国語、主要欧州言語に加え、完全なアラビア語RTLレイアウトを含む14言語でUIとトレイ／メニューバーをネイティブローカライズしています。</td>
<td width="50%" valign="top"><b>🔐 暗号技術による信頼性</b><br>日次のサーバーリストと回避戦略は<code>ed25519</code>で署名され、DNSCryptリゾルバーは<code>minisign</code>で検証されます。同梱のDPIエンジンも起動のたびにピン留めされたSHA-256ハッシュで検証されます。</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 安全なバックアップと復元</b><br>設定、ルール、リスト、カスタムサーバーを1つのポータブルなJSONファイルに書き出せます。秘密鍵や端末固有の値はエクスポートされず、インポート時にFake SNIやLAN共有が勝手に有効化されることもありません。</td>
<td width="50%" valign="top"><b>🖥️ シンプル＆フルモード</b><br>日常使い向けのコンパクトな1ボタン「シンプル」表示と、リアルタイムの遅延スパークライン、トレイ／メニューバーのクイック操作、RAM上のみに保持されるライブクエリログを備えた「フル」ダッシュボードを切り替えられます。</td>
</tr>
</table>

## 🎬 動画ウォークスルー

接続、保護レベル、サーバー、DPI回避、プロキシ、ルール、LAN DNS＋iPhone設定、Fake SNI、診断ツール、バックアップを3分で解説するナレーション付きツアーです。プレビューをクリックすると音声付きのフル動画が再生されます（[Tiếng Việt](../docs/videos/guide-vi.mp4)）。

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline 動画ウォークスルー（クリックでフル動画を再生）"></a>
</p>

## 🔒 プライバシー

Ghostlineはお使いの端末上ですべて完結し、**テレメトリ、アカウント登録、アナリティクスは一切ありません**。アクセスしたドメインやプロキシの接続先がディスクに書き込まれることもなく、ライブのクエリログおよび接続ログはRAM上のみに保持されます。ネットワーク通信の一覧やセキュリティ保証の詳細は **[PRIVACY.md](../PRIVACY.md)** をご確認ください。

## 📚 ドキュメント

| ドキュメント | 概要 |
| --- | --- |
| [ドキュメント一覧](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Ghostlineの全ガイドおよび技術リファレンスの総合インデックス |
| [クイックスタート](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | 初回起動、ワンクリック接続、ブロックされたサイトの解決、緊急時のDNS復元 |
| [インストール・アップデート・アンインストール](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | システム要件、パッケージ一覧、SHA-256検証、アプリ内自動更新、クリーンな削除手順 |
| [ユーザーガイド](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | 各画面、DPI回避、プロキシ、ルール、LAN DNS、Fake SNI、各種ツールの詳細解説 |
| [アーキテクチャとセーフティネット](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | データフロー、Windows 5層／systemd／launchd復元機構、ソースからのビルド、プロジェクト構成 |
| [プラットフォーム対応マトリックス](../docs/platforms.md) | Windows、Linux、macOSにおけるOS固有実装のメンテナー向け対応表 |
| [プライバシーポリシー](../PRIVACY.md) | ゼロテレメトリの約束、ローカルデータ保存、署名付きリストの検証 |
| [貢献ガイド](../CONTRIBUTING.md) ＆ [セキュリティ](../SECURITY.md) | バグ報告、翻訳やPRの貢献方法、脆弱性の責任ある開示手順 |

## ⚠️ 既知の制限事項

- **macOS:** Apple Silicon（M1以降）搭載のmacOS 26以降が必要です。Fake SNIおよびLAN DNSサーバーはmacOS版には含まれません。ゲームの通信をTUNに通さないよう、SpoofDPIはブラックリスト方式（IPv4のみ）で動作します。クエリがGhostlineをバイパスする場合は、iCloudプライベートリレーやブラウザー内蔵のセキュアDNSを無効にしてください。`Ghostline.app`をゴミ箱へ移動するだけではLaunchDaemonは削除されないため、先に **設定 → サービスをアンインストール** から削除してください。
- **Windows:** リリースバイナリにはまだAuthenticode署名が付与されていません（SHA-256を検証した上で、SmartScreenの *詳細情報 → 実行* をクリックしてください）。一部のウイルス対策ソフトがWinDivertを誤検知する場合があるため、`bin\zapret2` を除外設定に追加してください。LAN共有には**プライベート**ネットワークプロファイルが必要です。
- **Linux:** `systemd`、GTK 4、WebKitGTK 6.0が必要です（AppImage版にはglibc 2.39以降が必要）。GNOME環境には標準のシステムトレイがありません。システムプロキシの自動設定はGNOMEとKDEに対応しています。Ubuntu等のChromiumでFake SNIを使用する場合は `libnss3-tools` が必要です。
- **LAN DNS:** PCのDNSを利用している端末は、PCを切断またはスリープするとインターネットに接続できなくなります（LANクライアントが接続中の場合、Ghostlineは切断前に確認プロンプトを表示します）。

## ⚖️ 免責事項

Ghostlineはプライバシー保護、セキュリティ、研究、および教育を目的として提供されています。お住まいの法域の法令およびネットワークプロバイダーの利用規約を遵守する責任は、すべて利用者ご自身にあります。Ghostlineは当局によって遮断されたサイトのリストを同梱、推奨、または維持していません。本ソフトウェアは「現状のまま」提供され、いかなる種類の保証もありません。詳細は [LICENSE](../LICENSE) をご覧ください。

## 📄 ライセンスとクレジット

**[GNU GPL-3.0-only](../LICENSE)** ライセンスの下で公開されています（v0.1.0–v0.1.1はMIT）。[AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert)、および [Wails v3](https://v3.wails.io) を基盤に構築され、[DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient) から着想を得ています。サードパーティライセンスの一覧は [NOTICE](../NOTICE) に記載されています。

## 💖 寄付・支援

Ghostlineは無料のオープンソースソフトウェアです。まずは本ソフトウェアが依存しているアップストリームの各エンジン（[zapret2](https://github.com/bol-van/zapret2)、[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)、[SpoofDPI](https://github.com/xvzc/SpoofDPI)、[WinDivert](https://github.com/basil00/WinDivert)、[dnsproxy](https://github.com/AdguardTeam/dnsproxy)、[Wails](https://wails.io)）へのご支援をご検討ください。Ghostlineを直接ご支援いただく場合は以下をご利用いただけます:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="PayPalで寄付する"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**ステーブルコイン（USDT / USDC — BNB Smart Chain BEP20 または Arc のみ）:**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b>（クリックでQRコードを表示）</summary>
<br>
MoMoまたはベトナム国内の銀行アプリ（VietQR / Napas 247）でスキャンしてください。
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo / VietQR 寄付用QRコード"></p>
</details>
