<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline logosu">

# Ghostline

**Windows, Linux ve macOS için tek tıkla şifreli DNS ve DPI atlatma.**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-inactive-dark.svg"><img src="../docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-inactive-dark.svg"><img src="../docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="README.es.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/es-inactive-dark.svg"><img src="../docs/images/languages/es-inactive-light.svg" alt="Español" height="32"></picture></a>
  <a href="README.de.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/de-inactive-dark.svg"><img src="../docs/images/languages/de-inactive-light.svg" alt="Deutsch" height="32"></picture></a>
  <a href="README.ja.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ja-inactive-dark.svg"><img src="../docs/images/languages/ja-inactive-light.svg" alt="日本語" height="32"></picture></a>
  <br>
  <a href="README.ko.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ko-inactive-dark.svg"><img src="../docs/images/languages/ko-inactive-light.svg" alt="한국어" height="32"></picture></a>
  <a href="README.fr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/fr-inactive-dark.svg"><img src="../docs/images/languages/fr-inactive-light.svg" alt="Français" height="32"></picture></a>
  <a href="README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-inactive-dark.svg"><img src="../docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-active-dark.svg"><img src="../docs/images/languages/tr-active-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/tr-dark.svg"><img src="../docs/images/website/tr-light.svg" alt="Web Sitesi ve İndir" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline, yerel bir şifreli DNS sunucusu (`127.0.0.1` / `::1`) çalıştırarak sorguları **DoH, DoT, DoQ veya DNSCrypt** üzerinden doğrulanmış en hızlı çözümleyiciye iletir. Ağlar derin paket incelemesi (DPI) ile şifreli bağlantılara müdahale ettiğinde Ghostline, şifreli DNS'i paket içi, hash doğrulamalı DPI atlatma motorlarıyla (**zapret2**, **GoodbyeDPI** veya macOS'ta **SpoofDPI** seçici TUN) ve otomatik web parçalamayla birleştirir. Her şeyden önce, bir çökme, antivirüs karantinası veya elektrik kesintisi sonrasında bile **orijinal DNS ayarlarınızı her zaman geri yükleyecek** şekilde tasarlanmıştır.

> ⚖️ Ghostline'ı indirerek veya kullanarak [Sorumluluk Reddi](#sorumluluk-reddi) metnini ve [GPL-3.0 lisansını](../LICENSE) kabul etmiş olursunuz. Ghostline gizlilik, güvenlik ve araştırma amacıyla geliştirilmiştir; yasalara uygun kullanımdan siz sorumlusunuz.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline Basit arayüz">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline Tam arayüz">
</p>

## 📦 Kurulum ve Güncelleme

### Tek satırda kurulum

**Windows 10 / 11 (x64)** — PowerShell'de:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) ve macOS (Apple Silicon, macOS 26+)** — Terminal'de:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Linux veya macOS'ta belirli bir beta sürümünü kurmak için:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Her iki betik de kurulumdan önce SHA-256 doğrulamasını `SHA256SUMS` dosyasına göre yapar ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Manuel indirmeler

Otomatik algılanan yükleyiciyi **[İndirme sayfasından](https://hashcott.github.io/ghostline/)** edinin veya **[GitHub Releases](https://github.com/hashcott/ghostline/releases)** üzerinden seçin:

| Platform | Paket | Notlar |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Yükleyici tek tıkla uygulama içi güncellemeleri destekler; taşınabilir sürüm verileri `data\` klasöründe tutar |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Tek tıkla parolasız uygulama içi güncellemeler için `/Applications` klasörüne sürükleyin |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Diğer Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | `sudo ./install.sh`, `makepkg -si` veya `chmod +x *.AppImage` çalıştırın |

### Güncelleme

- **macOS (`/Applications/Ghostline.app`) ve Windows (yükleyici):** yeni bir sürüm yayınlandığında Ghostline uygulama içi bir güncelleme penceresi gösterir — indirmek, `ed25519` + SHA-256 (macOS'ta ek olarak `codesign`) doğrulaması yapmak, kurmak, yeniden başlatmak ve otomatik olarak yeniden bağlanmak için **Şimdi Güncelle** düğmesine tıklayın.
- **Linux:** pencere doğrudan paket indirme düğmesinin yanı sıra kurulum türünüze (`.deb`, `.rpm`, `tar.gz`, `AppImage` veya `PKGBUILD`) özel tek satırlık kopyalanabilir bir güncelleme komutu gösterir.

Tüm kurulum, doğrulama, sorun giderme ve kaldırma adımları **[Kurulum ve Güncelleme](../docs/start/install-and-update.md)** belgesinde yer alır.

## ⚡ Neden Ghostline

| | Ghostline | Varsayılan İS DNS'i | Geleneksel VPN |
| --- | --- | --- | --- |
| **Şifreli DNS** | Sistem genelinde DoH, DoT, DoQ ve DNSCrypt | Düz metin UDP 53 numaralı bağlantı noktası (İSS tarafından görülebilir ve sahtelenebilir) | Şifreli, VPN sağlayıcısına bağlı |
| **Oyun ve indirme gecikmesi** | **Doğal hız** — doğrudan yönlendirme (macOS'taki seçici TUN, `steamcontent.com` ve oyunları hariç tutar) | Doğal hız | Ekstra atlama ve bant genişliği kısıtlaması |
| **SNI / DPI müdahalesi** | Yerleşik **zapret2**, **GoodbyeDPI**, **SpoofDPI** ve proxy parçalama | Engellenir / sıfırlanır | Uzak tünel üzerinden aşılır |
| **DNS güvenlik ağı** | Windows'ta **5 katmanlı kurtarma**; Linux ve macOS'ta `systemd` / `launchd` geri yüklemesi | Yok | Kill-switch yerel ağı/interneti kilitleyebilir |
| **Gizlilik ve maliyet** | **Ücretsiz, açık kaynak (GPL-3.0), sıfır telemetri** | İSS sorguları kaydeder | Abonelik ve sağlayıcıya güven gerektirir |

## ✨ Özellikler

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Sunucular"><br><b>Akıllı Sunucu Seçici</b>: DoH, DoT, DoQ ve DNSCrypt çözümleyicilerini paralel olarak tarar, zehirlenmiş yanıtları eler ve her ağ için en hızlı sağlıklı sunucuları hatırlar.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI atlatma"><br><b>Hash Doğrulamalı DPI Atlatma</b>: İmzalı günlük stratejiler + otomatik ayar ile paket içi <b>zapret2</b> ve <b>GoodbyeDPI</b> (Windows/Linux) ve oyunların doğal ping değerinde kalması için hazır gruplara (Steam, Discord, YouTube, X) sahip <b>SpoofDPI</b> seçici TUN (macOS).</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Yerel Proxy ve Otomatik Parçalama</b>: Otomatik TLS ClientHello bölme, sistem proxy entegrasyonu ve QR kod aracılığıyla Wi-Fi LAN paylaşımı sunan HTTP/HTTPS/SOCKS4/5 proxy.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Kurallar ve listeler"><br><b>Kurallar ve Topluluk Listeleri</b>: Engelleme, izin verme, sahte DNS, parçalama veya üst proxy üzerinden yönlendirme yapın. Zamanlanmış güncellemelerle hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box veya CIDR listelerini içe aktarın.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS sunucusu"><br><b>Ev LAN DNS Sunucusu</b> <i>(Windows ve Linux)</i>: Wi-Fi ağınızdaki telefonlar, TV'ler, konsollar ve yönlendiricilerle 53 numaralı bağlantı noktası veya DoH üzerinden şifreli DNS paylaşın; QR kurulum sayfası ve iOS profiliyle birlikte.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows ve Linux, isteğe bağlı)</i>: Bağlantı kesildiğinde kaldırılan dar kapsamlı bir yerel sertifika kullanarak uyumlu CDN'ler arkasındaki seçili alan adları için domain fronting sağlar.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS Sorgulama"><br><b>Tanılama Araçları</b>: Zehirlenme tespitli çok kaynaklı DNS sorgulama, gelişmiş sunucu değerlendirici (gecikme, kayıp, DNSSEC, reklam filtreleme) ve DNS stamp okuyucu/oluşturucu.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare IP bulucu"><br><b>Cloudflare Temiz IP Bulucu</b>: Cloudflare aralıklarında gerçek gecikmeyi ve indirme hızını ölçer ve temiz IP'leri kullanıma hazır <code>ip=</code> kurallarına dönüştürür.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ İnternetiniz Hiç Kesilmez</b><br>Her değişiklikten önce orijinal DNS'in anlık görüntüsünü alır. Windows'ta 5 kurtarma katmanı (temiz bağlantı kesme, izleme süreci, başlangıçta geri yükleme, oturum açma görevi, SYSTEM Ağ Koruması); Linux ve macOS'ta <code>systemd</code> ve <code>launchd</code> kurtarması.</td>
<td width="50%" valign="top"><b>🚀 Tek Tıkla Uygulama İçi Güncellemeler</b><br><code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code> ile doğrulanan, canlı ilerleme göstergeli uygulama içi güncelleme penceresi. macOS ve Windows'ta otomatik olarak yeniden başlatır ve yeniden bağlanır; Linux'ta doğrudan indirme ve tek satırlık kopyalanabilir komut sunar.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 Dil ve RTL Desteği</b><br>Vietnamca, İngilizce, Çince (Basitleştirilmiş/Geleneksel), Japonca, Korece, Avrupa dilleri ve tam Arapça RTL düzeni dahil 14 dilde tam yerel arayüz ve sistem tepsisi/menü çubuğu yerelleştirmesi.</td>
<td width="50%" valign="top"><b>🔐 Kriptografik Güven</b><br>Günlük sunucu ve strateji listeleri <code>ed25519</code> ile imzalanır; DNSCrypt çözümleyicileri <code>minisign</code> ile doğrulanır; paket içi DPI motorları her başlatmadan önce sabitlenmiş SHA-256 özetlerine karşı denetlenir.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Güvenli Yedekleme ve Geri Yükleme</b><br>Ayarları, kuralları, listeleri ve özel sunucuları tek bir taşınabilir JSON dosyasına dışa aktarın. Gizli anahtarlar ve makineye bağlı değerler asla dışa aktarılmaz; içe aktarmalar Fake SNI veya LAN paylaşımını asla gizlice etkinleştirmez.</td>
<td width="50%" valign="top"><b>🖥️ Basit ve Tam Modlar</b><br>Günlük kullanım için tek düğmeli kompakt Basit görünüm; gerçek zamanlı gecikme grafikleri, sistem tepsisi/menü çubuğu hızlı kontrolleri ve yalnızca RAM'de tutulan canlı sorgu günlükleriyle genişletilebilir Tam kontrol paneli.</td>
</tr>
</table>

## 🎬 Video Tanıtımı

Bağlanma, koruma düzeyleri, sunucular, DPI atlatma, proxy, kurallar, LAN DNS + iPhone kurulumu, Fake SNI, tanılama araçları ve yedeklemeyi kapsayan 3 dakikalık sesli tur. Sesli tam video için önizlemeye tıklayın ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline video tanıtımı (tam video için tıklayın)"></a>
</p>

## 🔒 Gizlilik

Ghostline **hiçbir telemetri, hesap veya analiz aracı olmadan** tamamen cihazınızda çalışır. Ziyaret edilen alan adları ve proxy hedefleri asla diske yazılmaz (canlı sorgu ve bağlantı günlükleri yalnızca RAM'de tutulur). Ağ isteklerinin ve güvenlik garantilerinin tam listesi için **[PRIVACY.md](../PRIVACY.md)** dosyasına bakın.

## 📚 Belgeler

| Belge | Genel Bakış |
| --- | --- |
| [Belge Dizini](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Tüm Ghostline kılavuzlarının ve teknik referansların tam haritası |
| [Hızlı Başlangıç](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | İlk çalıştırma, tek tıkla bağlanma, engellenen siteleri düzeltme ve acil durum DNS geri yüklemesi |
| [Kurulum, Güncelleme ve Kaldırma](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Sistem gereksinimleri, paketler, SHA-256 doğrulama, uygulama içi otomatik güncelleme ve temiz kaldırma |
| [Kullanım Kılavuzu](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Her ekranın, DPI atlatma, proxy, kurallar, LAN DNS, Fake SNI ve araçların ayrıntılı anlatımı |
| [Mimari ve Güvenlik Ağı](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Veri akışı, 5 katmanlı Windows / systemd / launchd kurtarma, kaynaktan derleme ve proje yapısı |
| [Platform Matrisi](../docs/platforms.md) | Windows, Linux ve macOS genelindeki tüm İS'ye özgü uygulamaların geliştirici haritası |
| [Gizlilik Politikası](../PRIVACY.md) | Sıfır telemetri taahhüdü, yerel veri depolama ve imzalı liste doğrulaması |
| [Katkıda Bulunma](../CONTRIBUTING.md) ve [Güvenlik](../SECURITY.md) | Hata bildirme, çeviri/PR katkısı yapma ve güvenlik açıklarını sorumlu biçimde bildirme |

## ⚠️ Bilinen Sınırlamalar

- **macOS:** Apple Silicon (M1+) üzerinde macOS 26+ gerektirir; Fake SNI ve LAN DNS sunucusu macOS'ta yer almaz; oyun trafiğinin TUN dışında kalması için SpoofDPI yalnızca kara liste (IPv4) modunda çalışır; sorgular Ghostline'ı atlıyorsa iCloud Özel Geçişi'ni (Private Relay) / tarayıcının yerleşik Güvenli DNS özelliğini kapatın. `Ghostline.app` dosyasını Çöp Kutusu'na sürüklemek LaunchDaemon'u kaldırmaz — önce **Ayarlar → Hizmeti kaldır** yoluyla kaldırın.
- **Windows:** sürümler henüz Authenticode ile imzalanmamıştır (SHA-256 doğrulaması yapın, ardından SmartScreen'de *Ek bilgi → Yine de çalıştır* seçeneğine tıklayın); bazı antivirüs araçları WinDivert'i işaretleyebilir (`bin\zapret2` klasörünü istisnalara ekleyin); LAN paylaşımı için **Özel** ağ profili gerekir.
- **Linux:** systemd, GTK 4 ve WebKitGTK 6.0 gerektirir (AppImage için glibc 2.39+ gerekir); GNOME'da varsayılan sistem tepsisi yoktur; sistem proxy otomatik yapılandırması GNOME ve KDE'yi destekler; Chromium/Ubuntu üzerinde Fake SNI için `libnss3-tools` gerekir.
- **LAN DNS:** Bilgisayarınızın DNS'ini kullanan cihazlar, bilgisayar bağlantıyı kestiğinde veya uyku moduna geçtiğinde internet erişimini kaybeder (LAN istemcileri etkinken Ghostline bağlantıyı kesmeden önce uyarı verir).

## ⚖️ Sorumluluk Reddi

Ghostline gizlilik, güvenlik, araştırma ve eğitim amaçlarıyla sunulmaktadır. Bulunduğunuz yargı bölgesinin yasalarına ve ağ sağlayıcınızın koşullarına uymaktan yalnızca siz sorumlusunuz. Ghostline yetkili makamlarca engellenen sitelerin listelerini dağıtmaz, önermez veya sürdürmez. Hiçbir türde garanti olmaksızın "olduğu gibi" sağlanır — bkz. [LICENSE](../LICENSE).

## 📄 Lisans ve Emeği Geçenler

**[GNU GPL-3.0-only](../LICENSE)** kapsamında yayımlanmıştır (v0.1.0–v0.1.1 sürümleri MIT lisanslıydı). [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) ve [Wails v3](https://v3.wails.io) üzerine kurulmuştur ve [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient) projesinden ilham almıştır. Üçüncü taraf lisanslar [NOTICE](../NOTICE) dosyasında listelenmiştir.

## 💖 Bağış

Ghostline ücretsiz ve açık kaynaklıdır. Lütfen önce dayandığı üst kaynak motorları desteklemeyi düşünün ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Ghostline'ı doğrudan desteklemek için:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="PayPal ile bağış yapın"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoin'ler (USDT / USDC — yalnızca BNB Smart Chain BEP20 veya Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (QR kodunu göstermek için tıklayın)</summary>
<br>
MoMo veya herhangi bir Vietnam bankacılık uygulamasıyla (VietQR / Napas 247) tarayın.
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo / VietQR bağış QR kodu"></p>
</details>
