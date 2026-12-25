# Ghostline trên macOS — Thiết kế

- **Ngày:** 2026-12-25
- **Trạng thái:** Chờ duyệt
- **Phạm vi:** Đưa Ghostline lên macOS 26+ (Apple Silicon), vượt DPI bằng SpoofDPI ở chế độ TUN chọn lọc.
- **Nền:** Dựa trên kiến trúc daemon + GUI của bản Linux (`2026-10-07-ghostline-linux-design.md`, mục 4, 5 và 20). Tài liệu này chỉ ghi phần khác.

Ký hiệu **[đề xuất]** là quyết định do người viết tự chọn, chủ dự án chưa nói tới và có thể đổi. **[đã chốt]** là quyết định của chủ dự án.

## 1. Mục đích

**Cho ai [đã chốt]:** người chơi game trên máy Mac.

**Vấn đề [đề xuất]:** nhà mạng chặn trang và dịch vụ quanh game (cửa hàng, đăng nhập, cộng đồng, Discord). Người dùng cần mở được chúng mà ping trong trận không đổi. Chủ dự án mới xác nhận đối tượng; phần mô tả vấn đề là suy luận.

### Mục tiêu

1. Bấm Connect: DNS cả máy đi qua Ghostline, được mã hoá. Disconnect: DNS trở về đúng như trước.
2. Bật vượt DPI: trang trong danh sách bị chặn mở được ở mọi ứng dụng, kể cả ứng dụng bỏ qua proxy hệ thống.
3. **Traffic không thuộc danh sách không đi qua TUN.** Đây là lý do chọn TUN chọn lọc.
4. Không bao giờ làm mất mạng: crash, `kill -9` hay mất điện đều trả lại DNS và route.
5. Bản Windows và Linux không đổi hành vi.

### Không làm trong bản đầu

- **Fake SNI trên macOS [đề xuất].** Mỗi phiên tạo một chứng chỉ mới, mà macOS thường đòi người dùng xác nhận khi thêm chứng chỉ gốc, nên mỗi lần Connect có thể hiện một hộp thoại. Dùng `certstore.Unsupported`, ẩn trang Fake SNI.
- **DNS server cho LAN (điện thoại, TV, máy chơi game) [đã chốt].** Tính năng này bắt buộc cài CA vào máy (`internal/app/dnsphase.go:92`), mà bản đầu không có kho chứng chỉ. Ẩn trang DNS server. Settings hoặc backup từ máy khác có bật nó thì macOS bỏ qua, không báo lỗi và không ghi đè giá trị.
- **Máy Intel và macOS cũ hơn 26 [đề xuất]**, xem mục 3.
- Tự phát hiện trang bị chặn trong lúc duyệt web (auto-hostlist). SpoofDPI không có; Ghostline chỉ kiểm tra danh sách trang thử.
- Phạm vi DPI "mọi trang". Nó sẽ kéo cả máy chủ game vào TUN.
- Cập nhật một chạm (nút cập nhật mở trang phát hành), App Store, Homebrew chính thức, danh sách chiến lược SpoofDPI tải về có chữ ký.
- Vượt chặn theo IP. Không cách nào trong thiết kế này làm được; cần VPN.

### Coi là thất bại nếu

- Ping hoặc mất gói trong game tăng khi bật Ghostline.
- Máy mất DNS sau khi Ghostline chết hoặc bị gỡ.
- Phải tắt SIP, cài kext hoặc cài Homebrew mới dùng được.

### Tiêu chí thành công

1. Khi đã kết nối và không có VPN giữ DNS, kiểm tra rò rỉ xác nhận truy vấn của hệ thống đi qua Ghostline.
2. Bật DPI: `route -n get <IP trang bị chặn>` trả về `utunN` của SpoofDPI; `route -n get <IP bất kỳ khác>` trả về card mạng thật.
3. Gửi UDP tới một máy chủ ngoài danh sách khi DPI bật: `tcpdump` trên `utunN` không thấy gói nào của luồng đó.
4. `kill -9 ghostlined` khi đang kết nối và đã chạy hơn 10 giây: trong ≤ 5 giây DNS về như cũ, không còn tiến trình SpoofDPI và không còn route của Ghostline.
5. `kill -9 spoofdpi`: trang ngoài danh sách không bị gián đoạn; trang trong danh sách trở về đường thường trong ≤ 5 giây.
6. Rút điện khi đang kết nối: sau khi khởi động lại, DNS về như cũ hoặc tự Connect lại nếu bật cả "khởi động cùng hệ thống" và "tự kết nối".
7. Gỡ Ghostline: DNS, proxy, tường lửa, route, LaunchDaemon đều trở về như trước khi cài.
8. Trên một mạng gia đình có chặn SNI, ít nhất một chiến lược mở được trang bị chặn.

## 2. Cách tiếp cận

### Chọn engine và cách đưa traffic vào

| Cách | Được | Mất |
|---|---|---|
| **SpoofDPI, TUN chọn lọc [đã chốt]** | Gói giả và QUIC; mọi ứng dụng; game không qua TUN | Cách ghép này chưa ai kiểm chứng; phụ thuộc DNS của Ghostline |
| SpoofDPI, TUN toàn bộ | Cách chạy chính thức | Mọi UDP của game đi qua TUN |
| SpoofDPI, chế độ proxy | Ít rủi ro nhất | Bỏ sót ứng dụng không theo proxy hệ thống |
| Proxy sẵn có của Ghostline + `pf` | Không thêm engine | Không có gói giả, không xử lý QUIC |
| `tpws` + `pf` (dự kiến trong spec zapret2) | Có sẵn | Chỉ TCP; dựa vào API NAT của Apple đã có báo cáo lỗi |

zapret2 không hỗ trợ macOS (README của dự án ghi rõ). SpoofDPI được chọn vì có gói giả, xử lý QUIC, có bản cho macOS và còn được phát triển.

**Đường lui sau M0:**

- **Định tuyến chọn lọc không chạy được:** dùng SpoofDPI chế độ proxy. Sửa tài liệu này và xin duyệt lại.
- **Định tuyến chạy nhưng không chiến lược nào mở được trang bị chặn [đã chốt]:** hoãn M2, phát hành bản DNS mã hoá (M1, M3, M4) và ẩn trang DPI. Chế độ proxy không cứu được trường hợp này vì dùng cùng engine.

### Mô hình tiến trình

Giữ daemon root + GUI user như Linux. Chạy cả GUI bằng root bị loại vì đóng GUI là mất bảo vệ. Network Extension bị loại vì cần entitlement của Apple.

## 3. Ràng buộc đã kiểm chứng

Đọc từ mã nguồn và file phát hành SpoofDPI v1.8.2, chưa chạy thử:

- Cả hai file cho macOS ghi `minos 26.0`, nên **chỉ chạy trên macOS 26 trở lên**. Muốn hỗ trợ bản cũ phải tự build SpoofDPI với deployment target thấp hơn.
- Chúng liên kết `/usr/lib/libpcap.A.dylib` của hệ thống. Tài liệu của họ yêu cầu Homebrew, nhưng file phát hành không cần.
- Chữ ký chỉ là ad-hoc. File `spoofdpi` arm64 nặng khoảng 19 MB.
- Khi tắt `auto-configure-network`, chế độ TUN vẫn mở `utun` và in `server started on utunN`, nhưng không đặt địa chỉ và không thêm route.
- Kết nối ra ngoài được ghim vào card mạng bằng `IP_BOUND_IF`, nên không lặp lại vào TUN. Card được chọn **một lần lúc khởi động**.
- Khi không tự cấu hình mạng, TUN từ chối IPv6.
- `utun` và các route qua nó mất khi tiến trình chết (theo chú thích trong mã của họ).
- Nếu không đặt `safe-sni`, nó dò tên lúc khởi động, tối đa 5 giây, khi có dùng gói giả.
- SpoofDPI không nhận biết VPN. TUN được tác giả ghi là thử nghiệm.

**Chỉ Apple Silicon [đề xuất]:** thêm Intel nghĩa là thêm một bản phát hành và máy để thử. Code không được giả định kiến trúc, để thêm sau chỉ cần thêm hash và một job build.

## 4. Kiến trúc

```
Ghostline.app (user)  ──/var/run/ghostline/ctl.sock──▶  ghostlined (root, launchd)
                                                          ├─ DNS 127.0.0.1:53
                                                          ├─ proxy cục bộ
                                                          └─ spoofdpi (tiến trình con) ── utunN
```

- Dùng lại `internal/core`, `internal/rpc`, `internal/rpc/client`, `cmd/ghostlined`. Code đang gắn tag `linux` nhưng chỉ dùng Unix chung (`flock`, vòng đời daemon, GUI client) chuyển sang `linux || darwin`. Phần thật sự của Linux giữ nguyên.
- Thêm `internal/platform/platform_darwin.go`, `Name: "darwin"`, `UsesDaemon: true`. Đây là nơi duy nhất chọn backend macOS.
- Mỗi package giữ quy tắc của dự án: logic trong file không hậu tố, file `_darwin.go` chỉ gọi hệ thống.
- `ghostlined` build được với `CGO_ENABLED=0`. GUI cần cgo và phải build trên macOS.

### Thư mục

| Đường dẫn | Quyền | Nội dung |
|---|---|---|
| `/Library/Application Support/Ghostline/data` | root `0700` | Settings, state, danh sách, khoá |
| `/Library/Application Support/Ghostline/bin` | root `0755` | `ghostlined`, SpoofDPI đã giải nén và kiểm hash |
| `/Library/Logs/Ghostline` | root `0750` | Log |
| `/var/run/ghostline` | root `0755` | Socket, khoá. Mất khi khởi động lại, daemon tự tạo |
| `~/Library/Application Support/Ghostline` | user | Log của GUI |

### Phân quyền

Socket đọc danh tính bằng `LOCAL_PEERCRED`. Cho phép root và thành viên nhóm `admin`. Không tạo nhóm `ghostline` **[đề xuất]**.

### Từng việc theo OS

| Việc | Cách làm trên macOS |
|---|---|
| DNS hệ thống | `networksetup` theo từng network service (mục 5) |
| Theo dõi mạng | Socket định tuyến `AF_ROUTE`, cộng đọc lại DNS hiệu lực định kỳ |
| Thức dậy sau khi ngủ | So đồng hồ thực với đồng hồ đơn điệu; lệch quá ngưỡng thì gọi `onResume` |
| Proxy hệ thống | `networksetup` (web, secure web, SOCKS, danh sách bỏ qua). Chạy bằng root, không cần session-agent |
| Tường lửa | Application Firewall: chỉ khi nó đang bật, cho phép `ghostlined` nhận kết nối; gỡ khi tắt chia sẻ proxy cho LAN. `IsPublicNetwork` trả `false` |
| Định danh mạng | Gateway từ bảng route, MAC từ bảng ARP |
| Tên Wi-Fi | Danh sách mạng đã lưu qua `networksetup`. Tên mạng hiện tại bị macOS che nếu không có quyền vị trí: trả lỗi, giao diện để người dùng tự chọn |
| Tiến trình, ai giữ cổng | `sysctl` cho tiến trình, `lsof` cho cổng. `StopService` không hỗ trợ: chỉ nêu tên tiến trình |
| Bí mật | Dùng lại `secrets.NewFileKey` |
| Khởi động cùng hệ thống | `startup.ServiceManaged`: LaunchDaemon luôn chạy. Tự Connect lúc boot cần cả "khởi động cùng hệ thống" và "tự kết nối", giống Linux |

## 5. DNS và khôi phục

### Backend DNS

- **Snapshot:** với mỗi network service đang bật, lưu ID, tên và danh sách DNS. "Không đặt" (lấy từ DHCP) khác với danh sách rỗng và phải khôi phục đúng thành "không đặt".
- **Apply:** đặt `127.0.0.1`, thêm `::1` khi `v6` bật.
- **Reconcile:** service mới xuất hiện (cắm USB-C, đổi vị trí mạng) được ghi vào snapshot trước, rồi mới áp.
- **StillOurs / Restore:** chỉ khôi phục service vẫn đang trỏ về loopback.
- **RestoreDefault:** không có snapshot thì đưa mọi service đang trỏ loopback về "không đặt".
- **Flush:** `dscacheutil -flushcache` và báo `mDNSResponder` nạp lại.
- **Service của VPN bị bỏ qua:** không ghi DNS vào service do VPN tạo. Xem mục 5.1.

`networksetup` ghi xuống đĩa và còn sau khi khởi động lại, nên việc khôi phục lúc boot là bắt buộc. Đổi lại, nó ổn định qua DHCP và người dùng thấy được trong Cài đặt hệ thống.

Những thứ bỏ qua DNS của Ghostline: iCloud Private Relay, trình duyệt tự bật DoH, profile DNS mã hoá đã cài. Ghi vào phần hạn chế; không tự tắt giúp.

### 5.1 Khi VPN giữ DNS [đã chốt]

Hiện nay kiểm tra rò rỉ chỉ chạy một lần, là bước cuối của Connect; thất bại thì hoàn tác tất cả. Sau đó không gì kiểm tra lại, nên VPN bật giữa chừng thì giao diện vẫn báo "Đã bảo vệ".

- **Lúc Connect:** kiểm tra rò rỉ thất bại và có VPN giữ DNS thì hoàn tác như cũ, nhưng trả mã riêng `VPN_OWNS_DNS` thay cho lỗi rò rỉ chung.
- **Giữa phiên:** chạy lại kiểm tra rò rỉ khi mạng đổi và theo nhịp kiểm tra sức khoẻ. Thất bại (hai lần liên tiếp **[đề xuất]**, để bỏ qua lúc mạng chập chờn) thì chuyển sang trạng thái suy giảm kèm cảnh báo, **không tự ngắt**. Đạt lại thì tự hết cảnh báo.
- **Căn cứ là truy vấn thử, không phải cấu hình đọc được [đề xuất].** VPN có thể giữ DNS bằng resolver bổ sung trong khi resolver chính vẫn là `127.0.0.1`. `scutil --dns` chỉ dùng để biết nguyên nhân có phải VPN không; không phải VPN thì vẫn suy giảm, với thông báo chung.
- Phần giữa phiên bật bằng một cờ trong `platform.Deps`, chỉ macOS đặt. Windows và Linux giữ nguyên hành vi, có test.

Hai tình huống VPN độc lập với nhau:

| VPN | Kết quả |
|---|---|
| Giữ DNS | `VPN_OWNS_DNS`: không Connect được, hoặc suy giảm nếu bật giữa phiên |
| Giữ đường mặc định, không giữ DNS | Vẫn "Đã bảo vệ", vượt DPI tạm nghỉ (`DPI_VPN_ACTIVE`, mục 6.4) |
| Chỉ định tuyến một phần, không giữ DNS | Bình thường |

### 5.2 Các tầng khôi phục

| Tình huống | Cơ chế |
|---|---|
| Disconnect, tắt máy, launchd dừng dịch vụ | `SIGTERM` → ngắt kết nối sạch |
| Daemon crash hoặc `kill -9` | launchd `KeepAlive` chạy lại; việc đầu tiên là khôi phục từ `state.json` |
| Mất điện | `RunAtLoad` lúc boot, khôi phục trước mọi việc khác |
| SpoofDPI còn sót | Không tách process group, để launchd dọn cả nhóm khi daemon chết. Daemon mới kiểm tra lại PID đã ghi và đúng đường dẫn trước khi kill |

launchd không có `ExecStopPost`. Nếu daemon chết trong 10 giây đầu, launchd hoãn chạy lại, nên lúc đó khôi phục có thể chậm tới khoảng 10 giây. Chấp nhận.

## 6. Vượt DPI

### 6.1 Luồng

```
App hỏi store.steampowered.com
  → Ghostline phân giải qua DNS mã hoá
  → tên nằm trong danh sách: bỏ AAAA, thêm route <IPv4> → utunN
  → trả lời app
App kết nối <IPv4>:443 → utunN → SpoofDPI (chia nhỏ, gói giả) → card mạng → Internet
Mọi thứ khác → card mạng → Internet
```

### 6.2 Engine `spoofdpi`

Package `internal/dpi/spoofdpi`, theo interface `dpi.Engine` hiện có.

- Nhúng file `spoofdpi` arm64 của bản **v1.8.2**, ghim SHA-256 của file sau giải nén. `tools/fetchdpi` tải từ release và đối chiếu `checksums.txt`. Kèm giấy phép Apache-2.0 trong `assets` và `NOTICE`.
- Tham số cố định: `--clean` (không đọc file cấu hình của máy), `--app-mode tun`, `--no-tui`, `--ipv6=false`, `--desync-safe-sni <tên>`. Không bật `auto-configure-network`.
- Chiến lược có sẵn trong code, giống GoodbyeDPI **[đề xuất]**, xếp nhẹ trước:

| ID | Tên | TLS | QUIC |
|---|---|---|---|
| `s-split` | Nhẹ | Chia theo SNI | Chặn, trình duyệt về TCP |
| `s-disorder` | Vừa | Chia khối, đảo thứ tự | Chặn |
| `s-fake` | Mạnh | Chia theo SNI, gói giả trước | Gói giả |
| `s-fake-disorder` | Rất mạnh | Chia khối, đảo thứ tự, gói giả trước | Chặn |

  Tham số cụ thể là giá trị khởi đầu, chốt sau M0.
- Tham số người dùng tự gõ: chỉ nhận cờ `--desync-*` trong danh sách cho phép, có kiểm tra giá trị. Cờ mạng, file, DNS và chế độ bị từ chối, vì engine chạy bằng root.
- Phạm vi luôn là danh sách. `Scope` trong settings bị bỏ qua trên macOS và không bị ghi đè.

### 6.3 Định tuyến chọn lọc

Một thành phần dùng chung (logic) cộng một file `_darwin.go` (thao tác route), đóng vai `dpi.Interceptor` trên macOS.

**Khởi động**

1. Card đi Internet mặc định là đường hầm VPN thì không chạy, trả `DPI_VPN_ACTIVE`. VPN chỉ định tuyến một phần (như Tailscale không dùng exit node) thì vẫn chạy.
2. Chạy SpoofDPI, đọc tên `utunN` từ dòng `server started on`. Không đoán bằng cách so danh sách interface.
3. Đặt cho `utunN` một cặp địa chỉ không trùng mạng nào trên máy và bật nó lên.
4. Bảo đảm socket ghim card vẫn ra được Internet. Nếu M0 cho thấy cần default route theo phạm vi (scoped), thêm nó và ghi vào state để gỡ.
5. Xoá cache DNS hệ thống, để app hỏi lại và Ghostline thấy IP.

`Ready` chỉ trả `true` khi xong bước 3–4. Nó được chờ tới 8 giây, vì mốc 2 giây chung của `Manager` có thể chưa đủ.

**Theo dõi DNS**

- Thêm một hook tuỳ chọn vào `engine.handle`, gọi **trước khi trả lời**, cho mọi câu trả lời: từ upstream, từ cache và từ rule `ip=`. `nil` trên Windows và Linux.
- Tên khớp khi trùng hoặc là tên miền con của một mục trong danh sách. Xét tên được hỏi, nên CNAME vẫn đúng.
- Khi khớp và SpoofDPI đang chạy:
  - A: thêm route cho từng IPv4, xong mới trả lời.
  - AAAA: trả rỗng (`NOERROR`), vì TUN từ chối IPv6.
  - HTTPS/SVCB: bỏ `ipv6hint`, thêm route cho `ipv4hint`.
- SpoofDPI không chạy thì hook không sửa gì.
- Chỉ gắn vào `engine.handle` (truy vấn của máy này), không gắn vào đường phục vụ LAN.
- Thêm route lỗi thì vẫn trả lời bình thường và ghi log. Không bao giờ làm hỏng DNS vì DPI.

**Không bao giờ thêm route cho:** loopback, dải riêng, link-local, multicast, gateway, địa chỉ của máy, máy chủ DNS mà Ghostline đang dùng. Một câu trả lời DNS giả không được phép kéo mạng nội bộ vào TUN.

**Vòng đời route:** giữ tới khi DPI dừng hoặc mạng đổi, vì gỡ route sẽ cắt kết nối đang chạy. Tối đa 4096 route, đầy thì bỏ route cũ nhất.

**Đổi danh sách:** thêm mục có hiệu lực từ lần hỏi DNS sau (xoá cache DNS hệ thống ngay). Bỏ mục thì gỡ route của các IP không còn mục nào dùng.

**Dừng và dọn:** kill SpoofDPI (route qua `utunN` mất theo), gỡ scoped route nếu đã thêm, xoá cache DNS. Gọi lại nhiều lần không lỗi.

### 6.4 Đổi mạng, ngủ, engine chết

- Card mặc định hoặc gateway đổi, hoặc máy thức dậy: khởi động lại SpoofDPI và xoá mọi route cũ. Không đổi thì không khởi động lại, để khỏi cắt kết nối.
- VPN bật giữa chừng và chiếm đường mặc định: dừng DPI, hiện `DPI_VPN_ACTIVE`. VPN tắt thì chạy lại.
- SpoofDPI chết: chạy lại, tối đa 3 lần trong 10 phút. Quá mức thì tắt cho phiên này và cảnh báo.

### 6.5 Danh sách trang

- Dùng file blacklist hiện có.
- Thêm **nhóm có sẵn [đề xuất]**: Steam, Discord, YouTube, X. Bật nhóm là thêm các tên miền của nó vào danh sách. Tên miền trong nhóm phải được kiểm tra khi làm M2, không chép từ trí nhớ.
- Nhóm Steam **không gồm máy chủ tải game**, để tải nặng đi thẳng. Người dùng có thể tự thêm.
- Trang thử mặc định trên macOS thêm `store.steampowered.com`.
- Danh sách rỗng mà bật DPI: UI mời chọn nhóm, vì nếu không DPI chẳng làm gì.

### 6.6 Tự dò

Dùng lại vòng lặp của `Autotune`. Bốn điểm khác:

- Trang thử bị chặn phải nằm trong danh sách trước khi thử, nếu không phép thử không đi qua TUN. Thêm nhóm của trang đó, hoặc chính tên miền nếu không thuộc nhóm nào. Không dò được chiến lược thì trả danh sách về như cũ.
- Không có engine dự phòng. Hết chiến lược thì báo `AUTOTUNE_NO_PRESET`, và nói rõ trang có thể bị chặn theo IP.
- `Prober` hiện dùng resolver của hệ thống (`internal/core/core.go:154`), nên câu trả lời từ cache hệ thống không qua hook và không có route. Trên macOS nó dùng `Engine.Resolve`, chỉ lấy IPv4.
- `Autotune` hiện chỉ coi lỗi ở bước TLS là thất bại (`internal/app/autotune.go:93`). TUN hỏng gây lỗi ở bước DNS hoặc TCP sẽ bị lưu thành chiến lược tốt. Trên macOS, chiến lược chỉ đạt khi mọi trang thử qua được bước TLS.

### 6.7 Thay đổi code dùng chung

- `store`: thêm `EngineSpoofDPI` và phần settings riêng (chiến lược, tham số tự gõ). Không tăng phiên bản settings.
- `MigrateSettings` giữ giá trị `spoofdpi`.
- `startDPI`, `planFor`, `Autotune` đang ghi cứng zapret2 và đường lui GoodbyeDPI. Đổi: engine trong settings không có trên OS này thì dùng engine mặc định do `platform.Deps` khai báo (Windows và Linux: zapret2; macOS: SpoofDPI), không lấy engine đầu danh sách vì trên Windows đó là GoodbyeDPI; chỉ lui về GoodbyeDPI khi OS có nó. Windows và Linux giữ nguyên kết quả, có test chứng minh.
- Backup nhập từ OS khác vẫn hợp lệ.

## 7. Giao diện

- Dùng lại toàn bộ giao diện. Khác biệt chữ nằm trong `vi.darwin.json` và `en.darwin.json`; component không rẽ nhánh theo OS.
- **Trang DPI:** ẩn chọn engine, phạm vi, loại trừ antivirus, auto-hostlist. Hiện nhóm trang, danh sách, chiến lược, trạng thái TUN và số route.
- **Ẩn trang Fake SNI và DNS server**, theo khả năng do backend báo, không theo tên OS.
- **Cửa sổ:** dùng nút đóng/thu nhỏ gốc của macOS thay thanh tiêu đề tự vẽ.
- **Khay:** biểu tượng trên thanh menu, dạng template để hợp nền sáng/tối. Đóng cửa sổ thì ở lại thanh menu nếu bật *close to tray*.
- **Dịch vụ:** trang `DAEMON_UNREACHABLE` có nút cài/khởi động; bấm thì macOS hỏi mật khẩu quản trị. Cài đặt có nút "Gỡ dịch vụ".

Mã lỗi mới, có đủ tiếng Việt và tiếng Anh:

| Mã | Khi nào | Người dùng thấy |
|---|---|---|
| `VPN_OWNS_DNS` | VPN giữ DNS lúc Connect hoặc giữa phiên | DNS đang do VPN quản lý; tắt VPN hoặc tắt DNS của VPN để dùng Ghostline |
| `DPI_VPN_ACTIVE` | VPN giữ đường mặc định | Traffic đã qua VPN, vượt DPI tạm nghỉ |
| `DPI_ROUTE_FAILED` | Không đặt được địa chỉ hoặc route cho TUN | Không bật được; DNS mã hoá vẫn chạy |
| `DPI_ENGINE_CRASHED` | Quá số lần chạy lại | DPI đã tắt cho phiên này, kèm nút thử lại |

## 8. Cài đặt, đóng gói, phát hành

- **Cách cài chính [đã chốt]:** một dòng lệnh, theo kiểu script của `manta-db/manta`:

  ```sh
  curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
  ```

  Chi tiết ở mục 8.1.
- **File phát hành:** `Ghostline-<ver>-macos-arm64.dmg` chứa `Ghostline.app`; `ghostlined` nằm trong app. Script dùng chính file này; người dùng cũng có thể tải và kéo thả.
- **Cài dịch vụ:** GUI xin quyền quản trị rồi chạy `ghostlined --install-system`. Lệnh sao chép `ghostlined` vào thư mục root sở hữu, kiểm hash, ghi `/Library/LaunchDaemons/io.github.hashcott.ghostline.plist` (`RunAtLoad`, `KeepAlive`) và nạp nó. LaunchDaemon không bao giờ trỏ vào file user ghi được. Chạy lại với bản mới là cập nhật.
- **Gỡ:** `ghostlined --uninstall-system [--purge]`, có nút trong Cài đặt. Kéo app vào Thùng rác **không** gỡ dịch vụ; tài liệu phải nói rõ.
- **Ký [đề xuất]:** quy trình hỗ trợ cả hai. Có secret Apple Developer ID thì ký và notarize. Không có thì ký ad-hoc. File tải bằng `curl` không bị gắn cờ cách ly, nên cài bằng script dự kiến không gặp cảnh báo lần mở đầu (kiểm chứng ở M0). Người tải DMG bằng trình duyệt vẫn gặp, và trang tải hướng dẫn mở trong *Quyền riêng tư & Bảo mật*. Bản beta có thể ra khi chưa có tài khoản.
- Thêm file DMG vào `SHA256SUMS` đã ký. Trang tải bỏ dòng "chưa có bản cho macOS" và hiện lệnh cài kèm nút sao chép.
- Tài liệu: README, hai bản hướng dẫn, `docs/platforms.md` (thêm cột macOS), checklist phát hành, NOTICE.
- Bản phát hành dự kiến: **v0.9.0**, ra beta trước **[đề xuất]**.

### 8.1 Nhánh macOS của `install.sh`

Nhánh `feat/one-line-install` đang làm `site/install.sh` cho Linux và `site/install.ps1` cho Windows (spec `2026-12-25-ghostline-one-line-install-design.md` trên nhánh đó), và để macOS lại cho bản này. **macOS thêm một nhánh vào chính `site/install.sh`, không có script riêng**, nên mọi người dùng Mac và Linux dán cùng một lệnh. Theo các quy ước của spec đó: lấy phiên bản từ chuyển hướng `/releases/latest`, đối chiếu `SHA256SUMS`, tin nhắn tiếng Anh, `sudo` chỉ cho bước cài, toàn bộ nằm trong một hàm gọi ở dòng cuối, biến `GHOSTLINE_RELEASES_URL` và `GHOSTLINE_VERSION`.

Riêng cho macOS:

1. Kiểm tra trước khi tải: macOS 26+, Apple Silicon (kể cả khi shell chạy qua Rosetta). Không đạt thì nói rõ lý do và dừng.
2. Release không có file cho Mac thì báo đúng như vậy. Người thử bản beta phải đặt `GHOSTLINE_VERSION`, vì `latest` bỏ qua bản beta.
3. Chép app ra khỏi DMG xong mới thay bản cũ trong `/Applications`, để lỗi giữa chừng không làm mất app đang có.
4. Gọi `sudo` một lần, chỉ cho `ghostlined --install-system`, và nói trước vì sao cần mật khẩu. Người dùng từ chối thì app vẫn được cài, và cửa sổ có nút cài dịch vụ.
5. Chạy lại là cập nhật. Đang kết nối thì dịch vụ ngắt sạch, trả DNS, rồi khởi động bản mới.

Gỡ bằng nút trong Cài đặt hoặc `ghostlined --uninstall-system`, không qua script, giống spec kia. Nếu nhánh đó chưa vào `main` khi làm M4 thì chờ hoặc gộp nó trước.

## 9. Kiểm thử

**Unit (mọi OS):** snapshot/khôi phục DNS với `networksetup` giả, gồm "không đặt" khác danh sách rỗng; khớp tên miền; hook DNS với A, AAAA, HTTPS, CNAME, cache, rule `ip=`; IP cấm thêm route; giới hạn 4096; bỏ mục có IP dùng chung; kiểm tra tham số; chọn engine theo OS; khởi động lại khi đổi mạng; giới hạn chạy lại.

**CI, job `macos` (runner macOS 26, arm64):** lint, test, build app và `ghostlined`, `go vet` chéo, `depcheck` thêm luật cho darwin (không lẫn code Windows/Linux). Job Windows và Linux thêm type-check `GOOS=darwin` cho phần không cần cgo.

**Integration bằng root trên runner:** áp và trả DNS thật; `kill -9` daemon; SpoofDPI + route chọn lọc theo tiêu chí 2, 3, 5; chạy `site/install.sh` với DMG vừa build (cài, cài đè, sai checksum), rồi gỡ. Runner không bị chặn DPI, nên chỉ chứng minh định tuyến và khôi phục.

**Thủ công, trên máy Mac cá nhân và mạng gia đình, tắt VPN:** tiêu chí 6 và 8; đổi Wi-Fi, ngủ/thức; bật/tắt VPN; Steam, Discord, một game online có đo ping trước và sau; Application Firewall bật; mở app chưa notarize.

**Người và máy thử: chưa có.** Cần một máy Mac cá nhân Apple Silicon ở mạng nhà có chặn SNI. Thiếu nó thì M2 không thể coi là xong. Phần định tuyến và khôi phục phải thử trên cả macOS 26 và 27.

**Không thử trên máy do công ty quản lý.** Phần mềm bảo mật và VPN trên đó làm sai kết quả, và đổi route bằng root có thể gây cảnh báo.

## 10. Các chặng

Mỗi chặng có plan riêng. Sau mỗi chặng, bản Windows và Linux vẫn phát hành được.

| Chặng | Nội dung | Xong khi |
|---|---|---|
| **M0. Thử** | Code bỏ đi. Trên runner macOS: SpoofDPI không tự cấu hình + route tự thêm; có cần scoped route không; `kill -9`; app ký ad-hoc tải bằng `curl` có mở được không. Trên máy thật: `spoofdpi probe` và từng chiến lược với trang bị chặn | Có câu trả lời cho từng điểm; chốt tham số chiến lược hoặc chuyển sang đường lui |
| **M1. Daemon, DNS, khôi phục** | `platform_darwin`, launchd, RPC, backend DNS, xử lý VPN giữ DNS (5.1), theo dõi mạng, ngủ/thức. Điều khiển bằng CLI | Tiêu chí 1, 4 (phần DNS), 6 |
| **M2. Vượt DPI** | Engine, định tuyến chọn lọc, hook DNS, tự dò, nhóm trang | Tiêu chí 2, 3, 4, 5, 8 |
| **M3. GUI và tích hợp** | App, thanh menu, chữ, nút dịch vụ, proxy hệ thống, tường lửa, định danh mạng | Dùng được đầy đủ không cần Terminal |
| **M4. Đóng gói** | DMG, nhánh macOS của `site/install.sh`, ký, CI phát hành, trang tải, tài liệu | Tiêu chí 7; phát hành beta |

M0 đi trước M2 bắt buộc. M1 không phụ thuộc M0 nên làm được ngay cả khi chưa có người thử. Nếu M2 bị hoãn, M3 và M4 vẫn đi tiếp.

## 11. Rủi ro

| Rủi ro | Cách xử lý |
|---|---|
| TUN chọn lọc không chạy như đọc từ code | M0 trước; đường lui là chế độ proxy |
| Nhà mạng chặn theo IP | Không khắc phục được; M0 đo bằng `probe`, UI nói rõ |
| Trang bị chặn dùng chung IP CDN với dịch vụ khác | Luồng tới IP đó cũng qua TUN và vẫn chạy. Kết nối đang mở tới đúng IP đó có thể đứt một lần khi thêm route |
| App tự dùng DoH hoặc IP ghi cứng | Không thấy tên nên không vượt được; ghi vào hạn chế |
| SpoofDPI đổi tham số giữa các bản | Ghim phiên bản; test khởi động engine thật trong CI trước khi nâng |
| Dòng log `server started on` thay đổi | Cùng test trên bắt được |
| Mạng chỉ có IPv6 | Không hỗ trợ DPI trong bản đầu; DNS vẫn chạy |
| Người dùng tắt mục chạy nền trong Cài đặt hệ thống | Daemon nhận `SIGTERM` và trả DNS; GUI hiện trang khởi động dịch vụ |

## 12. Để người làm tự quyết

- Gọi `networksetup`/`route` hay dùng syscall, miễn thoả tiêu chí và giữ `ghostlined` không cần cgo.
- Chia file, tên hàm, cách ghép Runner và Interceptor để chia sẻ tên `utunN`.
- Chu kỳ đọc lại DNS (phát hiện thay đổi trong ≤ 5 giây) và ngưỡng phát hiện thức dậy.
- Cách chọn cặp địa chỉ cho TUN.
- Bố cục chi tiết trang DPI, trong khuôn khổ giao diện hiện có.

## 13. Trạng thái bàn giao (2026-12-25)

Xoá mục này khi thiết kế được duyệt.

**Đã xong:** khảo sát, chọn cách tiếp cận, một lượt phản biện độc lập đã đưa vào tài liệu. Chưa viết dòng code nào, chưa chạy SpoofDPI. Mục 5.1 và 8.1 viết sau lượt phản biện.

**Chủ dự án đã chốt:** đối tượng là người chơi game; engine SpoofDPI; TUN chọn lọc; cài bằng một dòng lệnh; ẩn DNS server cho LAN ở bản đầu; cách xử lý khi VPN giữ DNS; không vượt được DPI thì phát hành bản DNS mã hoá trước.

**Duyệt:** chủ dự án trả lời "ok" ngày 2026-12-25.

**Bước tiếp theo:** chủ dự án xem plan M1 (`docs/superpowers/plans/2026-12-25-ghostline-macos-m1.md`) và chọn cách thực hiện. M0 chưa có plan. Không viết code sản phẩm trước khi plan được duyệt.

**Số liệu để khỏi tra lại (SpoofDPI v1.8.2, commit `67caeaa`)**

| File | SHA-256 |
|---|---|
| `spoofdpi_1.8.2_darwin_arm64.tar.gz` (khớp `checksums.txt`) | `3b6f9a14b837ab157cb20c9fa36434535a7101067cd866f2e2cbc509061dab09` |
| `spoofdpi` arm64 sau giải nén | `fba6eebe87468a3d583578e8f3cbcf45781f96e7598482e553d3f8f9c61e0925` |

**Chỗ cần đọc trong mã SpoofDPI:** `internal/cmd/serve/server.go` (khởi động khi không tự cấu hình mạng), `internal/netconfig/netconfig_darwin.go` (route, ghim card mạng), `internal/proxy/tun/tun.go` (từ chối IPv6).

**Chỗ phải sửa trong Ghostline:** `internal/dpi/manager.go:233` (`autoHostlistName` chưa có cho darwin, lỗi biên dịch đầu tiên), `internal/app/dpi.go` và `internal/app/autotune.go` (ghi cứng zapret2 và GoodbyeDPI), `internal/engine/engine.go:253` (nơi gắn hook DNS), `internal/store/settings.go:386` (`MigrateSettings` đổi engine lạ thành zapret2).
