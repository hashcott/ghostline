<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Logo do Ghostline">

# Ghostline

**DNS criptografado e contorno de DPI em um clique para Windows, Linux e macOS.**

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
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-active-dark.svg"><img src="../docs/images/languages/pt-BR-active-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/pt-BR-dark.svg"><img src="../docs/images/website/pt-BR-light.svg" alt="Site e Download" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

O Ghostline executa um servidor DNS criptografado local (`127.0.0.1` / `::1`) encaminhando consultas via **DoH, DoT, DoQ ou DNSCrypt** para o resolvedor verificado mais rápido. Quando as redes interferem em conexões criptografadas por meio de inspeção profunda de pacotes (DPI), o Ghostline combina o DNS criptografado com mecanismos integrados de contorno de DPI com hash fixado (**zapret2**, **GoodbyeDPI** ou TUN seletivo do **SpoofDPI** no macOS) e fragmentação automática na web. Acima de tudo, ele foi projetado para **sempre restaurar seu DNS original**, mesmo após uma falha, quarentena de antivírus ou queda de energia.

> ⚖️ Ao baixar ou usar o Ghostline, você concorda com o [Aviso Legal](#aviso-legal) e com a [licença GPL-3.0](../LICENSE). O Ghostline foi criado para privacidade, segurança e pesquisa; você é responsável por usá-lo de forma legal.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Interface Simples do Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Interface Completa do Ghostline">
</p>

## 📦 Instalação e Atualização

### Instalação em uma linha

**Windows 10 / 11 (x64)** — no PowerShell:

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) e macOS (Apple Silicon, macOS 26+)** — no Terminal:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Para instalar uma versão beta específica no Linux ou macOS:

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Ambos os scripts verificam o SHA-256 em `SHA256SUMS` antes de instalar ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Downloads manuais

Baixe o instalador detectado automaticamente na **[página de Download](https://hashcott.github.io/ghostline/)** ou escolha em **[GitHub Releases](https://github.com/hashcott/ghostline/releases)**:

| Plataforma | Pacote | Observações |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | O instalador oferece atualizações no app em 1 clique; a versão portátil mantém os dados em `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Arraste para `/Applications` para atualizações no app em 1 clique sem senha |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Outros Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Execute `sudo ./install.sh`, `makepkg -si` ou `chmod +x *.AppImage` |

### Atualização

- **macOS (`/Applications/Ghostline.app`) e Windows (instalador):** quando uma nova versão é lançada, o Ghostline exibe um pop-up de atualização no app — clique em **Atualizar Agora** para baixar, verificar `ed25519` + SHA-256 (+ `codesign` no macOS), instalar, reiniciar e reconectar automaticamente.
- **Linux:** o pop-up exibe um botão de download direto do pacote e um comando de atualização copiável de 1 linha adaptado ao seu tipo de instalação (`.deb`, `.rpm`, `tar.gz`, `AppImage` ou `PKGBUILD`).

As instruções completas de instalação, verificação, solução de problemas e desinstalação estão em **[Instalação e Atualização](../docs/start/install-and-update.md)**.

## ⚡ Por que usar o Ghostline

| | Ghostline | DNS padrão do SO | VPN tradicional |
| --- | --- | --- | --- |
| **DNS criptografado** | DoH, DoT, DoQ e DNSCrypt em todo o sistema | Porta UDP 53 em texto simples (visível ao provedor e falsificável) | Criptografado, vinculado ao provedor de VPN |
| **Latência em jogos e downloads** | **Velocidade nativa** — roteamento direto (o TUN seletivo no macOS exclui `steamcontent.com` e jogos) | Velocidade nativa | Salto extra e limitação de banda |
| **Interferência de SNI / DPI** | **zapret2**, **GoodbyeDPI**, **SpoofDPI** integrados e fragmentação via proxy | Bloqueado / redefinido | Contornado via túnel remoto |
| **Rede de segurança de DNS** | **Recuperação em 5 camadas** no Windows; restauração via `systemd` / `launchd` no Linux e macOS | N/A | O kill-switch pode bloquear a rede local/internet |
| **Privacidade e custo** | **Gratuito, código aberto (GPL-3.0), zero telemetria** | O provedor registra as consultas | Assinatura e confiança no provedor |

## ✨ Recursos

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Servidores"><br><b>Seletor Inteligente de Servidores</b>: testa resolvedores DoH, DoT, DoQ e DNSCrypt em paralelo, filtra respostas envenenadas e lembra os servidores saudáveis mais rápidos para cada rede.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="Contorno de DPI"><br><b>Contorno de DPI com Hash Fixado</b>: <b>zapret2</b> e <b>GoodbyeDPI</b> integrados (Windows/Linux) com estratégias diárias assinadas + ajuste automático, e TUN seletivo do <b>SpoofDPI</b> (macOS) com grupos predefinidos (Steam, Discord, YouTube, X) para manter os jogos com ping nativo.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Proxy Local e Fragmentação Automática</b>: proxy HTTP/HTTPS/SOCKS4/5 com divisão automática de TLS ClientHello, integração com o proxy do sistema e compartilhamento na rede local Wi-Fi via QR code.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Regras e listas"><br><b>Regras e Listas da Comunidade</b>: bloqueie, permita, use DNS falso, fragmente ou roteie via proxy upstream. Importe listas hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box ou CIDR com atualizações agendadas.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="Servidor DNS"><br><b>Servidor DNS na Rede Local</b> <i>(Windows e Linux)</i>: compartilhe DNS criptografado com celulares, TVs, consoles e roteadores no seu Wi-Fi pela porta 53 ou DoH, completo com página de configuração por QR e perfil iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows e Linux, opcional)</i>: domain fronting para domínios escolhidos atrás de CDNs compatíveis, usando um certificado local de escopo restrito removido ao desconectar.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="Consulta DNS"><br><b>Ferramentas de Diagnóstico</b>: consulta DNS multiorigem com detecção de envenenamento, avaliador avançado de servidores (latência, perda, DNSSEC, filtragem de anúncios) e leitor/construtor de DNS stamp.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Localizador de IP Cloudflare"><br><b>Localizador de IP Limpo da Cloudflare</b>: mede a latência real e a velocidade de download nas faixas da Cloudflare e transforma IPs limpos em regras <code>ip=</code> prontas para uso.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Nunca Perca a Internet</b><br>Salva um instantâneo do DNS original antes de cada alteração. 5 camadas de recuperação no Windows (desconexão limpa, watchdog, restauração na inicialização, tarefa de logon, SYSTEM Network Guard); recuperação via <code>systemd</code> e <code>launchd</code> no Linux e macOS.</td>
<td width="50%" valign="top"><b>🚀 Atualizações no App em 1 Clique</b><br>Modal de atualização no app com progresso em tempo real, verificado via <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Reinicia e reconecta automaticamente no macOS e Windows; oferece download direto + comando de 1 linha copiável no Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 Idiomas e RTL</b><br>Interface nativa completa e localização da bandeja/barra de menus em 14 idiomas, incluindo vietnamita, inglês, chinês (simplificado/tradicional), japonês, coreano, idiomas europeus e layout árabe RTL completo.</td>
<td width="50%" valign="top"><b>🔐 Confiança Criptográfica</b><br>Listas diárias de servidores e estratégias assinadas com <code>ed25519</code>; resolvedores DNSCrypt verificados com <code>minisign</code>; mecanismos de DPI integrados verificados contra hashes SHA-256 fixados antes de cada execução.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Backup e Restauração Seguros</b><br>Exporte configurações, regras, listas e servidores personalizados para um único arquivo JSON portável. Segredos e valores vinculados à máquina nunca são exportados, e importações nunca ativam Fake SNI ou compartilhamento na rede local silenciosamente.</td>
<td width="50%" valign="top"><b>🖥️ Modos Simples e Completo</b><br>Visualização Simples compacta com 1 botão para o uso diário e painel Completo expansível com gráficos de latência em tempo real, controles rápidos na bandeja/barra de menus e logs de consultas ao vivo apenas na RAM.</td>
</tr>
</table>

## 🎬 Tour em Vídeo

Um tour narrado de 3 minutos cobrindo conexão, níveis de proteção, servidores, contorno de DPI, proxy, regras, DNS na rede local + configuração no iPhone, Fake SNI, ferramentas de diagnóstico e backup. Clique na prévia para assistir ao vídeo completo com áudio ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Tour em vídeo do Ghostline (clique para o vídeo completo)"></a>
</p>

## 🔒 Privacidade

O Ghostline roda inteiramente no seu dispositivo, **sem telemetria, sem contas e sem análises**. Domínios acessados e destinos de proxy nunca são gravados em disco (os logs ao vivo de consultas e conexões permanecem apenas na RAM). Veja **[PRIVACY.md](../PRIVACY.md)** para a lista completa de requisições de rede e garantias de segurança.

## 📚 Documentação

| Documento | Visão geral |
| --- | --- |
| [Índice da Documentação](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Mapa completo de todos os guias e referências técnicas do Ghostline |
| [Início Rápido](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Primeira execução, conexão em 1 clique, correção de sites bloqueados e restauração de emergência de DNS |
| [Instalação, Atualização e Desinstalação](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Requisitos do sistema, pacotes, verificação SHA-256, autoatualização no app e remoção limpa |
| [Guia do Usuário](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Passo a passo detalhado de cada tela, contorno de DPI, proxy, regras, DNS na rede local, Fake SNI e ferramentas |
| [Arquitetura e Rede de Segurança](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Fluxo de dados, recuperação em 5 camadas no Windows / systemd / launchd, compilação do código-fonte e estrutura do projeto |
| [Matriz de Plataformas](../docs/platforms.md) | Mapa para mantenedores de cada implementação específica de SO entre Windows, Linux e macOS |
| [Política de Privacidade](../PRIVACY.md) | Compromisso de zero telemetria, armazenamento local de dados e verificação de listas assinadas |
| [Contribuição](../CONTRIBUTING.md) e [Segurança](../SECURITY.md) | Como relatar bugs, contribuir com traduções/PRs e divulgar vulnerabilidades de forma responsável |

## ⚠️ Limitações Conhecidas

- **macOS:** requer macOS 26+ em Apple Silicon (M1+); Fake SNI e servidor DNS na rede local não estão incluídos no macOS; o SpoofDPI opera apenas em modo lista de bloqueio (IPv4) para manter o tráfego de jogos fora do TUN; desative a Retransmissão Privada do iCloud / DNS Seguro integrado do navegador se as consultas ignorarem o Ghostline. Arrastar o `Ghostline.app` para o Lixo não remove o LaunchDaemon — desinstale antes em **Configurações → Desinstalar serviço**.
- **Windows:** as versões ainda não possuem assinatura Authenticode (verifique o SHA-256 e depois clique em *Mais informações → Executar assim mesmo* no SmartScreen); alguns antivírus sinalizam o WinDivert (adicione `bin\zapret2` às exclusões); o compartilhamento na rede local exige um perfil de rede **Privado**.
- **Linux:** requer systemd, GTK 4 e WebKitGTK 6.0 (AppImage requer glibc 2.39+); o GNOME não tem bandeja padrão; a autoconfiguração de proxy do sistema oferece suporte ao GNOME e ao KDE; o Fake SNI no Chromium/Ubuntu precisa de `libnss3-tools`.
- **DNS na Rede Local:** dispositivos que usam o DNS do seu PC perdem acesso à internet quando o PC se desconecta ou entra em suspensão (o Ghostline solicita confirmação antes de desconectar quando há clientes da rede local ativos).

## ⚖️ Aviso Legal

O Ghostline é fornecido para fins de privacidade, segurança, pesquisa e educação. Você é o único responsável por cumprir as leis da sua jurisdição e os termos do seu provedor de rede. O Ghostline não distribui, recomenda nem mantém listas de sites bloqueados por autoridades. Fornecido "no estado em que se encontra", sem garantias de qualquer tipo — consulte [LICENSE](../LICENSE).

## 📄 Licença e Créditos

Distribuído sob **[GNU GPL-3.0-only](../LICENSE)** (v0.1.0–v0.1.1 eram MIT). Construído sobre [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) e [Wails v3](https://v3.wails.io), e inspirado por [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). As licenças de terceiros estão listadas em [NOTICE](../NOTICE).

## 💖 Doações

O Ghostline é gratuito e de código aberto. Considere apoiar primeiro os projetos base dos quais ele depende ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Para apoiar o Ghostline diretamente:

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Doar com PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoins (USDT / USDC — somente BNB Smart Chain BEP20 ou Arc):**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (clique para exibir o QR code)</summary>
<br>
Escaneie com o MoMo ou qualquer aplicativo bancário vietnamita (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="QR code de doação MoMo / VietQR"></p>
</details>
