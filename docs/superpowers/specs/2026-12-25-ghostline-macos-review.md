# Phản biện thiết kế macOS

- **Ngày:** 2026-12-25
- **Cho:** `2026-12-25-ghostline-macos-design.md` (commit `a0a3cbd`)
- **Trạng thái:** Chưa đưa vào bản thiết kế. Mọi điểm về code dưới đây đã được đối chiếu lại với mã nguồn. Người phản biện có thể đã đọc bản trước khi thêm mục 8.1 (`install.sh`), nên mục đó coi như chưa được soát.

Xoá file này khi đã đưa hết vào bản thiết kế.

## A. Cần chủ dự án trả lời

### 1. DNS server cho LAN có trong bản đầu không?

Bản thiết kế vừa giữ tính năng này vừa bỏ kho chứng chỉ. Hai điều đó mâu thuẫn: bước đầu tiên của DNS server là cài CA cho LAN vào máy, lỗi thì cả tính năng dừng, kể cả DNS cổng 53 thường (`internal/app/dnsphase.go:92`, `internal/core/certwire.go:90`).

| Lựa chọn | Đánh đổi |
|---|---|
| **Ẩn trong bản đầu (đề xuất)** | Ít việc nhất. Mất DNS cho điện thoại và máy chơi game trong nhà. Tường lửa chỉ còn phần chia sẻ proxy |
| Không bắt buộc cài CA trên Mac | Giữ được DNS cho LAN. Phải sửa code mà Windows và Linux đang dùng |
| Làm kho chứng chỉ macOS | Đầy đủ nhất. Có thể cần hộp thoại qua GUI; gỡ cài đặt phải xoá cả CA |

### 2. VPN đang giữ DNS thì Ghostline làm gì?

Bản thiết kế nói "kiểm tra rò rỉ hiện có sẽ báo". Thực tế kiểm tra đó là bước cuối của Connect và thất bại thì hoàn tác tất cả, nên người dùng VPN loại này **không Connect được**. Sau khi Connect nó không chạy lại, nên VPN bật giữa chừng thì giao diện vẫn báo "Đã bảo vệ" (`internal/app/orchestrator.go:473`, `internal/app/health.go:99`).

**Đề xuất:** lúc Connect thì dừng với thông báo riêng rằng VPN đang giữ DNS. Giữa phiên thì chuyển sang trạng thái suy giảm kèm cảnh báo, không tự ngắt; VPN tắt thì tự hết. Phần giữa phiên chỉ bật trên macOS.

### 3. Ai thử trên mạng thật, và nếu không chiến lược nào vượt được thì sao?

M0 cần một máy Mac cá nhân, Apple Silicon, ở mạng nhà có chặn SNI. Chưa có người và máy cụ thể. Đường lui trong thiết kế chỉ xử lý trường hợp định tuyến hỏng; chế độ proxy dùng cùng engine nên không cứu được trường hợp engine không vượt nổi.

**Đề xuất:** không chiến lược nào chạy thì hoãn M2 và phát hành bản DNS mã hoá (M1, M3, M4). M0 phải thử trên cả macOS 26 và 27, vì runner và máy người dùng có thể khác bản.

## B. Lỗi trong bản thiết kế, sửa không cần hỏi

| Mục | Viết sai | Thực tế trong code | Cách sửa |
|---|---|---|---|
| 6.6 | `Prober` phân giải qua listener của Ghostline | Dùng `net.DefaultResolver` (`internal/core/core.go:154`). Câu trả lời lấy từ cache hệ thống sẽ không qua hook, nên không có route | Trên macOS cho `Prober` dùng `Engine.Resolve`, chỉ lấy IPv4 |
| 6.6 | Dùng lại `Autotune`, chỉ hai điểm khác | Chỉ lỗi ở bước TLS mới tính là thất bại (`internal/app/autotune.go:93`). TUN hỏng làm lỗi ở DNS hoặc TCP sẽ được lưu là chiến lược tốt | Trên macOS chỉ nhận khi trang thử qua được bước TLS; lỗi DNS/TCP tính là thất bại |
| 6.7 | Engine lạ thì dùng engine đầu tiên của OS, Windows không đổi | Engine đầu tiên trên Windows là GoodbyeDPI (`internal/platform/platform_windows.go:50`), còn hiện nay engine lạ thành zapret2. Backup từ Mac nhập vào Windows sẽ đổi engine | Mỗi OS khai báo engine mặc định: Windows và Linux là zapret2, macOS là SpoofDPI |
| 4, tiêu chí 6 | "Khởi động cùng hệ thống" quyết định tự Connect | Cần cả `StartWithWindows` và `AutoConnect` (`cmd/ghostlined/daemon.go:103`) | Theo đúng Linux, giữ hai công tắc |
