<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Логотип Ghostline">

# Ghostline

**Шифрованный DNS и обход DPI в один клик для Windows, Linux и macOS.**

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
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-active-dark.svg"><img src="../docs/images/languages/ru-active-light.svg" alt="Русский" height="32"></picture></a>
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/ru-dark.svg"><img src="../docs/images/website/ru-light.svg" alt="Сайт и загрузка" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline запускает локальный сервер шифрованного DNS (`127.0.0.1` / `::1`) и перенаправляет запросы по **DoH, DoT, DoQ или DNSCrypt** на самый быстрый проверенный резолвер. Когда сеть вмешивается в шифрованные соединения с помощью глубокого анализа пакетов (DPI), Ghostline объединяет шифрованный DNS со встроенными движками обхода DPI с проверкой хешей (**zapret2**, **GoodbyeDPI** или выборочный TUN **SpoofDPI** на macOS) и автоматической фрагментацией веб-трафика. Главное — программа спроектирована так, чтобы **всегда восстанавливать ваш исходный DNS**, даже после сбоя, помещения в карантин антивирусом или отключения питания.

> ⚖️ Скачивая или используя Ghostline, вы соглашаетесь с [Отказом от ответственности](#отказ-от-ответственности) и [лицензией GPL-3.0](../LICENSE). Ghostline создан для приватности, безопасности и исследований; ответственность за законность его использования несёте вы.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Простой интерфейс Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Полный интерфейс Ghostline">
</p>

## 📦 Установка и обновление

### Установка одной командой

**Windows 10 / 11 (x64)** — в PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) и macOS (Apple Silicon, macOS 26+)** — в Терминале:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Чтобы установить конкретную бета-версию на Linux или macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Оба скрипта сверяют SHA-256 с файлом `SHA256SUMS` перед установкой ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Ручная загрузка

Скачайте автоматически подобранный установщик со **[страницы загрузки](https://hashcott.github.io/ghostline/)** или выберите пакет на **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Платформа | Пакет | Примечания |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | Установщик поддерживает обновления в 1 клик; портативная версия хранит данные в `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Перетащите в `/Applications` для обновлений в 1 клик без ввода пароля |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Другие Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Выполните `sudo ./install.sh`, `makepkg -si` или `chmod +x *.AppImage` |

### Обновление

- **macOS (`/Applications/Ghostline.app`) и Windows (установщик):** при выходе новой версии Ghostline покажет окно обновления — нажмите **Обновить сейчас**, чтобы программа сама скачала сборку, проверила `ed25519` + SHA-256 (+ `codesign` на macOS), установила обновление, перезапустилась и автоматически подключилась снова.
- **Linux:** в окне появится кнопка прямой загрузки пакета и команда обновления в одну строку для вашего способа установки (`.deb`, `.rpm`, `tar.gz`, `AppImage` или `PKGBUILD`).

Подробные инструкции по установке, проверке, решению проблем и удалению собраны в **[Install & Update](../docs/start/install-and-update.md)**.

## ⚡ Почему Ghostline

| | Ghostline | Системный DNS по умолчанию | Обычный VPN |
| --- | --- | --- | --- |
| **Шифрованный DNS** | Системные DoH, DoT, DoQ и DNSCrypt | Открытый UDP-порт 53 (виден провайдеру и уязвим к подмене) | Шифрованный, привязан к VPN-провайдеру |
| **Задержка в играх и загрузках** | **Нативная скорость** — прямая маршрутизация (выборочный TUN на macOS исключает `steamcontent.com` и игры) | Нативная скорость | Лишний узел и ограничение пропускной способности |
| **Блокировки SNI / DPI** | Встроенные **zapret2**, **GoodbyeDPI**, **SpoofDPI** и фрагментация через прокси | Блокируется / сбрасывается | Обход через удалённый туннель |
| **Страховка DNS** | **5 уровней восстановления** в Windows; восстановление через `systemd` / `launchd` в Linux и macOS | — | Kill-switch может заблокировать LAN и интернет |
| **Приватность и цена** | **Бесплатно, открытый код (GPL-3.0), ноль телеметрии** | Провайдер записывает запросы | Подписка и доверие к провайдеру |

## ✨ Возможности

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Серверы"><br><b>Умный подбор серверов</b>: параллельно проверяет резолверы DoH, DoT, DoQ и DNSCrypt, отсеивает подменённые ответы и запоминает самые быстрые надёжные серверы для каждой сети.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="Обход DPI"><br><b>Обход DPI с проверкой хешей</b>: встроенные <b>zapret2</b> и <b>GoodbyeDPI</b> (Windows/Linux) с подписанными ежедневными стратегиями и автоподбором, а также выборочный TUN <b>SpoofDPI</b> (macOS) с готовыми группами (Steam, Discord, YouTube, X), чтобы пинг в играх оставался нативным.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Прокси"><br><b>Локальный прокси и автофрагментация</b>: прокси HTTP/HTTPS/SOCKS4/5 с автоматическим разбиением TLS ClientHello, интеграцией с системным прокси и раздачей по локальной сети Wi-Fi через QR-код.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Правила и списки"><br><b>Правила и списки сообщества</b>: блокировка, разрешение, фиктивный DNS, фрагментация или маршрутизация через вышестоящий прокси. Импорт списков hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box и CIDR с обновлением по расписанию.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS-сервер"><br><b>Домашний DNS-сервер для локальной сети</b> <i>(Windows и Linux)</i>: раздавайте шифрованный DNS на смартфоны, телевизоры, консоли и роутеры в вашей сети Wi-Fi через порт 53 или DoH — с готовой страницей настройки по QR-коду и профилем для iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows и Linux, по желанию)</i>: domain fronting для выбранных доменов за совместимыми CDN с использованием строго ограниченного локального сертификата, который удаляется при отключении.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="Диагностика DNS"><br><b>Инструменты диагностики</b>: многоисточниковая проверка DNS с выявлением подмены ответов, расширенная оценка серверов (задержка, потери, DNSSEC, фильтрация рекламы) и чтение/сборка DNS-штампов.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Поиск чистых IP Cloudflare"><br><b>Поиск чистых IP Cloudflare</b>: измеряет реальную задержку и скорость загрузки по диапазонам Cloudflare и превращает чистые IP в готовые правила <code>ip=</code>.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Интернет не пропадёт</b><br>Сохраняет снимок исходного DNS перед каждым изменением. 5 уровней восстановления в Windows (штатное отключение, watchdog, восстановление при запуске, задача при входе в систему, SYSTEM Network Guard); восстановление через <code>systemd</code> и <code>launchd</code> в Linux и macOS.</td>
<td width="50%" valign="top"><b>🚀 Обновления в 1 клик внутри приложения</b><br>Окно обновления с прогрессом в реальном времени и проверкой через <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. На macOS и Windows автоматически перезапускается и восстанавливает подключение; на Linux предлагает прямую ссылку и команду обновления в одну строку.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 языков и RTL</b><br>Полный перевод интерфейса, трея и строки меню на 14 языков, включая вьетнамский, английский, китайский (упрощённый и традиционный), японский, корейский, европейские языки и полноценную арабскую RTL-разметку.</td>
<td width="50%" valign="top"><b>🔐 Криптографическая проверка</b><br>Ежедневные списки серверов и стратегий подписаны ключом <code>ed25519</code>; резолверы DNSCrypt проверяются через <code>minisign</code>; встроенные движки DPI сверяются с закреплёнными хешами SHA-256 перед каждым запуском.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Безопасное резервное копирование</b><br>Экспортируйте настройки, правила, списки и собственные серверы в один переносимый файл JSON. Секреты и привязанные к устройству параметры никогда не экспортируются, а импорт никогда не включает Fake SNI или раздачу в локальную сеть без вашего ведома.</td>
<td width="50%" valign="top"><b>🖥️ Простой и полный режимы</b><br>Компактный Простой режим с одной кнопкой на каждый день и раскрываемая Полная панель со спарклайнами задержки в реальном времени, быстрым управлением из трея/строки меню и журналом запросов только в ОЗУ.</td>
</tr>
</table>

## 🎬 Видеообзор

Трёхминутный обзор с озвучкой: подключение, уровни защиты, серверы, обход DPI, прокси, правила, DNS для локальной сети + настройка iPhone, Fake SNI, инструменты диагностики и резервное копирование. Нажмите на превью, чтобы открыть полное видео со звуком ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Видеообзор Ghostline (нажмите, чтобы открыть полное видео)"></a>
</p>

## 🔒 Приватность

Ghostline работает полностью на вашем устройстве — **без телеметрии, учётных записей и аналитики**. Посещаемые домены и адреса назначения прокси никогда не записываются на диск (журналы запросов и соединений в реальном времени хранятся только в ОЗУ). Полный список сетевых запросов и гарантии безопасности приведены в **[PRIVACY.md](../PRIVACY.md)**.

## 📚 Документация

| Документ | Описание |
| --- | --- |
| [Указатель документации](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Полная карта всех руководств и технических справочников Ghostline |
| [Быстрый старт](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Первый запуск, подключение в 1 клик, доступ к заблокированным сайтам и экстренное восстановление DNS |
| [Установка, обновление и удаление](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Системные требования, пакеты, проверка SHA-256, встроенное обновление и чистое удаление |
| [Руководство пользователя](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Подробный разбор каждого экрана, обхода DPI, прокси, правил, DNS для локальной сети, Fake SNI и инструментов |
| [Архитектура и защита DNS](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Потоки данных, 5-уровневое восстановление в Windows / systemd / launchd, сборка из исходников и структура проекта |
| [Матрица платформ](../docs/platforms.md) | Карта для мейнтейнеров по всем платформенно-зависимым реализациям в Windows, Linux и macOS |
| [Политика приватности](../PRIVACY.md) | Обязательство нулевой телеметрии, локальное хранение данных и проверка подписанных списков |
| [Участие в проекте](../CONTRIBUTING.md) и [Безопасность](../SECURITY.md) | Как сообщать об ошибках, присылать переводы/PR и ответственно сообщать об уязвимостях |

## ⚠️ Известные ограничения

- **macOS:** требуется macOS 26+ на Apple Silicon (M1+); Fake SNI и локальный DNS-сервер на macOS не включены; SpoofDPI работает только по чёрному списку (IPv4), чтобы игровой трафик шёл в обход TUN; отключите «Частный узел iCloud» (iCloud Private Relay) и встроенный защищённый DNS браузера, если запросы идут мимо Ghostline. Перетаскивание `Ghostline.app` в Корзину не удаляет LaunchDaemon — сначала удалите его через **Настройки → Удалить службу**.
- **Windows:** релизы пока не подписаны сертификатом Authenticode (проверьте SHA-256, затем нажмите *Подробнее → Выполнить в любом случае* в SmartScreen); некоторые антивирусы реагируют на WinDivert (добавьте `bin\zapret2` в исключения); для раздачи по локальной сети нужен **Частный** профиль сети.
- **Linux:** требуются systemd, GTK 4 и WebKitGTK 6.0 (для AppImage нужна glibc 2.39+); в GNOME по умолчанию нет системного трея; автонастройка системного прокси поддерживается в GNOME и KDE; для работы Fake SNI в Chromium/Ubuntu требуется `libnss3-tools`.
- **Локальный DNS (LAN):** устройства, использующие DNS вашего ПК, потеряют доступ к интернету при отключении или засыпании ПК (Ghostline запрашивает подтверждение перед отключением, если к нему подключены клиенты локальной сети).

## ⚖️ Отказ от ответственности

Ghostline предоставляется для обеспечения приватности, безопасности, исследований и обучения. Вы несёте полную ответственность за соблюдение законов вашей юрисдикции и условий вашего интернет-провайдера. Ghostline не поставляет, не рекомендует и не ведёт списки сайтов, заблокированных властями. Программа предоставляется «как есть», без каких-либо гарантий — см. [LICENSE](../LICENSE).

## 📄 Лицензия и благодарности

Распространяется по лицензии **[GNU GPL-3.0-only](../LICENSE)** (версии v0.1.0–v0.1.1 выпускались под MIT). Построен на базе [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) и [Wails v3](https://v3.wails.io), вдохновлён [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Лицензии сторонних компонентов перечислены в [NOTICE](../NOTICE).

## 💖 Поддержать проект

Ghostline бесплатен и имеет открытый исходный код. В первую очередь рассмотрите поддержку проектов, на которых он основан ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Чтобы поддержать Ghostline напрямую:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Поддержать через PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Стейблкоины (USDT / USDC — только BNB Smart Chain BEP20 или Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (нажмите, чтобы показать QR-код)</summary>
<br>
Отсканируйте через MoMo или любое банковское приложение Вьетнама (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="QR-код для пожертвований MoMo / VietQR"></p>
</details>
