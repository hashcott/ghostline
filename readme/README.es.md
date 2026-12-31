<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Logotipo de Ghostline">

# Ghostline

**DNS cifrado y evasión de DPI en un solo clic para Windows, Linux y macOS.**

<!-- languages:start · go run ./tools/genlangbar -->
<p align="center">
  <a href="../README.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/en-inactive-dark.svg"><img src="../docs/images/languages/en-inactive-light.svg" alt="English" height="32"></picture></a>
  <a href="../README.vi.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/vi-inactive-dark.svg"><img src="../docs/images/languages/vi-inactive-light.svg" alt="Tiếng Việt" height="32"></picture></a>
  <a href="README.zh.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-inactive-dark.svg"><img src="../docs/images/languages/zh-inactive-light.svg" alt="简体中文" height="32"></picture></a>
  <a href="README.zh-TW.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/zh-TW-inactive-dark.svg"><img src="../docs/images/languages/zh-TW-inactive-light.svg" alt="繁體中文" height="32"></picture></a>
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/es-active-dark.svg"><img src="../docs/images/languages/es-active-light.svg" alt="Español" height="32"></picture></a>
  <a href="README.de.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/de-inactive-dark.svg"><img src="../docs/images/languages/de-inactive-light.svg" alt="Deutsch" height="32"></picture></a>
  <a href="README.ja.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ja-inactive-dark.svg"><img src="../docs/images/languages/ja-inactive-light.svg" alt="日本語" height="32"></picture></a>
  <br>
  <a href="README.ko.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ko-inactive-dark.svg"><img src="../docs/images/languages/ko-inactive-light.svg" alt="한국어" height="32"></picture></a>
  <a href="README.fr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/fr-inactive-dark.svg"><img src="../docs/images/languages/fr-inactive-light.svg" alt="Français" height="32"></picture></a>
  <a href="README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-inactive-dark.svg"><img src="../docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/es-dark.svg"><img src="../docs/images/website/es-light.svg" alt="Sitio web y Descarga" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline ejecuta un servidor DNS cifrado local (`127.0.0.1` / `::1`) que reenvía las consultas mediante **DoH, DoT, DoQ o DNSCrypt** al resolvedor verificado más rápido. Cuando las redes interfieren con las conexiones cifradas mediante inspección profunda de paquetes (DPI), Ghostline combina el DNS cifrado con motores integrados de evasión de DPI verificados por hash (**zapret2**, **GoodbyeDPI** o TUN selectivo de **SpoofDPI** en macOS) y fragmentación web automática. Por encima de todo, está diseñado para **restaurar siempre tu DNS original**, incluso tras un cierre inesperado, la cuarentena de un antivirus o un corte de energía.

> ⚖️ Al descargar o usar Ghostline, aceptas el [Aviso legal](#aviso-legal) y la [licencia GPL-3.0](../LICENSE). Ghostline está diseñado para la privacidad, la seguridad y la investigación; eres responsable de utilizarlo de forma legal.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Interfaz Simple de Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Interfaz Completa de Ghostline">
</p>

## 📦 Instalación y actualización

### Instalación en una línea

**Windows 10 / 11 (x64)** — en PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) y macOS (Apple Silicon, macOS 26+)** — en Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Para instalar una versión beta específica en Linux o macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Ambos scripts verifican el SHA-256 frente a `SHA256SUMS` antes de instalar ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Descargas manuales

Obtén el instalador detectado automáticamente en la **[página de descarga](https://hashcott.github.io/ghostline/)** o elige el paquete en **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Plataforma | Paquete | Notas |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | El instalador admite actualizaciones en la app en 1 clic; la versión portátil guarda los datos en `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Arrástralo a `/Applications` para actualizaciones en 1 clic sin contraseña desde la app |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Otros Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Ejecuta `sudo ./install.sh`, `makepkg -si` o `chmod +x *.AppImage` |

### Actualización

- **macOS (`/Applications/Ghostline.app`) y Windows (instalador):** cuando llega una nueva versión, Ghostline muestra una ventana emergente dentro de la app — haz clic en **Actualizar ahora** para descargar, verificar `ed25519` + SHA-256 (+ `codesign` en macOS), instalar, reiniciar y reconectar automáticamente.
- **Linux:** la ventana emergente muestra un botón de descarga directa del paquete junto con un comando de actualización de 1 línea listo para copiar y adaptado a tu tipo de instalación (`.deb`, `.rpm`, `tar.gz`, `AppImage` o `PKGBUILD`).

Los pasos completos de instalación, verificación, solución de problemas y desinstalación están en **[Instalación y actualización](../docs/start/install-and-update.md)**.

## ⚡ Por qué Ghostline

| | Ghostline | DNS predeterminado del SO | VPN tradicional |
| --- | --- | --- | --- |
| **DNS cifrado** | DoH, DoT, DoQ y DNSCrypt en todo el sistema | UDP puerto 53 en texto plano (visible y suplantable por el ISP) | Cifrado, vinculado al proveedor de VPN |
| **Latencia en juegos y descargas** | **Velocidad nativa** — enrutamiento directo (el TUN selectivo en macOS excluye `steamcontent.com` y juegos) | Velocidad nativa | Salto adicional y limitación de ancho de banda |
| **Interferencia SNI / DPI** | **zapret2**, **GoodbyeDPI**, **SpoofDPI** y fragmentación de proxy integrados | Bloqueado / reiniciado | Evadido mediante túnel remoto |
| **Red de seguridad de DNS** | **Recuperación en 5 capas** en Windows; restauración mediante `systemd` / `launchd` en Linux y macOS | N/A | El interruptor de desconexión (kill-switch) puede bloquear la LAN o internet |
| **Privacidad y costo** | **Gratuito, código abierto (GPL-3.0), cero telemetría** | El ISP registra las consultas | Suscripción y confianza en el proveedor |

## ✨ Características

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Servidores"><br><b>Selector inteligente de servidores</b>: analiza en paralelo resolvedores DoH, DoT, DoQ y DNSCrypt, filtra respuestas envenenadas y recuerda los servidores estables más rápidos de cada red.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="Evasión de DPI"><br><b>Evasión de DPI verificada por hash</b>: incluye <b>zapret2</b> y <b>GoodbyeDPI</b> (Windows/Linux) con estrategias diarias firmadas + autoajuste, y TUN selectivo con <b>SpoofDPI</b> (macOS) con grupos predefinidos (Steam, Discord, YouTube, X) para mantener el ping nativo en juegos.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Proxy local y autofragmentación</b>: proxy HTTP/HTTPS/SOCKS4/5 con división automática de TLS ClientHello, integración con el proxy del sistema y compartición en LAN Wi-Fi mediante código QR.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Reglas y listas"><br><b>Reglas y listas comunitarias</b>: bloquea, permite, usa DNS falso, fragmenta o enruta mediante un proxy saliente. Importa listas hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box o CIDR con actualizaciones programadas.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="Servidor DNS"><br><b>Servidor DNS para LAN doméstica</b> <i>(Windows y Linux)</i>: comparte DNS cifrado con teléfonos, televisores, consolas y routers en tu Wi-Fi mediante el puerto 53 o DoH, con página de configuración QR y perfil para iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows y Linux, opcional)</i>: domain fronting para los dominios elegidos detrás de CDNs compatibles mediante un certificado local de alcance estricto que se elimina al desconectar.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="Consulta DNS"><br><b>Herramientas de diagnóstico</b>: consulta DNS multifuente con detección de envenenamiento, evaluador avanzado de servidores (latencia, pérdida, DNSSEC, filtrado de anuncios) y lector/constructor de DNS stamps.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Buscador de IP de Cloudflare"><br><b>Buscador de IP limpias de Cloudflare</b>: mide la latencia real y la velocidad de descarga en rangos de Cloudflare y convierte las IP limpias en reglas <code>ip=</code> listas para usar.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Nunca pierdas internet</b><br>Guarda una instantánea del DNS original antes de cada cambio. 5 capas de recuperación en Windows (desconexión limpia, watchdog, restauración al inicio, tarea de inicio de sesión y SYSTEM Network Guard); recuperación con <code>systemd</code> y <code>launchd</code> en Linux y macOS.</td>
<td width="50%" valign="top"><b>🚀 Actualizaciones en la app en 1 clic</b><br>Ventana modal de actualización con progreso en tiempo real, verificada mediante <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Se reinicia y reconecta automáticamente en macOS y Windows; ofrece descarga directa y comando de 1 línea para copiar en Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 idiomas y RTL</b><br>Interfaz nativa completa y localización de la bandeja/barra de menú en 14 idiomas, incluidos vietnamita, inglés, chino (simplificado/tradicional), japonés, coreano, idiomas europeos y diseño RTL completo en árabe.</td>
<td width="50%" valign="top"><b>🔐 Confianza criptográfica</b><br>Listas diarias de servidores y estrategias firmadas con <code>ed25519</code>; resolvedores DNSCrypt verificados con <code>minisign</code>; motores de DPI integrados verificados frente a hashes SHA-256 fijados antes de cada ejecución.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Copia de seguridad y restauración seguras</b><br>Exporta ajustes, reglas, listas y servidores personalizados a un único archivo JSON portátil. Nunca se exportan secretos ni valores vinculados al equipo, y las importaciones jamás activan silenciosamente Fake SNI ni la compartición en LAN.</td>
<td width="50%" valign="top"><b>🖥️ Modos Simple y Completo</b><br>Vista Simple compacta de un solo botón para el uso diario y panel Completo expandible con gráficos de latencia en tiempo real, controles rápidos en la bandeja/barra de menú y registros de consultas en vivo solo en RAM.</td>
</tr>
</table>

## 🎬 Recorrido en video

Un recorrido narrado de 3 minutos que cubre conexión, niveles de protección, servidores, evasión de DPI, proxy, reglas, DNS en LAN + configuración en iPhone, Fake SNI, herramientas de diagnóstico y copias de seguridad. Haz clic en la vista previa para ver el video completo con sonido ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Recorrido en video de Ghostline (haz clic para ver el video completo)"></a>
</p>

## 🔒 Privacidad

Ghostline se ejecuta íntegramente en tu dispositivo **sin telemetría, sin cuentas y sin analíticas**. Los dominios visitados y los destinos del proxy nunca se escriben en el disco (los registros en vivo de consultas y conexiones permanecen únicamente en RAM). Consulta **[PRIVACY.md](../PRIVACY.md)** para ver la lista completa de solicitudes de red y garantías de seguridad.

## 📚 Documentación

| Documento | Resumen |
| --- | --- |
| [Índice de documentación](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Mapa completo de todas las guías y referencias técnicas de Ghostline |
| [Inicio rápido](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Primer inicio, conexión en 1 clic, desbloqueo de sitios y restauración de emergencia de DNS |
| [Instalación, actualización y desinstalación](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Requisitos del sistema, paquetes, verificación SHA-256, autoactualización en la app y desinstalación limpia |
| [Guía de usuario](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Recorrido detallado de cada pantalla, evasión de DPI, proxy, reglas, DNS en LAN, Fake SNI y herramientas |
| [Arquitectura y red de seguridad](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Flujo de datos, recuperación en 5 capas en Windows / systemd / launchd, compilación desde el código fuente y estructura del proyecto |
| [Matriz de plataformas](../docs/platforms.md) | Mapa para mantenedores de cada implementación específica por SO en Windows, Linux y macOS |
| [Política de privacidad](../PRIVACY.md) | Compromiso de cero telemetría, almacenamiento local de datos y verificación de listas firmadas |
| [Contribuir](../CONTRIBUTING.md) y [Seguridad](../SECURITY.md) | Cómo reportar errores, aportar traducciones o PRs y divulgar vulnerabilidades de forma responsable |

## ⚠️ Limitaciones conocidas

- **macOS:** requiere macOS 26+ en Apple Silicon (M1+); Fake SNI y el servidor DNS para LAN no están incluidos en macOS; SpoofDPI funciona solo con lista negra (IPv4) para que el tráfico de juegos quede fuera del TUN; desactiva iCloud Private Relay o el Secure DNS integrado del navegador si las consultas evaden Ghostline. Arrastrar `Ghostline.app` a la Papelera no elimina el LaunchDaemon — desinstálalo primero desde **Configuración → Desinstalar servicio**.
- **Windows:** las versiones aún no están firmadas con Authenticode (verifica el SHA-256 y luego haz clic en *Más información → Ejecutar de todas formas* en SmartScreen); algunos antivirus marcan WinDivert (añade `bin\zapret2` a las exclusiones); compartir en LAN requiere un perfil de red **Privada**.
- **Linux:** requiere systemd, GTK 4 y WebKitGTK 6.0 (AppImage necesita glibc 2.39+); GNOME no incluye bandeja del sistema de forma predeterminada; la autoconfiguración del proxy del sistema es compatible con GNOME y KDE; Fake SNI en Chromium/Ubuntu requiere `libnss3-tools`.
- **DNS en LAN:** los dispositivos que usen el DNS de tu PC perderán acceso a internet cuando el PC se desconecte o entre en suspensión (Ghostline avisa antes de desconectarse si hay clientes LAN activos).

## ⚖️ Aviso legal

Ghostline se proporciona con fines de privacidad, seguridad, investigación y educación. Eres el único responsable de cumplir con las leyes de tu jurisdicción y las condiciones de tu proveedor de red. Ghostline no incluye, recomienda ni mantiene listas de sitios bloqueados por autoridades. Se ofrece «tal cual», sin garantía de ningún tipo — consulta [LICENSE](../LICENSE).

## 📄 Licencia y créditos

Publicado bajo **[GNU GPL-3.0-only](../LICENSE)** (v0.1.0–v0.1.1 fueron MIT). Basado en [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) y [Wails v3](https://v3.wails.io), e inspirado en [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Las licencias de terceros figuran en [NOTICE](../NOTICE).

## 💖 Donar

Ghostline es gratuito y de código abierto. Por favor, considera apoyar primero a los motores en los que se basa ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Para apoyar directamente a Ghostline:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Donar con PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoins (USDT / USDC — solo BNB Smart Chain BEP20 o Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (haz clic para mostrar el código QR)</summary>
<br>
Escanea con MoMo o cualquier app bancaria vietnamita (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="Código QR de donación MoMo / VietQR"></p>
</details>
