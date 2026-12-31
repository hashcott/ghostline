<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Ghostline 로고">

# Ghostline

**Windows, Linux, macOS용 원클릭 암호화 DNS 및 DPI 우회 도구**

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
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ko-active-dark.svg"><img src="../docs/images/languages/ko-active-light.svg" alt="한국어" height="32"></picture></a>
  <a href="README.fr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/fr-inactive-dark.svg"><img src="../docs/images/languages/fr-inactive-light.svg" alt="Français" height="32"></picture></a>
  <a href="README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-inactive-dark.svg"><img src="../docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/ko-dark.svg"><img src="../docs/images/website/ko-light.svg" alt="웹사이트 및 다운로드" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline은 로컬에서 암호화 DNS 서버(`127.0.0.1` / `::1`)를 실행해 **DoH, DoT, DoQ 또는 DNSCrypt**로 검증된 가장 빠른 리졸버에 쿼리를 전달합니다. 네트워크가 심층 패킷 검사(DPI)로 암호화 연결을 방해할 때는 암호화 DNS와 함께 해시 검증을 거친 내장 DPI 우회 엔진(**zapret2**, **GoodbyeDPI** 또는 macOS용 선택적 TUN 기반 **SpoofDPI**) 및 자동 웹 패킷 분할을 조합해 동작합니다. 무엇보다도 예기치 않은 충돌, 백신 격리, 정전이 발생하더라도 **항상 기존 DNS 설정을 복구**하도록 설계되었습니다.

> ⚖️ Ghostline을 다운로드하거나 사용하면 [면책 조항](#면책-조항) 및 [GPL-3.0 라이선스](../LICENSE)에 동의하게 됩니다. Ghostline은 개인정보 보호, 보안 및 연구 목적으로 제작되었으며, 합법적으로 사용할 책임은 사용자 본인에게 있습니다.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Ghostline 간편 화면">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Ghostline 전체 화면">
</p>

## 📦 설치 및 업데이트

### 한 줄 설치

**Windows 10 / 11 (x64)** — PowerShell에서 실행:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) 및 macOS (Apple Silicon, macOS 26+)** — 터미널에서 실행:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Linux 또는 macOS에서 특정 베타 릴리스를 설치하려면:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

두 스크립트 모두 설치 전 `SHA256SUMS`와 대조해 SHA-256 해시를 검증합니다([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### 수동 다운로드

**[다운로드 페이지](https://hashcott.github.io/ghostline/)** 에서 자동 감지된 설치 파일을 받거나 **[GitHub Releases](https://github.com/hashcott/ghostline/releases)** 에서 직접 선택하세요:

| 플랫폼 | 패키지 | 비고 |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | 설치 프로그램은 앱 내 원클릭 업데이트 지원, 포터블 버전은 `data\`에 데이터 저장 |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | `/Applications`로 드래그하면 암호 입력 없는 앱 내 원클릭 업데이트 지원 |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / 기타 Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | `sudo ./install.sh`, `makepkg -si` 또는 `chmod +x *.AppImage` 실행 |

### 업데이트 방법

- **macOS(`/Applications/Ghostline.app`) 및 Windows(설치 프로그램):** 새 버전이 출시되면 앱 내 업데이트 팝업이 표시됩니다. **지금 업데이트**를 클릭하면 다운로드, `ed25519` + SHA-256(macOS는 `codesign` 포함) 검증, 설치, 재시작, 자동 재연결까지 자동으로 진행됩니다.
- **Linux:** 팝업에 패키지 직접 다운로드 버튼과 함께 설치 방식(`.deb`, `.rpm`, `tar.gz`, `AppImage` 또는 `PKGBUILD`)에 맞춘 복사 가능한 한 줄 업데이트 명령어가 표시됩니다.

설치, 검증, 문제 해결 및 제거에 대한 전체 절차는 **[설치 및 업데이트](../docs/start/install-and-update.md)** 에서 확인할 수 있습니다.

## ⚡ Ghostline을 선택하는 이유

| | Ghostline | 기본 OS DNS | 기존 VPN |
| --- | --- | --- | --- |
| **암호화 DNS** | 시스템 전역 DoH, DoT, DoQ 및 DNSCrypt 지원 | 평문 UDP 53번 포트(ISP에 노출 및 변조 가능) | 암호화되지만 VPN 제공업체에 종속 |
| **게임 및 다운로드 지연 시간** | **네이티브 속도** — 직접 라우팅(macOS 선택적 TUN은 `steamcontent.com` 및 게임 제외) | 네이티브 속도 | 경유 홉 증가 및 대역폭 제한 |
| **SNI / DPI 간섭** | **zapret2**, **GoodbyeDPI**, **SpoofDPI** 및 프록시 분할 내장 | 차단 / 연결 초기화 | 원격 터널을 통해 우회 |
| **DNS 안전장치** | Windows **5단계 복구**, Linux 및 macOS `systemd` / `launchd` 복구 | 없음 | 킬 스위치가 LAN/인터넷을 차단할 수 있음 |
| **개인정보 보호 및 비용** | **무료, 오픈소스(GPL-3.0), 텔레메트리 전혀 없음** | ISP가 쿼리 기록 | 유료 구독 및 사업자 신뢰 필요 |

## ✨ 주요 기능

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="서버"><br><b>스마트 서버 선택</b>: DoH, DoT, DoQ, DNSCrypt 리졸버를 병렬로 스캔해 오염된 응답을 걸러내고, 네트워크별로 가장 빠르고 정상적인 서버를 기억합니다.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="DPI 우회"><br><b>해시 검증 DPI 우회</b>: 서명된 일일 전략과 자동 조정을 지원하는 <b>zapret2</b> &amp; <b>GoodbyeDPI</b>(Windows/Linux)가 내장되어 있으며, macOS에서는 Steam·Discord·YouTube·X 프리셋 그룹을 갖춘 <b>SpoofDPI</b> 선택적 TUN으로 게임 핑을 네이티브 그대로 유지합니다.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="프록시"><br><b>로컬 프록시 및 자동 분할</b>: 자동 TLS ClientHello 분할, 시스템 프록시 연동, QR 코드를 통한 Wi-Fi LAN 공유를 지원하는 HTTP/HTTPS/SOCKS4/5 프록시입니다.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="규칙 및 목록"><br><b>규칙 및 커뮤니티 목록</b>: 차단, 허용, Fake DNS, 분할 또는 업스트림 프록시 경유 라우팅을 설정할 수 있습니다. hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box, CIDR 목록을 가져와 예약 업데이트할 수 있습니다.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="DNS 서버"><br><b>가정용 LAN DNS 서버</b> <i>(Windows 및 Linux)</i>: 53번 포트 또는 DoH를 통해 같은 Wi-Fi의 휴대폰, TV, 콘솔, 공유기와 암호화 DNS를 공유할 수 있으며, QR 설정 페이지와 iOS 프로파일도 함께 제공합니다.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows 및 Linux, 선택 사용)</i>: 연결 해제 시 제거되는 엄격하게 범위가 제한된 로컬 인증서를 사용해, 호환되는 CDN 뒤의 지정 도메인에 도메인 프론팅을 적용합니다.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="DNS 조회"><br><b>진단 도구</b>: 오염 감지 기능이 있는 다중 소스 DNS 조회, 고급 서버 평가 도구(지연 시간, 패킷 손실, DNSSEC, 광고 필터링), DNS 스탬프 리더/빌더를 제공합니다.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Cloudflare IP 찾기"><br><b>Cloudflare 클린 IP 찾기</b>: Cloudflare 대역 전반의 실제 지연 시간과 다운로드 속도를 측정하고, 깨끗한 IP를 바로 사용할 수 있는 <code>ip=</code> 규칙으로 변환합니다.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ 인터넷 끊김 걱정 없는 안전장치</b><br>변경할 때마다 기존 DNS 설정을 스냅샷으로 저장합니다. Windows에서는 5단계 복구(정상 연결 해제, 워치독, 시작 시 복원, 로그온 작업, SYSTEM Network Guard)를, Linux 및 macOS에서는 <code>systemd</code>와 <code>launchd</code> 복구를 제공합니다.</td>
<td width="50%" valign="top"><b>🚀 앱 내 원클릭 업데이트</b><br>실시간 진행률 표시가 포함된 앱 내 업데이트 창을 제공하며 <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>으로 검증합니다. macOS와 Windows에서는 자동으로 재시작 및 재연결되며, Linux에서는 직접 다운로드와 복사 가능한 1줄 명령어를 제공합니다.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14개 언어 및 RTL 지원</b><br>베트남어, 영어, 중국어(간체/번체), 일본어, 한국어, 유럽 주요 언어와 완전한 아랍어 RTL 레이아웃을 포함해 14개 언어의 기본 UI 및 트레이/메뉴 막대 로컬라이제이션을 지원합니다.</td>
<td width="50%" valign="top"><b>🔐 암호화 기반 신뢰 검증</b><br>일일 서버 및 우회 전략 목록은 <code>ed25519</code>로 서명되고, DNSCrypt 리졸버는 <code>minisign</code>으로 검증되며, 내장 DPI 엔진은 실행할 때마다 고정된 SHA-256 해시와 대조해 검증합니다.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 안전한 백업 및 복원</b><br>설정, 규칙, 목록, 사용자 지정 서버를 하나의 휴대용 JSON 파일로 내보낼 수 있습니다. 비밀 키와 기기 종속 값은 내보내지 않으며, 가져오기 시 Fake SNI나 LAN 공유가 임의로 켜지지 않습니다.</td>
<td width="50%" valign="top"><b>🖥️ 간편 및 전체 모드</b><br>일상 사용을 위한 간결한 원버튼 간편 보기와 실시간 지연 시간 스파크라인, 트레이/메뉴 막대 빠른 제어, RAM에만 보관되는 실시간 쿼리 로그가 포함된 확장형 전체 대시보드를 제공합니다.</td>
</tr>
</table>

## 🎬 동영상 둘러보기

연결, 보호 수준, 서버, DPI 우회, 프록시, 규칙, LAN DNS + iPhone 설정, Fake SNI, 진단 도구, 백업을 다루는 3분 분량의 내레이션 가이드입니다. 미리보기를 클릭하면 소리가 포함된 전체 영상을 시청할 수 있습니다([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Ghostline 동영상 둘러보기 (클릭하여 전체 영상 보기)"></a>
</p>

## 🔒 개인정보 보호

Ghostline은 사용자 기기 내에서만 완전히 동작하며 **텔레메트리, 계정, 분석 수집 기능이 전혀 없습니다**. 방문한 도메인이나 프록시 목적지는 디스크에 절대 기록되지 않으며(실시간 쿼리 및 연결 로그는 RAM에만 유지됨), 전체 네트워크 요청 목록과 보안 보증 내용은 **[PRIVACY.md](../PRIVACY.md)** 에서 확인할 수 있습니다.

## 📚 문서

| 문서 | 개요 |
| --- | --- |
| [문서 색인](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | 모든 Ghostline 가이드 및 기술 참고 자료 전체 목록 |
| [빠른 시작](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | 첫 실행, 원클릭 연결, 차단된 사이트 해결 및 긴급 DNS 복구 |
| [설치, 업데이트 및 제거](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | 시스템 요구 사항, 패키지, SHA-256 검증, 앱 내 자체 업데이트 및 깔끔한 삭제 방법 |
| [사용자 가이드](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | 각 화면, DPI 우회, 프록시, 규칙, LAN DNS, Fake SNI 및 도구 상세 안내 |
| [아키텍처 및 안전장치](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | 데이터 흐름, Windows 5단계 / systemd / launchd 복구, 소스 빌드 및 프로젝트 구조 |
| [플랫폼 매트릭스](../docs/platforms.md) | Windows, Linux, macOS별 OS 전용 구현을 정리한 메인테이너용 매핑 |
| [개인정보 처리방침](../PRIVACY.md) | 무관제(Zero-telemetry) 원칙, 로컬 데이터 저장 및 서명된 목록 검증 |
| [기여 안내](../CONTRIBUTING.md) 및 [보안](../SECURITY.md) | 버그 제보, 번역/PR 기여 방법 및 취약점 책임 공개 절차 |

## ⚠️ 알려진 제한 사항

- **macOS:** Apple Silicon(M1 이상) 탑재 macOS 26+가 필요합니다. Fake SNI 및 LAN DNS 서버는 macOS에 포함되지 않습니다. 게임 트래픽이 TUN을 거치지 않도록 SpoofDPI는 블랙리스트 전용(IPv4)으로 동작합니다. 쿼리가 Ghostline을 우회한다면 iCloud 비공개 릴레이 또는 브라우저 내장 보안 DNS를 끄세요. `Ghostline.app`을 휴지통으로 옮겨도 LaunchDaemon은 제거되지 않으므로 먼저 **설정 → 서비스 제거**를 통해 제거하세요.
- **Windows:** 릴리스 바이너리에 아직 Authenticode 서명이 적용되지 않았습니다(SHA-256을 검증한 뒤 SmartScreen에서 *추가 정보 → 실행*을 클릭하세요). 일부 백신 프로그램이 WinDivert를 오진할 수 있으므로 `bin\zapret2`를 예외 항목에 추가하세요. LAN 공유를 사용하려면 **개인** 네트워크 프로필이 필요합니다.
- **Linux:** `systemd`, GTK 4, WebKitGTK 6.0이 필요합니다(AppImage는 glibc 2.39+ 필요). GNOME은 기본 시스템 트레이를 제공하지 않습니다. 시스템 프록시 자동 구성은 GNOME과 KDE를 지원합니다. Ubuntu 등의 Chromium에서 Fake SNI를 사용하려면 `libnss3-tools`가 필요합니다.
- **LAN DNS:** PC의 DNS를 사용하는 기기는 PC 연결이 끊기거나 절전 모드로 들어가면 인터넷 연결이 끊깁니다(LAN 클라이언트가 활성 상태일 때는 연결 해제 전 Ghostline이 확인 메시지를 표시합니다).

## ⚖️ 면책 조항

Ghostline은 개인정보 보호, 보안, 연구 및 교육 목적으로 제공됩니다. 거주 관할권의 법률과 네트워크 제공업체의 약관을 준수할 전적인 책임은 사용자 본인에게 있습니다. Ghostline은 당국이 차단한 사이트 목록을 포함, 권장 또는 유지 관리하지 않습니다. 본 소프트웨어는 어떠한 종류의 보증도 없이 "있는 그대로" 제공됩니다 — 자세한 내용은 [LICENSE](../LICENSE)를 참고하세요.

## 📄 라이선스 및 출처

**[GNU GPL-3.0-only](../LICENSE)** 로 배포됩니다(v0.1.0–v0.1.1은 MIT). [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [Wails v3](https://v3.wails.io)를 기반으로 제작되었으며 [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient)에서 영감을 받았습니다. 서드파티 라이선스 목록은 [NOTICE](../NOTICE)에 수록되어 있습니다.

## 💖 후원하기

Ghostline은 무료 오픈소스 소프트웨어입니다. 먼저 Ghostline이 의존하는 업스트림 엔진([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io))을 후원해 주시면 감사하겠습니다. Ghostline을 직접 후원하시려면 아래 방법을 이용해 주세요:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="PayPal로 후원하기"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**스테이블코인 (USDT / USDC — BNB Smart Chain BEP20 또는 Arc 전용):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (클릭하여 QR 코드 보기)</summary>
<br>
MoMo 또는 베트남 은행 앱(VietQR / Napas 247)으로 스캔하세요.
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="MoMo / VietQR 후원 QR 코드"></p>
</details>
