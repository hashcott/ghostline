# Bắt đầu nhanh

[← Mục lục tài liệu](../README.md) · [English](../../start/quick-start.md)

## 1. Cài đặt và mở ứng dụng

Cài Ghostline bằng [lệnh 1 dòng hoặc gói cài đặt](install-and-update.md), sau đó mở ứng dụng:
- **Windows:** duyệt hộp thoại UAC (cần quyền quản trị để đổi DNS và nạp WinDivert).
- **Linux / macOS:** nếu dịch vụ nền (`ghostlined`) chưa được cài, bấm **Cài dịch vụ** và nhập mật khẩu quản trị một lần.

## 2. Kết nối 1 chạm

1. Bấm nút **Nguồn** lớn ở chính giữa.
2. Ghostline quét song song các máy chủ DNS đã xác thực, chọn máy chủ nhanh và sạch nhất cho mạng hiện tại, chuyển DNS hệ thống sang `127.0.0.1` / `::1` và kiểm tra không rò rỉ.
3. Khi trạng thái hiện **`[ Đã bảo vệ ]`**, toàn bộ truy vấn DNS của máy đã được mã hoá.

## 3. Khi vẫn có trang không vào được (bị chặn DPI)

Nếu trang web bị reset kết nối hoặc treo dù DNS đã mã hoá:

- **Nhanh nhất — Thêm & tự sửa một trang:** ở giao diện **Đơn giản** khi đang kết nối, bấm **`+ Thêm trang bạn muốn vào`**, dán link hoặc tên trang rồi bấm **Thêm**. Ghostline tự kiểm tra trang, thử các địa chỉ máy chủ khác từ tất cả máy chủ DNS đang dùng (chỉ nhận khi chứng chỉ hợp lệ), rồi thử chiến lược vượt DPI tự động.
- **Cách A — Proxy cục bộ (không cần driver):** mở **Đầy đủ → Proxy**, bật proxy cục bộ và **Dùng cho máy này**. Ghostline tự động cắt nhỏ TLS ClientHello khi phát hiện lọc SNI và ghi nhớ cho từng mạng.
- **Cách B — Engine vượt DPI:** mở **Đầy đủ → Vượt DPI**, bật lên, quản lý danh sách **Trang bạn muốn vào**, hoặc bấm **Tự dò**:
  - **Windows / Linux:** dùng **zapret2** (khuyên dùng) hoặc **GoodbyeDPI** (dự phòng trên Windows).
  - **macOS (Apple Silicon):** dùng **SpoofDPI** ở **chế độ TUN chọn lọc** — chọn các nhóm tên miền có sẵn (**Steam**, **Discord**, **YouTube**, **X**) hoặc thêm tên miền riêng. Lưu lượng game và máy chủ tải game `steamcontent.com` vẫn đi thẳng qua card mạng thật với ping gốc.

## 4. Điều khiển nhanh & chuyển ngôn ngữ

- Bấm vào **biểu tượng thanh menu (macOS)** hoặc **khay hệ thống (Windows / Linux)** để xem trạng thái bảo vệ trực tiếp, bật/tắt kết nối, bật/tắt DPI hoặc proxy, mở thẳng **Cài đặt** hoặc kiểm tra cập nhật.
- Ghostline hỗ trợ **14 ngôn ngữ** (bao gồm bố cục RTL tiếng Ả Rập) — đổi bất kỳ lúc nào trong **Cài đặt → Ngôn ngữ** hoặc trên thanh tiêu đề.

## 5. Ngắt kết nối & khôi phục DNS khẩn cấp

Bấm **Ngắt kết nối** (hoặc thoát từ khay hệ thống) để trả lại DNS gốc ngay lập tức.

Nếu DNS của máy có dấu hiệu bất thường sau khi crash hoặc đổi mạng, mở **Cài đặt → Khôi phục DNS ngay**, hoặc chạy lệnh:

- **Windows:** `ghostline.exe --restore`
- **Linux:** `sudo systemctl stop ghostline`
- **macOS:** `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --restore`

Tiếp theo: xem chi tiết từng màn hình tại **[Hướng dẫn sử dụng đầy đủ](../../huong-dan-su-dung.md)**.
