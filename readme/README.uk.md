<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Логотип Ghostline">

# Ghostline

**Шифрований DNS і обхід DPI в один клік для Windows, Linux і macOS.**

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
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-active-dark.svg"><img src="../docs/images/languages/uk-active-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/uk-dark.svg"><img src="../docs/images/website/uk-light.svg" alt="Вебсайт і завантаження" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline запускає локальний шифрований DNS-сервер (`127.0.0.1` / `::1`), пересилаючи запити через **DoH, DoT, DoQ або DNSCrypt** до найшвидшого перевіреного резолвера. Коли мережа втручається у шифровані з'єднання за допомогою глибокого аналізу пакетів (DPI), Ghostline поєднує шифрований DNS із вбудованими рушіями обходу DPI з перевіреними хешами (**zapret2**, **GoodbyeDPI** або вибірковим TUN **SpoofDPI** на macOS) та автоматичною фрагментацією вебтрафіку. Перш за все, застосунок спроєктовано так, щоб **завжди відновлювати ваші початкові налаштування DNS**, навіть після збою, карантину антивірусом або раптового вимкнення живлення.

> ⚖️ Завантажуючи або використовуючи Ghostline, ви погоджуєтеся з [Відмовою від відповідальності](#відмова-від-відповідальності) та [ліцензією GPL-3.0](../LICENSE). Ghostline створено для приватності, безпеки та досліджень; ви самі несете відповідальність за законність його використання.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Простий інтерфейс Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Повний інтерфейс Ghostline">
</p>

## 📦 Встановлення й оновлення

### Встановлення в один рядок

**Windows 10 / 11 (x64)** — у PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) і macOS (Apple Silicon, macOS 26+)** — у терміналі:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Щоб встановити конкретну бета-версію на Linux або macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Обидва скрипти перед встановленням звіряють контрольну суму SHA-256 за файлом `SHA256SUMS` ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Завантаження вручну

Скористайтеся автовизначенням на **[сторінці завантаження](https://hashcott.github.io/ghostline/)** або оберіть потрібний пакет у **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Платформа | Пакет | Примітки |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Інсталятор підтримує оновлення в 1 клік; портативна версія зберігає дані в `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Перетягніть у `/Applications` для оновлень в 1 клік без пароля |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Інші дистрибутиви Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Виконайте `sudo ./install.sh`, `makepkg -si` або `chmod +x *.AppImage` |

### Оновлення

- **macOS (`/Applications/Ghostline.app`) і Windows (інсталятор):** щойно виходить нова версія, Ghostline показує вікно оновлення — натисніть **Оновити зараз**, щоб автоматично завантажити реліз, перевірити `ed25519` + SHA-256 (+ `codesign` на macOS), встановити, перезапустити й відновити підключення.
- **Linux:** вікно пропонує кнопку прямого завантаження пакета та готову команду в один рядок для копіювання відповідно до вашого способу встановлення (`.deb`, `.rpm`, `tar.gz`, `AppImage` або `PKGBUILD`).

Докладні інструкції зі встановлення, перевірки, усунення несправностей і видалення дивіться у **[Встановлення й оновлення](../docs/start/install-and-update.md)**.

## ⚡ Чому Ghostline

| | Ghostline | Системний DNS за замовчуванням | Класичний VPN |
| --- | --- | --- | --- |
| **Шифрований DNS** | Загальносистемні DoH, DoT, DoQ і DNSCrypt | Нешифрований UDP-порт 53 (видно провайдеру, легко підмінити) | Шифрований, прив'язаний до VPN-провайдера |
| **Затримки в іграх і завантаженнях** | **Нативна швидкість** — пряма маршрутизація (вибірковий TUN на macOS виключає `steamcontent.com` та ігри) | Нативна швидкість | Додатковий вузол і обмеження швидкості |
| **Втручання SNI / DPI** | Вбудовані **zapret2**, **GoodbyeDPI**, **SpoofDPI** і фрагментація через проксі | Блокування / скидання з'єднання | Обхід через віддалений тунель |
| **Захист від втрати DNS** | **5 рівнів відновлення** у Windows; відновлення через `systemd` / `launchd` у Linux і macOS | Немає | Kill-switch може заблокувати локальну мережу або інтернет |
| **Приватність і вартість** | **Безкоштовно, відкритий код (GPL-3.0), нуль телеметрії** | Провайдер веде журнал запитів | Платна підписка та довіра до провайдера |

## ✨ Можливості

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Сервери"><br><b>Розумний підбір серверів</b>: паралельно сканує резолвери DoH, DoT, DoQ і DNSCrypt, відсіює отруєні відповіді та запам'ятовує найшвидші стабільні сервери для кожної мережі.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="Обхід DPI"><br><b>Обхід DPI з фіксацією хешів</b>: вбудовані <b>zapret2</b> і <b>GoodbyeDPI</b> (Windows/Linux) із підписаними щоденними стратегіями й автопідбором, а також вибірковий TUN <b>SpoofDPI</b> (macOS) із готовими групами (Steam, Discord, YouTube, X), щоб ігри працювали з мінімальним пінгом.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Проксі"><br><b>Локальний проксі й автофрагментація</b>: HTTP/HTTPS/SOCKS4/5-проксі з автоматичним розбиттям TLS ClientHello, інтеграцією із системним проксі та роздачею по Wi-Fi LAN через QR-код.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Правила та списки"><br><b>Правила та списки спільноти</b>: блокування, дозвіл, фейковий DNS, фрагментація або маршрутизація через зовнішній проксі. Імпорт списків hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box або CIDR з оновленням за розкладом.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS-сервер"><br><b>Домашній LAN DNS-сервер</b> <i>(Windows і Linux)</i>: роздавайте шифрований DNS на телефони, телевізори, консолі та роутери у вашій мережі Wi-Fi через порт 53 або DoH, зі сторінкою налаштування через QR-код і профілем для iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows і Linux, вмикається вручну)</i>: підміна SNI (domain fronting) для вибраних доменів за сумісними CDN із використанням вузько обмеженого локального сертифіката, який видаляється після відключення.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS Lookup"><br><b>Діагностичні інструменти</b>: багатоджерельний DNS-запит із виявленням підміни, розширена оцінка серверів (затримка, втрати, DNSSEC, фільтрація реклами), а також читач і конструктор DNS-штампів.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Пошук чистих IP Cloudflare"><br><b>Пошук чистих IP Cloudflare</b>: вимірює реальну затримку та швидкість завантаження в діапазонах Cloudflare і перетворює чисті IP-адреси на готові правила <code>ip=</code>.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Інтернет не зникне</b><br>Зберігає знімок вихідного DNS перед кожною зміною. 5 рівнів відновлення у Windows (коректне відключення, сторожовий таймер, відновлення під час запуску, завдання входу в систему, SYSTEM Network Guard); відновлення через <code>systemd</code> і <code>launchd</code> у Linux і macOS.</td>
<td width="50%" valign="top"><b>🚀 Оновлення в застосунку в 1 клік</b><br>Вікно оновлення з індикатором прогресу та перевіркою через <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Автоматично перезапускається та перепідключається на macOS і Windows; на Linux пропонує пряме завантаження й команду в один рядок для копіювання.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 мов і RTL</b><br>Повна локалізація інтерфейсу та меню в треї / рядку меню 14 мовами, зокрема в'єтнамською, англійською, китайською (спрощеною й традиційною), японською, корейською, європейськими мовами та з повноцінним RTL-інтерфейсом арабською.</td>
<td width="50%" valign="top"><b>🔐 Криптографічна довіра</b><br>Щоденні списки серверів і стратегій підписані ключем <code>ed25519</code>; резолвери DNSCrypt перевіряються через <code>minisign</code>; вбудовані DPI-рушії звіряються з зафіксованими хешами SHA-256 перед кожним запуском.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Безпечне резервне копіювання та відновлення</b><br>Експорт налаштувань, правил, списків і власних серверів в один портативний JSON-файл. Секрети й прив'язані до машини значення ніколи не експортуються, а імпорт не вмикає тихо Fake SNI або LAN-доступ.</td>
<td width="50%" valign="top"><b>🖥️ Режими «Простий» і «Повний»</b><br>Компактний режим «Простий» з однією кнопкою для щоденного користування та розгорнута панель «Повний» із графіками затримки в реальному часі, швидким керуванням у треї / рядку меню та журналом запитів виключно в ОЗП.</td>
</tr>
</table>

## 🎬 Відеоогляд

3-хвилинний озвучений огляд основних можливостей: підключення, рівні захисту, сервери, обхід DPI, проксі, правила, LAN DNS + налаштування iPhone, Fake SNI, інструменти діагностики та резервне копіювання. Натисніть на прев'ю, щоб відкрити повне відео зі звуком ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Відеоогляд Ghostline (натисніть для перегляду повного відео)"></a>
</p>

## 🔒 Приватність

Ghostline працює повністю на вашому пристрої — **без телеметрії, облікових записів і аналітики**. Відвідані домени та адреси призначення проксі ніколи не записуються на диск (журнали запитів і з'єднань зберігаються лише в оперативній пам'яті). Повний перелік мережевих запитів і гарантії безпеки наведено в **[PRIVACY.md](../PRIVACY.md)**.

## 📚 Документація

| Документ | Опис |
| --- | --- |
| [Покажчик документації](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Повна карта всіх посібників і технічних довідників Ghostline |
| [Швидкий старт](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Перший запуск, підключення в 1 клік, відкриття заблокованих сайтів і аварійне відновлення DNS |
| [Встановлення, оновлення та видалення](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Системні вимоги, пакети, перевірка SHA-256, автооновлення в застосунку та чисте видалення |
| [Посібник користувача](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Детальний розбір кожного екрана, обходу DPI, проксі, правил, LAN DNS, Fake SNI й інструментів |
| [Архітектура та система захисту](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Потоки даних, 5-рівневе відновлення у Windows / systemd / launchd, збірка з вихідного коду та структура проєкту |
| [Матриця платформ](../docs/platforms.md) | Довідник для мейнтейнерів щодо реалізацій під Windows, Linux і macOS |
| [Політика приватності](../PRIVACY.md) | Відсутність телеметрії, локальне зберігання даних і перевірка підписаних списків |
| [Участь у розробці](../CONTRIBUTING.md) і [Безпека](../SECURITY.md) | Як повідомляти про помилки, додавати переклади/PR та відповідально розкривати вразливості |

## ⚠️ Відомі обмеження

- **macOS:** потрібна macOS 26+ на Apple Silicon (M1+); Fake SNI і LAN DNS-сервер на macOS недоступні; SpoofDPI працює лише за чорним списком (IPv4), щоб ігровий трафік не потрапляв у TUN; вимкніть iCloud Private Relay або вбудований Secure DNS у браузері, якщо запити йдуть в обхід Ghostline. Перетягування `Ghostline.app` у Кошик не видаляє LaunchDaemon — спочатку виконайте **Налаштування → Видалити службу**.
- **Windows:** релізи ще не мають підпису Authenticode (перевірте SHA-256 і натисніть *Докладніше → Виконати все одно* в SmartScreen); деякі антивіруси реагують на WinDivert (додайте `bin\zapret2` у виключення); для LAN-доступу мережевий профіль має бути **Приватний (Private)**.
- **Linux:** потрібні systemd, GTK 4 і WebKitGTK 6.0 (для AppImage потрібен glibc 2.39+); у GNOME за замовчуванням немає системного трею; автоналаштування системного проксі підтримується в GNOME і KDE; для Fake SNI у Chromium на Ubuntu потрібен пакет `libnss3-tools`.
- **LAN DNS:** пристрої, що використовують DNS вашого ПК, втратять доступ до інтернету після відключення або переходу ПК у режим сну (Ghostline попередить перед відключенням, якщо в локальній мережі є активні клієнти).

## ⚖️ Відмова від відповідальності

Ghostline надається для забезпечення приватності, безпеки, дослідницьких та освітніх цілей. Ви несете повну відповідальність за дотримання законодавства вашої юрисдикції та умов вашого інтернет-провайдера. Ghostline не постачає, не рекомендує та не підтримує списки сайтів, заблокованих державними органами. Програма надається «як є» («as is»), без жодних гарантій — див. [LICENSE](../LICENSE).

## 📄 Ліцензія та подяки

Випущено під ліцензією **[GNU GPL-3.0-only](../LICENSE)** (версії v0.1.0–v0.1.1 поширювалися під MIT). Побудовано на основі [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) і [Wails v3](https://v3.wails.io), за натхненням [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Ліцензії сторонніх компонентів перелічено в [NOTICE](../NOTICE).

## 💖 Підтримати проєкт

Ghostline — безкоштовний проєкт із відкритим вихідним кодом. Будь ласка, насамперед розгляньте підтримку базових рушіїв, на яких він працює ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Щоб підтримати безпосередньо Ghostline:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Підтримати через PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Стейблкоїни (USDT / USDC — лише мережі BNB Smart Chain BEP20 або Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (натисніть, щоб показати QR-код)</summary>
<br>
Відскануйте через MoMo або будь-який в'єтнамський банківський застосунок (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="QR-код для пожертви через MoMo / VietQR"></p>
</details>
