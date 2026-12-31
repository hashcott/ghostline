<div align="center">

<img src="build/appicon.png" width="104" height="104" alt="Logo Ghostline">

# Ghostline

**Mã hoá DNS và vượt chặn DPI chỉ với một nút bấm cho Windows, Linux và macOS.**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/en-inactive-dark.svg"><img src="docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/languages/vi-active-dark.svg"><img src="docs/images/languages/vi-active-light.svg" alt="Tiếng Việt" height="32"></picture></a>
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

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/website/vi-dark.svg"><img src="docs/images/website/vi-light.svg" alt="Trang chủ & Tải về" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Phiên bản mới nhất](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&label=phi%C3%AAn%20b%E1%BA%A3n&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Lượt tải](https://img.shields.io/github/downloads/hashcott/ghostline/total?label=l%C6%B0%E1%BB%A3t%20t%E1%BA%A3i&color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![Giấy phép: GPL-3.0](https://img.shields.io/badge/gi%E1%BA%A5y%20ph%C3%A9p-GPL--3.0-blue.svg)](LICENSE)
![Nền tảng](https://img.shields.io/badge/n%E1%BB%81n%20t%E1%BA%A3ng-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline chạy một máy chủ DNS mã hoá cục bộ (`127.0.0.1` / `::1`), chuyển tiếp truy vấn qua **DoH, DoT, DoQ hoặc DNSCrypt** tới máy chủ nhanh và sạch nhất. Khi nhà mạng can thiệp kết nối mã hoá bằng cách soi gói tin (DPI), Ghostline kết hợp sẵn các engine vượt DPI đã khoá mã băm (**zapret2**, **GoodbyeDPI**, hoặc **SpoofDPI** ở chế độ TUN chọn lọc trên macOS) cùng tự động fragment web qua proxy. Quan trọng nhất, Ghostline được thiết kế để **luôn khôi phục DNS gốc của máy**, kể cả khi ứng dụng crash, bị antivirus cách ly hay mất điện đột ngột.

> ⚖️ Khi tải hoặc dùng Ghostline, bạn đồng ý với [Tuyên bố miễn trừ trách nhiệm](#tuyên-bố-miễn-trừ-trách-nhiệm) và [giấy phép GPL-3.0](LICENSE). Ghostline phục vụ quyền riêng tư, bảo mật và nghiên cứu; bạn tự chịu trách nhiệm tuân thủ pháp luật hiện hành.

<p align="center">
  <img src="docs/screenshots/simple-vi.png" height="360" alt="Giao diện Đơn giản của Ghostline">
  &nbsp;
  <img src="docs/screenshots/overview-vi.png" height="360" alt="Giao diện Đầy đủ của Ghostline">
</p>

## 📦 Cài đặt & Cập nhật

### Cài nhanh bằng một lệnh

**Windows 10 / 11 (x64)** — dán vào PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) & macOS 14+ (Apple Silicon & Intel)** — dán vào Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Để cài một bản beta cụ thể trên Linux hoặc macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Cả hai script đều đối chiếu SHA-256 với `SHA256SUMS` trước khi cài ([install.ps1](site/install.ps1), [install.sh](site/install.sh)).

### Tải thủ công

Dùng **[Trang tải về](https://hashcott.github.io/ghostline/)** tự chọn đúng gói hoặc tải từ **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Nền tảng | Gói cài đặt | Ghi chú |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Bản installer hỗ trợ tự cập nhật 1-click; bản portable lưu dữ liệu ở `data\` |
| **macOS 14+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Kéo vào `/Applications` để bật cập nhật 1-click không hỏi mật khẩu |
| **macOS 14+ (Intel x86_64)** | `Ghostline-<ver>-macos-amd64.dmg` | Kéo vào `/Applications` để bật cập nhật 1-click không hỏi mật khẩu |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Linux khác** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Chạy `sudo ./install.sh`, `makepkg -si`, hoặc `chmod +x *.AppImage` |

### Cập nhật

- **macOS (`/Applications/Ghostline.app`) & Windows (bản installer):** khi có bản mới, Ghostline hiện popup ngay trong app — bấm **Cập nhật ngay** để tự tải, xác thực chữ ký `ed25519` + SHA-256 (+ `codesign` trên macOS), cài đè, tự mở lại và tự kết nối lại.
- **Linux:** popup hiện nút tải trực tiếp đúng gói cài đặt kèm ô lệnh 1 dòng để bấm **Copy** dán vào terminal (`.deb`, `.rpm`, `tar.gz`, `AppImage`, `PKGBUILD`).

Xem chi tiết cài đặt, kiểm tra mã băm, khắc phục sự cố và gỡ bỏ sạch tại **[Cài đặt & Cập nhật](docs/vi/start/install-and-update.md)**.

## ⚡ So sánh nhanh

| | Ghostline | DNS mặc định hệ thống | VPN truyền thống |
| --- | --- | --- | --- |
| **Mã hoá DNS** | Toàn hệ thống qua DoH, DoT, DoQ & DNSCrypt | UDP cổng 53 không mã hoá (nhà mạng đọc & giả mạo được) | Có mã hoá, phụ thuộc nhà cung cấp VPN |
| **Ping game & tốc độ tải** | **Tốc độ gốc** — đi thẳng (TUN chọn lọc trên macOS loại trừ `steamcontent.com` & game) | Tốc độ gốc | Tăng độ trễ, dễ bóp băng thông |
| **Can thiệp SNI / DPI** | Tích hợp **zapret2**, **GoodbyeDPI**, **SpoofDPI** & fragment proxy | Bị chặn / reset kết nối | Vượt qua nhờ đường hầm từ xa |
| **Lưới an toàn DNS** | **Khôi phục 5 lớp** trên Windows; `systemd` / `launchd` tự khôi phục trên Linux & macOS | Không áp dụng | Kill-switch có thể khoá cả mạng LAN |
| **Quyền riêng tư & chi phí** | **Miễn phí, mã nguồn mở (GPL-3.0), không telemetry** | Nhà mạng ghi log truy vấn | Tốn phí & cần tin nhà cung cấp |

## ✨ Tính năng nổi bật

<table>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/servers-vi.png" alt="Máy chủ"><br><b>Chọn máy chủ thông minh</b>: quét song song các máy chủ DoH, DoT, DoQ và DNSCrypt, loại bỏ kết quả bị đầu độc và ghi nhớ máy chủ nhanh nhất theo từng mạng.</td>
<td width="50%" valign="top"><img src="docs/screenshots/dpi-vi.png" alt="Vượt DPI"><br><b>Vượt DPI khoá mã băm &amp; Tự sửa trang 1 chạm</b>: dán link vào <b>+ Thêm trang bạn muốn vào</b> để Ghostline tự kiểm tra, đổi địa chỉ máy chủ khác rồi thử cách vượt chặn. Tích hợp <b>zapret2</b> &amp; <b>GoodbyeDPI</b> (Windows/Linux) và <b>SpoofDPI</b> TUN chọn lọc (macOS) với nhóm sẵn (Steam, Discord, YouTube, X) giữ nguyên ping game.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/proxy-vi.png" alt="Proxy"><br><b>Proxy cục bộ &amp; Tự động Fragment</b>: proxy HTTP/HTTPS/SOCKS4/5 tự cắt nhỏ TLS ClientHello, tích hợp proxy hệ thống và chia sẻ Wi-Fi LAN qua mã QR.</td>
<td width="50%" valign="top"><img src="docs/screenshots/rules-vi.png" alt="Rules và danh sách"><br><b>Rules &amp; Danh sách cộng đồng</b>: chặn, cho phép, DNS giả, fragment hoặc định tuyến qua upstream proxy. Nhập danh sách hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box hoặc CIDR tự cập nhật theo lịch.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/dnsserver-vi.png" alt="DNS server"><br><b>DNS Server cho mạng nhà</b> <i>(Windows &amp; Linux)</i>: chia sẻ DNS mã hoá cho điện thoại, TV, máy chơi game và router qua cổng 53 hoặc DoH, có trang cài đặt mã QR và profile iOS.</td>
<td width="50%" valign="top"><img src="docs/screenshots/fakesni-vi.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows &amp; Linux, tuỳ chọn)</i>: domain fronting cho các tên miền bạn chọn sau CDN tương thích, dùng chứng chỉ phạm vi hẹp tự gỡ khi ngắt kết nối.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/screenshots/lookup-vi.png" alt="Tra cứu DNS"><br><b>Công cụ chẩn đoán</b>: tra cứu DNS đa nguồn phát hiện đầu độc DNS, Scanner chấm điểm máy chủ (độ trễ, mất gói, DNSSEC, lọc quảng cáo) và trình đọc/tạo DNS stamp.</td>
<td width="50%" valign="top"><img src="docs/screenshots/cfscan-vi.png" alt="Tìm IP Cloudflare"><br><b>Tìm IP Cloudflare sạch</b>: đo độ trễ và tốc độ thực tế trên các dải IP Cloudflare rồi biến kết quả thành rule <code>ip=</code> dùng ngay.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Không bao giờ mất mạng</b><br>Chụp DNS gốc trước mỗi lần đổi. Windows có 5 lớp khôi phục (ngắt sạch, watchdog, khôi phục lúc mở lại, tác vụ đăng nhập, Network Guard quyền SYSTEM); Linux &amp; macOS tự khôi phục qua <code>systemd</code> &amp; <code>launchd</code>.</td>
<td width="50%" valign="top"><b>🚀 Cập nhật 1-click trong app</b><br>Popup cập nhật kèm thanh tiến trình thực, xác thực chữ ký <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Tự cài, tự mở lại &amp; tự kết nối lại trên macOS/Windows; có nút tải + lệnh copy 1 dòng trên Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 ngôn ngữ &amp; hỗ trợ RTL</b><br>Việt hoá và bản địa hoá đầy đủ giao diện, menu bar / khay hệ thống cho 14 ngôn ngữ gồm Tiếng Việt, English, Trung (Giản/Phồn thể), Nhật, Hàn, châu Âu và bố cục RTL tiếng Ả Rập.</td>
<td width="50%" valign="top"><b>🔐 Chuỗi tin cậy mật mã</b><br>Danh sách máy chủ &amp; chiến lược DPI ký hằng ngày bằng <code>ed25519</code>; danh sách DNSCrypt xác thực <code>minisign</code>; engine DPI được kiểm tra mã băm SHA-256 trước mọi lần chạy.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Sao lưu &amp; Khôi phục an toàn</b><br>Xuất cài đặt, rule, danh sách và máy chủ tự thêm ra một file JSON duy nhất. Không bao giờ xuất bí mật gắn máy và khi nhập không tự bật Fake SNI hay chia sẻ LAN.</td>
<td width="50%" valign="top"><b>🖥️ Hai chế độ Đơn giản &amp; Đầy đủ</b><br>Chế độ Đơn giản gọn 1 nút bấm cho hằng ngày và bảng điều khiển Đầy đủ với biểu đồ độ trễ trực tiếp, điều khiển nhanh ở menu bar/khay và nhật ký truy vấn chỉ lưu trong RAM.</td>
</tr>
</table>

## 🎬 Video hướng dẫn

Video hơn 3 phút có lồng tiếng giới thiệu từ A–Z: kết nối 1 chạm, mức bảo vệ, máy chủ, vượt DPI, proxy, rules, DNS server kèm cài đặt iPhone, Fake SNI, công cụ chẩn đoán và sao lưu. Bấm vào ảnh để xem bản đầy đủ có tiếng ([English](docs/videos/guide-en.mp4)).

<p align="center">
  <a href="docs/videos/guide-vi.mp4"><img src="docs/videos/guide-vi.webp" width="720" alt="Video hướng dẫn Ghostline (bấm để xem đầy đủ)"></a>
</p>

## 🔒 Quyền riêng tư

Ghostline chạy hoàn toàn trên máy bạn: **không telemetry, không tài khoản, không thu thập thống kê**. Tên miền truy cập và kết nối proxy không bao giờ ghi xuống đĩa (nhật ký trực tiếp chỉ nằm trong RAM). Xem đầy đủ tại **[PRIVACY.md](PRIVACY.md#tiếng-việt)**.

## 📚 Tài liệu

| Tài liệu | Nội dung |
| --- | --- |
| [Mục lục tài liệu](docs/vi/README.md) ([English](docs/README.md)) | Toàn bộ bản đồ hướng dẫn và tài liệu kỹ thuật của Ghostline |
| [Bắt đầu nhanh](docs/vi/start/quick-start.md) ([English](docs/start/quick-start.md)) | Lần chạy đầu, kết nối 1 chạm, xử lý trang bị chặn và khôi phục DNS khẩn cấp |
| [Cài đặt, Cập nhật & Gỡ bỏ](docs/vi/start/install-and-update.md) ([English](docs/start/install-and-update.md)) | Yêu cầu hệ thống, các gói cài, kiểm tra SHA-256, tự cập nhật trong app và gỡ sạch |
| [Hướng dẫn sử dụng đầy đủ](docs/huong-dan-su-dung.md) ([English](docs/user-guide.md)) | Chi tiết từng màn hình: vượt DPI, proxy, rules, DNS server LAN, Fake SNI và công cụ |
| [Kiến trúc & Lưới an toàn](docs/vi/architecture.md) ([English](docs/architecture.md)) | Luồng dữ liệu, cơ chế khôi phục 5 lớp / systemd / launchd, build từ mã nguồn & cấu trúc dự án |
| [Bảng triển khai theo nền tảng](docs/platforms.md) | Bản đồ mã nguồn theo từng hệ điều hành Windows, Linux và macOS |
| [Chính sách quyền riêng tư](PRIVACY.md#tiếng-việt) | Cam kết không telemetry, dữ liệu lưu cục bộ và xác thực chữ ký danh sách |
| [Đóng góp](CONTRIBUTING.md) & [Bảo mật](SECURITY.md) | Báo lỗi, đóng góp bản dịch/PR và quy trình báo cáo lỗ hổng bảo mật |

## ⚠️ Hạn chế đã biết

- **macOS:** yêu cầu macOS 14 (Sonoma) trở lên trên Apple Silicon hoặc Intel (`x86_64`); chưa có Fake SNI và DNS server cho LAN; SpoofDPI chỉ chạy theo danh sách đen (IPv4) để giữ ping game; tắt iCloud Private Relay / DNS an toàn tích hợp trong trình duyệt nếu lưu lượng đi vòng qua Ghostline. Kéo `Ghostline.app` vào Thùng rác không gỡ LaunchDaemon — hãy gỡ qua **Cài đặt → Gỡ dịch vụ** trước.
- **Windows:** bản phát hành chưa ký số Authenticode (đối chiếu SHA-256 rồi chọn *More info → Run anyway* trên SmartScreen); một số phần mềm diệt virus báo nhầm WinDivert (thêm thư mục `bin\zapret2` vào ngoại lệ); chia sẻ LAN yêu cầu mạng **Private**.
- **Linux:** cần systemd, GTK 4 và WebKitGTK 6.0 (AppImage cần glibc 2.39+); GNOME không có khay mặc định; tự cấu hình proxy hệ thống hỗ trợ GNOME và KDE; Fake SNI trên Chromium/Ubuntu cần `libnss3-tools`.
- **DNS cho LAN:** thiết bị dùng DNS của máy tính sẽ mất mạng khi máy tính ngắt kết nối hoặc ngủ (Ghostline sẽ hỏi xác nhận trước khi ngắt khi còn thiết bị LAN đang dùng).

## ⚖️ Tuyên bố miễn trừ trách nhiệm

Ghostline được phát triển cho mục đích bảo vệ quyền riêng tư, bảo mật, nghiên cứu và học tập. Người dùng tự chịu hoàn toàn trách nhiệm tuân thủ pháp luật nơi mình sinh sống và điều khoản của nhà cung cấp mạng. Ghostline không đóng gói, không khuyến nghị và không duy trì danh sách trang bị cơ quan chức năng chặn. Phần mềm cung cấp "nguyên trạng", không kèm bảo đảm — xem [LICENSE](LICENSE).

## 📄 Giấy phép & Ghi công

Phát hành theo **[GNU GPL-3.0-only](LICENSE)** (bản v0.1.0–v0.1.1 theo MIT). Xây dựng trên [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) và [Wails v3](https://v3.wails.io), lấy cảm hứng từ [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Giấy phép bên thứ ba xem tại [NOTICE](NOTICE).

## 💖 Ủng hộ

Ghostline hoàn toàn miễn phí và mã nguồn mở. Nếu có thể, hãy ưu tiên ủng hộ các dự án nền tảng trước ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Để ủng hộ trực tiếp Ghostline:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Ủng hộ qua PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoin (USDT / USDC — chỉ hỗ trợ mạng BNB Smart Chain BEP20 hoặc Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (bấm để xem mã QR)</summary>
<br>
Quét bằng MoMo hoặc bất kỳ ứng dụng ngân hàng Việt Nam nào (VietQR / Napas 247).
<p align="center"><img src="docs/donate-momo.png" width="240" alt="Mã QR ủng hộ MoMo / VietQR"></p>
</details>
