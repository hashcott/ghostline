# Cài Ghostline bằng một lệnh — Thiết kế

- **Ngày:** 2026-12-25
- **Trạng thái:** Đã duyệt (2026-12-25)
- **Cỡ việc:** nhỏ

Ký hiệu **[đã chốt]** là quyết định của chủ dự án. **[đề xuất]** là lựa chọn của người viết, có thể đổi.

## 1. Mục đích

Người dùng cài Ghostline theo cách đơn giản nhất **[đã chốt]**: không chọn file, không mở thư mục, chỉ dán một dòng. Tham khảo script của [Manta](https://github.com/manta-db/manta) **[đã chốt]**.

```
Linux:    curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
Windows:  irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Coi là thất bại nếu:** cài file sai hash; để máy ở trạng thái cài dở; tạo hai bản Ghostline song song trên một máy; hoặc báo lỗi mà người dùng không biết làm gì tiếp.

**Không làm:** winget, AUR, apt/dnf repo; bản beta; ARM; macOS (thêm khi nhánh `feat/macos` có bản phát hành); gỡ cài đặt qua script.

## 2. Các cách đã cân nhắc

| Cách | Được | Mất |
| --- | --- | --- |
| **A. Một lệnh cho Linux và Windows [đã chốt]** | Một dòng, dùng lại gói sẵn có, không phải nuôi kho | Có người ngại dán lệnh, nên nút tải vẫn giữ |
| B. winget, AUR, apt/dnf repo | Cập nhật theo hệ thống | Nuôi 3–4 kho; bản chưa ký số dễ kẹt khâu duyệt; apt cần thêm key và repo |
| C. Chỉ script Linux | Ít việc nhất | Bỏ qua khoảng 94% lượt tải (Windows) |

## 3. Phần chung của hai script

1. Lấy phiên bản từ nơi `/releases/latest` chuyển hướng tới. Không dùng GitHub API, không dính giới hạn lượt gọi. Bản beta tự động bị bỏ qua.
2. Tải `SHA256SUMS`, chọn file trong đó theo đuôi tên, tải file vào thư mục tạm, so SHA-256. Sai thì dừng, chưa đụng gì vào máy.
3. In một dòng dẫn tới tuyên bố miễn trừ trách nhiệm, giống trang tải.
4. Giao việc cài cho gói hoặc installer sẵn có, rồi xoá thư mục tạm.

- **Nơi đặt [đề xuất]:** `site/install.sh` và `site/install.ps1`. `pages.yml` đã chép `site/*`, nên có địa chỉ ngắn mà không phải sửa workflow. Chạy được ngay với v0.8.1.
- **Tin nhắn bằng tiếng Anh [đề xuất]:** Windows PowerShell 5.1 dễ làm hỏng dấu tiếng Việt khi tải script qua `irm`. Phần hướng dẫn trên trang và README vẫn có đủ hai thứ tiếng.
- **Không kiểm chữ ký `SHA256SUMS.sig` [đề xuất]:** PowerShell không có sẵn ed25519. SHA-256 qua HTTPS bắt được file hỏng, nhưng không chống được trường hợp chính release bị chiếm. Mức này bằng Manta và bằng cách tải tay hiện nay.
- **Biến cho kiểm thử:** `GHOSTLINE_RELEASES_URL` và `GHOSTLINE_VERSION`, để CI chạy script với gói vừa build. Không ghi vào hướng dẫn.

## 4. Linux: `install.sh`

POSIX `sh`. Toàn bộ nằm trong một hàm gọi ở dòng cuối, để tải đứt giữa chừng thì không chạy gì. Lệnh con không được đọc stdin, vì stdin chính là script. Chỉ dùng `sudo` cho bước cài.

Xét lần lượt, khớp dòng nào dùng dòng đó:

| Máy | Làm gì |
| --- | --- |
| Không phải Linux x86_64, không chạy systemd, hoặc hệ ostree (Silverblue, Bazzite) | Dừng, nói lý do, đưa link trang tải |
| Đã có gói pacman `ghostline-bin` | Dừng, bảo cập nhật bằng PKGBUILD |
| Đã cài từ tar.gz (`/usr/local/lib/ghostline/ghostlined`) | tar.gz mới, để không thành hai bản |
| Có `apt-get` | `.deb` |
| Có `dnf` | `.rpm` |
| Có `pacman` | `pacman -S --needed gtk4 webkitgtk-6.0`, rồi tar.gz và `install.sh` bên trong |
| Còn lại (gồm openSUSE) | Dừng, đưa link AppImage |

Chạy lại lệnh là cập nhật. Linux hiện chưa có cập nhật một chạm, nên đây cũng là cách cập nhật được ghi trong hướng dẫn.

**Sửa kèm trong tar.gz:** `install.sh` chép thêm `uninstall.sh` vào `/usr/local/lib/ghostline/`, và `uninstall.sh` xoá luôn bản chép đó. Không có nó, người cài bằng một lệnh trên Arch sẽ không còn file để gỡ. Có hiệu lực từ bản phát hành kế tiếp; với v0.8.1, muốn gỡ thì tải tar.gz.

## 5. Windows: `install.ps1`

Chạy được trên Windows PowerShell 5.1 và PowerShell 7. Báo lỗi bằng `throw`, vì `exit` sẽ đóng cửa sổ của người dùng.

- Không phải x64: dừng, nói lý do.
- **Ghostline đang mở [đề xuất]:** dừng, bảo bấm nút cập nhật trong app, hoặc thoát app rồi chạy lại. Installer sẽ kill app đang kết nối, còn nút trong app thì ngắt kết nối sạch và tự kết nối lại.
- Còn lại: chạy `ghostline-amd64-installer.exe /S /UPDATE`. Người dùng thấy một hộp UAC, installer chạy im lặng, xong thì mở Ghostline. `/UPDATE` là cờ sẵn có, và là thứ khiến installer mở app.
- Bấm *No* ở UAC: báo là chưa cài gì.

## 6. Trang tải, README, hướng dẫn

Ô lệnh nằm ngay dưới nút tải, theo hệ điều hành của người xem, có nút sao chép, tiếng Việt và tiếng Anh. macOS và điện thoại không hiện ô này.

```
[ ⬇ Tải cho Windows ]
Windows 10 và 11, 64-bit.

Hoặc dán vào PowerShell:
┌──────────────────────────────────────────────────────────┐
│ irm https://hashcott.github.io/ghostline/install.ps1 | iex │ [Sao chép]
└──────────────────────────────────────────────────────────┘
```

README, README.vi và hai bản hướng dẫn sử dụng: đưa lệnh lên đầu mục cài, bảng file giữ nguyên bên dưới. Mục cập nhật và gỡ trên Linux sửa theo phần 4.

## 7. Kiểm thử

- **CI Linux, cài thật:** `smoke.sh script` dựng một release giả từ `bin/`, chạy script qua pipe, kiểm tra dịch vụ chạy, rồi gỡ sạch bằng apt.
- **CI Linux, lệnh giả:** thay `sudo`, `apt-get`, `dnf`, `pacman` bằng lệnh ghi log để kiểm tra bảng ở phần 4, và kiểm tra sai hash thì không lệnh cài nào chạy.
- **CI Windows:** chạy `install.ps1` bằng PowerShell 5.1 với bản phát hành mới nhất, kiểm tra `ghostline.exe` có trong Program Files.
- **Bằng tay, trước khi đưa lên trang:** Windows thật (UAC, SmartScreen, antivirus), Fedora, Arch. CI không kiểm được các điểm này.

**Phát hành:** gộp vào `main`, rồi chạy tay workflow `pages`. Không cần ra phiên bản mới.

## 8. Để người làm quyết

Câu chữ tin nhắn, kiểu dáng ô lệnh theo `site.css`, cách chạy `apt-get update` khi thiếu danh sách gói, cách tổ chức file test.
