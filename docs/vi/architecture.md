# Kiến trúc, Lưới an toàn DNS & Build từ mã nguồn

[← Mục lục tài liệu](README.md) · [English](../architecture.md)

## Cách Ghostline hoạt động

```text
ứng dụng ──► DNS hệ thống ──► 127.0.0.1:53 (Ghostline / dnsproxy) ──► DoH · DoT · DoQ · DNSCrypt
            (DNS client của Windows,      │
             NetworkManager, resolved,    │
             resolv.conf, hoặc            │
             networksetup trên macOS)     │
            zapret2 / GoodbyeDPI (Windows & Linux) hoặc SpoofDPI TUN chọn lọc (macOS) né lọc SNI
```

- **Windows:** một tiến trình quản trị (`ghostline.exe`) đảm nhận giao diện Wails, máy chủ DNS cục bộ, proxy, engine vượt DPI và lưới khôi phục.
- **Linux & macOS:** mô hình tách đặc quyền 2 tiến trình:
  - **`ghostlined`** (dịch vụ `systemd` quyền root trên Linux, LaunchDaemon `launchd` trên macOS) quản lý DNS hệ thống, proxy, vượt DPI (`zapret2` trên Linux, `SpoofDPI` TUN chọn lọc trên macOS) và tải/xác thực bản cập nhật.
  - **`Ghostline` GUI** chạy bằng tài khoản người dùng thường, giao tiếp với daemon qua Unix socket có xác thực từ kernel (`SO_PEERCRED` trên Linux, `LOCAL_PEERCRED` + `LOCAL_PEERPID` trên macOS). Đóng cửa sổ không làm gián đoạn bảo vệ.

## Lưới an toàn khôi phục DNS

Trước khi sửa DNS hệ thống, Ghostline lưu nguyên tử bản chụp trạng thái gốc vào `state.json`.

### Windows (5 lớp bảo vệ)
1. **Ngắt kết nối sạch:** đường thoát bình thường.
2. **Tiến trình Watchdog:** tiến trình `--watchdog` riêng khôi phục DNS trong vài giây nếu ứng dụng chết đột ngột.
3. **Khôi phục lúc khởi động:** tự xử lý bản chụp sót lại ở lần mở app kế tiếp.
4. **Tác vụ đăng nhập:** tác vụ `Ghostline Recovery` chạy `--restore` sau khi treo máy hoặc mất điện.
5. **Network Guard (quyền SYSTEM):** trong lúc kết nối, `Ghostline Network Guard` chạy script PowerShell độc lập mỗi phút, lúc khởi động máy và ngay sau khi Microsoft Defender cách ly file — vẫn trả DNS và proxy hệ thống về bình thường kể cả khi `ghostline.exe` bị xoá.

### Linux & macOS
`systemd` (`ExecStopPost=--restore`) và `launchd` (`KeepAlive` + `ExitTimeOut` + khôi phục lúc `SIGTERM` / khởi động) đóng vai watchdog cấp hệ điều hành, đảm bảo DNS luôn được trả về khi ngắt kết nối, dừng dịch vụ, `kill -9` hay mất điện.

## Cấu trúc dự án

| Thư mục | Nhiệm vụ |
| --- | --- |
| `internal/app` | Bộ điều phối kết nối, kiểm tra sức khoẻ, DPI, proxy, rules và dịch vụ UI |
| `internal/core` | Phần lõi dùng chung dưới giao diện (chạy cùng tiến trình trên Windows, nằm trong `ghostlined` trên Linux/macOS) |
| `internal/platform` | Nơi duy nhất nối các module theo từng hệ điều hành (`platform_windows.go`, `platform_linux.go`, `platform_darwin.go`) |
| `internal/engine` | Máy chủ DNS mã hoá cục bộ xây trên AdGuard `dnsproxy` |
| `internal/sysdns` | Điều khiển DNS hệ thống (Win32/netsh, NetworkManager/systemd-resolved/resolv.conf, macOS `networksetup`/`scutil`) |
| `internal/dpi` | Engine vượt DPI khoá mã băm (`zapret2`, `GoodbyeDPI`, `SpoofDPI`), định tuyến WinDivert/nftables/TUN chọn lọc |
| `internal/updater` | Kiểm tra bản phát hành, xác thực `ed25519` `SHA256SUMS.sig`, stream tiến trình tải, staging macOS |
| `cmd/ghostlined`, `internal/rpc` | Daemon quyền root cho Linux/macOS, RPC qua Unix socket xác thực từ kernel và proxy phía client |
| `internal/shell` | Cửa sổ Wails v3, menu bar / khay hệ thống, khởi động cùng OS và cầu nối sự kiện |
| `frontend/` | Giao diện React 19 + TypeScript + Zustand với 14 ngôn ngữ i18next (hỗ trợ RTL tiếng Ả Rập) |
| `tools/` | Công cụ sinh mã & kiểm tra build (`genrpc`, `genicons`, `genlangbar`, `genservers`, `depcheck`, `sizecheck`) |

Xem bảng ánh xạ chi tiết từng file theo hệ điều hành tại **[Platform Implementation Matrix](../platforms.md)**.

## Build từ mã nguồn

**Cần có:** Go 1.27+, Node.js 24, [Wails v3](https://v3.wails.io) `v3.0.0-beta.27`, và [NSIS](https://nsis.sourceforge.io) (để đóng gói bộ cài Windows).

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0-beta.27
```

- **Windows:** `wails3 build` · `wails3 package` · `wails3 task windows:portable`
- **Linux** (cần GTK 4, WebKitGTK 6.0 dev, `squashfs-tools`): `wails3 task linux:build` · `wails3 task linux:package VERSION=0.9.0`
- **macOS** (Apple Silicon, Xcode Command Line Tools): `wails3 task darwin:build` · `wails3 task darwin:package VERSION=0.9.0`

### Chạy test

```bash
go test ./...
cd frontend && npm test
```

Test tích hợp cấp hệ thống (thay đổi và khôi phục DNS/DPI thật):
- **Windows (Admin):** `go test -tags integration ./internal/sysdns/... ./internal/startup/...`
- **Linux (root):** `sudo -E env "PATH=$PATH" go test -tags integration_root ./internal/sysdns/ ./internal/dpi/ ./cmd/ghostlined/`
- **macOS (root):** build `ghostlined` với `CGO_ENABLED=0` rồi chạy các binary test `-tags integration_root` cho `internal/sysdns`, `internal/dpi` và `cmd/ghostlined`.

Trước khi cắt tag phát hành (`v*`), kiểm tra đủ các bước trong **[Release Checklist](../release-checklist.md)**.
