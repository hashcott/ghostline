# Privacy Policy / Chính sách quyền riêng tư

- [English](#english)
- [Tiếng Việt](#tiếng-việt)

---

## English

Ghostline is designed to keep your DNS queries and network activity on your own machine.

### What stays local
- **Zero telemetry, zero accounts, zero analytics, zero automatic crash uploads.**
- Settings, custom servers, rules, and scan latency caches are stored locally on your device (`%APPDATA%\Ghostline` on Windows, `/var/lib/ghostline/data` on Linux, `/Library/Application Support/Ghostline/data` on macOS).
- **Visited domains and proxy destinations are never written to disk.** Live query logs (last 500 entries) and live proxy connection views live strictly in RAM while toggled on and are cleared immediately when closed or turned off.
- Application diagnostic logs record structured event codes and error summaries without domain names.
- Settings backups (`Export`) strip machine-bound secrets and never enable LAN sharing or Fake SNI on import.

### Outbound network requests Ghostline makes
Ghostline only contacts external hosts for these explicit purposes:
1. **Your chosen encrypted DNS resolvers** (DoH, DoT, DoQ, DNSCrypt) and bootstrap DNS for resolving their hostnames.
2. **Signed server & DPI strategy lists** (once daily, opt-out in Settings): fetched from GitHub and verified with Ghostline's pinned `ed25519` public key before use.
3. **Public DNSCrypt resolver list** (once daily, opt-out in Settings): verified with its `minisign` signature before use.
4. **Release update check** (at startup and every 6 hours, opt-out in Settings): queries the GitHub Releases API to detect newer versions. Downloads happen **only** when you click **Update Now** and are verified against `ed25519`-signed `SHA256SUMS.sig` + SHA-256 (plus `codesign` on macOS).
5. **Community blocklists / rules** you explicitly add or enable from the catalog (fetched on schedule from their listed upstream URLs).
6. **Optional reachability probes** against the test sites listed in Settings to detect ISP blocking or suggest DPI auto-tune.

Ghostline never sends a report by itself. **Send result** first shows you the text, including the names of the sites in your list, and lets you edit it. Only when you click **Open the form** does your browser open GitHub with that text and your Ghostline version, OS and package.

---

## Tiếng Việt

Ghostline được thiết kế để toàn bộ truy vấn DNS và hoạt động mạng luôn thuộc về thiết bị của bạn.

### Dữ liệu chỉ lưu cục bộ
- **Không telemetry, không tài khoản, không phân tích hành vi, không tự động gửi báo cáo lỗi.**
- Cài đặt, máy chủ tự thêm, quy tắc và bộ nhớ đệm độ trễ quét chỉ lưu cục bộ trên máy (`%APPDATA%\Ghostline` trên Windows, `/var/lib/ghostline/data` trên Linux, `/Library/Application Support/Ghostline/data` trên macOS).
- **Tên miền truy cập và đích đến của proxy không bao giờ được ghi xuống đĩa.** Nhật ký truy vấn trực tiếp (500 mục gần nhất) và danh sách kết nối proxy chỉ nằm trong RAM khi bạn bật xem và bị xoá sạch ngay khi tắt.
- Nhật ký chẩn đoán ứng dụng chỉ ghi mã sự kiện có cấu trúc và lỗi, không ghi tên miền.
- File sao lưu (`Xuất cài đặt`) tự động loại bỏ bí mật gắn máy và khi nhập không bao giờ tự bật chia sẻ LAN hay Fake SNI.

### Các kết nối mạng Ghostline thực hiện
Ghostline chỉ kết nối ra ngoài cho đúng những mục đích minh bạch sau:
1. **Máy chủ DNS mã hoá bạn chọn** (DoH, DoT, DoQ, DNSCrypt) và DNS bootstrap để phân giải địa chỉ của chúng.
2. **Danh sách máy chủ & chiến lược DPI có chữ ký** (mỗi ngày một lần, có thể tắt trong Cài đặt): tải từ GitHub và xác thực chữ ký `ed25519` bằng khoá công khai ghim sẵn trước khi dùng.
3. **Danh sách máy chủ DNSCrypt công cộng** (mỗi ngày một lần, có thể tắt trong Cài đặt): xác thực chữ ký `minisign` trước khi dùng.
4. **Kiểm tra phiên bản mới** (lúc khởi động và mỗi 6 giờ, có thể tắt trong Cài đặt): gọi GitHub Releases API để báo có bản mới. Quá trình tải về **chỉ chạy khi bạn bấm Cập nhật ngay** và bắt buộc xác thực `SHA256SUMS.sig` (`ed25519`) + SHA-256 (kèm `codesign` trên macOS).
5. **Danh sách cộng đồng / bộ lọc** do chính bạn chủ động thêm hoặc bật trong danh mục.
6. **Kiểm tra khả năng truy cập** tới các trang thử nghiệm trong Cài đặt để phát hiện nhà mạng chặn và gợi ý tự dò DPI.

Ghostline không bao giờ tự gửi báo cáo. Nút **Gửi kết quả** cho bạn xem và sửa nội dung trước, gồm cả tên các trang trong danh sách của bạn. Chỉ khi bạn bấm **Mở biểu mẫu**, trình duyệt mới mở GitHub kèm nội dung đó cùng phiên bản Ghostline, hệ điều hành và gói cài.
