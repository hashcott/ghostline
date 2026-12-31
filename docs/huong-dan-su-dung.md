# Hướng dẫn sử dụng Ghostline

[← Mục lục tài liệu](vi/README.md) · [English](user-guide.md)

Hướng dẫn này dành cho người dùng Windows 10/11, Linux và macOS, không cần biết về kỹ thuật. Bạn chỉ cần đọc phần 1–3 là dùng được ngay; các phần sau dành cho khi bạn muốn tinh chỉnh hoặc gặp sự cố.

## Mục lục

1. [Ghostline làm gì?](#1-ghostline-làm-gì)
2. [Cài đặt](#2-cài-đặt)
3. [Bắt đầu nhanh: một nút bấm](#3-bắt-đầu-nhanh-một-nút-bấm)
4. [Giao diện Đầy đủ](#4-giao-diện-đầy-đủ)
   - [Tổng quan](#41-tổng-quan)
   - [Máy chủ](#42-máy-chủ)
   - [Vượt DPI](#43-vượt-dpi)
   - [Nhật ký](#44-nhật-ký)
   - [Cài đặt](#45-cài-đặt)
   - [Proxy](#46-proxy)
   - [Rules và danh sách](#47-rules-và-danh-sách)
   - [DNS server](#48-dns-server)
   - [Fake SNI](#49-fake-sni)
   - [Công cụ](#410-công-cụ)
   - [Sao lưu và chuyển máy](#411-sao-lưu-và-chuyển-máy)
5. [Icon ở khay hệ thống](#5-icon-ở-khay-hệ-thống)
6. [Khi một trang web vẫn không vào được](#6-khi-một-trang-web-vẫn-không-vào-được)
7. [Xử lý sự cố](#7-xử-lý-sự-cố)
8. [Gỡ cài đặt](#8-gỡ-cài-đặt)
9. [Câu hỏi thường gặp](#9-câu-hỏi-thường-gặp)

---

## 1. Ghostline làm gì?

Mỗi khi bạn mở một trang web, máy tính phải hỏi **DNS** "trang này ở địa chỉ IP nào?". Bình thường câu hỏi đó được gửi đi **không mã hoá**, nên nhà mạng có thể đọc, ghi lại hoặc trả lời sai để chặn trang.

Ghostline chạy một DNS nhỏ ngay trên máy bạn (`127.0.0.1`), trỏ DNS của hệ thống về đó (mọi card mạng trên Windows; NetworkManager, systemd-resolved hoặc `/etc/resolv.conf` trên Linux; các dịch vụ mạng đang bật qua `networksetup` trên macOS), rồi gửi câu hỏi DNS qua kênh **mã hoá** (DoH, DoT, DoQ, DNSCrypt) tới máy chủ nhanh nhất. Nếu nhà mạng còn chặn bằng cách soi gói tin (DPI), Ghostline có thể bật thêm engine vượt DPI (**zapret2** trên Windows và Linux, **GoodbyeDPI** trên Windows, hoặc **SpoofDPI** ở chế độ TUN chọn lọc trên macOS), hoặc tự động cắt nhỏ TLS ClientHello qua proxy cục bộ (Windows, Linux và macOS).

Điều quan trọng nhất: **Ghostline luôn trả lại DNS gốc của bạn** khi ngắt kết nối, kể cả khi app bị tắt đột ngột hay máy mất điện.

## 2. Cài đặt

Dán một dòng là xong. Trên Windows 10 hoặc 11, dán vào PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

Windows hỏi quyền quản trị một lần, rồi Ghostline tự mở. Trên Linux hoặc macOS, dán vào terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Trên Linux, lệnh tự chọn `.deb`, `.rpm` hoặc `tar.gz` cho máy của bạn; trên macOS (Apple Silicon, macOS 26+), lệnh cài `Ghostline.app` vào `/Applications` và cài dịch vụ nền. Lệnh hỏi mật khẩu một lần; chạy lại để cập nhật. Để cài bản beta, truyền `GHOSTLINE_VERSION` cho `sh`:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Trên Linux, máy chưa có `curl`, như Ubuntu mới cài, thì chạy `sudo apt install curl` trước. Cả hai script đều kiểm tra mã SHA-256 của file tải về. Muốn đọc trước: [install.ps1](../site/install.ps1), [install.sh](../site/install.sh).

Tải về từ [trang tải](https://hashcott.github.io/ghostline/) (tự chọn đúng file cho máy của bạn) hoặc trang [Releases](https://github.com/hashcott/ghostline/releases).

### Windows

Có hai lựa chọn:

| Bản | Khi nào nên dùng |
| --- | --- |
| `ghostline-amd64-installer.exe` | Dùng lâu dài trên máy của bạn. Có shortcut trong Start Menu, gỡ được qua Settings → Apps. |
| `Ghostline-<phiên bản>-portable.zip` | Không muốn cài, hoặc chạy từ USB. Giải nén ra một thư mục rồi chạy `ghostline.exe`. Mọi dữ liệu nằm trong thư mục `data\` bên cạnh. |

**Kiểm tra file (khuyến nghị).** Mở PowerShell trong thư mục chứa file vừa tải:

```powershell
Get-FileHash .\ghostline-amd64-installer.exe -Algorithm SHA256
```

So mã hiện ra với dòng tương ứng trong file `SHA256SUMS` trên trang Releases. Nếu khác nhau, **đừng chạy file đó**.

**Cảnh báo SmartScreen.** Bản phát hành chưa được ký số nên Windows sẽ hiện "Windows protected your PC". Sau khi đã kiểm tra SHA-256, bấm **More info → Run anyway**.

**Quyền admin.** Ghostline cần quyền quản trị để đổi DNS và chạy GoodbyeDPI, nên Windows sẽ hỏi UAC mỗi lần mở. Chọn **Yes**. Nếu bật *Khởi động cùng Windows*, app được mở qua Task Scheduler và không hỏi UAC nữa.

**Phần mềm diệt virus.** zapret2 và GoodbyeDPI dùng driver **WinDivert**, hay bị antivirus báo nhầm. Ghostline kiểm tra mã băm của engine trước mỗi lần chạy. Nếu zapret2 bị chặn, Ghostline tạm dùng GoodbyeDPI và trang Vượt DPI hiện đường dẫn thư mục `bin\zapret2` để bạn thêm vào danh sách loại trừ (exclusions) của Windows Defender.

**Cập nhật.** Không bao giờ cần gỡ ra trước. Khi có bản mới, Ghostline tự mở **popup Cập nhật** trong app (đồng thời có lối mở lại ở màn hình chính, Cài đặt và khay hệ thống). Với bản cài đặt, bấm **Cập nhật ngay**: Ghostline tải bộ cài kèm thanh tiến trình thực, xác thực chữ ký `ed25519` `SHA256SUMS.sig` + SHA-256, tự đóng, cài bản mới rồi mở lại và tự kết nối lại nếu trước đó đang bảo vệ. Nếu có lỗi, popup cho phép Thử lại hoặc mở trang tải thủ công. Bản portable hiện nút tải trực tiếp file `.zip`: giải nén đè lên thư mục cũ (`data\` được giữ nguyên). Mọi cài đặt, rules và lựa chọn máy chủ còn nguyên sau mỗi lần cập nhật.

### Linux

Chọn file cho bản phân phối của bạn ở trang Releases (xem bảng trong README): `.deb` cho Ubuntu và Debian, `.rpm` cho Fedora, `tar.gz` (hoặc `PKGBUILD` đính kèm) cho Arch, AppImage cho các bản khác. Kiểm tra bằng `sha256sum -c SHA256SUMS --ignore-missing`.

- **Hai phần.** Dịch vụ nền `ghostline.service` chạy bằng root: đổi DNS, chạy zapret2 và proxy, vẫn bảo vệ khi đã đóng cửa sổ, sau khi khởi động lại máy và cả khi bạn đã đăng xuất. Cửa sổ app chạy bằng tài khoản của bạn và chỉ nói chuyện với dịch vụ, không bao giờ cần `sudo`.
- **Ai được điều khiển.** Thành viên các nhóm `wheel`, `sudo`, `admin` hoặc `ghostline`. Cho tài khoản khác: `sudo usermod -aG ghostline <tài khoản>` rồi đăng nhập lại. Tài khoản khác sẽ thấy "Tài khoản của bạn không có quyền điều khiển Ghostline".
- **Dịch vụ chưa chạy.** Cửa sổ báo điều đó và có nút **khởi động dịch vụ** (deb, rpm, Arch) hoặc **cài dịch vụ** (AppImage, tar.gz); cả hai hỏi mật khẩu qua hộp thoại của hệ thống. Trong terminal: `sudo systemctl enable --now ghostline`.
- **Khởi động cùng hệ thống.** Trong Cài đặt, *Khởi động cùng hệ thống* tự kết nối lúc bật máy (khi bật *Tự kết nối khi mở*) và mở Ghostline ở khay khi bạn đăng nhập.
- **Cập nhật.** Khi có bản mới, **popup Cập nhật** trong app tự nhận diện kiểu gói cài đặt (`.deb`, `.rpm`, `tar.gz`, `AppImage` hoặc `PKGBUILD`), hiện nút tải trực tiếp và ô lệnh 1 dòng có nút Copy để dán vào terminal. Bạn cũng có thể chạy lại lệnh cài một dòng ở đầu mục này hoặc tự cài gói `.deb`/`.rpm` mới. Với AppImage, mở bản mới lên app sẽ tự cập nhật dịch vụ nền sau khi bạn nhập mật khẩu.

### Steam Deck (SteamOS) — chưa kiểm chứng

Ghostline chưa được thử trên Steam Deck. Cách dự kiến, trong Desktop Mode:

1. Mở Konsole và đặt mật khẩu cho tài khoản `deck` một lần: `passwd`. Bước cài dịch vụ sẽ hỏi mật khẩu này.
2. Tải AppImage, cho phép chạy (*Properties → Permissions*) rồi mở.
3. Bấm **cài dịch vụ** và nhập mật khẩu. Kết nối.
4. Chuyển sang Game Mode: dịch vụ vẫn bảo vệ, không cần mở cửa sổ.

Nếu AppImage báo thiếu WebKitGTK 6.0 thì bản SteamOS này chưa chạy được cửa sổ; hãy mở issue kèm phiên bản SteamOS.

### macOS

**Yêu cầu:** macOS 26 trở lên trên Apple Silicon (M1 trở lên). Máy Mac dùng chip Intel không được hỗ trợ.

**Cài bằng một lệnh (khuyên dùng):** dán vào Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Lệnh tải `Ghostline-<phiên bản>-macos-arm64.dmg`, kiểm tra SHA-256 với `SHA256SUMS`, chép `Ghostline.app` vào `/Applications`, và hỏi mật khẩu quản trị một lần (`sudo`) để cài dịch vụ nền (`io.github.hashcott.ghostline`). Với bản beta (`latest` bỏ qua bản thử nghiệm), truyền `GHOSTLINE_VERSION=<phiên bản>` cho `sh`:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

**Cài bằng DMG:** tải `Ghostline-<phiên bản>-macos-arm64.dmg` từ trang [Releases](https://github.com/hashcott/ghostline/releases) (kiểm tra bằng `shasum -a 256 -c SHA256SUMS --ignore-missing`), mở ra rồi kéo `Ghostline.app` vào `Applications`. Trong thời gian bản phát hành còn ký ad-hoc, nếu tải DMG bằng trình duyệt và macOS chặn mở, hãy vào **Cài đặt hệ thống → Quyền riêng tư & Bảo mật → Vẫn mở**.

- **Hai phần.** Giống Linux, Ghostline trên macOS gồm LaunchDaemon chạy nền (`io.github.hashcott.ghostline`, do `launchd` chạy bằng root) đổi DNS, quản lý proxy hệ thống và tường lửa Application Firewall, vẫn bảo vệ khi đã đóng cửa sổ hay sau khi khởi động lại máy; và cửa sổ app chạy bằng tài khoản của bạn (cần tài khoản quản trị).
- **Dịch vụ chưa cài hoặc chưa chạy.** Nếu bạn kéo `Ghostline.app` từ DMG hoặc bỏ qua bước `sudo` khi cài, cửa sổ sẽ hiện nút **Cài dịch vụ** hoặc **Khởi động dịch vụ** và hỏi mật khẩu quản trị qua hộp thoại của macOS.
- **Khởi động khi đăng nhập.** Trong Cài đặt, *Khởi động khi đăng nhập* giữ việc bảo vệ chạy lúc khởi động máy (khi bật *Tự kết nối khi mở*) và mở Ghostline trên thanh menu khi bạn đăng nhập (`~/Library/LaunchAgents/io.github.hashcott.ghostline.gui.plist`).
- **Cập nhật.** Khi `Ghostline.app` nằm trong `/Applications` và `ghostlined` đang chạy, Ghostline tự hiện **popup Cập nhật** — chỉ cần bấm **Cập nhật ngay** để tải kèm thanh tiến trình thực, xác thực `ed25519` `SHA256SUMS.sig` + SHA-256 + `codesign`, thay nguyên tử cả `Ghostline.app` lẫn `ghostlined`, tự mở lại và tự kết nối lại mà không cần tải DMG thủ công. Bạn cũng có thể chạy lại lệnh cài một dòng bất kỳ lúc nào. Cài đặt trong `/Library/Application Support/Ghostline/data` được giữ nguyên.
- **Phạm vi bản macOS (v1).** Hỗ trợ DNS mã hoá, xác minh rò rỉ (gồm phát hiện VPN chiếm DNS giữa phiên), **vượt DPI bằng SpoofDPI v1.8.2 ở chế độ TUN chọn lọc (`utunN`)** kèm các nhóm trang có sẵn (Steam, Discord, YouTube, X), proxy cục bộ và proxy hệ thống (kèm fragment web tự động), tường lửa Application Firewall, rules/danh sách, công cụ chẩn đoán và sao lưu/khôi phục. **Chưa có ở bản v1 trên macOS:** Fake SNI và DNS server cho thiết bị LAN (do chưa có kho chứng chỉ Keychain cho macOS), tự phát hiện trang bị chặn (auto-hostlist), và phạm vi DPI "mọi trang" (vượt DPI chỉ dùng danh sách đen để lưu lượng game không đi qua TUN).

## 3. Bắt đầu nhanh: một nút bấm

> Ảnh chụp theo giao diện mới, với dữ liệu mẫu. Video và ảnh động quay từ bản trước nên chữ và vị trí vài nút khác với app hiện tại; hãy theo phần chữ.

<p align="center"><img src="screenshots/simple-vi.png" width="320" alt="Giao diện Đơn giản"></p>
<a href="videos/clips/connect-vi.mp4"><img src="videos/clips/connect-vi.webp" width="640" alt="Kết nối ở giao diện Đơn giản"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

Khi mở lần đầu, Ghostline ở giao diện **Đơn giản**.

1. Bấm **nút nguồn tròn ở giữa**.
2. Ghostline lần lượt: kiểm tra hệ thống → chọn máy chủ → bật engine → chụp DNS gốc → bật lưới an toàn → đặt DNS → xác minh không rò rỉ. Để chọn máy chủ, Ghostline giữ một bảng xếp hạng toàn bộ máy chủ cho mỗi mạng. Lần đầu trên một mạng, app quét hết danh sách (khoảng 900 máy chủ, 30–60 giây; bước này hiện tiến độ, ví dụ *chọn máy chủ 120/906*) rồi lấy những máy chủ nhanh nhất không lọc nội dung, máy chủ đã ghim được ưu tiên. Những lần sau app kết nối trong vài giây nhờ bảng xếp hạng. Khi bảng xếp hạng cũ hơn một ngày, app kiểm tra nhanh các máy chủ đứng đầu trước khi dùng và quét lại cả bảng ở nền sau khi đã kết nối.
3. Khi vòng tròn sáng xanh và hiện **[ Đã bảo vệ ]** là xong: mọi truy vấn DNS của máy đã được mã hoá.

Muốn huỷ khi đang kết nối: bấm nút nguồn lần nữa. Muốn tắt bảo vệ: bấm nút nguồn khi đang ở trạng thái Đã bảo vệ, DNS được trả về như cũ.

<a href="videos/clips/disconnect-vi.mp4"><img src="videos/clips/disconnect-vi.webp" width="640" alt="Ngắt kết nối"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Lần kết nối đầu tiên: tự dò.** Lần đầu bấm kết nối sau khi cài, Ghostline thêm một bước vào danh sách: khi vượt DPI (nếu bật) đã chạy, app kiểm tra các trang đang theo dõi, và nếu vẫn còn trang bị chặn thì tự dò vượt DPI trên các trang đó, kèm cách đang thử (ví dụ *tự dò vượt DPI: thử cách 2/4*). Tìm được chiến lược thì vượt DPI tự bật và mức chuyển sang **DNS + vượt DPI**; không trang nào bị chặn thì giữ nguyên mức. Bước này chỉ chạy một lần; ngắt kết nối giữa chừng thì lần kết nối sau chạy lại. Trong lúc tự dò, các nút mức tạm khoá.

**Có trang không vào được?** Khi đang kết nối, bấm **+ Thêm trang bạn muốn vào** ở cuối cửa sổ, dán link rồi bấm **Thêm**. Ghostline kiểm tra trang, tìm địa chỉ khác nếu máy chủ của trang bị treo, rồi thử các cách vượt chặn, và báo kết quả. Các trang khác vẫn vào bình thường, không cần thêm. Sau đó cứ vài phút Ghostline kiểm tra lại; khi trang không vào được, app hiện thông báo ghi rõ tên trang kèm nút **Sửa**.

**Mức bảo vệ.** Dưới dòng trạng thái, chọn Ghostline làm tới đâu. Đổi được bất cứ lúc nào, kể cả khi đang kết nối:

| Mức | Bật gì | Khi nào |
| --- | --- | --- |
| **Chỉ DNS** | DNS mã hoá | Nhà mạng chỉ can thiệp vào DNS; nhẹ nhất |
| **DNS + vượt DPI** *(khuyên dùng)* | Thêm vượt DPI cho mọi ứng dụng | Đổi DNS rồi mà kết nối mã hoá vẫn bị reset |
| **Tối đa** | Thêm proxy cho máy này (đặt proxy hệ thống); trình duyệt tự được fragment khi kết nối bị can thiệp *(ẩn trên macOS vì Fake SNI chưa có ở v1)* | Vượt DPI vẫn chưa đủ với vài trang |
| **Tuỳ chỉnh** | Tổ hợp bạn tự chỉnh ở giao diện Đầy đủ | Sáng lên khi cài đặt ở đó không khớp mức nào |

Chọn một mức cũng là tìm máy chủ tốt nhất: app quét lại toàn bộ danh sách (dòng dưới các mức hiện *Đang tìm máy chủ tốt nhất 120/906…*) và, khi đang kết nối, chuyển sang những máy chủ nhanh nhất mà không ngắt kết nối. Bấm lại mức đang chọn để tìm lại.

<a href="videos/clips/levels-vi.mp4"><img src="videos/clips/levels-vi.webp" width="640" alt="Chọn mức bảo vệ"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

Mỗi mức chỉ đổi các công tắc trên; engine, chiến lược, máy chủ, rules và các cài đặt khác giữ nguyên. Khi chuyển từ **Tuỳ chỉnh** sang một mức, Ghostline ghi nhớ tổ hợp của bạn, bấm **Tuỳ chỉnh** để lấy lại. Fake SNI cần proxy: chọn mức không có proxy sẽ hỏi trước khi tắt Fake SNI, và **Tuỳ chỉnh** bật lại nó.

**Bảng thông tin bên dưới:**

| Dòng | Ý nghĩa |
| --- | --- |
| Máy chủ | Máy chủ DNS đang dùng; `+4` nghĩa là còn 4 máy chủ khác chạy song song làm dự phòng |
| Độ trễ | Thời gian trung bình để nhận câu trả lời DNS |
| Vượt DPI | Preset vượt DPI đang chạy, hoặc *Tắt* |
| Thời gian | Đã bảo vệ được bao lâu |

**Các trạng thái có thể gặp:**

| Trạng thái | Ý nghĩa |
| --- | --- |
| Chưa bảo vệ | Đang dùng DNS gốc của máy |
| Đang kết nối | Đang chạy các bước ở trên |
| Đã bảo vệ | Mọi thứ hoạt động bình thường |
| Suy giảm | Máy chủ phản hồi chậm hoặc không phản hồi; Ghostline đang tự tìm máy chủ khác. Mạng vẫn dùng được |
| Lỗi | Không kết nối được. **DNS của máy không bị thay đổi**. Đọc thông báo bên dưới để biết cách xử lý (xem [phần 7](#7-xử-lý-sự-cố)) |

## 4. Giao diện Đầy đủ

Bấm **Đầy đủ** ở góc trên bên trái để xem mọi trang và cài đặt. Bấm **Đơn giản** để quay lại. Cùng hàng đó, bên phải, luôn có trạng thái và nút **Kết nối / Ngắt kết nối**, ở mọi trang; khi đang kết nối có thêm độ trễ, số máy chủ và thời gian bảo vệ.

Thanh bên chia trang thành nhóm: **Cơ bản** (Tổng quan, Máy chủ, Vượt DPI), **Nâng cao** (Proxy, Rules, DNS server) và **Chẩn đoán** (Công cụ); **Cài đặt** nằm ở cuối. **Fake SNI** là một tab của trang **Proxy**, còn **Nhật ký** là tab đầu tiên của trang **Công cụ**.

### 4.1. Tổng quan

![Tổng quan](screenshots/overview-vi.png)

- **Độ trễ · 60 giây:** biểu đồ độ trễ trong một phút gần nhất. Đường càng thấp càng tốt.
- **Máy chủ đang dùng:** các máy chủ Ghostline gửi truy vấn tới song song; câu trả lời nhanh nhất được dùng. **Truy vấn** là số câu hỏi DNS đã xử lý từ lúc kết nối.
- **Dịch vụ:** proxy, DNS server và Fake SNI đang tắt hay chạy ở địa chỉ nào, cùng số thiết bị trong LAN đang dùng.

### 4.2. Máy chủ

![Máy chủ](screenshots/servers-vi.png)

<a href="videos/clips/servers-vi.mp4"><img src="videos/clips/servers-vi.webp" width="640" alt="Quét, tìm và ghim máy chủ"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Từng bước: dùng máy chủ bạn thích**

1. Mở **Máy chủ**, bấm **Quét toàn bộ** và chờ quét xong.
2. Gõ tên, nhà cung cấp hoặc giao thức vào ô tìm kiếm, ví dụ `cloudflare`.
3. Bấm ngôi sao **☆** ở máy chủ muốn dùng, hoặc **★ Ghim N kết quả** để ghim tất cả kết quả.
4. Nếu đang kết nối, bấm **Kết nối lại để áp dụng**.
5. Muốn chỉ dùng máy chủ đã ghim, bật **Chỉ dùng máy chủ đã ghim**.

Danh sách toàn bộ máy chủ DNS mã hoá mà Ghostline biết (vài trăm máy chủ), được cập nhật mỗi ngày từ danh sách có chữ ký số.

- **Quét toàn bộ:** đo lại độ trễ của mọi máy chủ, loại các máy chủ trả kết quả sai (bị đầu độc) và, khi đang kết nối, chuyển sang những máy chủ nhanh nhất mà không ngắt kết nối. Ghostline cũng tự làm việc này khi bảng xếp hạng cũ hơn một ngày hoặc khi bạn vào mạng khác. Máy chủ có lọc nội dung (`adblock`, `family`) vẫn được đo nhưng ghi *Đạt · không tự chọn*: app không bao giờ tự chọn chúng; muốn dùng thì ghim.
- **"Đạt" nghĩa là gì:** máy chủ trả lời đúng tên miền thử 2 lần trong 3 giây, bằng IP công cộng. "Đạt" không phát hiện được máy chủ chặn riêng vài trang, nhà mạng trả IP công cộng giả, hay lỗi DNSSEC; muốn kiểm tra kỹ hơn, dùng **Công cụ › Scanner**. Bấm **“Đạt” nghĩa là gì?** trên trang để xem tóm tắt và nút **Đổi tên miền thử ›**.
- **Lọc:** chọn giao thức (`doh`, `dot`, `doq`, `dnscrypt`) hoặc loại máy chủ:
  - `no-filter`: không chặn gì.
  - `adblock`: chặn quảng cáo và theo dõi.
  - `family`: chặn nội dung người lớn, phù hợp cho máy của trẻ em.
  - **Chỉ đạt:** chỉ hiện các máy chủ đang hoạt động tốt.
- **Bấm tiêu đề cột** (Tên, Độ trễ…) để sắp xếp. Tiêu đề cột luôn hiện khi cuộn danh sách.
- **Không máy chủ nào khớp:** bấm **Bỏ mọi bộ lọc** để hiện lại cả danh sách.
- **☆ Ghim:** bấm ngôi sao (hoặc double-click vào dòng) để ghim máy chủ bạn thích. Chuột phải vào dòng để có thêm: chỉ dùng máy chủ này, kiểm tra lại, sao chép địa chỉ/IP, xoá (chỉ máy chủ tự thêm). Máy chủ đã ghim luôn nằm trên cùng bảng và được **ưu tiên khi kết nối**: mọi máy chủ ghim đạt kiểm tra đều được dùng trước, các chỗ còn lại mới lấy máy chủ nhanh nhất. Bật **Chỉ dùng máy chủ đã ghim** (dưới hàng bộ lọc) để không dùng máy chủ nào khác.
- **Tìm kiếm và ghim hàng loạt:** gõ vào ô tìm kiếm (tên, nhà cung cấp, giao thức, địa chỉ, IP hoặc nhãn; nhiều từ thì phải khớp tất cả), rồi bấm **★ Ghim N kết quả** để ghim tất cả. Chip **★ Đã ghim (N)** chỉ hiện máy chủ đã ghim; **Bỏ ghim tất cả** để xoá hết. Đổi ghim khi đang kết nối thì bấm **Kết nối lại để áp dụng**.
- **+ Thêm:** thêm máy chủ riêng. Dán URL (`https://…`, `tls://…`, `quic://…`) hoặc stamp `sdns://…`, mỗi dòng một máy chủ, hoặc import từ file. Dòng không hợp lệ được giữ lại trong ô để bạn sửa. Máy chủ tự thêm có nút **✕** để xoá; app hỏi lại trước khi xoá.
- **Trạng thái:** *Đang dùng* (đang nhận truy vấn), *Đạt* (hoạt động tốt), *Chưa kiểm tra*, hoặc **✕** (không đạt).

### 4.3. Vượt DPI

![Vượt DPI](screenshots/dpi-vi.png)

<a href="videos/clips/dpi-vi.mp4"><img src="videos/clips/dpi-vi.webp" width="640" alt="Trang Vượt DPI"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Từng bước: khi nhà mạng can thiệp làm hỏng kết nối mã hoá tới một trang hợp pháp**

1. Bấm **Kết nối** trước; engine chỉ chạy khi đang kết nối.
2. Ở **Vượt DPI**, bật công tắc. Trên Windows và Linux, giữ engine **zapret2**; trên macOS, Ghostline tự dùng **SpoofDPI** ở chế độ TUN chọn lọc (`utunN`) — chọn một **Nhóm trang** (như **Steam**, **Discord**, **YouTube**, **X**) hoặc thêm tên miền vào danh sách bên dưới.
3. Trong khung **Trang bạn muốn vào**, dán link rồi bấm **Thêm**. Ghostline kiểm tra trang và tự sửa nếu được: đổi địa chỉ trước, rồi thử chiến lược khác.
4. Muốn dò cho cả danh sách một lần, bấm **Tự dò** cạnh ô **Preset**. Ghostline giữ chiến lược nhẹ nhất mở được mọi trang, hoặc chiến lược mở được nhiều trang nhất.
5. Trên Windows và Linux, nếu chỉ vài trang bị ảnh hưởng, đặt **Phạm vi** là **Danh sách đen** và chỉ liệt kê các trang đó. (Trên macOS, vượt DPI luôn chỉ dùng danh sách đen để game và mọi lưu lượng khác đi thẳng qua card mạng thật với ping không đổi.)

Dùng khi DNS đã được mã hoá nhưng kết nối tới một trang **vẫn bị can thiệp**: thiết bị trên đường truyền soi tên trang trong gói tin (SNI) rồi ngắt kết nối.

> ⚖️ Bạn tự chịu trách nhiệm tuân thủ pháp luật và điều khoản của nhà mạng. Không dùng các tính năng này để truy cập nội dung bị cấm theo quy định của pháp luật. Xem [Tuyên bố miễn trừ trách nhiệm](../README.vi.md#tuyên-bố-miễn-trừ-trách-nhiệm).

**Vượt DPI cho mọi ứng dụng**

- **Công tắc:** bật/tắt. Engine chỉ chạy khi Ghostline **đang kết nối**:
  - `zapret2 đã chạy (preset …)` / `spoofdpi đã chạy (preset …)`: đang hoạt động.
  - `Đang khởi động…`: chờ vài giây để phần bắt gói tin / TUN sẵn sàng (driver WinDivert trên Windows, hàng đợi nftables trên Linux, hoặc `utunN` của SpoofDPI trên macOS).
  - `Đã bật — sẽ chạy khi kết nối`: bạn đã bật nhưng chưa kết nối.
- **Engine:**
  - **zapret2 (khuyên dùng, Windows và Linux):** mạnh hơn, có gói giả, nhiều kiểu cắt và hỗ trợ QUIC (YouTube, Google). Danh sách chiến lược được Ghostline cập nhật hằng ngày (có chữ ký), không cần cài bản mới.
  - **GoodbyeDPI** (Windows): engine cũ. Bản cài từ trước khi có zapret2 vẫn dùng GoodbyeDPI cho tới khi bạn tự đổi.
  - **SpoofDPI** (macOS): đi kèm **SpoofDPI v1.8.2** đã khoá mã băm, chạy ở **chế độ TUN chọn lọc (`utunN`)**. Chỉ các tên miền trong danh sách đen mới đi qua `utunN` (tối đa 4096 route host đang hoạt động) qua hook phản hồi DNS của Ghostline; game và mọi lưu lượng khác vẫn đi qua card mạng thật với ping không đổi. Vì macOS chỉ dùng một engine nên bộ chọn engine được ẩn.
  - Trên Windows, nếu zapret2 bị antivirus chặn, Ghostline tạm chạy GoodbyeDPI, báo *Suy giảm* và hiện nút **Thử lại zapret2**.
- **Preset:** mức độ can thiệp vào gói tin.
  - **Nhẹ → Vừa → Mạnh → Cực mạnh:** mức càng cao càng chống can thiệp mạnh nhưng có thể làm vài trang chậm hoặc lỗi. Nên bắt đầu từ **Nhẹ**.
  - **Mode 1–6** (chỉ GoodbyeDPI): các cấu hình có sẵn của GoodbyeDPI, thử khi các mức trên không hiệu quả.
  - **Tự nhập:** nhập tham số của riêng bạn. Với zapret2 chỉ nhận `--lua-desync=…` gọi các hàm có sẵn; với SpoofDPI chỉ nhận các cờ `--desync-*` an toàn; Ghostline từ chối các tham số nguy hiểm.
- **Tự dò:** Ghostline tự thử từng preset từ nhẹ đến mạnh và giữ preset nhẹ nhất mở được tất cả *Trang bạn muốn vào*; nếu không có, giữ preset mở được nhiều trang nhất, miễn là hơn preset đang dùng. Các chiến lược có thể làm hỏng cả trang không bị chặn (`z-fake-ttl`, `z-tr-2`, `z-tr-3`) không được dò; bạn vẫn tự chọn được. *Thổ Nhĩ Kỳ 1* (`z-tr-1`) chỉ được dò khi Ghostline dùng tiếng Thổ Nhĩ Kỳ. Cần **kết nối trước** khi tự dò. Bấm lần nữa để huỷ. Trên macOS, nếu trang bị chặn chưa có trong danh sách đen, Tự dò tạm thêm nhóm trang (hoặc tên miền) của nó lúc thử và trả lại danh sách đen cũ nếu không có chiến lược nào mở được.
- **Phạm vi:**
  - **Mọi kết nối** *(Windows và Linux)*: áp dụng cho mọi trang web.
  - **Danh sách đen:** chỉ áp dụng cho các domain trong danh sách. Nhập vào ô hiện ra bên dưới, mỗi dòng một domain, rồi bấm **Lưu**. Cách này ít ảnh hưởng tới các trang khác nhất. Trên macOS, **Phạm vi** được khoá ở **Danh sách đen** và bộ chọn phạm vi được ẩn.
- **Nhóm trang** *(macOS)*: các nút chọn nhanh cho **Steam**, **Discord**, **YouTube** và **X (Twitter)**. Bấm một nhóm sẽ thêm hoặc gỡ các tên miền của nhóm đó trong danh sách đen và lưu lại. Nhóm **Steam** cố ý loại trừ máy chủ tải game (`steamcontent.com`) để việc tải game nặng đi thẳng ngoài TUN với toàn bộ tốc độ đường truyền. Khi đang chạy, trang hiển thị giao diện và số route (`TUN: utunN · N route`).
- **Tự phát hiện trang bị can thiệp** *(zapret2 trên Windows và Linux, phạm vi danh sách đen)*: zapret2 tự nhận ra trang có kết nối bị can thiệp và thêm vào một danh sách riêng hiện ngay bên dưới; bạn xoá được từng trang.
- **Tương tác với VPN** *(macOS)*:
  - Khi VPN toàn tuyến (full-tunnel) giữ đường mặc định, vượt DPI tự tạm dừng (`DPI_VPN_ACTIVE` — *"VPN đang giữ đường mặc định nên vượt DPI tạm nghỉ"*) và tự chạy lại ngay khi VPN ngắt.
  - VPN chia tách tuyến (như Tailscale không dùng exit node) vẫn hoạt động bình thường cùng TUN chọn lọc.
  - Khi VPN giữ DNS hệ thống, Ghostline báo `VPN_OWNS_DNS`.
- **Hạn chế trên macOS:**
  - **Chặn theo địa chỉ IP** không vượt được bằng SpoofDPI (cần dùng VPN).
  - **Mạng chỉ có IPv6** chưa hỗ trợ vượt DPI (TUN từ chối IPv6 và bỏ bản ghi `AAAA` / `ipv6hint` của các tên miền khớp danh sách; DNS mã hoá vẫn chạy).
  - **Trình duyệt bật sẵn DoH** (*DNS an toàn*), **iCloud Private Relay** và **profile DNS mã hoá** sẽ đi vòng qua DNS và định tuyến TUN chọn lọc của Ghostline trừ khi tắt chúng (hoặc đặt trình duyệt dùng DNS hệ thống).
- **Dòng lệnh** trong khung **Engine** cho xem chính xác lệnh engine sẽ chạy.

**Fragment DNS**

Chia nhỏ gói tin gửi tới máy chủ DoH để nhà mạng khó nhận ra. Chỉ cần khi **không tìm được máy chủ nào** (nhà mạng chặn cả kết nối DNS mã hoá). Khi đang bật engine vượt DPI (zapret2 hoặc GoodbyeDPI) thì Fragment là thừa.

- **Số mảnh:** chia thành bao nhiêu phần (2–20).
- **Độ trễ (ms):** thời gian chờ giữa các mảnh.

**Trang bạn muốn vào**

Các trang Ghostline kiểm tra sau khi kết nối và cứ vài phút một lần (mặc định: youtube.com, discord.com, x.com, store.steampowered.com). Các trang khác vẫn vào bình thường, không cần có ở đây. Dán link rồi bấm **Thêm** để kiểm tra và sửa một trang, **Thử lại tất cả** để kiểm tra cả danh sách, **×** để bỏ một trang. **Gửi kết quả** mở biểu mẫu công khai trên GitHub kèm danh sách và kết quả, để giúp Ghostline chạy tốt hơn trên mạng của bạn; bạn được xem và sửa nội dung trước.

| Kết quả | Ý nghĩa |
| --- | --- |
| Vào được | Không cần làm gì |
| Vào được, đã đổi sang … | Địa chỉ DNS trả về bị treo nên Ghostline dùng địa chỉ khác, cho tới khi ngắt kết nối |
| Không vào được | Bấm **Sửa** |
| Trang đang hỏng | Không máy chủ DNS nào đang dùng có địa chỉ vào được, hoặc máy chủ không trả lời; thử lại sau |
| Có thể bị chặn, chưa vượt được | Không địa chỉ hay chiến lược nào vào được. Chặn theo địa chỉ IP thì cần VPN |
| Có thể bị chặn, đang tắt vượt DPI | Bấm **Bật và sửa** |
| Bị danh sách của bạn chặn | Trang nằm trong Rules hoặc danh sách chặn của bạn |

Khi dùng tham số **Tự nhập**, Ghostline không thử chiến lược khác.

### 4.4. Nhật ký

Mở ở **Công cụ › Nhật ký** (tab đầu tiên).

![Nhật ký](screenshots/logs-vi.png)

Ghi lại các sự kiện: kết nối, đổi máy chủ, bật/tắt vượt DPI, lỗi.

- **Lọc:** Tất cả, Engine, DPI, Proxy, Rules, Hệ thống.
- **Tạm dừng / Tiếp tục:** dừng nhận dòng mới, kể cả truy vấn, để đọc. Khi không tạm dừng, danh sách tự cuộn theo dòng mới nhất.
- **Copy / Lưu file:** sao chép hoặc lưu thành `ghostline-log.txt` để gửi khi báo lỗi.
- **Copy và báo lỗi:** sao chép nhật ký rồi mở mẫu báo lỗi trên GitHub, đã điền sẵn phiên bản Ghostline, hệ điều hành và gói cài; bạn chỉ cần dán nhật ký vào ô *Nhật ký* và kể chuyện gì đã xảy ra. Nút **Báo lỗi** ở cuối trang Cài đặt mở cùng mẫu đó.
- **Hiện truy vấn:** xem từng truy vấn DNS theo thời gian thực. Chỉ giữ trong RAM, tối đa 500 dòng, **không bao giờ ghi xuống đĩa**.

### 4.5. Cài đặt

![Cài đặt](screenshots/settings-vi.png)

Công tắc và lựa chọn được lưu ngay, ô nhập được lưu khi bạn bấm ra ngoài; góc dưới bên phải hiện **Đã lưu** hoặc lý do lỗi.

| Mục | Ý nghĩa |
| --- | --- |
| Ngôn ngữ | 14 ngôn ngữ (Tiếng Việt, English, 简体中文, 繁體中文, Español, Deutsch, 日本語, 한국어, Français, Русский, Türkçe, Português (Brasil), Українська, العربية có hỗ trợ RTL); có thể đổi nhanh trên thanh tiêu đề |
| Khởi động cùng Windows / cùng hệ thống / khi đăng nhập | Windows: tự mở Ghostline khi đăng nhập, không hỏi UAC. Linux & macOS: tự kết nối lúc bật máy (khi bật *Tự kết nối khi mở*) và mở Ghostline ở khay / thanh menu khi đăng nhập |
| Tự kết nối khi mở | Bấm kết nối ngay khi app mở |
| Đóng cửa sổ thì thu xuống khay / ở lại thanh menu | Bấm ✕ thì ẩn xuống khay hoặc thanh menu thay vì thoát. Ghostline vẫn bảo vệ ở chế độ nền. Trên Linux không có khay (GNOME chưa cài extension), mở lại Ghostline từ menu ứng dụng để hiện cửa sổ; trên macOS, bấm icon trên Dock hoặc thanh menu |
| Phiên bản · Kiểm tra cập nhật | Xem phiên bản đang dùng và kiểm tra ngay có bản mới không |
| Cập nhật danh sách máy chủ | Tải danh sách máy chủ mới mỗi ngày (có kiểm tra chữ ký) |
| Báo có bản mới | Hiện thông báo khi có phiên bản mới. Ghostline **không bao giờ tự cập nhật khi chưa hỏi**: phải do bạn bấm (xem *Cập nhật* ở mục 2) |
| Nhận bản beta (thử nghiệm) | Báo cả bản thử nghiệm (ví dụ `v0.8.0-beta.1`): có tính năng mới sớm hơn nhưng chưa được thử kỹ. Mặc định tắt, và luôn bật khi đang dùng bản beta để bản beta được báo bản beta tiếp theo. Tắt đi thì thông báo bản beta biến mất |
| Card mạng | Windows: **Tự động** bảo vệ mọi card mạng đang dùng (khuyến nghị), **Chọn tay** chỉ bảo vệ các card bạn chọn. Linux hiện hệ thống DNS mà Ghostline điều khiển (NetworkManager, systemd-resolved hoặc `/etc/resolv.conf`). macOS hiện `networksetup` (các dịch vụ mạng đang bật) |
| Số máy chủ tối đa | Số máy chủ dùng song song (mặc định 5). Nhiều hơn thì ổn định hơn nhưng tốn băng thông hơn một chút |
| Bootstrap | DNS thường dùng để tìm địa chỉ của các máy chủ DoH lúc khởi động (mặc định `1.1.1.1:53`, `8.8.8.8:53`). Đây là lưu lượng DNS không mã hoá duy nhất, và chỉ dùng để tra tên máy chủ DoH |
| Tên miền thử máy chủ DNS | Chỉ dùng để chọn máy chủ DNS, không sửa trang bị lỗi (việc đó ở **Trang bạn muốn vào**). Các tên miền bộ quét máy chủ hỏi, mỗi dòng một tên (mặc định `www.google.com`); máy chủ phải trả lời đúng tất cả. Nên dùng 1–2 trang luôn mở được: mỗi tên miền thêm làm mọi lượt quét lâu hơn (tối đa 5). Tên miền mới được kiểm tra khi lưu: tên miền không có địa chỉ IPv4 (ví dụ `steam.com`; hãy dùng `store.steampowered.com`) sẽ bị từ chối. Nếu sau này một tên miền trượt ở hầu hết máy chủ, lượt quét bỏ qua nó và hiện cảnh báo nhờ bạn sửa. Áp dụng từ lần quét sau |
| Mất mạng? › ⚠ Khôi phục DNS ngay | Đưa DNS của máy về như trước khi kết nối. Dùng khi mất mạng sau khi Ghostline dừng đột ngột, hoặc khi nghi ngờ DNS bị sai |
| Chứng chỉ | Các chứng chỉ Ghostline đã cài và ngày hết hạn. **Gỡ tất cả chứng chỉ Ghostline** tắt luôn DNS server và Fake SNI |
| Sao lưu và chuyển máy | Xuất và nhập cài đặt, xem [phần 4.11](#411-sao-lưu-và-chuyển-máy) |
| Gỡ dịch vụ | macOS: gỡ LaunchDaemon chạy nền (`io.github.hashcott.ghostline`) sạch sẽ trước khi chuyển `Ghostline.app` vào Thùng rác |

### 4.6. Proxy

![Proxy](screenshots/proxy-vi.png)

<a href="videos/clips/proxy-vi.mp4"><img src="videos/clips/proxy-vi.webp" width="640" alt="Bật và chia sẻ proxy"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Từng bước: dùng proxy cho máy này và cho điện thoại**

1. Bật công tắc **Bật proxy**. Proxy chạy khi bạn đang kết nối.
2. Cho trình duyệt trên máy này: bật **Dùng cho máy này**.
3. Cho điện thoại: bật **Chia sẻ LAN**. Trên điện thoại vào *Wi-Fi › mạng này › Proxy › Thủ công* và nhập địa chỉ hiện ra, hoặc quét mã QR.
4. Trên Windows, nếu Ghostline báo mạng là *Public*, đổi sang *Private* trong Cài đặt Windows › Mạng.

Ghostline có thể chạy một proxy cục bộ trên một cổng (mặc định `8080`), hiểu được **HTTP, HTTPS (CONNECT) và SOCKS4/4a/5**. Proxy bật và tắt cùng nút **Connect**, và luôn phân giải tên miền qua DNS mã hoá của Ghostline nên không bao giờ rò DNS plain.

| Cài đặt | Ý nghĩa |
| --- | --- |
| bật proxy | Chạy proxy khi đã kết nối |
| dùng cho máy này | Đặt proxy hệ thống trỏ vào Ghostline (Windows; GNOME và KDE trên Linux, đặt trong phiên đăng nhập của bạn; macOS qua `networksetup`). Cài đặt cũ được lưu lại trước và trả về khi ngắt, khi app crash hay mất điện. Nếu app khác (VPN, proxy công ty) đã đặt proxy, Ghostline hỏi trước khi ghi đè, và không bao giờ giành lại khi app khác đổi nó sau đó |
| chia sẻ LAN | Cho điện thoại và thiết bị khác cùng Wi-Fi dùng proxy. Chỉ nhận địa chỉ mạng riêng. Trên Windows, luật tường lửa `Ghostline Proxy` chỉ áp dụng cho mạng *Private*; trên Linux, Ghostline mở cổng trong firewalld hoặc ufw và đóng lại khi ngắt kết nối; trên macOS, Ghostline cho phép app qua Application Firewall (`socketfilterfw`) nếu đang bật và dọn lại khi ngắt kết nối |
| cổng | 1024–65535 |

**Trên điện thoại:** bật *Chia sẻ LAN*, rồi trên điện thoại vào Wi-Fi → mạng này → Proxy → Thủ công, nhập địa chỉ hiện trên trang (hoặc quét mã QR). Trên Windows, nếu trang báo mạng đang là *Public*, đổi sang *Private* trong Cài đặt Windows → Mạng.

**Fragment web** cắt nhỏ ClientHello của TLS để DPI không đọc được tên trang:

- **Tự động** (mặc định, chỉ cắt gói khi kết nối bị can thiệp): kết nối bình thường; nếu bị reset hoặc treo trước khi server trả lời thì thử lại một lần có fragment và ghi nhớ trang đó cho mạng này (7 ngày). Lần đầu vào một trang bị ảnh hưởng có thể chậm thêm tối đa 3 giây.
- **Luôn bật** / **Tắt**.
- **Tinh chỉnh › Kiểu cắt:** TCP (cắt quanh SNI), TLS record (cắt thành nhiều bản ghi TLS), hoặc kết hợp (mặc định).
- Mở **Domain đã ghi nhớ (mạng này)** để xem những gì đã học được ở mạng này; xoá mục nào nếu trang đó đã vào được mà không cần giúp.

Nếu thống kê có kết nối *bị chặn dù đã fragment*, mạng đó cần bật vượt DPI.

**Upstream proxy** (SOCKS5 hoặc HTTP, có thể kèm user/mật khẩu) cho phép rules đẩy một số trang qua proxy khác, ví dụ Tor. Mật khẩu được mã hoá (DPAPI trên Windows; trên Linux và macOS bằng khoá chỉ root đọc được). Bấm **+ Thêm** để thêm, **Kiểm tra** để thử.

### 4.7. Rules và danh sách

![Rules và danh sách](screenshots/rules-vi.png)

<a href="videos/clips/rules-vi.mp4"><img src="videos/clips/rules-vi.webp" width="640" alt="Thêm rule và thử tên miền"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Từng bước: chặn một tên miền**

1. Ở **Rules**, trong khung **Rule của bạn**, gõ mẫu như `ads.example.com` vào ô mẫu.
2. Chọn hành động **Chặn**, rồi bấm **+ Thêm rule**.
3. Gõ tên miền vào ô **Thử tên miền** và bấm **Thử**: Ghostline cho biết rule hay danh sách nào quyết định.
4. Muốn xoá rule, bấm **✕** của nó rồi xác nhận.

Rules quyết định cách xử lý một tên miền, cho cả DNS lẫn proxy. Rule đầu tiên khớp được dùng, đổi thứ tự bằng **▲ ▼**; nếu không rule nào khớp thì xét các danh sách theo thứ tự.

| Mẫu | Khớp với |
| --- | --- |
| `example.com` | example.com và mọi subdomain |
| `=example.com` | chỉ example.com |
| `*.example.com` | chỉ các subdomain |
| `~ads` | mọi tên có chứa "ads" |
| `/^ad[0-9]+\./` | biểu thức chính quy (RE2) |
| `10.0.0.0/8` | dải IP (chỉ áp dụng ở proxy) |

| Hành động | Tác dụng |
| --- | --- |
| `block` | DNS trả 0.0.0.0 (hoặc NXDOMAIN, xem *Chặn ở DNS trả về*); proxy từ chối |
| `allow` | đi thẳng và bỏ qua các danh sách, dùng để chữa chặn nhầm |
| `ip=1.2.3.4` | DNS giả (lặp lại cho IPv6) |
| `fragment=auto\|on\|off` | ghi đè fragment web cho trang này |
| `upstream=<id>` | đi qua upstream proxy |

Sửa rules ở tab **Bảng** hoặc chuyển sang **Text** (mỗi dòng một rule, `#` là chú thích, `#!` là rule đang tắt). Không có gì được lưu cho tới khi mọi dòng hợp lệ; dòng sai được đánh dấu kèm số dòng. Rời tab Text khi chưa lưu, app hỏi lại trước khi bỏ thay đổi.

**Chặn ở DNS trả về** ở cuối trang chọn câu trả lời cho tên miền bị chặn: `0.0.0.0` hoặc `NXDOMAIN`, áp dụng từ lần kết nối sau.

**Danh sách:** dán link GitHub bất kỳ dạng nào (blob, raw, gist, jsDelivr) hoặc đường dẫn file trên máy, chọn hành động, rồi bấm **+ Thêm danh sách**. Ghostline tự nhận diện định dạng (hosts, domain, AdBlock/AdGuard, dnsmasq, Unbound, RPZ, Clash/Surge, v2ray domain-list-community, sing-box JSON, CIDR), cho biết đọc được bao nhiêu mục và bỏ qua dòng nào, và tự cập nhật mỗi 24 giờ (hoặc bấm **Cập nhật tất cả**). **Thêm nhanh** gợi ý các danh sách phổ biến kèm license và repo gốc. Nếu không kết nối được GitHub, Ghostline tự chuyển sang jsDelivr.

**Thử tên miền** cho biết rule hay danh sách nào quyết định một tên, ví dụ *Chặn — danh sách HaGeZi Light, dòng 120*.

### 4.8. DNS server

> Có trên Windows và Linux (chưa có ở bản v1 trên macOS).

![DNS server](screenshots/dnsserver-vi.png)

<a href="videos/clips/dnsserver-vi.mp4"><img src="videos/clips/dnsserver-vi.webp" width="640" alt="Chia sẻ DNS server và mở trang cài đặt cho điện thoại"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

Chia sẻ DNS mã hoá của Ghostline cho trình duyệt trên máy này và cho thiết bị khác trong mạng nhà. DNS server chạy khi bạn đang kết nối.

- **Bật DoH cục bộ:** trình duyệt trên máy này có thể dùng `https://127.0.0.1/dns-query` làm DNS an toàn tuỳ chỉnh.
- **Chia sẻ cho LAN:** trả lời thêm DNS cổng 53 và DoH trên IP LAN của máy. Chỉ thiết bị trong mạng nội bộ dùng được; truy vấn từ nơi khác bị từ chối. Trên Windows, mạng phải là **Private**; trên Linux, Ghostline mở cổng trong firewalld hoặc ufw.
- **Cổng DoH:** mặc định 443; đổi nếu chương trình khác đang dùng cổng này.

**Dùng cho thiết bị khác** (DNS cổng 53 không cần chứng chỉ):

| Thiết bị | Cách làm |
| --- | --- |
| Router, TV, máy chơi game | đặt DNS là IP của máy tính |
| Android | tắt *DNS riêng tư*, rồi đặt DNS tĩnh cho Wi-Fi nhà |
| Steam Deck | đặt DNS thủ công cho riêng Wi-Fi nhà (không đặt cho mọi mạng) |
| iPhone / iPad | *Cài đặt › Wi-Fi › (i) › Định cấu hình DNS › Thủ công* với IP máy tính — hoặc cài profile DoH bên dưới |

**Từng bước: profile DoH cho iPhone**

1. Bấm **Kết nối**, rồi ở **DNS server** bật hai công tắc **Bật DoH cục bộ** và **Chia sẻ cho LAN** (trên Windows, mạng phải là *Private*).
2. Chọn hoặc nhập **Tên Wi-Fi nhà**, đúng như trên điện thoại. Ghostline liệt kê các Wi-Fi máy biết; máy cắm dây có thể không có, và điện thoại cũng nhập được trên trang. Bấm **Lưu**.
3. Trong khung **Cài cho điện thoại**, bấm **Mở trang cài đặt cho điện thoại** và quét mã QR bằng iPhone. Trang mở trong 10 phút.
4. Trên điện thoại, so vân tay với vân tay trong Ghostline (mở **Chứng chỉ LAN (CA)** ở cuối trang), bấm **Tải profile** rồi cài trong *Cài đặt › Đã tải về hồ sơ*.
5. **Bắt buộc:** mở *Cài đặt › Cài đặt chung › Giới thiệu › Cài đặt tin cậy chứng chỉ* và bật **Ghostline LAN CA** (Tin cậy hoàn toàn). Thiếu bước này, iPhone mất mạng ở Wi-Fi nhà.
6. Kiểm tra *Cài đặt › Cài đặt chung › VPN và quản lý thiết bị › DNS* đang chọn **Ghostline DNS**.

DNS mã hoá chỉ dùng khi ở Wi-Fi nhà; khi dùng 4G/5G hay mạng khác, iPhone dùng DNS như bình thường. **Lưu file cài đặt…** ghi chứng chỉ và profile ra đĩa thay vì mở trang.

<p align="center"><img src="screenshots/setuppage-vi.png" width="300" alt="Trang cài đặt trên điện thoại"></p>

**Khi máy tính tắt hoặc ngắt kết nối,** mọi thiết bị dùng DNS của máy sẽ mất mạng ở mạng nhà. iOS không tự chuyển sang DNS khác. Để iPhone có mạng lại, mở *Cài đặt › Cài đặt chung › VPN và quản lý thiết bị › DNS* và chọn **Tự động** (hoặc xoá profile). Nếu máy tính hay tắt, hãy dùng cách đặt DNS thủ công ở trên thay cho profile: không cần chứng chỉ và đổi lại rất nhanh. Khi có thiết bị trong mạng dùng DNS server trong 10 phút gần nhất, nút **Ngắt kết nối** (trong app và trên khay) sẽ hỏi lại trước; tắt máy và **Thoát** thì không hỏi.

**Chứng chỉ LAN (CA):** chứng chỉ mà thiết bị khác tin. Nó chỉ ký được cho IP nội bộ và `*.ghostline.lan`, nên không thể dùng để giả mạo trang web. **Tạo lại CA LAN** sinh CA mới (thiết bị phải cài lại); **Gỡ CA LAN** xoá CA và tắt DNS server.

### 4.9. Fake SNI

> Có trên Windows và Linux (chưa có ở bản v1 trên macOS).

![Fake SNI](screenshots/fakesni-vi.png)

<a href="videos/clips/fakesni-vi.mp4"><img src="videos/clips/fakesni-vi.webp" width="640" alt="Bật Fake SNI"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

**Từng bước: bật Fake SNI**

1. Bấm **Kết nối**. Ở **Proxy**, bật **Bật proxy** và **Dùng cho máy này**.
2. Mở **Proxy › Fake SNI**, đọc và cuộn cảnh báo tới cuối, tích **Tôi đã hiểu**, rồi bấm **Tiếp tục**.
3. Bật công tắc **Bật Fake SNI**, rồi bật một **Nhóm preset** hoặc viết rule `sni=` ở trang **Rules**.
4. Mở trang đó trong trình duyệt. Bộ đếm cho biết số kết nối đã giải mã hoặc phải quay về fragment.
5. Xong thì bấm **Tắt Fake SNI** trên dải tím.

Tính năng nâng cao cho trang nằm sau CDN cho phép *domain fronting*. Proxy giải mã HTTPS của trình duyệt cho những tên miền bạn chọn và kết nối tới máy chủ bằng một tên khác được phép, nên nhà mạng thấy tên đó thay vì trang thật.

- Lần đầu phải đọc hết cảnh báo và xác nhận.
- Cần bật **Proxy** và **Dùng cho máy này** (chỉ áp dụng cho trình duyệt trên máy này).
- Bật một **Nhóm preset** hoặc viết rule như `app.example sni=front.example connect=front.example` (tên miền bình phong phải cùng CDN). `sni=none` không gửi tên nào. `connect=` chọn host để lấy địa chỉ kết nối.
- Khi đang chạy, mọi trang có banner tím cho biết đang giải mã bao nhiêu tên miền. **Tắt Fake SNI** dừng ngay.
- Nếu máy chủ từ chối tên giả, Ghostline tự quay về fragment; bộ đếm trên trang cho thấy điều này.
- Chứng chỉ được cài (vào kho chứng chỉ của Windows; trên Linux vào kho tin cậy của hệ thống, và cho Firefox, Chrome khi chúng dùng kho riêng) chỉ tồn tại khi đang kết nối, chỉ ký được cho các tên miền trong rule, và bị gỡ khi ngắt kết nối, khi app bị tắt đột ngột (watchdog gỡ) và khi gỡ cài đặt.
- Không dùng cho ngân hàng hay tài khoản quan trọng; app ghim chứng chỉ sẽ lỗi với các tên miền này. Firefox có thể cần bật `security.enterprise_roots.enabled` trong `about:config`.

Danh sách từ nguồn khác chỉ được dùng rule `sni=` sau khi bạn bật **Tin cho Fake SNI**; preset của Ghostline có chữ ký.


### 4.10. Công cụ

Trang công cụ gồm nhật ký (tab đầu tiên, [phần 4.4](#44-nhật-ký)) và bốn công cụ chẩn đoán.

<a href="videos/clips/tools-vi.mp4"><img src="videos/clips/tools-vi.webp" width="640" alt="Lookup, Scanner, IP Cloudflare và Stamp"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

| Lookup | IP Cloudflare |
| --- | --- |
| ![Lookup](screenshots/lookup-vi.png) | ![IP Cloudflare](screenshots/cfscan-vi.png) |
| **Scanner** | **Stamp** |
| ![Scanner](screenshots/scanner-vi.png) | ![Stamp](screenshots/stamp-vi.png) |

**Lookup** tra một tên miền qua nhiều nguồn cùng lúc và cho biết các câu trả lời có khớp nhau không.

1. Gõ tên miền (dán link từ trình duyệt cũng được) và chọn loại bản ghi. Với **PTR**, gõ một IP.
2. Tích các nguồn. Mặc định có Ghostline (khi đã kết nối) và các server nhanh nhất từ lần quét gần nhất.
3. Bấm **Tra**. Thẻ ở trên cho biết:
   - **Bị đầu độc DNS:** một nguồn trả về IP nội bộ, hoặc báo tên miền không tồn tại trong khi nguồn khác tìm thấy. Đó là cách nhà mạng chặn bằng DNS.
   - **Kết quả khác nhau:** địa chỉ khác nhau. CDN trả IP theo vị trí, nên chỉ vậy thì chưa chắc là bị chặn.
   - **Kết quả khớp nhau:** cùng địa chỉ, hoặc cùng một CDN.
4. **Chi tiết** hiện từng câu trả lời như `dig` in ra, có TTL và các cờ.

Nguồn **DNS nhà mạng** là chỗ duy nhất Ghostline gửi truy vấn không mã hoá: nhà mạng thấy tên miền bạn tra. Ghostline không bao giờ tích sẵn nguồn này; chỉ tích khi cần so sánh. Khi máy nhận DNS từ router, Ghostline đưa ra địa chỉ của router.

**Scanner** chấm nhiều server cùng lúc: độ trễ qua nhiều lượt (trung vị, p90, jitter), tỉ lệ mất gói, server có kiểm tra DNSSEC không, có lọc quảng cáo không, và có trả địa chỉ giả cho các trang mẫu ở trang **Vượt DPI** không. Quét danh sách server có lọc, hoặc dán danh sách địa chỉ. Mặc định một lượt quét tối đa 500 server (chỉnh 50–2000 trong **Tuỳ chọn**); bộ lọc khớp nhiều hơn thì quét các server hữu ích nhất trước: đã ghim, chạy tốt lần trước, rồi server có sẵn. Quét càng nhiều càng lâu: 2000 server mất khoảng 6–8 phút. Từ kết quả có thể ghim server, chỉ dùng một server, thêm server vừa dán vào danh sách, hoặc xuất CSV mở được bằng Excel.

**IP Cloudflare** tìm các địa chỉ Cloudflare còn dùng được và nhanh trên mạng của bạn.

1. Bấm **Quét**. Ghostline thử một địa chỉ trong mỗi khối mạng của Cloudflare, chỉ qua cổng 443, tối đa 200 kết nối mới mỗi giây, đi thẳng ra mạng (không qua proxy của Ghostline). Đủ 50 địa chỉ dùng được thì dừng.
2. 10 địa chỉ nhanh nhất được đo thêm tốc độ tải.
3. Chọn vài địa chỉ rồi **Sao chép**, hoặc **Tạo rule**: gõ các domain (ví dụ `example.com` và `*.example.com`), Ghostline thêm rule `ip=` vào trang **Rules**.

Rule `ip=` chỉ có tác dụng với ứng dụng dùng DNS hoặc proxy của Ghostline, và chỉ đúng với domain thật sự nằm sau Cloudflare. Kết quả được lưu theo từng mạng; **Kiểm tra lại** thử lại các địa chỉ đang chọn. Địa chỉ dùng được hôm nay có thể không dùng được ngày mai: quét lại khi trang không vào được nữa.

**Stamp** đọc và tạo stamp `sdns://`. Dán stamp để xem bên trong có gì, hoặc điền biểu mẫu (hay **Điền từ URL**) để tạo stamp, rồi **Thêm vào danh sách server**. Stamp relay và ODoH đọc được nhưng Ghostline không dùng.

### 4.11. Sao lưu và chuyển máy

Trong **Cài đặt › Sao lưu và chuyển máy**:

<a href="videos/clips/backup-vi.mp4"><img src="videos/clips/backup-vi.webp" width="640" alt="Tên miền thử và xuất cài đặt"></a>

*Ảnh động được tua nhanh, không có tiếng; bấm vào để xem video có lồng tiếng.*

- **Xuất cài đặt…** lưu một file `.ghostline.json`. Chọn phần cần xuất: cài đặt, rule và danh sách, server tự thêm, danh sách đen vượt DPI, danh sách tự học của zapret2. File không bao giờ chứa tên Wi-Fi nhà, card mạng, mật khẩu proxy, nhật ký hay chứng chỉ. Danh sách trỏ tới một file trên máy này không được xuất.
- **Nhập cài đặt…** chỉ dùng được khi đã ngắt kết nối. Ghostline cho xem trước những gì sẽ thay đổi, và hỏi riêng trước khi nhập rule chuyển hướng lưu lượng đã giải mã (`sni=`, `connect=`). Khi nhập, Fake SNI, DNS server, chia sẻ trong LAN và khởi động cùng Windows (cùng hệ thống) luôn bị tắt, và danh sách từ nguồn khác không còn được tin cho Fake SNI: bật lại trên máy này nếu cần. Mật khẩu proxy phải nhập lại.
- Nếu ghi lỗi giữa chừng, mọi file được trả về như cũ. File bị thay khi nhập được giữ lại bên cạnh với tên `*.bak-import`.

`Ghostline.exe --export <file>` ghi cùng bản sao lưu đó từ dòng lệnh, để gửi cho người đang giúp bạn. Chạy trong Command Prompt hoặc PowerShell để thấy kết quả; giống như khi mở Ghostline, Windows sẽ hỏi quyền quản trị. Trên Linux: `sudo /usr/lib/ghostline/ghostlined --export <file>` (dùng `/var/lib/ghostline/bin/ghostlined` nếu dịch vụ được cài từ AppImage hoặc tar.gz). Trên macOS: `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --export <file>`.

## 5. Icon ở khay hệ thống

Ghostline có icon hình vòng tròn ở khay (trên Windows ở góc dưới bên phải, cạnh đồng hồ; trên Linux ở khay của thanh panel: KDE có sẵn, GNOME cần extension cho khay; trên macOS ở thanh menu góc trên bên phải dạng icon template). Màu icon cho biết trạng thái. **Bấm chuột phải** (hoặc bấm trực tiếp trên macOS) để mở menu:

- **Kết nối / Ngắt kết nối** (hỏi lại khi có thiết bị trong mạng đang dùng DNS của máy)
- **Vượt DPI:** bật/tắt vượt DPI nhanh (Windows, Linux và macOS)
- **Proxy: bật/tắt:** bật hoặc tắt proxy cục bộ
- **Mở Ghostline:** hiện lại cửa sổ (trên macOS, bấm icon trên Dock cũng mở lại cửa sổ)
- **Thoát:** trên Windows, ngắt kết nối, trả DNS về như cũ, rồi tắt app. Trên Linux và macOS chỉ đóng cửa sổ: dịch vụ nền vẫn bảo vệ cho tới khi bạn bấm **Ngắt kết nối**

## 6. Khi một trang web vẫn không vào được

> ⚖️ Bạn tự chịu trách nhiệm tuân thủ pháp luật và điều khoản của nhà mạng. Không dùng các tính năng này để truy cập nội dung bị cấm theo quy định của pháp luật. Xem [Tuyên bố miễn trừ trách nhiệm](../README.vi.md#tuyên-bố-miễn-trừ-trách-nhiệm).

Mục này dành cho các trang hợp pháp mà nhà mạng can thiệp làm hỏng kết nối mã hoá (bị reset, treo, ✕ TLS). Làm lần lượt, dừng lại khi trang đã mở được:

1. **Kết nối Ghostline.** Nhiều khi chỉ là kết quả DNS bị giả mạo, nên kết nối là đủ.
2. **Xoá cache trình duyệt** hoặc mở thử bằng cửa sổ ẩn danh (trình duyệt có thể còn nhớ kết quả DNS cũ).
3. Vào **Vượt DPI** và bật lên (trên Windows và Linux chọn engine **zapret2** với preset **Nhẹ**; trên macOS chọn **Nhóm trang** tương ứng hoặc thêm trang vào danh sách đen với preset **Nhẹ**).
4. Bấm **Tự dò** để Ghostline tự tìm preset phù hợp. Nếu chỉ một trang bị lỗi, hãy thêm trang đó vào **Trang bạn muốn vào**: Ghostline thử cả các địa chỉ khác của trang.
5. Vẫn lỗi: thử preset mạnh hơn (trên Windows với GoodbyeDPI, thử **Mode 1–6**). Trên macOS, nếu Tự dò không tìm được preset nào, có thể trang bị chặn theo địa chỉ IP (cần dùng VPN) hoặc trình duyệt đang đi vòng qua DNS hệ thống.
6. Trên Windows và Linux, nếu chỉ vài trang bị ảnh hưởng, chuyển **Phạm vi** sang **Danh sách đen** và thêm các trang đó, để vượt DPI không ảnh hưởng tới phần còn lại.

> **Lưu ý về trình duyệt và macOS:** Chrome, Edge và Firefox có tuỳ chọn *Secure DNS / DNS over HTTPS* riêng, còn macOS có **iCloud Private Relay** và profile DNS mã hoá. Nếu bật, chúng sẽ đi vòng qua DNS và định tuyến TUN chọn lọc của Ghostline. Hãy tắt chúng, hoặc đặt trình duyệt dùng DNS của hệ thống.

## 7. Xử lý sự cố

| Thông báo | Nguyên nhân và cách xử lý |
| --- | --- |
| **Ghostline cần quyền quản trị (admin) để đổi DNS** | Windows: bạn đã mở app không có quyền admin. Đóng lại, chuột phải → **Run as administrator** |
| **Có vẻ … đang chặn DNS của máy nên Ghostline không nhận được truy vấn** | Một phần mềm chặn quảng cáo, diệt virus hoặc VPN lấy truy vấn DNS trước khi tới Ghostline (AdGuard, Avast, AVG, YogaDNS, Portmaster…). Thông báo nêu tên chương trình và cách tắt; hãy tắt lọc DNS trong chương trình đó (hoặc thoát nó) rồi thử lại |
| **Cổng 53 đang bị … chiếm** | Một chương trình khác đang chạy DNS trên 127.0.0.1 (thường là WSL, Hyper-V hoặc một phần mềm DNS khác; Mobile Hotspot không còn gây lỗi này). Tắt chương trình đó, hoặc dùng nút **Tạm dừng dịch vụ …** mà Ghostline đưa ra. Ghostline luôn hỏi trước khi dừng dịch vụ nào |
| **Không tìm được máy chủ hoạt động** | Mạng đang mất kết nối, hoặc nhà mạng chặn cả DNS mã hoá. Kiểm tra mạng, rồi thử bật **Fragment DNS** |
| **Truy vấn DNS không đi qua Ghostline** | Có VPN hoặc phần mềm khác đang chiếm DNS. Nếu dưới lỗi có dòng **card mạng có DNS riêng**, đó là card mạng Windows vẫn hỏi DNS qua đường khác (VPN, PPPoE, USB 4G...): tắt nó hoặc chọn nó trong Cài đặt → card mạng, rồi kết nối lại. Dùng Tailscale thì xem *Bật Tailscale thì Ghostline không kết nối được?* ở mục 9 |
| **Không đặt được DNS cho …** | Card mạng đó không cho đổi DNS (thường là card ảo của VPN/máy ảo). Vào **Cài đặt → Card mạng → Chọn tay** và bỏ card đó ra |
| **Không trả được DNS về như cũ cho …** | Bấm **⚠ Khôi phục DNS ngay** trong **Cài đặt**. Thông báo này sẽ còn hiện cho tới khi khôi phục thành công |
| **GoodbyeDPI không chạy được** | Thử preset khác. Xem thêm chi tiết trong ngoặc của thông báo |
| **Một chương trình khác đang dùng driver WinDivert** | Windows: GoodbyeDPI hoặc zapret chạy ngoài Ghostline đang giữ driver. Tắt nó (`goodbyedpi.exe`, `winws.exe`, `winws2.exe`) rồi thử lại |
| **GoodbyeDPI bị phần mềm diệt virus chặn** | Thêm thư mục Ghostline vào danh sách loại trừ của antivirus |
| **File GoodbyeDPI đã bị thay đổi** | File GoodbyeDPI không còn khớp mã băm gốc (có thể bị antivirus sửa hoặc bị can thiệp). Cài lại Ghostline |
| **Không tìm được cấu hình vượt DPI phù hợp** | Tự dò không tìm được preset mở được nhiều trang hơn. Thử Mode 1–6 hoặc tham số tự nhập |
| **Cần kết nối trước khi tự dò vượt DPI** | Bấm Kết nối rồi tự dò lại |
| **Dịch vụ nền của Ghostline chưa chạy** | Linux: bấm **Khởi động dịch vụ** (hoặc **Cài dịch vụ**) trong cửa sổ, hoặc chạy `sudo systemctl enable --now ghostline`. macOS: bấm **Cài dịch vụ** hoặc **Khởi động dịch vụ** trong cửa sổ, hoặc chạy `sudo launchctl bootstrap system /Library/LaunchDaemons/io.github.hashcott.ghostline.plist` |
| **DNS đang do VPN quản lý** | macOS (`VPN_OWNS_DNS`): một VPN đang nắm DNS của hệ thống (lúc Kết nối hoặc giữa phiên). Tắt VPN hoặc tắt DNS của VPN, rồi kết nối lại |
| **VPN đang giữ đường mặc định nên vượt DPI tạm nghỉ** | macOS (`DPI_VPN_ACTIVE`): một VPN toàn tuyến (full-tunnel) đang giữ đường mặc định, nên vượt DPI qua TUN chọn lọc tự tạm nghỉ trong khi DNS mã hoá vẫn chạy. Tắt VPN (hoặc dùng VPN chia tách tuyến không bật exit node) để tiếp tục vượt DPI |
| **Không đặt được route cho vượt DPI; DNS mã hoá vẫn đang chạy** | macOS (`DPI_ROUTE_FAILED`): không cấu hình được `utunN` hoặc route host; DNS mã hoá vẫn chạy bình thường. Bấm **Thử lại vượt DPI** hoặc xem nhật ký |
| **Vượt DPI đã dừng sau nhiều lần lỗi và bị tắt cho phiên này** | macOS (`DPI_ENGINE_CRASHED`): SpoofDPI thoát bất thường liên tiếp (quá 3 lần trong 10 phút) nên tạm tắt cho phiên này. Bấm **Thử lại vượt DPI** hoặc xem nhật ký |
| **Không đặt / khôi phục được proxy hệ thống của macOS** | macOS: mở **Cài đặt hệ thống → Mạng → Proxy** và tắt proxy thủ công |
| **macOS chặn mở Ghostline.app** | Bản phát hành hiện còn ký ad-hoc. Nếu tải DMG qua trình duyệt, mở **Cài đặt hệ thống → Quyền riêng tư & Bảo mật → Vẫn mở**, hoặc cài bằng lệnh `curl ... \| sh` |
| **Tài khoản của bạn không có quyền điều khiển Ghostline** | Linux: chạy `sudo usermod -aG ghostline $USER`, rồi đăng xuất và đăng nhập lại |
| **Kernel Linux này không chuyển được gói tin cho engine DPI** | Linux: kernel thiếu `nfnetlink_queue` / `nft_queue`. Từ 0.6.1 dịch vụ tự nạp chúng; với bản cũ hơn, chạy `sudo modprobe -a nfnetlink_queue nft_queue` hoặc cập nhật. Không có chúng thì fragment của proxy vẫn giúp được |
| **Chrome và Chromium chưa tin chứng chỉ Fake SNI** | Linux (Ubuntu, Debian): cài `libnss3-tools`, rồi tắt và bật lại Fake SNI |
| **Ghostline không đổi được cài đặt proxy của desktop này** | Linux: chỉ GNOME và KDE được đặt tự động. Tự đặt proxy HTTP theo địa chỉ ở trang Proxy |

**Mất mạng sau khi dùng Ghostline?** Gần như không thể xảy ra vì có nhiều lớp khôi phục. Trên Windows, kể cả khi antivirus kill Ghostline và xoá `ghostline.exe`, tác vụ `Ghostline Network Guard` vẫn tự trả DNS về như cũ trong khoảng 1 phút, và chạy lại khi khởi động máy. Trên Linux, systemd trả DNS về mỗi khi dịch vụ dừng hoặc bị crash, và dịch vụ khôi phục lúc khởi động máy. Nếu vẫn gặp trên Windows:

1. Mở Ghostline → **Cài đặt → Mất mạng? → ⚠ Khôi phục DNS ngay**.
2. Hoặc mở PowerShell bằng quyền admin và chạy:
   ```powershell
   & "C:\Program Files\Ghostline\Ghostline\ghostline.exe" --restore
   ```
   (với bản portable, thay bằng đường dẫn tới `ghostline.exe` của bạn).
3. Cách cuối cùng: vào **Settings → Network & internet → card mạng → DNS server assignment → Edit → Automatic (DHCP)**.

Trên Linux: mở Ghostline → **Cài đặt → Mất mạng? → ⚠ Khôi phục DNS ngay**, hoặc chạy `sudo systemctl stop ghostline` (dừng dịch vụ là DNS được trả về), rồi `sudo systemctl start ghostline`.

Trên macOS: mở Ghostline → **Cài đặt → Mất mạng? → ⚠ Khôi phục DNS ngay**, hoặc chạy `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --restore` trong Terminal. Cách cuối cùng: **Cài đặt hệ thống → Mạng → dịch vụ mạng của bạn → Chi tiết → DNS**, hoặc `sudo networksetup -setdnsservers "Wi-Fi" Empty`.

**Báo lỗi:** vào **Công cụ → Nhật ký → Lưu file**, rồi mở issue tại [GitHub](https://github.com/hashcott/ghostline/issues) kèm file đó. Nhật ký không chứa tên các trang bạn đã truy cập.

**Gỡ chứng chỉ Ghostline bằng tay:** trong app, vào **Cài đặt → Chứng chỉ → Gỡ tất cả chứng chỉ Ghostline**. Không có app thì trên Windows chạy `certlm.msc`, mở *Trusted Root Certification Authorities → Certificates* và xoá các mục bắt đầu bằng `Ghostline`. Trên Linux, `sudo /usr/lib/ghostline/ghostlined --remove-certs` gỡ chúng khỏi kho tin cậy của hệ thống và các trình duyệt (gỡ cài đặt cũng làm việc này).

## 8. Gỡ cài đặt

- **Bản cài đặt:** Settings → Apps → Ghostline → Uninstall. Trình gỡ cài đặt tự trả DNS về như cũ, xoá các tác vụ khởi động, driver WinDivert và mọi chứng chỉ Ghostline.
- **Bản portable:** trong app bấm **Ngắt kết nối**, tắt **Khởi động cùng Windows**, thoát từ khay, rồi xoá thư mục.
- **Linux:** `sudo apt remove ghostline` (`apt purge` xoá luôn cài đặt), `sudo dnf remove ghostline`, `sudo pacman -R ghostline-bin`; tar.gz, hoặc cài bằng lệnh trên Arch: `sudo /usr/local/lib/ghostline/uninstall.sh [--purge]` (bản 0.8.1 trở về trước: `sudo ./uninstall.sh [--purge]` trong thư mục `tar.gz` đã giải nén); AppImage: `sudo /var/lib/ghostline/bin/ghostlined --uninstall-system [--purge]`, rồi xoá file AppImage. DNS, proxy hệ thống, chứng chỉ (cả trong profile Firefox), luật firewall và bảng nftables được trả lại trước. rpm và Arch giữ lại `/var/lib/ghostline` và `/var/log/ghostline`; xoá hai thư mục này để gỡ sạch.
- **macOS:** **kéo `Ghostline.app` vào Thùng rác KHÔNG gỡ bỏ LaunchDaemon chạy nền.** Trước tiên mở Ghostline → **Cài đặt → Gỡ dịch vụ**, hoặc chạy trong Terminal:
  ```bash
  sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge
  ```
  Sau đó mới chuyển `/Applications/Ghostline.app` vào Thùng rác. (`--uninstall-system` trả lại DNS, proxy hệ thống và luật Application Firewall trước và giữ lại cài đặt; `--purge` xoá luôn `/Library/Application Support/Ghostline`, `/Library/Logs/Ghostline` và `/var/run/ghostline`.)

## 9. Câu hỏi thường gặp

**Ghostline có phải VPN không?**
Không. Ghostline chỉ mã hoá **DNS** (câu hỏi "trang này ở đâu?"), không đổi địa chỉ IP của bạn và không mã hoá nội dung bạn truy cập. Nếu bạn cần ẩn IP, hãy dùng VPN; lưu ý VPN và Ghostline thường không chạy cùng lúc được.

**Ghostline có làm chậm mạng không?**
Thường là không. Ghostline gửi truy vấn tới nhiều máy chủ cùng lúc, lấy câu trả lời nhanh nhất, và có bộ nhớ đệm. GoodbyeDPI ở preset cao có thể làm vài trang chậm hơn một chút.

**Ghostline có thu thập dữ liệu của tôi không?**
Không. Không telemetry, không tài khoản, không ghi tên trang bạn truy cập xuống đĩa. Mã nguồn mở, bạn có thể tự kiểm tra.

**Tắt máy khi đang kết nối thì sao?**
Không sao. Trên Windows, Ghostline trả DNS về trước khi Windows tắt; nếu máy mất điện đột ngột, lần đăng nhập sau tác vụ *Ghostline Recovery* sẽ tự khôi phục DNS, kể cả khi bạn không mở Ghostline. Trên Linux và macOS, dịch vụ nền trả DNS về khi dừng lúc tắt máy, và khôi phục lại lúc khởi động nếu máy mất điện (rồi tự kết nối nếu bật *Khởi động cùng hệ thống* / *Khởi động khi đăng nhập*).

**Dùng chung với Mobile Hotspot được không?** (Windows)
Được. Mobile Hotspot nghe cổng 53 trên mọi địa chỉ, nhưng Windows vẫn cho Ghostline dùng 127.0.0.1:53, nên bạn kết nối được ngay cả khi đang bật hotspot.

**Cập nhật lên bản mới có phải gỡ ra cài lại không?**
Không. Khi có bản mới, Ghostline hiện nút **Cập nhật lên vX**. Với bản cài đặt trên Windows, bấm nút là app tự tải, kiểm tra chữ ký, cài và mở lại, cài đặt giữ nguyên. Bản portable, Linux và macOS thì cài bản mới đè lên bản cũ (xem *Cập nhật* ở mục 2).

**Trên macOS có thể gỡ Ghostline bằng cách kéo vào Thùng rác không?** (macOS)
Không. Kéo `Ghostline.app` vào Thùng rác vẫn để lại LaunchDaemon chạy nền (`io.github.hashcott.ghostline`). Trước tiên hãy bấm **Cài đặt → Gỡ dịch vụ** hoặc chạy `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge`, rồi mới kéo `Ghostline.app` vào Thùng rác.

**Bản beta là gì, có nên dùng không?**
Bản beta có tính năng mới sớm hơn nhưng chưa được thử kỹ bằng bản chính thức. Mặc định Ghostline chỉ báo bản chính thức; muốn dùng thử thì bật **Nhận bản beta (thử nghiệm)** trong Cài đặt. Khi có bản chính thức mới hơn, bản beta cũng được báo cập nhật lên đó.

**Windows Defender hoặc phần mềm diệt virus báo Ghostline có virus?** (Windows)
Đây là báo nhầm. Để chống can thiệp DPI, Ghostline đi kèm zapret2 và GoodbyeDPI, hai công cụ dùng driver **WinDivert** để đọc và sửa gói tin mạng. Antivirus hay nghi ngờ loại công cụ này và có thể báo nhầm thành trojan, ví dụ `Trojan:Win32/Bearfoos.A!ml` hoặc `Trojan:Win32/Suschil!rfn`. Bản phát hành cũng chưa được ký số nên SmartScreen hiện cảnh báo. Toàn bộ mã nguồn của Ghostline mở trên GitHub, và mỗi bản phát hành được build tự động bằng GitHub Actions từ mã nguồn đó.

Nên làm:

1. Chỉ tải Ghostline từ [trang tải](https://hashcott.github.io/ghostline/) hoặc trang [Releases](https://github.com/hashcott/ghostline/releases), rồi so mã SHA-256 với file `SHA256SUMS` (xem *Kiểm tra file* ở mục 2). Đừng dùng bản tải từ nơi khác.
2. Thêm thư mục Ghostline vào danh sách loại trừ của Defender: *Windows Security → Virus & threat protection → Manage settings → Exclusions → Add or remove exclusions → Add an exclusion → Folder*, chọn `C:\Program Files\Ghostline\Ghostline` (hoặc thư mục bạn giải nén bản portable). Hoặc mở PowerShell bằng quyền quản trị và chạy `Add-MpPreference -ExclusionPath "C:\Program Files\Ghostline\Ghostline"`.
3. Nếu Defender đã cách ly file, khôi phục nó trong *Protection history*, hoặc cài lại Ghostline sau khi thêm loại trừ.

Nếu Defender dừng Ghostline khi đang kết nối, tác vụ *Ghostline Network Guard* trả DNS về trong khoảng một phút, nên bạn không bị mất mạng.

**Báo "cổng 53 đang bị … chiếm" khi bấm kết nối?**
Ghostline cần cổng 53 trên `127.0.0.1` để chạy DNS ngay trên máy bạn. Lỗi này nghĩa là một chương trình khác đã giữ cổng đó trước; thông báo ghi tên và PID của chương trình. Thường gặp nhất:

- **Windows:** dịch vụ của WSL, Hyper-V hoặc Docker Desktop (như *Host Network Service* hay *Internet Connection Sharing*); phần mềm DNS hoặc chặn quảng cáo khác (Acrylic DNS Proxy, dnscrypt-proxy, YogaDNS, AdGuard Home, Technitium…). Mobile Hotspot không gây lỗi này.
- **Linux:** dnsmasq, unbound, AdGuard Home, Pi-hole hoặc một máy chủ DNS khác chạy trên máy. systemd-resolved dùng `127.0.0.53` nên không xung đột.

Cách xử lý:

1. Nếu là một phần mềm bạn cài thêm, tắt nó (hoặc tắt phần DNS của nó) rồi bấm kết nối lại.
2. Nếu là một dịch vụ chạy nền (dịch vụ Windows, hoặc dịch vụ systemd trên Linux), vào **Cài đặt** của Ghostline, bấm **Tạm dừng dịch vụ …**. Ghostline luôn hỏi trước khi dừng. Trên Windows, dừng dịch vụ có thể làm WSL, Hyper-V hay Mobile Hotspot ngừng chạy cho tới khi bạn khởi động lại máy.
3. Muốn tự xem ai đang giữ cổng: trên Windows mở Command Prompt, chạy `netstat -ano | findstr ":53 "` rồi tìm PID ở cột cuối trong Task Manager (tab *Details*); trên Linux chạy `sudo ss -lunp 'sport = :53'`.

Lỗi tương tự với cổng khác: **cổng proxy** (mặc định 8080) hoặc **Cổng DoH** của DNS server (mặc định 443) đang bị chiếm thì đổi sang cổng khác ở trang Proxy hoặc DNS server, hoặc đóng chương trình đang giữ cổng đó.

**Bật Tailscale thì Ghostline không kết nối được?**
Ghostline chạy cùng Tailscale (và các VPN dạng mesh khác như NetBird) được, miễn là Tailscale không giữ toàn bộ DNS của máy. Tailscale làm vậy khi bật **Override local DNS** trong trang quản trị Tailscale, khi bạn dùng **exit node**, hoặc trên Linux khi Tailscale ghi đè `/etc/resolv.conf`. Lúc đó bước kiểm tra cuối của Ghostline thấy truy vấn DNS đi tới Tailscale (`100.100.100.100`) chứ không qua Ghostline, nên huỷ kết nối và báo *truy vấn DNS không đi qua Ghostline* ([#8](https://github.com/hashcott/ghostline/issues/8)).

Cách xử lý (chỉ cần một trong các cách):

1. Vào trang quản trị Tailscale, mở **DNS** và tắt **Override local DNS**. Tên MagicDNS (`may-cua-toi.tailnet.ts.net`) vẫn dùng được. Đây là cách đã sửa được #8.
2. Không dùng exit node trong lúc Ghostline đang kết nối.
3. Chỉ trên máy này: chạy `tailscale set --accept-dns=false`. Tailscale thôi đụng tới DNS của máy, nhưng tên MagicDNS sẽ không phân giải được trên máy này nữa; hãy dùng địa chỉ `100.x`.

Rồi bấm Kết nối lại. Tailscale vẫn chạy bình thường.

**Máy tôi chạy Windows 10 bản cũ, có dùng được không?**
Ghostline chạy trên Windows 10 và 11 bản 64-bit. Windows 7, 8, 8.1 và Windows 32-bit không được hỗ trợ. Để xem máy bạn đang chạy bản nào, bấm **Win + R**, gõ `winver` rồi Enter: cửa sổ hiện ra ghi *Version* (ví dụ 1909, 22H2) và *OS Build*.

- **Windows 10 bản 2004 trở lên và Windows 11:** dùng bình thường.
- **Windows 10 bản 1909 trở về trước:** hãy dùng Ghostline 0.6.3 trở lên. Trên các bản này Windows có thể nhận cài đặt DNS mới mà vẫn hỏi máy chủ DNS cũ, khiến kết nối báo *truy vấn DNS không đi qua Ghostline*; từ 0.6.3 Ghostline nhận ra trường hợp này, đặt lại DNS theo cách của `netsh` rồi kiểm tra lại. Các bản này ít được thử hơn; nếu vẫn lỗi, hãy [báo lỗi](https://github.com/hashcott/ghostline/issues) kèm số *OS Build* và ảnh chụp thông báo.
- **Windows 10 LTSC/LTSB** không có sẵn Microsoft Edge WebView2, phần Ghostline dùng để vẽ cửa sổ. Bản cài đặt tự cài WebView2 (cần mạng). Với bản portable, nếu Ghostline báo thiếu WebView2, hãy cài *WebView2 Runtime* từ [trang của Microsoft](https://go.microsoft.com/fwlink/p/?LinkId=2124703) rồi mở lại.

Nếu được, hãy cập nhật Windows qua *Windows Update*: các bản cũ không còn nhận bản vá bảo mật.
