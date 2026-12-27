# Danh sách kiểm tra trước khi phát hành

Phần Windows chạy trên Windows 11 x64, terminal **admin**; phần Linux ở mục *Kiểm tra thủ công Linux* và phần macOS ở mục *Kiểm tra thủ công macOS* bên dưới. Đánh dấu từng mục; mục nào hỏng thì không phát hành.

## Kênh phát hành

- **Bản chính thức:** tag `vX.Y.Z`. Mọi người dùng được báo; trang tải và nút tải trên README trỏ tới nó.
- **Bản beta:** tag có hậu tố, ví dụ `vX.Y.Z-beta.1`, `vX.Y.Z-rc.1`. CI tạo release dạng **pre-release**: `releases/latest`, trang tải và kênh mặc định trong app bỏ qua nó; chỉ ai bật *nhận bản beta* mới được báo. Thay đổi hằng ngày phát hành dạng beta, gom lại thành bản chính thức khi đã ổn.
- Trang tải (workflow `pages`) chỉ deploy sau khi workflow `release` build và phát hành xong thành công. Sửa trang giữa hai lần phát hành thì chạy tay: Actions → pages → Run workflow.
- Trang **Thay đổi** của site (`site/changelog.html`) và popup cập nhật trong app (`internal/updater.SummarizeNotes`) đọc trực tiếp ghi chú phát hành trên GitHub:
  - Mở đầu thẳng bằng `### What's changed in X.Y.Z` (các bullet thay đổi gọn, không đặt khối disclaimer ở đầu bài).
  - Sau đó là `### Downloads` với link tới trang tải / hướng dẫn cài, 1 bảng file gọn theo nền tảng (Windows, macOS 14+ Apple Silicon & Intel, Linux, `SHA256SUMS` + `.sig`), 1 dòng miễn trừ trách nhiệm dẫn tới `https://hashcott.github.io/ghostline/disclaimer.html` + `README.vi.md` + `LICENSE`, và dòng `**Full Changelog**`.
  - Mọi thứ từ `### Downloads` trở xuống tự động bị cắt khỏi trang Changelog trên web và khỏi popup Update trong app.
  - Trang **Hướng dẫn**, **Hỏi đáp** (mục 9 của hướng dẫn) và **Miễn trừ trách nhiệm** (mục Disclaimer và Privacy của README) lấy thẳng từ repo lúc deploy.
- CI ký `SHA256SUMS` bằng secret `SERVERLIST_SIGNING_KEY` thành `SHA256SUMS.sig`. Thiếu secret thì job publish dừng; release thiếu `.sig` thì nút cập nhật trong app chuyển sang mở trang phát hành.

## Test tự động

- [ ] `go test ./...` và `cd frontend && npm test` xanh
- [ ] `go test -tags integration ./internal/sysdns/... ./internal/startup/... ./internal/sysproxy/...` xanh (admin)
- [ ] CI trên `main` xanh cả năm job: `test` (Windows), `install-ps1` (cài bằng một lệnh trên Windows), `linux` (gồm test root, đóng gói, cài/gỡ deb, tar.gz và cài bằng một lệnh trên runner), `pkgbuild`, `macos` (gồm build DMG, test root `sysdns`/`dpi`/`ghostlined`, `package_test.sh`, `install_test.sh` và `smoke.sh`)
- [ ] Linux, bằng root: `sudo -E env "PATH=$PATH" go test -p 1 -tags integration_root ./internal/sysdns/ ./internal/dpi/ ./cmd/ghostlined/` xanh
- [ ] macOS 14+ (Apple Silicon / Intel), bằng root: `CGO_ENABLED=0 go build -o /tmp/ghostlined ./cmd/ghostlined && go test -c -tags integration_root -o /tmp/sysdns.test ./internal/sysdns && go test -c -tags integration_root -o /tmp/dpi.test ./internal/dpi && go test -c -tags integration_root -o /tmp/ghostlined.test ./cmd/ghostlined && sudo /tmp/sysdns.test -test.v -test.run TestRoot && sudo /tmp/dpi.test -test.v -test.run TestRoot && sudo GHOSTLINED_BIN=/tmp/ghostlined /tmp/ghostlined.test -test.v -test.run TestRoot` xanh

## Kiểm tra thủ công (spec §11)

- [ ] **Máy Windows 11 vừa cài mới**: tải zip portable, chạy, bấm Connect → **Đã bảo vệ ≤ 25 giây**. Ngắt rồi Connect lại → **≤ 5 giây** (dùng kết quả quét đã lưu).
- [ ] **Connect / Disconnect**: sau Disconnect, `Get-DnsClientServerAddress` cho mọi card mạng trả về đúng DNS ban đầu (DHCP hay tĩnh).
- [ ] **App bị kill**: khi đang kết nối chạy `taskkill /F /IM ghostline.exe`; trong **≤ 3 giây** DNS trở về như cũ (watchdog). Đo bằng `Get-DnsClientServerAddress` lặp mỗi 0,5 giây.
- [ ] **Khởi động lại máy khi đang kết nối** (giữ nút nguồn): sau khi đăng nhập, DNS được khôi phục dù không mở Ghostline (tác vụ `Ghostline Recovery`).
- [ ] **Cổng 53 bị ICS giữ**: bật Mobile Hotspot (svchost giữ `0.0.0.0:53`) → Connect vẫn thành công, DNS đi qua Ghostline, hotspot vẫn chạy.
- [ ] **Cổng 53 bị chiếm thật**: một chương trình khác nghe `127.0.0.1:53` → Connect báo `PORT53_BUSY` kèm tên và PID; nút "Tạm dừng dịch vụ" (khi là dịch vụ) hỏi xác nhận trong trang; không có gì bị dừng khi chưa xác nhận.
- [ ] **Đổi Wi-Fi sang dây mạng** khi đang kết nối: card mới được chụp DNS và đặt về loopback; Disconnect khôi phục cả hai card.
- [ ] **Máy ngủ rồi thức** khi đang kết nối: DNS vẫn hoạt động; nếu engine hỏng, nhật ký có "đang tìm máy chủ khác".
- [ ] **Wireshark** với filter `udp.port==53 || tcp.port==53` trên card mạng thật: khi đã bảo vệ, không có truy vấn DNS plain ra ngoài, trừ bootstrap tới 1.1.1.1/8.8.8.8 để phân giải hostname máy chủ DoH.
- [ ] **Vượt DPI**: bật GoodbyeDPI preset Nhẹ → chạy; tắt → service `WinDivert1.4` biến mất (`sc query WinDivert1.4`).
- [ ] **Installer**: cài, chạy, kết nối; gỡ cài đặt khi đang kết nối → DNS khôi phục, tác vụ `Ghostline` và `Ghostline Recovery` bị xoá, service `WinDivert1.4` bị xoá.
- [ ] **Ngôn ngữ**: chuyển VI ↔ EN, không còn chuỗi nào chưa dịch.

## Kiểm tra thủ công cập nhật một nút

- [ ] **Cập nhật khi đang kết nối:** cài bản trước (đã có tính năng này) bằng installer, Connect, bấm **cập nhật lên vX** → app đóng, installer chạy ngầm, app mở lại ở bản mới và tự kết nối; `settings.json` và rules còn nguyên; sau khi xong `Get-DnsClientServerAddress` trỏ đúng loopback.
- [ ] **Cập nhật khi đang ngắt:** app mở lại, không tự kết nối.
- [ ] **File bị sửa:** trên một release thử, đổi một byte trong installer (hoặc xoá `SHA256SUMS.sig`) → nút báo lỗi và chuyển thành mở trang phát hành; không có gì được chạy.
- [ ] **Bản portable:** chỉ có nút mở trang phát hành.
- [ ] **Kênh beta:** bật *nhận bản beta* khi có pre-release mới hơn → được báo ngay; tắt → thông báo biến mất (cả trên khay).
- [ ] **Trang tải** (https://hashcott.github.io/ghostline/): trên Windows nút tải đúng installer của bản chính thức mới nhất; trên macOS nút tải đúng `.dmg` của bản chính thức mới nhất và hiện lệnh cài Terminal; trên Linux và điện thoại nút dẫn tới bảng; dòng beta hiện khi có pre-release mới hơn.

## Cài bằng một lệnh

Làm trước khi đưa trang lên, mỗi khi `site/install.sh` hoặc `site/install.ps1` thay đổi. Để thử khi chưa đưa lên, lấy file từ nhánh, ví dụ `irm https://raw.githubusercontent.com/hashcott/ghostline/feat/one-line-install/site/install.ps1 | iex` và `curl -fsSL https://raw.githubusercontent.com/hashcott/ghostline/feat/one-line-install/site/install.sh | sh`.

- [ ] **Windows 11 thật, chọn Yes ở UAC:** cài xong, Ghostline tự mở, PowerShell trở lại dấu nhắc ngay khi app vẫn đang mở. Ghi lại nếu SmartScreen hoặc antivirus chặn.
- [ ] **Chọn No ở UAC:** báo chưa cài gì, cửa sổ PowerShell không bị đóng.
- [ ] **Chạy lại khi Ghostline đang mở:** báo app đang chạy; app và kết nối không bị ảnh hưởng.
- [ ] **Ubuntu 24.04:** cài, mở app, Connect; chạy lại lệnh để cập nhật → dịch vụ vẫn chạy.
- [ ] **Fedora 41+:** cài, mở app, Connect.
- [ ] **Arch:** cài trên máy mới; chạy lại để cập nhật; gỡ bằng `sudo /usr/local/lib/ghostline/uninstall.sh` (từ bản sau 0.8.1).
- [ ] **macOS 14+ (Apple Silicon & Intel), cài mới:** chạy `curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh` → tải đúng `.dmg` (`arm64` hoặc `amd64`), kiểm tra SHA-256, cài `/Applications/Ghostline.app`, hỏi `sudo` cài dịch vụ nền → mở Ghostline và Connect thành công.
- [ ] **macOS, chọn bản beta:** chạy `curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<ver> sh` → cài đúng pre-release.
- [ ] **macOS, cập nhật:** chạy lại lệnh cài khi Ghostline đang cài/kết nối → ngắt kết nối sạch, trả DNS, cài bản mới và khởi động lại dịch vụ.
- [ ] **macOS, từ chối/huỷ `sudo`:** `Ghostline.app` vẫn được cài vào `/Applications`, script báo bỏ qua bước cài dịch vụ, mở app hiện nút **Cài dịch vụ** hoạt động qua hộp thoại admin.

## Kiểm tra thủ công giai đoạn 2A (spec 2A §11)

- [ ] **Trình duyệt vào trang bị chặn theo SNI** qua system proxy (GoodbyeDPI tắt): bật proxy + "dùng cho máy này", Connect, mở trang → vào được; lần thứ hai không chậm thêm.
- [ ] **Điện thoại trong LAN** dùng proxy qua mã QR (mạng Private) → duyệt web được; trang Proxy hiện 1 thiết bị LAN.
- [ ] **Mạng Public** → trang Proxy hiện cảnh báo, điện thoại không vào được, Ghostline không tự đổi profile mạng.
- [ ] **`taskkill /F /IM ghostline.exe`** khi đang dùng system proxy + chia sẻ LAN → trong ≤ 3 giây system proxy trở về như cũ và luật `Ghostline Proxy` bị xoá (`netsh advfirewall firewall show rule name="Ghostline Proxy"` báo không có).
- [ ] **Khởi động lại máy** khi đang dùng system proxy → sau đăng nhập system proxy được khôi phục.
- [ ] **VPN đổi system proxy giữa chừng** → Ghostline báo `SYSPROXY_TAKEN_OVER`, không giành lại; Disconnect không ghi đè cài đặt của VPN.
- [ ] **Máy đã có proxy/PAC khác** → Connect hỏi xác nhận trước khi ghi đè; chọn "không dùng system proxy" thì proxy vẫn chạy.
- [ ] **Wireshark** (`udp.port==53 || tcp.port==53`) khi duyệt web qua proxy: không có DNS plain do proxy gây ra.
- [ ] **Import danh sách từ link GitHub** cho cả 6 mục "Thêm nhanh" → nhận đúng định dạng, có số mục, ô "Thử tên miền" chỉ đúng danh sách.
- [ ] **Gỡ cài đặt** khi đang chia sẻ LAN → luật `Ghostline Proxy` bị xoá.

## Kiểm tra thủ công engine zapret2 (spec zapret2 §10.2)

- [ ] **Cài mới, Connect:** các trang mẫu mở được bằng zapret2; YouTube trên Chrome chạy QUIC (kiểm tra `chrome://net-internals`) vẫn xem được.
- [ ] **Tự dò với zapret2** trên ít nhất hai nhà mạng (ví dụ Viettel, VNPT): tìm được chiến lược; ghi lại chiến lược thắng để chỉnh `lists/strategies.json`.
- [ ] **Nâng cấp từ v0.2.5:** engine là GoodbyeDPI 0.2.3rc3, preset cũ chạy được, dịch vụ `WinDivert1.4` cũ đã bị gỡ.
- [ ] **Đổi GoodbyeDPI → zapret2 → GoodbyeDPI khi đang kết nối:** `sc qc WinDivert` trỏ đúng file `.sys` của engine đang chạy.
- [ ] **Kill `ghostline.exe` bằng Task Manager:** `winws2` chết theo; dịch vụ được gỡ trong ≤ 3 giây.
- [ ] **Để Defender chặn `winws2.exe`** (bỏ loại trừ, giải nén lại): Connect quay về GoodbyeDPI, banner hướng dẫn hiện ra.
- [ ] **Phạm vi danh sách đen + tự phát hiện:** mở một trang bị chặn không có trong danh sách ba lần → domain hiện trong danh sách tự thêm, lần sau mở được.
- [ ] **Tự chạy một `winws2` ngoài Ghostline rồi Connect:** lỗi `DPI_START_FAILED` với gợi ý đúng.
- [ ] **Defender với bản build:** `ghostline.exe` (đã nhúng `winws2.exe`) không bị Defender xoá khi tải về và khi chạy.
- [ ] **Nâng zapret2:** `grep -n "_G\[\|load(" assets/zapret2/lua/*.lua` — mọi khoá tham số mới mà thư viện tra như tên hàm phải được thêm vào `funcKeys` trong `internal/dpi/zapret2/validate.go`.
- [ ] **Ký danh sách chiến lược** (tăng `version` mỗi lần đổi): `go run ./tools/genservers -sign-file lists/strategies.json -sign-env SERVERLIST_SIGNING_KEY`, commit cả `lists/strategies.json.sig`.
- [ ] **Gửi `winws2.exe` và `ghostline.exe`** lên https://www.microsoft.com/wdsi/filesubmission (báo nhầm); ghi lại mã gửi.

## Kiểm tra thủ công giai đoạn 2B (spec 2B §12)

- [ ] **Preset Fake SNI:** làm theo `lists/fakesni/README.md` trên mạng bị chặn, ghi kết quả; ký từng preset và commit `.sig`. `GHOSTLINE_RELEASE=1 go test ./lists/` phải qua.
- [x] **iPhone:** cài `.mobileconfig` qua trang cài đặt (QR), bật tin cậy hoàn toàn; DoH chạy ở Wi-Fi nhà; ra 4G vẫn có mạng; ghi lại hành vi khi Ghostline ngắt kết nối và cập nhật hướng dẫn.
  - Kết quả (0.4.0-dev, 2026-10-05): thiếu bước bật tin cậy hoàn toàn thì iPhone kết nối Wi-Fi nhưng không vào được mạng; bật xong DoH chạy. Mạng Public: iPhone bị chặn; đổi sang Private thì chạy. 4G: vẫn có mạng. Ghostline ngắt kết nối: iPhone **mất mạng ở Wi-Fi nhà** (iOS không có DNS dự phòng); có mạng lại khi chọn *Tự động* trong *VPN và quản lý thiết bị › DNS*. Hướng dẫn, README và trang cài đặt đã ghi điều này.
- [ ] **Hỏi lại khi ngắt kết nối:** có thiết bị LAN dùng DNS server trong 10 phút gần nhất → nút Ngắt kết nối trong app (cả hai chế độ) và trên khay hỏi lại, chọn Không thì vẫn kết nối; không có thiết bị nào thì không hỏi; tắt Windows và Thoát không hỏi.
- [ ] **Android:** tắt DNS riêng tư, đặt DNS tĩnh là IP máy; duyệt web được.
- [ ] **Steam Deck:** đặt DNS thủ công (ghi lại làm được ở Game Mode hay phải sang Desktop mode, cập nhật hướng dẫn).
- [ ] **Router / TV:** đặt DNS là IP máy; truy vấn hiện trong số thiết bị LAN.
- [ ] **Chrome, Edge, Firefox với Fake SNI:** trang trong preset mở được khi tắt cả hai engine vượt DPI; banner tím hiện ở cả hai chế độ.
- [ ] **`certlm.msc`:** không còn `Ghostline Fake SNI` sau Disconnect, sau `taskkill /F`, sau khởi động lại máy; không còn chứng chỉ Ghostline nào sau gỡ cài đặt.
- [ ] **Wireshark:** không có DNS plain do DoH server, DNS cho LAN hay Fake SNI gây ra (ngoài truy vấn LAN tới cổng 53 của máy).
- [ ] **Mạng Public:** thiết bị khác không vào được (kể cả khi đã bấm Allow ở hộp thoại firewall của Windows); có luật `Ghostline Block Public` khi đang chia sẻ, mất sau Disconnect; gợi ý đổi sang Private hiện ra.
- [ ] **Cổng 53 bị ICS chiếm** (bật chia sẻ Internet): IP đó bị bỏ qua, các IP khác vẫn chạy.

## Kiểm tra thủ công giai đoạn 3 (spec 3 §13)

- [ ] **Bảng xếp hạng máy chủ:** cài mới, Connect → bước 2 quét khoảng 900 máy chủ; Ngắt rồi Connect lại ≤ 5 giây; trang Máy chủ và bước 2 cùng một tổng số; máy chủ `adblock`/`family` ghi *không tự chọn*. Chọn một mức khi đang kết nối → dòng mô tả hiện tiến độ, xong thì máy chủ đang dùng đổi mà không ngắt kết nối.
- [ ] **Hai mạng cùng gateway** (ví dụ hai router đều `192.168.1.1`): mỗi mạng có bảng xếp hạng riêng (mạng thứ hai quét lại từ đầu).
- [ ] **Danh sách DNSCrypt nhúng sẵn:** chạy `go run ./tools/fetchdnscrypt` (tải và kiểm tra chữ ký minisign), `go test ./lists/` phải qua, rồi commit `lists/dnscrypt/`.
- [ ] **Dải IP Cloudflare:** chạy `go run ./tools/gencfranges`, xem lại diff của `internal/cfscan/ranges_v4.txt` rồi commit.
- [ ] **Lookup đầu độc:** trên mạng Viettel, VNPT, FPT, tra một tên miền bị chặn qua DNS nhà mạng và qua Ghostline → thẻ **Bị đầu độc DNS**.
- [ ] **IP Cloudflare:** có ≥ 10 IP dùng được trong ≤ 60 giây; một rule `ip=` tạo từ kết quả mở được một trang thật nằm sau Cloudflare.
- [ ] **Chuyển máy:** xuất trên máy A, nhập trên máy B cài mới → rule, server, ghim, vượt DPI giống nhau; Fake SNI, DNS server cho LAN và chia sẻ proxy vẫn tắt; mật khẩu proxy upstream phải nhập lại.
- [ ] **Tường lửa và antivirus:** quét IP Cloudflare ở mặc định không làm Windows Defender Firewall hay antivirus cảnh báo.
- [ ] **`Ghostline.exe --export x.json`** chạy trong PowerShell: hỏi UAC, ghi được file, in "settings exported to …" (hoặc lỗi) ra console và không mở cửa sổ.

## Kiểm tra thủ công Linux (spec Linux §19.3, L5)

CI đã cài, gỡ và purge gói deb và tar.gz trên runner, và chạy `makepkg` với PKGBUILD. Phần dưới cần máy (hoặc VM) có desktop.

- [ ] **Ubuntu 24.04 GNOME (VM):** cài deb → dịch vụ chạy, mở app từ menu; Connect → `resolvectl query example.com` đi qua Ghostline, kiểm tra rò rỉ sạch; zapret2 mở được site bị chặn; proxy hệ thống GNOME bật/tắt đúng; Fake SNI với Firefox snap và Chrome (có `libnss3-tools`); chia sẻ LAN qua ufw; `apt remove` → DNS, proxy, chứng chỉ, ufw, bảng nft về như trước; CA biến mất khỏi profile Firefox snap (cả sau khi chỉ tắt Fake SNI).
- [ ] **Fedora 41 (VM):** cài rpm; NetworkManager + resolved; firewalld; Fake SNI qua p11-kit; `dnf remove` gỡ sạch.
- [ ] **Arch KDE (VM hoặc máy thật):** build từ PKGBUILD (`makepkg -si`), `systemctl enable --now ghostline` (hoặc nút "khởi động dịch vụ"); proxy KDE; tắt NetworkManager để thử resolv.conf thuần; `pacman -R` gỡ sạch.
- [ ] **AppImage trên distro chưa cài gói:** mở → trang "dịch vụ nền chưa chạy" có nút "cài dịch vụ" → nhập mật khẩu → kết nối được; huỷ hộp thoại mật khẩu → hiện lệnh để chạy trong terminal.
- [ ] **Khởi động cùng hệ thống:** bật → có `~/.config/autostart/ghostline.desktop`; reboot → tự kết nối và app nằm ở khay; tắt → file biến mất.
- [ ] **Rút điện khi đang kết nối** → boot lại → DNS về như cũ (hoặc tự kết nối lại nếu bật khởi động cùng hệ thống).
- [ ] **Steam Deck (tuỳ chọn, khi có máy):** spike §16.4 spec tổng — có `webkitgtk-6.0` và glibc ≥ 2.39 không, kernel có NFQUEUE/`nft_queue` không, `/etc` và `/var` còn sau một lần cập nhật SteamOS không; rồi AppImage → `passwd` → cài dịch vụ → Connect + DPI → Game Mode → reboot. Ghi kết quả vào README (bỏ "chưa kiểm chứng" nếu chạy).

## Kiểm tra thủ công macOS (spec macOS §9)

CI đã chạy `package_test.sh`, `install_test.sh` (cho cả macOS và Linux), `smoke.sh` (cài, kết nối, `kill -9`, dừng, cập nhật, gỡ sạch) và kiểm tra cấu trúc DMG trên runner `macos-26`. Phần dưới cần máy Mac Apple Silicon cá nhân ở mạng nhà, tắt VPN:

- [ ] **Yêu cầu phần cứng & hệ điều hành:** máy Apple Silicon (M1 trở lên) hoặc Intel (`x86_64`) chạy macOS 14 (Sonoma) trở lên; chạy thử `install.sh` trên macOS 13 cũ hơn bị từ chối với thông báo rõ ràng.
- [ ] **Mở DMG tải từ trình duyệt (Gatekeeper):** khi release ký ad-hoc, tải `Ghostline-<ver>-macos-arm64.dmg` bằng trình duyệt, kéo `Ghostline.app` vào `Applications` → gặp cảnh báo Gatekeeper → vào *Cài đặt hệ thống → Quyền riêng tư & Bảo mật → Vẫn mở* → mở được app; bấm **Cài dịch vụ**, nhập mật khẩu qua hộp thoại `osascript` → LaunchDaemon cài và chạy thành công.
- [ ] **Connect / Disconnect & đổi mạng / ngủ thức:** Connect thành công (`scutil --dns` trỏ về `127.0.0.1` / `::1`, không rò rỉ); đổi Wi-Fi hoặc gập máy ngủ rồi mở lại → dịch vụ cập nhật/phục hồi DNS sạch; Disconnect → `networksetup -getdnsservers` trên mọi dịch vụ trả về đúng ban đầu.
- [ ] **Phục hồi sau `kill -9` và khởi động lại máy:** khi đang kết nối, chạy `sudo kill -9 $(pgrep ghostlined)` → `launchd` khởi động lại daemon và DNS được khôi phục; khởi động lại / tắt nguồn đột ngột khi đang kết nối → sau khi khởi động DNS trở về như cũ (hoặc tự kết nối lại nếu bật *Khởi động khi đăng nhập* + *Tự kết nối khi mở*).
- [ ] **Phát hiện VPN giữ DNS (`VPN_OWNS_DNS`) và VPN giữ đường mặc định (`DPI_VPN_ACTIVE`):** bật VPN chiếm DNS trước khi Connect hoặc bật VPN giữa phiên đang kết nối → Ghostline báo `VPN_OWNS_DNS`, không giành DNS của VPN và không làm hỏng cài đặt DNS của VPN khi ngắt. Bật VPN giữ đường mặc định (không chiếm DNS) khi vượt DPI đang chạy → vượt DPI tự tạm dừng (`DPI_VPN_ACTIVE`), tắt VPN thì chạy lại; VPN chia tách tuyến (như Tailscale không dùng exit node) vẫn hoạt động bình thường.
- [ ] **Vượt DPI TUN chọn lọc trên macOS (spec macOS §1 tiêu chí 2, 3):** bật SpoofDPI với một nhóm trang (ví dụ Steam) hoặc tên miền trong danh sách đen → `route -n get <IP trong danh sách>` đi qua `utunN` của SpoofDPI, còn `route -n get <IP ngoài danh sách>` (như `8.8.8.8` hoặc `steamcontent.com`) đi qua card mạng thật (`en0`); gửi UDP tới máy chủ ngoài danh sách (ví dụ server game / `8.8.8.8`), `tcpdump -ni utunN` không thấy gói nào của luồng đó và ping game không đổi.
- [ ] **Khôi phục khi `kill -9 spoofdpi` và khởi động lại khi đổi mạng/ngủ thức (spec macOS §1 tiêu chí 5):** khi SpoofDPI đang chạy, chạy `sudo kill -9 $(pgrep spoofdpi)` → lưu lượng ngoài danh sách không gián đoạn, `utunN` và host route biến mất trong ≤ 5 giây, `ghostlined` tự chạy lại SpoofDPI (tối đa 3 lần trong 10 phút; lần thứ 4 báo `DPI_ENGINE_CRASHED` kèm nút thử lại). Đổi Wi-Fi/Ethernet hoặc gập máy ngủ rồi mở lại → SpoofDPI khởi động lại sạch sẽ không để sót route cũ.
- [ ] **Tự dò và vượt chặn SNI trên mạng nhà (spec macOS §1 tiêu chí 8):** trên mạng gia đình có chặn SNI (tắt VPN), bấm Tự dò hoặc thử từng preset SpoofDPI → ít nhất một chiến lược mở được trang bị chặn (`✓`); nếu Tự dò bị huỷ hoặc không tìm được chiến lược thì danh sách đen trở về đúng nội dung trước đó.
- [ ] **Proxy hệ thống & Application Firewall:** bật proxy + *Dùng cho máy này* → `networksetup -getwebproxy` / `-getsecurewebproxy` / `-getsocksfirewallproxy` trỏ về Ghostline, vào được trang bị chặn SNI qua fragment web, và trở về như cũ sau Disconnect / `kill -9`; bật Application Firewall của macOS + *Chia sẻ LAN* → `socketfilterfw` cho phép Ghostline, thiết bị LAN dùng được proxy, và luật được dọn sạch khi tắt/gỡ.
- [ ] **Gỡ cài đặt sạch sẽ:** xác nhận kéo `Ghostline.app` vào Thùng rác không gỡ LaunchDaemon; dùng **Cài đặt → Gỡ dịch vụ** hoặc chạy `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --uninstall-system --purge` → `launchctl print system/io.github.hashcott.ghostline` báo không còn dịch vụ (exit 113), DNS/proxy/tường lửa về như cũ, các thư mục `/Library/Application Support/Ghostline`, `/Library/Logs/Ghostline`, `/var/run/ghostline` và `/Library/LaunchDaemons/io.github.hashcott.ghostline.plist` bị xoá sạch.

## Cần xác minh trên máy thật (reviewer không kiểm chứng được)

- [ ] **Luật firewall với đường dẫn có dấu cách và chữ có dấu** (`C:\Program Files\…`, `C:\Users\Đức Hạnh\…` cho bản portable): `netsh` tạo đúng luật `Ghostline Proxy` cho exe đó.

- [ ] **Tắt máy khi app đang ẩn ở khay**: Windows gửi `WM_QUERYENDSESSION` tới cửa sổ ẩn, và DNS được trả về trước khi tắt.
- [ ] **Khởi động cùng Windows** (`--autostart` qua Task Scheduler) rồi Connect: watchdog vẫn sống sau khi tác vụ kết thúc (thử `taskkill /F` → DNS khôi phục).
- [ ] **Windows 11 có cấu hình DoH riêng cho từng card mạng**: sau Disconnect, cấu hình DoH ban đầu vẫn còn.
- [ ] **Danh sách đen GoodbyeDPI và zapret2 khi tên người dùng có dấu** (ví dụ `C:\Users\Đức Hạnh`): phạm vi "danh sách đen" hoạt động.
- [ ] **Nhật ký → lưu file** trong WebView2 tải được file `ghostline-log.txt`.
