# Cập nhật trực tiếp trong app (In-App Self-Update & Popup) — Thiết kế

- **Ngày:** 2026-12-26
- **Trạng thái:** Đã duyệt (2026-12-26)
- **Cỡ việc:** Dự án (nhiều lớp: `updater`, `core`, `rpc`, `ghostlined`, `shell`, React UI & 14 ngôn ngữ)

Ký hiệu **[đã chốt]** là quyết định của chủ dự án. **[đề xuất]** là lựa chọn kỹ thuật của người viết, có thể điều chỉnh trước khi lập kế hoạch.

---

## 1. Mục đích & Phạm vi

Người dùng muốn khi Ghostline có bản mới thì app **hiện popup thông báo ngay trong giao diện**, bấm **một nút Cập nhật to** là app tự tải, tự cài đè và tự khởi động lại — không phải tự lên GitHub tải DMG/EXE, tự tắt app cũ rồi kéo đè thủ công **[đã chốt]**.

### Mục tiêu theo nền tảng **[đã chốt]**
1. **macOS (Apple Silicon, cài trong `/Applications/Ghostline.app` và `ghostlined` đang chạy)**: cập nhật 1-click trực tiếp trong app không cần nhập mật khẩu ở trường hợp thông thường (tách quyền gọn giữa `ghostlined` và GUI để tương thích macOS App Management TCC), thay đồng bộ cả `Ghostline.app` lẫn dịch vụ nền `ghostlined`, tự mở lại app mới và tự kết nối lại nếu trước đó đang bật bảo vệ.
2. **Windows (bản cài đặt NSIS)**: nâng cấp luồng tự cập nhật sẵn có lên popup mới + thanh tiến trình tải `%` theo thời gian thực; giữ nguyên cơ chế cài im lặng `/S /UPDATE`, tự mở lại và tự kết nối lại.
3. **Linux (mọi kiểu cài: `.deb`, `.rpm`, `tar.gz`, `AppImage`, Arch PKGBUILD)**: hiện cùng popup bản mới với nút **Tải bản cập nhật** + ô **lệnh cập nhật 1 dòng** đúng theo kiểu cài đặt để bấm **Copy** dán vào terminal.
4. **Các bản không tự cài đè được** (Windows Portable, hoặc macOS đang chạy ngoài `/Applications` như từ ổ DMG / `~/Downloads` trong khi `ghostlined` đã chạy): popup vẫn hiện đầy đủ nhưng nút chính chuyển sang **Tải bản cập nhật** (mở link tải trực tiếp hoặc trang GitHub Release).
5. **Chưa cài `ghostlined` lần đầu (macOS / Linux) [đã chốt]**: giữ luồng kiểm tra bản mới nằm trong `ghostlined`; popup chỉ hiện sau khi `ghostlined` đã chạy và người dùng đã đồng ý điều khoản (`terms === "accepted"`), không nhân đôi bộ kiểm tra GitHub phía GUI và không đè lên màn hình cài đặt dịch vụ (`<ServiceError />` / `<Terms />`).

### Không làm (Non-goals)
- Không tự cập nhật ngầm khi người dùng chưa bấm nút.
- Không tách thành 2 bước riêng "Tải về" rồi mới "Khởi động lại" — gộp 1 nút duy nhất **`↑ CẬP NHẬT NGAY`** **[đã chốt]**.
- Không tự thay file nhị phân trên Linux (`.deb`/`.rpm`/AUR/AppImage vẫn đi qua nút tải + lệnh copy).
- Không đổi định dạng đóng gói CI hiện có (dùng lại nguyên `Ghostline-<ver>-macos-arm64.dmg`, `ghostline-amd64-installer.exe`, `SHA256SUMS`, `SHA256SUMS.sig` do `release.yml` xuất ra).
- Không hạ `LSMinimumSystemVersion` trong phạm vi việc này (nhưng cơ chế cập nhật vẫn dùng fallback `diskutil` → `hdiutil` để sẵn sàng chạy trên macOS 13–26 nếu sau này hạ phiên bản tối thiểu).
- Không thêm dependency ngoài (không dùng Sparkle, Squirrel, hay package Go/npm mới).

### Coi là thất bại nếu (Anti-goals)
- Cài file chưa xác thực chữ ký `ed25519` (`SHA256SUMS.sig`), sai SHA-256, hoặc cho phép hạ cấp phiên bản (downgrade).
- Để lại máy ở trạng thái nửa vời: mất `/Applications/Ghostline.app`, hỏng `ghostlined`, hoặc để DNS hệ thống bị kẹt `127.0.0.1` sau khi cập nhật / khi lỗi giữa chừng.
- App mới mở lên nhưng báo lỗi xung đột với app cũ đang chạy, hoặc lại hiện banner `ServiceOutdated` bắt cập nhật `ghostlined` thêm một lần nữa.
- Người dùng bấm `×` đóng popup mà bị ẩn vĩnh viễn cho bản đó (trái yêu cầu "lần sau mở lại vẫn hiện").
- Làm phình kích thước `ghostline.exe` vượt ngưỡng `sizecheck -max 5` của CI Windows.

---

## 2. Các hướng kiến trúc đã cân nhắc

| Hướng | Cách hoạt động trên macOS | Ưu điểm | Đánh đổi |
| --- | --- | --- | --- |
| **Cách 1A: Tách quyền gọn `ghostlined` (tải, xác thực, cập nhật daemon) + GUI (thay `/Applications/Ghostline.app`, fallback `osascript` khi `EPERM`) [đã chốt]** | `ghostlined` (quyền `root`) tải `.dmg` từ GitHub cố định, kiểm tra chữ ký `ed25519` + SHA-256 + chống hạ cấp + `codesign`, giải nén ra thư mục staging chỉ-đọc thuộc `root` (`/Library/Application Support/Ghostline/update/Ghostline.app`). **GUI `Ghostline.app`** (chạy trong phiên desktop) chép & thay nguyên tử `/Applications/Ghostline.app` từ thư mục staging đó (tương thích chuẩn macOS 13–26 App Management TCC, không đòi mật khẩu; nếu gặp `EPERM` do chủ sở hữu `root` thì fallback `osascript` 1 lần). Sau đó GUI gọi daemon `CommitUpdate()` để daemon tự cập nhật `/Library/Application Support/Ghostline/bin/ghostlined` từ chính thư mục staging `root` của nó, lưu `ReconnectAfterUpdate` + `ReopenGUIUID`, đợi GUI thoát sạch rồi tự thoát để `launchd` (`KeepAlive: true`) khởi chạy daemon mới và mở lại `/Applications/Ghostline.app` vào đúng phiên người dùng. | 1-click không hỏi mật khẩu ở trường hợp chuẩn; **tránh lỗi `EPERM` của App Management TCC** trên macOS 13–26 kể cả với bản ký ad-hoc; cập nhật đồng bộ cả App lẫn Daemon; daemon không bao giờ đọc file từ `/Applications` (không sợ tráo file); rollback nguyên tử khi lỗi. | Giao thức RPC macOS có 2 bước nội bộ (`PrepareUpdate` / `CommitUpdate` + `CancelStagedUpdate`), nhưng được đóng gói kín trong `client.Service.InstallUpdate()` nên frontend vẫn chỉ gọi 1 hàm duy nhất. |
| Cách 1 (thuần daemon) | `ghostlined` tự thay luôn `/Applications/Ghostline.app` dưới quyền `root`. | Ít code phía GUI hơn. | Trên macOS 13–26, `root` LaunchDaemon nằm ngoài bundle `.app` bị **App Management TCC** trả `EPERM` khi đổi tên `/Applications/Ghostline.app` (nhất là bản ký ad-hoc) và không thể bật hộp thoại xin quyền. |
| Cách 2 (GUI tải + `osascript` mỗi lần) | GUI tải `.dmg` ở quyền user rồi luôn gọi `osascript` hỏi Touch ID / mật khẩu để cài cả app và daemon. | Bề mặt tấn công phía `root` nhỏ nhất, luôn có xác nhận vật lý mỗi lần. | Mỗi lần cập nhật (đặc biệt bản beta) đều bị ngắt bởi hộp thoại mật khẩu macOS. |

**Lựa chọn:** **Cách 1A [đã chốt]** — giữ trọn trải nghiệm 1-click không hỏi mật khẩu của Cách 1 đồng thời giải quyết triệt để rào cản App Management TCC trên macOS 13–26 (cả bản ad-hoc lẫn Developer ID).

---

## 3. Trải nghiệm giao diện & Hành vi Popup **[đã chốt]**

### 3.1. Kiểu hiển thị
- **Modal giữa cửa sổ** (`UpdateModal`), dùng chung một component cho cả chế độ **Đơn giản (380px)** và **Đầy đủ (Full / Detail mode)**, đồng bộ phong cách neon terminal (`#070d12`, viền cyan corner-brackets, nền làm mờ).
- **Nút hành động chính to, toàn chiều ngang** (full-width CTA, cao ≥ 46px, nổi bật màu xanh neon `#00ffa3` cho tự cập nhật và gradient cyan cho tải xuống). Nhãn nút gọn: **`↑ CẬP NHẬT NGAY`** kèm dòng phụ *"Tự khởi động lại & giữ kết nối sau khi xong"* **[đã chốt]**.
- **Không có** nút "Để sau" hay "Bỏ qua bản này" — chỉ giữ duy nhất nút đóng **`×`** ở góc trên phải (và phím `Esc` khi chưa bắt đầu cài) **[đã chốt]**. Trong lúc đang tải/cài đặt thì ẩn/khóa nút `×` để tránh đóng nhầm giữa chừng.

### 3.2. Khi nào popup hiện & nhắc lại
- **Tự động mở**: mỗi khi cửa sổ được mở lên (hoặc đang mở mà bộ kiểm tra nền vừa phát hiện bản mới hơn `brand.Version`) và `terms === "accepted"`.
- **Không tự bật cửa sổ từ tray [đề xuất]**: nếu app đang ẩn trong menu bar/tray, không tự giật cửa sổ lên làm phiền; chỉ cập nhật mục `Cập nhật lên v…` trong menu bar/tray. Khi người dùng bấm vào mục đó (hoặc tự mở cửa sổ app lại), cửa sổ mở ra và hiện thẳng `UpdateModal`.
- **Nhắc lại lần sau [đã chốt]**: trạng thái đóng `×` chỉ giữ trong bộ nhớ phiên cửa sổ hiện tại (Zustand store, **không** ghi vào `settings.json` hay `localStorage`). Do đó:
  - Bấm `×` → ẩn trong phiên cửa sổ này; vẫn mở lại được bất kỳ lúc nào qua nút cập nhật ở màn Đơn giản, mục *Cài đặt → Cập nhật*, hoặc mục *Cập nhật* trong Menu bar / Tray (`ui:showUpdate`).
  - Lần sau đóng cửa sổ về tray rồi mở lại (Wails tạo WebView mới), hoặc khởi động lại app mà vẫn chưa cập nhật → popup tự hiện lại.
- **Bỏ `window.confirm` [đề xuất]**: `UpdateAction` cũ ở màn Đơn giản và trang Cài đặt sẽ mở `UpdateModal` thay vì bật `window.confirm`.

### 3.3. Bốn trạng thái trong Modal
1. **Sẵn sàng (macOS / Windows installer — `selfUpdate: true`)**:
   - Huy hiệu `● BẢN CẬP NHẬT MỚI`, tiêu đề `Ghostline <tag>`, dòng phiên bản `<current> → <tag>`.
   - Khung ghi chú thay đổi ngắn (tối đa ~6 gạch đầu dòng thuần văn bản rút từ GitHub Release `body` — tuyệt đối không render HTML) + link `Xem ghi chú phát hành trên GitHub ↗`.
   - Nút chính to: **`↑ CẬP NHẬT NGAY`** + dòng phụ *"Tự khởi động lại & giữ kết nối sau khi xong"*.
2. **Đang cập nhật (real-time progress)**:
   - Thanh tiến trình `%` mượt (hoặc indeterminate khi thiếu `Content-Length`), hiển thị dung lượng (`14.2 / 22.1 MB`) khi đang tải.
   - 3 bước dạng terminal:
     1. Xác thực chữ ký bảo mật (`SHA256SUMS.sig`)
     2. Tải gói cài đặt (`%` + MB)
     3. Cài đặt & khởi động lại
   - Dòng lưu ý nhỏ: app sẽ tự kết nối lại nếu đang bật bảo vệ.
3. **Lỗi (Fallback an toàn)**:
   - Khung cảnh báo đỏ nêu rõ nguyên nhân ngắn gọn + cam kết *"Phiên bản hiện tại không bị thay đổi"*.
   - Nút chính to: **`↻ THỬ CẬP NHẬT LẠI`** + nút phụ toàn chiều ngang **`Mở trang tải thủ công trên GitHub ↗`**.
4. **Linux & Bản không tự cài đè (`selfUpdate: false`)**:
   - **Linux**: hiển thị loại gói phát hiện (`.deb`, `.rpm`, `tar.gz`, `AppImage`, hoặc `Arch PKGBUILD`), nút chính to **`↓ TẢI BẢN CẬP NHẬT ↗`** + ô lệnh cập nhật 1 dòng kèm nút **`Copy`**:
     - `.deb` / `.rpm` / `tar.gz`:
       - Bản ổn định: `curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh`
       - Bản pre-release: `GHOSTLINE_VERSION=<ver-no-v> curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh`
     - `AppImage`: tải trực tiếp `.AppImage` + lệnh `chmod +x Ghostline-<ver>-x86_64.AppImage`.
     - Arch PKGBUILD (`pacman` + packaged): hướng dẫn `makepkg -si` + link trang release chứa `PKGBUILD`.
   - **Windows Portable / macOS chạy ngoài `/Applications`**: nút chính to **`↓ TẢI BẢN CẬP NHẬT ↗`** + 1 dòng gợi ý ngắn (macOS: *"Di chuyển Ghostline.app vào /Applications để bật cập nhật 1-click"*).

---

## 4. Kiến trúc chi tiết & Luồng dữ liệu

### 4.1. Mở rộng `internal/updater`
- **`Release`** (`internal/updater/release.go`): thêm trường `Notes string` từ `apiRelease.Body`, kèm helper `SummarizeNotes(body string) string` (lấy tối đa 6 mục chính, bỏ ký tự markdown thừa, cắt tối đa 600 ký tự).
- **Chọn tên file theo nền tảng** (`internal/brand/brand.go` & `internal/updater/installer.go`):
  - `windows/amd64` → `ghostline-amd64-installer.exe`
  - `darwin/arm64` → `Ghostline-<ver>-macos-arm64.dmg` (`<ver> = strings.TrimPrefix(tag, "v")`)
  - Cập nhật `signedSum()` trong `internal/updater/installer.go` thêm nhận diện `"-"+ver+"-macos-"`.
- **Tiến trình tải**: bổ sung callback tiến trình cho `DownloadInstaller` để báo `verifying` trước khi tải `SHA256SUMS.sig` và `downloading(downloaded, total)` có tiết lưu (mỗi ≥100ms hoặc ≥1% hoặc khi hoàn tất).

### 4.2. Sự kiện & hợp đồng RPC (`internal/app`, `internal/rpc`, `internal/shell`)
- **Sự kiện mới**: `app.EventUpdateProgress = "update:progress"` với struct `app.UpdateProgress`:
  ```go
  type UpdateProgress struct {
      Stage      string `json:"stage"`      // "verifying" | "downloading" | "installing" | "restarting" | "error"
      Tag        string `json:"tag"`
      Downloaded int64  `json:"downloaded"`
      Total      int64  `json:"total"`      // -1 nếu không có Content-Length
      Percent    int    `json:"percent"`    // 0..100, hoặc -1 nếu indeterminate
      Error      string `json:"error,omitempty"`
  }
  ```
  Đăng ký đầy đủ trong `internal/shell/events.go` và `internal/shell/eventdecode.go`.
- **Mở rộng `UpdateInfo` & `AppInfo`**:
  - `UpdateInfo`: thêm `Notes string` (`json:"notes,omitempty"`).
  - `AppInfo`: thêm `UpdateNotes`, `UpdateDownloadURL`, `UpdateCommand`, `UpdateKind` (`"self"`, `"deb"`, `"rpm"`, `"tarball"`, `"appimage"`, `"aur"`, `"portable"`, `"dmg-manual"`).
  - `store.Meta`: thêm `LatestNotes string`, `ReopenGUIUID uint32`.
- **Xác thực peer trên RPC Unix (`internal/rpc`)**:
  - Đọc `CallerUID` (`LOCAL_PEERCRED` / `SO_PEERCRED`) và `CallerPID` (`LOCAL_PEERPID` trên macOS) trực tiếp từ kernel khi kết nối socket và gắn vào `context.Context` (`rpc.CallerUID(ctx)`, `rpc.CallerPID(ctx)`). Tuyệt đối không nhận UID/PID từ tham số client.
- **Hợp đồng RPC cập nhật 2 pha cho macOS (ẩn sau `client.Service.InstallUpdate()`)**:
  - Frontend luôn gọi duy nhất `Service.InstallUpdate()` trên cả Windows lẫn macOS.
  - Trên Windows: gọi thẳng `core.Svc.InstallUpdate()`.
  - Trên macOS: `client.Service.InstallUpdate()` điều phối 3 RPC nội bộ tới `ghostlined`:
    1. `PrepareUpdate() (StagedUpdate, error)` — daemon tải, xác thực, giải nén ra thư mục staging chỉ-đọc thuộc `root`, trả `{Tag, AppPath}`.
    2. GUI thực hiện swap nguyên tử `/Applications/Ghostline.app` từ `AppPath` (xem mục 4.3). Nếu lỗi → gọi `CancelStagedUpdate()` rồi trả lỗi cho modal.
    3. `CommitUpdate() error` — daemon cài `ghostlined` mới từ chính thư mục staging `root` của mình, lưu `ReconnectAfterUpdate` + `ReopenGUIUID`, dọn staging, trả `nil` và hẹn tự thoát sau khi GUI đóng. Nếu `CommitUpdate()` lỗi → GUI rollback `/Applications/.Ghostline.app.old.<pid>` về `/Applications/Ghostline.app` rồi trả lỗi cho modal.
- **Điều kiện bật `SelfUpdate` trên macOS (`internal/rpc/client/install_darwin.go` & `service.go`)**:
  - `AppInfo()` chỉ giữ `SelfUpdate = true` khi daemon hỗ trợ **và** binary GUI đang chạy resolve (sau `filepath.EvalSymlinks`) nằm trong `/Applications/Ghostline.app/Contents/MacOS/Ghostline`. Ngược lại đặt `SelfUpdate = false`, `UpdateKind = "dmg-manual"`.

### 4.3. Luồng tự cập nhật macOS chi tiết (Cách 1A)
1. **Pha 1 — `PrepareUpdate` (trong `ghostlined`, quyền `root`)**:
   - Giữ `busy` lock (chỉ cho 1 lượt cập nhật chạy tại một thời điểm).
   - Gọi `updater.ByTag` trên `brand.ReleasesAPI` (cố định) cho `tag` mới nhất; kiểm tra bắt buộc `updater.Newer(brand.Version, r.Tag)` (chống hạ cấp).
   - Phát `update:progress` `verifying` → tải `SHA256SUMS` + `SHA256SUMS.sig`, verify `ed25519` bằng `serverListKey()`.
   - Tạo thư mục `0700` thuộc `root` cho file tải về, phát `downloading` theo thời gian thực khi tải `Ghostline-<ver>-macos-arm64.dmg` và đối chiếu SHA-256.
   - Phát `installing`: gắn DMG chỉ đọc ẩn Finder (`diskutil image attach --mountOptions nobrowse --readOnly --mountPoint <mnt> <dmg>`, fallback `hdiutil attach` cho macOS cũ hơn).
   - Kiểm tra cấu trúc bundle (`Contents/MacOS/Ghostline`, `Contents/MacOS/ghostlined`, `Contents/Info.plist` tồn tại và không phải symlink lạ).
   - Dọn & tạo thư mục staging `/Library/Application Support/Ghostline/update` (`root:wheel`, mode `0755` — **chỉ `root` ghi được**, mọi user chỉ đọc), chép `Ghostline.app` vào đó bằng `/usr/bin/ditto`, chạy `/usr/bin/codesign --verify --deep --strict` trên bản staging, tháo DMG và xóa `.dmg` tạm.
   - Trả `{Tag, AppPath: "/Library/Application Support/Ghostline/update/Ghostline.app"}` về GUI.
2. **Pha 2 — Swap `/Applications/Ghostline.app` (trong GUI `Ghostline.app`, phiên desktop người dùng)**:
   - Kiểm tra `/Applications` và `/Applications/Ghostline.app` không phải symlink (`os.Lstat`).
   - Chép `/Library/Application Support/Ghostline/update/Ghostline.app` → `/Applications/.Ghostline.app.new.<pid>` bằng `/usr/bin/ditto`, kiểm tra `codesign --verify --deep --strict`.
   - Đổi tên nguyên tử `/Applications/Ghostline.app` → `/Applications/.Ghostline.app.old.<pid>`, rồi `.new.<pid>` → `/Applications/Ghostline.app` (nếu bước 2 lỗi thì đổi tên `.old.<pid>` trả về ngay).
   - **Fallback khi `EPERM` / `EACCES`** (ví dụ `/Applications/Ghostline.app` trước đó bị cài dưới quyền `root` hoặc TCC từ chối quyền ghi): xóa `.new.<pid>` và chạy đúng một lệnh nâng quyền qua `osascript` (Touch ID / mật khẩu) thực hiện thao tác `ditto` + swap nguyên tử y hệt từ `/Library/Application Support/Ghostline/update/Ghostline.app`. Nếu người dùng hủy hoặc lỗi → gọi `CancelStagedUpdate()`, trả lỗi về modal (không gì bị thay đổi).
3. **Pha 3 — `CommitUpdate` (trong `ghostlined`, quyền `root`) & Khởi động lại đồng bộ**:
   - Đọc binary mới từ chính thư mục staging thuộc `root` `/Library/Application Support/Ghostline/update/Ghostline.app/Contents/MacOS/ghostlined` (**không bao giờ đọc từ `/Applications`**).
   - Ghi đè nguyên tử `/Library/Application Support/Ghostline/bin/ghostlined` bằng `writeVerified` (tmp + fsync + `0755` + rename). Nếu lỗi → trả lỗi để GUI rollback `.old.<pid>` ngay.
   - Ghi `meta.json`: `ReconnectAfterUpdate = wasConnected`, `ReopenGUIUID = callerUID` (lấy từ `LOCAL_PEERCRED`, chỉ ghi khi `callerUID > 0`).
   - Xóa thư mục staging `/Library/Application Support/Ghostline/update`.
   - Phát `update:progress{stage: "restarting"}` và trả `nil` cho GUI.
4. **Thoát sạch & Mở lại**:
   - **GUI**: xóa bản sao lưu `/Applications/.Ghostline.app.old.<pid>` (nếu còn) rồi gọi `wapp.Quit()` sau ~300ms.
   - **Daemon cũ**: goroutine ngắn đợi tối đa 5s cho `callerPID` thoát hẳn (nếu quá 5s thì gửi `SIGTERM` một lần, đợi thêm 2s), rồi hủy `ctx` của `runDaemon` → `c.Shutdown()` khôi phục sạch DNS/DPI/proxy, đóng `ctl.sock`, nhả `daemon.lock` và thoát mã `0`.
   - **`launchd` (`KeepAlive: true`)**: lập tức chạy bản `ghostlined` mới.
   - **Daemon mới (`cmd/ghostlined/daemon.go`)**: mở `ctl.sock` xong → đọc & xóa `ReconnectAfterUpdate` (tự động `Connect` lại nếu `true`) → đọc & xóa `ReopenGUIUID` (nếu `> 0`, chạy `/bin/launchctl asuser <uid> /usr/bin/open /Applications/Ghostline.app`).

### 4.4. Windows, Linux & Tray
- **Windows**: giữ `installerRunner` chạy `ghostline-amd64-installer.exe /S /UPDATE`, bổ sung phát `update:progress` qua `DownloadInstaller`. Bản Portable đặt `UpdateKind = "portable"`, `UpdateDownloadURL` trỏ trực tiếp file `Ghostline-<ver>-portable.zip`.
- **Linux**: `install_linux.go` suy ra `UpdateKind` (`deb`/`rpm`/`tarball`/`appimage`/`aur`), `UpdateDownloadURL` và `UpdateCommand` dựa trên `sysinstall.Detect` + gói hệ thống hiện có + cờ pre-release của `UpdateTag`.
- **Tray / Menu Bar (`internal/shell/ui.go`)**: bấm mục `Cập nhật lên v…` ở mọi hệ điều hành đều mở cửa sổ (nếu đang đóng) và phát sự kiện `ui:showUpdate` bật `UpdateModal`.

### 4.5. Đa ngôn ngữ (14 ngôn ngữ)
- Bổ sung đủ key cho `UpdateModal` trên cả 14 file `frontend/src/i18n/*.json` (`vi`, `en`, `zh`, `zh-TW`, `ru`, `es`, `de`, `ja`, `ko`, `fr`, `tr`, `pt-BR`, `uk`, `ar`), giữ `parity.test.ts` pass 100% và tương thích RTL cho tiếng Ả Rập (`ar`).

---

## 5. Ràng buộc & Bảo mật

1. **Chuỗi tin cậy bất biến**: daemon chỉ tải từ `brand.ReleasesAPI`, bắt buộc verify `SHA256SUMS.sig` bằng `ed25519` (`serverListKey()`), kiểm tra đúng `tag`, chặn hạ cấp (`updater.Newer`), verify SHA-256 và `codesign --verify --deep --strict`.
2. **Cách ly staging chỉ-đọc**: thư mục tải DMG giữ `0700` (`root`); thư mục staging `/Library/Application Support/Ghostline/update` giữ `root:wheel` `0755` nên GUI đọc được để chép vào `/Applications` nhưng không một tiến trình non-root nào sửa được nội dung; daemon luôn cài `ghostlined` từ chính thư mục staging này chứ không bao giờ đọc từ `/Applications`.
3. **Chống symlink & đường dẫn cố định**: kiểm tra `os.Lstat` từ chối symlink ở `/Applications` và `/Applications/Ghostline.app`; đường dẫn mở lại `/Applications/Ghostline.app` là hằng số cố định.
4. **Test không cần `sudo` trên máy cục bộ**: toàn bộ bước hệ thống trong `apply_darwin.go` / swap GUI được inject qua struct field để unit test chạy sạch không cần `root`; thêm kiểm thử thực trên CI `macos-26`.
5. **Tương thích `sizecheck` Windows**: không thêm dependency ngoài; giữ `ghostline.exe` dưới ngưỡng `-max 5`.

---

## 6. Kiểm thử dự kiến

- **Go unit & race tests**:
  - `internal/updater`: `SummarizeNotes`, `DownloadInstaller` có progress + throttle + lỗi checksum xóa file + chống hạ cấp + `signedSum` hỗ trợ `-macos-`, `apply_darwin_test.go` (prepare/commit/cancel, rollback, chống symlink, lỗi codesign).
  - `internal/core`: `selfUpdater` phát `update:progress`, chặn gọi song song, lưu/xóa `ReconnectAfterUpdate` & `ReopenGUIUID`.
  - `internal/rpc`: đọc `CallerUID` & `CallerPID` thật từ Unix socket (`LOCAL_PEERCRED` / `LOCAL_PEERPID`).
  - `internal/rpc/client`: `AppInfo()` cho macOS (trong vs ngoài `/Applications`), swap GUI + rollback khi `CommitUpdate` lỗi + fallback `osascript` khi `EPERM`, và Linux đủ 5 loại (`deb`/`rpm`/`tarball`/`appimage`/`aur`, stable vs beta).
  - `internal/shell`: `eventdecode_test.go` khớp `events.go` cho `update:progress`, click tray mở modal `ui:showUpdate`.
- **Frontend tests (Vitest)**:
  - `UpdateModal.test.tsx`: tự mở khi có update mới (`terms === "accepted"`), bấm `×` ẩn phiên hiện tại (không lưu `localStorage`), mở lại khi có `ui:showUpdate` hoặc mount mới, đủ 4 trạng thái (macOS/Win ready với nút `↑ CẬP NHẬT NGAY`, progress `%` + 3 bước, error + retry + tải thủ công, Linux tải + copy lệnh), không có nút "Để sau"/"Bỏ qua", khóa `×` khi đang cài.
  - `parity.test.ts`: 14/14 ngôn ngữ đủ key và placeholder.
- **CI**: full CI (`test`, `linux`, `macos`, `pkgbuild`, `install-ps1`) xanh 100%.

---

## 7. Phần để người lập kế hoạch / triển khai quyết định

- Tên file cụ thể của các module mới (ví dụ `internal/updater/apply_darwin.go`, `internal/rpc/client/update_darwin.go`, `frontend/src/components/UpdateModal.tsx` + CSS module).
- Ngưỡng tiết lưu (throttle) sự kiện `update:progress` (mỗi 100ms hoặc 1%).
- Timeout chờ GUI thoát (đề xuất 5s) và retry mở lại app qua `launchctl asuser`.
- Cách dọn thư mục staging cũ sót lại khi `ghostlined` khởi động (nếu lần cập nhật trước bị gián đoạn giữa chừng).
