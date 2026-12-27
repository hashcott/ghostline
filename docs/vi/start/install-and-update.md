# Cài đặt, Cập nhật & Gỡ bỏ

[← Mục lục tài liệu](../README.md) · [English](../../start/install-and-update.md)

## Yêu cầu hệ thống

| Nền tảng | Yêu cầu tối thiểu |
| --- | --- |
| **Windows** | Windows 10 / 11 (x64), quyền Quản trị (Administrator) |
| **Linux** | x86_64 có `systemd`, GTK 4, WebKitGTK 6.0 (AppImage cần glibc 2.39+: Ubuntu 24.04+, Debian 13+, Fedora 40+) |
| **macOS** | macOS 26+ trên Apple Silicon (M1 trở lên; không hỗ trợ máy Mac Intel), quyền Quản trị |

---

## Windows

### Cài đặt
Chạy trong PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

Hoặc tải từ [GitHub Releases](https://github.com/hashcott/ghostline/releases):
- **`ghostline-amd64-installer.exe`** — bản cài đặt đầy đủ (tự cài WebView2 nếu thiếu; hỗ trợ cập nhật 1-click trong app).
- **`Ghostline-<phiên bản>-portable.zip`** — bản portable lưu toàn bộ dữ liệu trong thư mục `data\` cạnh `ghostline.exe`.

Kiểm tra mã SHA-256:

```powershell
Get-FileHash .\ghostline-amd64-installer.exe -Algorithm SHA256
```

> [!NOTE]
> Bản phát hành chưa ký số Authenticode. Sau khi kiểm tra SHA-256, chọn **More info → Run anyway** trên Windows SmartScreen. Nếu phần mềm diệt virus chặn `zapret2` (WinDivert), Ghostline sẽ tự chuyển sang GoodbyeDPI và hiển thị đường dẫn `bin\zapret2` để thêm vào danh sách loại trừ.

### Cập nhật
- **Bản installer:** khi có bản mới, popup **Cập nhật** tự mở trong app. Bấm **Cập nhật ngay** để tải với thanh tiến trình thực, xác thực `SHA256SUMS.sig` (`ed25519`) + SHA-256, cài im lặng (`/S /UPDATE`), tự mở lại và tự kết nối lại nếu trước đó đang bật bảo vệ.
- **Bản portable:** popup cung cấp link tải trực tiếp file `.zip` mới — giải nén đè lên thư mục cũ (thư mục `data\` được giữ nguyên).

### Gỡ bỏ
Gỡ trong **Settings → Apps → Installed apps → Ghostline → Uninstall** (bản installer), hoặc ngắt kết nối rồi xoá thư mục (bản portable).

---

## macOS 14+ (Apple Silicon & Intel)

### Cài đặt
Chạy trong Terminal (khuyên dùng):

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Để cài một bản beta cụ thể:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Hoặc tải **`Ghostline-<phiên bản>-macos-arm64.dmg`** (Apple Silicon) hoặc **`Ghostline-<phiên bản>-macos-amd64.dmg`** (Intel) từ [GitHub Releases](https://github.com/hashcott/ghostline/releases), kiểm tra bằng `shasum -a 256 -c SHA256SUMS --ignore-missing` rồi kéo `Ghostline.app` vào `/Applications`. Trong lúc bản phát hành ký ad-hoc, nếu macOS chặn DMG tải qua trình duyệt, vào **Cài đặt hệ thống → Quyền riêng tư & Bảo mật → Vẫn mở**.

### Cập nhật (1-click ngay trong app)
Khi `Ghostline.app` nằm trong `/Applications` và `ghostlined` đang chạy:
1. Ghostline tự hiện popup **Cập nhật** khi phát hiện phiên bản mới (hoặc bấm **Cập nhật lên v…** trên menu bar).
2. Bấm **Cập nhật ngay**:
   - `ghostlined` tải `.dmg` từ GitHub, kiểm tra chữ ký `ed25519` `SHA256SUMS.sig`, SHA-256, chặn hạ cấp phiên bản và xác thực `codesign --verify --deep --strict`.
   - Giao diện GUI đổi nguyên tử `/Applications/Ghostline.app` (chỉ rơi về hộp thoại mật khẩu/Touch ID 1 lần nếu quyền thư mục chặn ghi trực tiếp), sau đó `ghostlined` tự nâng cấp chính mình và khởi động lại sạch qua `launchd KeepAlive`.
   - Ghostline tự mở lại bản mới và tự kết nối lại nếu trước đó đang bật bảo vệ.

*(Nếu bạn mở `Ghostline.app` từ ngoài `/Applications`, popup sẽ hiện nút tải DMG trực tiếp kèm hướng dẫn di chuyển app vào `/Applications` để bật cập nhật 1-click.)*

### Gỡ bỏ
> [!IMPORTANT]
> Kéo `Ghostline.app` vào Thùng rác **không** gỡ bỏ LaunchDaemon chạy nền.

Trước tiên bấm **Gỡ dịch vụ** trong **Cài đặt**, hoặc chạy lệnh:

```bash
sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge
```

Sau đó mới chuyển `/Applications/Ghostline.app` vào Thùng rác. (`--uninstall-system` trả lại DNS, proxy hệ thống và luật Application Firewall trước; `--purge` xoá thêm `/Library/Application Support/Ghostline`, `/Library/Logs/Ghostline` và `/var/run/ghostline`.)

---

## Linux (x86_64)

### Cài đặt
Chạy trong Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Để cài một bản beta cụ thể:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Hoặc cài thủ công từ [GitHub Releases](https://github.com/hashcott/ghostline/releases) (đối chiếu bằng `sha256sum -c SHA256SUMS --ignore-missing`):

| Bản phân phối | Gói cài đặt | Lệnh cài |
| --- | --- | --- |
| Ubuntu 24.04+, Debian 13+ | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| Fedora 41+ | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| Arch / Manjaro / CachyOS | `ghostline-<ver>-linux-amd64.tar.gz` hoặc `PKGBUILD` | Giải nén & `sudo ./install.sh`, hoặc `makepkg -si` |
| Phân phối khác | `Ghostline-<ver>-x86_64.AppImage` | `chmod +x` rồi chạy; bấm **Cài dịch vụ** trong app |

Để cho phép tài khoản thường khác điều khiển `ghostline.service`: `sudo usermod -aG ghostline <user>` rồi đăng nhập lại.

### Cập nhật
Khi có bản mới, popup **Cập nhật** trong app tự nhận diện kiểu cài đặt (`.deb`, `.rpm`, `tar.gz`, `AppImage`, hoặc `PKGBUILD`), hiện **nút tải trực tiếp** và **ô lệnh 1 dòng** có nút **Copy** để dán vào terminal.

### Gỡ bỏ
- **Debian / Ubuntu:** `sudo apt remove ghostline` (`apt purge` xoá luôn cài đặt)
- **Fedora:** `sudo dnf remove ghostline`
- **Arch (`PKGBUILD`):** `sudo pacman -R ghostline-bin`
- **`tar.gz` / cài 1 lệnh trên Arch:** `sudo /usr/local/lib/ghostline/uninstall.sh --purge`
- **AppImage:** `sudo /var/lib/ghostline/bin/ghostlined --uninstall-system --purge`, rồi xoá file `.AppImage`.
