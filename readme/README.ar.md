<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="شعار Ghostline">

# Ghostline

**تشفير DNS وتجاوز فحص الحزم العميق (DPI) بنقرة واحدة لأنظمة Windows وLinux وmacOS.**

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
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-active-dark.svg"><img src="../docs/images/languages/ar-active-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/ar-dark.svg"><img src="../docs/images/website/ar-light.svg" alt="الموقع الإلكتروني والتنزيل" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

يشغّل Ghostline خادم DNS مشفّراً محلياً (`127.0.0.1` / `::1`) يمرّر الاستعلامات عبر **DoH أو DoT أو DoQ أو DNSCrypt** إلى أسرع خادم موثوق. وعندما تتدخّل الشبكة في الاتصالات المشفّرة عبر فحص الحزم العميق (DPI)، يجمع Ghostline بين DNS المشفّر ومحركات تجاوز DPI المدمجة والمثبّتة بالتحقق التشفيري (**zapret2** و**GoodbyeDPI** أو واجهة TUN الانتقائية **SpoofDPI** على macOS) مع التجزئة التلقائية لحركة الويب. والأهم من ذلك أنه مصمّم ليضمن **استعادة إعدادات DNS الأصلية دائماً**، حتى في حال تعطل النظام أو حجر برنامج مكافحة الفيروسات للملفات أو انقطاع الكهرباء.

> ⚖️ بتنزيل Ghostline أو استخدامه، فإنك توافق على [إخلاء المسؤولية](#إخلاء-المسؤولية) و[رخصة GPL-3.0](../LICENSE). طُوّر Ghostline للخصوصية والأمان والبحث العلمي، وأنت وحدك المسؤول عن استخدامه بصورة قانونية.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="الواجهة البسيطة في Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="الواجهة الكاملة في Ghostline">
</p>

## 📦 التثبيت والتحديث

### التثبيت بأمر واحد

**Windows 10 / 11 (x64)** — في PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) وmacOS (Apple Silicon، إصدار macOS 26 فأحدث)** — في الطرفية (Terminal):

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

لتثبيت إصدار تجريبي محدد على Linux أو macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

يتحقق كلا السكربتين من بصمة SHA-256 مقابل ملف `SHA256SUMS` قبل التثبيت ([install.ps1](../site/install.ps1)، [install.sh](../site/install.sh)).

### التنزيل اليدوي

احصل على المثبّت المناسب تلقائياً من **[صفحة التنزيل](https://hashcott.github.io/ghostline/)** أو اختر الحزمة من **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| المنصة | الحزمة | ملاحظات |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | يدعم المثبّت التحديث داخل التطبيق بنقرة واحدة؛ والنسخة المحمولة تحفظ البيانات في `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | اسحبه إلى `/Applications` للحصول على تحديثات بنقرة واحدة دون كلمة مرور |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / توزيعات Linux أخرى** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | نفّذ `sudo ./install.sh` أو `makepkg -si` أو `chmod +x *.AppImage` |

### التحديث

- **macOS (`/Applications/Ghostline.app`) وWindows (المثبّت):** عند توفر إصدار جديد، يعرض Ghostline نافذة تحديث داخل التطبيق — انقر على **التحديث الآن** لتنزيل الإصدار والتحقق من `ed25519` وSHA-256 (و`codesign` على macOS)، ثم التثبيت وإعادة التشغيل وإعادة الاتصال تلقائياً.
- **Linux:** تعرض النافذة زر تنزيل مباشر للحزمة مع أمر تحديث من سطر واحد قابل للنسخ يطابق نوع التثبيت لديك (`.deb` أو `.rpm` أو `tar.gz` أو `AppImage` أو `PKGBUILD`).

للاطلاع على خطوات التثبيت والتحقق واستكشاف الأخطاء وإصلاحها وإزالة التثبيت بالكامل، راجع **[التثبيت والتحديث](../docs/start/install-and-update.md)**.

## ⚡ لماذا Ghostline

| | Ghostline | إعداد DNS الافتراضي للنظام | VPN التقليدي |
| --- | --- | --- | --- |
| **تشفير DNS** | DoH وDoT وDoQ وDNSCrypt على مستوى النظام بالكامل | منفذ UDP 53 غير مشفّر (مكشوف لمزود الخدمة وقابل للتزييف) | مشفّر ومرتبط بمزود خدمة VPN |
| **زمن الاستجابة في الألعاب والتنزيلات** | **السرعة الأصلية للشبكة** — توجيه مباشر (واجهة TUN الانتقائية على macOS تستثني `steamcontent.com` والألعاب) | السرعة الأصلية | قفزة شبكة إضافية وتقييد لعرض النطاق |
| **التدخل عبر SNI / DPI** | محركات مدمجة: **zapret2** و**GoodbyeDPI** و**SpoofDPI** وتجزئة عبر الوكيل | حجب / إعادة ضبط الاتصال | تجاوز عبر نفق بعيد |
| **شبكة أمان DNS** | **5 طبقات استعادة** على Windows؛ واستعادة عبر `systemd` / `launchd` على Linux وmacOS | غير متوفر | مفتاح الإيقاف (Kill-switch) قد يعزل الشبكة المحلية أو الإنترنت |
| **الخصوصية والتكلفة** | **مجاني ومفتوح المصدر (GPL-3.0) ومن دون أي تتبع** | مزود الخدمة يسجل الاستعلامات | اشتراك مدفوع واعتماد على ثقة المزود |

## ✨ المزايا

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="الخوادم"><br><b>اختيار ذكي للخوادم</b>: يفحص خوادم DoH وDoT وDoQ وDNSCrypt بالتوازي، ويستبعد الردود المزيفة أو المسمّمة، ويحفظ أسرع الخوادم السليمة لكل شبكة.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="تجاوز DPI"><br><b>تجاوز DPI موثّق بالبصمة</b>: يضم <b>zapret2</b> و<b>GoodbyeDPI</b> (على Windows وLinux) مع استراتيجيات يومية موقّعة وضبط تلقائي، إضافةً إلى TUN انتقائي عبر <b>SpoofDPI</b> (على macOS) مع مجموعات جاهزة (Steam وDiscord وYouTube وX) لتحافظ الألعاب على زمن استجابتها الطبيعي.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="الوكيل"><br><b>وكيل محلي وتجزئة تلقائية</b>: وكيل HTTP/HTTPS/SOCKS4/5 مع تقسيم تلقائي لحزمة TLS ClientHello، وتكامل مع وكيل النظام، ومشاركة عبر شبكة Wi-Fi المحلية برمز QR.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="القواعد والقوائم"><br><b>القواعد وقوائم المجتمع</b>: حظر أو سماح أو DNS وهمي أو تجزئة أو توجيه عبر وكيل خارجي. استيراد قوائم hosts وAdBlock/AdGuard وdnsmasq وRPZ وClash وv2ray وsing-box أو CIDR مع تحديثات مجدولة.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="خادم DNS"><br><b>خادم DNS للشبكة المنزلية</b> <i>(Windows وLinux)</i>: شارك DNS المشفّر مع الهواتف وأجهزة التلفاز ومنصات الألعاب والموجّهات عبر شبكة Wi-Fi على المنفذ 53 أو DoH، مع صفحة إعداد برمز QR وملف تعريف لنظام iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows وLinux، اختياري)</i>: إخفاء النطاق (Domain Fronting) لنطاقات محددة خلف شبكات CDN متوافقة باستخدام شهادة محلية محدودة النطاق تُزال فور قطع الاتصال.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="فحص DNS"><br><b>أدوات التشخيص</b>: استعلام DNS متعدد المصادر مع كشف التزييف، ومقيّم متقدم للخوادم (زمن الاستجابة، فقدان الحزم، DNSSEC، حجب الإعلانات)، وأداة لقراءة وإنشاء أختام DNS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="مكتشف عناوين Cloudflare النظيفة"><br><b>مكتشف عناوين Cloudflare النظيفة</b>: يقيس زمن الاستجابة الفعلي وسرعة التنزيل عبر نطاقات Cloudflare ويحوّل العناوين النظيفة إلى قواعد <code>ip=</code> جاهزة للاستخدام.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ لا تفقد اتصالك بالإنترنت</b><br>يحفظ نسخة احتياطية لإعدادات DNS الأصلية قبل كل تغيير. 5 طبقات استعادة على Windows (قطع اتصال نظيف، ومراقب خدمة، واستعادة عند الإقلاع، ومهمة تسجيل الدخول، وSYSTEM Network Guard)؛ واستعادة عبر <code>systemd</code> و<code>launchd</code> على Linux وmacOS.</td>
<td width="50%" valign="top"><b>🚀 تحديثات داخل التطبيق بنقرة واحدة</b><br>نافذة تحديث داخلية تعرض التقدم لحظياً مع التحقق عبر <code>ed25519</code> <code>SHA256SUMS.sig</code> وSHA-256 و<code>codesign</code>. يعيد التشغيل والاتصال تلقائياً على macOS وWindows، ويوفر تنزيلاً مباشراً وأمر نسخ من سطر واحد على Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 لغة ودعم كامل للاتجاه من اليمين لليسار (RTL)</b><br>تعريب كامل للواجهة وقائمة شريط المهام/القوائم بـ 14 لغة تشمل الفيتنامية والإنجليزية والصينية (المبسطة والتقليدية) واليابانية والكورية واللغات الأوروبية، مع تخطيط عربي أصلي كامل من اليمين إلى اليسار.</td>
<td width="50%" valign="top"><b>🔐 موثوقية تشفيرية</b><br>قوائم الخوادم والاستراتيجيات اليومية موقّعة بمفتاح <code>ed25519</code>؛ وخوادم DNSCrypt موثّقة عبر <code>minisign</code>؛ ويتم التحقق من محركات DPI المدمجة مقابل بصمات SHA-256 المثبّتة قبل كل تشغيل.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 نسخ احتياطي واستعادة بأمان</b><br>صدّر الإعدادات والقواعد والقوائم والخوادم المخصّصة في ملف JSON واحد قابل للنقل. لا يتم تصدير الأسرار أو القيم المرتبطة بالجهاز أبداً، ولا يفعل الاستيراد ميزة Fake SNI أو مشاركة الشبكة المحلية تلقائياً.</td>
<td width="50%" valign="top"><b>🖥️ وضع «بسيط» ووضع «كامل»</b><br>عرض «بسيط» مدمج بزر واحد للاستخدام اليومي، ولوحة «كامل» قابلة للتوسيع مع رسوم بيانية لحظية لزمن الاستجابة، وأزرار تحكم سريعة في شريط المهام/القوائم، وسجل استعلامات مباشر في الذاكرة العشوائية (RAM) فقط.</td>
</tr>
</table>

## 🎬 جولة مرئية

جولة مصورة بالصوت مدتها 3 دقائق تشرح الاتصال، ومستويات الحماية، والخوادم، وتجاوز DPI، والوكيل، والقواعد، وLAN DNS + إعداد iPhone، وFake SNI، وأدوات التشخيص، والنسخ الاحتياطي. انقر على المعاينة لمشاهدة الفيديو الكامل بالصوت ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="جولة فيديو في Ghostline (انقر لمشاهدة الفيديو الكامل)"></a>
</p>

## 🔒 الخصوصية

يعمل Ghostline بالكامل على جهازك **من دون تتبع أو حسابات أو تحليلات**. لا يتم حفظ النطاقات التي تزورها أو وجهات الوكيل على القرص مطلقاً (تبقى سجلات الاستعلامات والاتصالات المباشرة في الذاكرة العشوائية RAM فقط). راجع **[PRIVACY.md](../PRIVACY.md)** للاطلاع على القائمة الكاملة لطلبات الشبكة وضمانات الأمان.

## 📚 التوثيق

| المستند | نظرة عامة |
| --- | --- |
| [فهرس التوثيق](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | خريطة كاملة لجميع أدلة Ghostline والمراجع التقنية |
| [البدء السريع](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | التشغيل الأول، والاتصال بنقرة واحدة، وفتح المواقع المحجوبة، واستعادة DNS في الطوارئ |
| [التثبيت والتحديث والإزالة](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | متطلبات النظام، والحزم، والتحقق من SHA-256، والتحديث الذاتي، والإزالة النظيفة |
| [دليل المستخدم](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | شرح مفصل لكل شاشة، وتجاوز DPI، والوكيل، والقواعد، وLAN DNS، وFake SNI، والأدوات |
| [البنية المعمارية وشبكة الأمان](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | تدفق البيانات، واستعادة الطبقات الخمس على Windows / systemd / launchd، والبناء من المصدر، وهيكل المشروع |
| [مصفوفة المنصات](../docs/platforms.md) | خريطة للمطورين توضح كل تطبيق خاص بنظام التشغيل عبر Windows وLinux وmacOS |
| [سياسة الخصوصية](../PRIVACY.md) | الالتزام بانعدام التتبع، وتخزين البيانات محلياً، والتحقق من القوائم الموقّعة |
| [المساهمة](../CONTRIBUTING.md) و[الأمان](../SECURITY.md) | كيفية الإبلاغ عن الأخطاء، والمساهمة في الترجمة وطلبات السحب، والإفصاح المسؤول عن الثغرات |

## ⚠️ القيود المعروفة

- **macOS:** يتطلب macOS 26+ على أجهزة Apple Silicon (M1+)؛ لا يتوفر Fake SNI وخادم LAN DNS على macOS؛ يعمل SpoofDPI بنظام القائمة السوداء فقط (IPv4) حتى لا تمر حركة الألعاب عبر TUN؛ عطّل iCloud Private Relay أو ميزة Secure DNS المدمجة في المتصفح إذا تجاوزت الاستعلامات Ghostline. سحب `Ghostline.app` إلى سلة المهملات لا يزيل LaunchDaemon — أزل التثبيت أولاً عبر **الإعدادات ← إزالة تثبيت الخدمة**.
- **Windows:** الإصدارات غير موقّعة بشهادة Authenticode بعد (تحقق من SHA-256، ثم انقر على *معلومات إضافية ← التشغيل على أي حال* في SmartScreen)؛ قد تنبّه بعض برامج مكافحة الفيروسات بشأن WinDivert (أضف `bin\zapret2` إلى الاستثناءات)؛ تتطلب مشاركة الشبكة المحلية تعيين ملف تعريف الشبكة إلى **خاص (Private)**.
- **Linux:** يتطلب systemd وGTK 4 وWebKitGTK 6.0 (وتحتاج حزمة AppImage إلى glibc 2.39+)؛ لا تحتوي بيئة GNOME على أيقونة شريط مهام افتراضياً؛ يدعم الضبط التلقائي لوكيل النظام بيئتي GNOME وKDE؛ يحتاج Fake SNI في Chromium على Ubuntu إلى حزمة `libnss3-tools`.
- **LAN DNS:** الأجهزة التي تستخدم DNS الخاص بجهاز الحاسوب ستفقد الاتصال بالإنترنت عند قطع اتصال الحاسوب أو دخوله وضع السكون (ينبّهك Ghostline قبل قطع الاتصال عند وجود أجهزة متصلة عبر الشبكة المحلية).

## ⚖️ إخلاء المسؤولية

يُقدَّم Ghostline لأغراض الخصوصية والأمان والبحث والتعليم. أنت وحدك المسؤول عن الامتثال لقوانين بلدك وشروط مزود خدمة الإنترنت الخاص بك. لا يضمّ Ghostline أو يوصي أو يدير أي قوائم بمواقع محجوبة من قبل السلطات. يُوفَّر البرنامج «كما هو» دون أي ضمان من أي نوع — راجع [LICENSE](../LICENSE).

## 📄 الترخيص والشكر والتقدير

منشور بموجب رخصة **[GNU GPL-3.0-only](../LICENSE)** (كانت الإصدارات v0.1.0–v0.1.1 برخصة MIT). مبني على [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy) و[zapret2](https://github.com/bol-van/zapret2) و[GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI) و[SpoofDPI](https://github.com/xvzc/SpoofDPI) و[WinDivert](https://github.com/basil00/WinDivert) و[Wails v3](https://v3.wails.io)، ومستوحى من [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). تراخيص الأطراف الثالثة مدرجة في [NOTICE](../NOTICE).

## 💖 التبرع والدعم

Ghostline مجاني ومفتوح المصدر. يرجى التفكير أولاً في دعم المحركات الأساسية التي يعتمد عليها ([zapret2](https://github.com/bol-van/zapret2)، [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI)، [SpoofDPI](https://github.com/xvzc/SpoofDPI)، [WinDivert](https://github.com/basil00/WinDivert)، [dnsproxy](https://github.com/AdguardTeam/dnsproxy)، [Wails](https://wails.io)). ولدعم Ghostline مباشرةً:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="التبرع عبر PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**العملات المستقرة (USDT / USDC — على شبكة BNB Smart Chain BEP20 أو Arc فقط):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (انقر لعرض رمز QR)</summary>
<br>
امسح الرمز باستخدام تطبيق MoMo أو أي تطبيق مصرفي فيتنامي (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="رمز QR للتبرع عبر MoMo / VietQR"></p>
</details>
