<div align="center">

<img src="../build/appicon.png" width="104" height="104" alt="Logo Ghostline">

# Ghostline

**DNS chiffré et contournement DPI en un clic pour Windows, Linux et macOS.**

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
  <a href="#ghostline"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/fr-active-dark.svg"><img src="../docs/images/languages/fr-active-light.svg" alt="Français" height="32"></picture></a>
  <a href="README.ru.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ru-inactive-dark.svg"><img src="../docs/images/languages/ru-inactive-light.svg" alt="Русский" height="32"></picture></a>
  <a href="README.tr.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/tr-inactive-dark.svg"><img src="../docs/images/languages/tr-inactive-light.svg" alt="Türkçe" height="32"></picture></a>
  <a href="README.pt-BR.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/pt-BR-inactive-dark.svg"><img src="../docs/images/languages/pt-BR-inactive-light.svg" alt="Português (Brasil)" height="32"></picture></a>
  <a href="README.uk.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/uk-inactive-dark.svg"><img src="../docs/images/languages/uk-inactive-light.svg" alt="Українська" height="32"></picture></a>
  <a href="README.ar.md"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/languages/ar-inactive-dark.svg"><img src="../docs/images/languages/ar-inactive-light.svg" alt="العربية" height="32"></picture></a>
</p>
<!-- languages:end -->

<a href="https://hashcott.github.io/ghostline/"><picture><source media="(prefers-color-scheme: dark)" srcset="../docs/images/website/fr-dark.svg"><img src="../docs/images/website/fr-light.svg" alt="Site web et téléchargement" height="38"></picture></a>

[![CI](https://github.com/hashcott/ghostline/actions/workflows/ci.yml/badge.svg)](https://github.com/hashcott/ghostline/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hashcott/ghostline?include_prereleases&sort=semver&color=059669)](https://github.com/hashcott/ghostline/releases)
[![Downloads](https://img.shields.io/github/downloads/hashcott/ghostline/total?color=0284c7)](https://github.com/hashcott/ghostline/releases)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](../LICENSE)
![Platforms](https://img.shields.io/badge/platform-Windows%2010%2F11%20x64%20%7C%20Linux%20x86__64%20%7C%20macOS%2026%2B%20arm64-0ea5e9)

</div>

---

Ghostline exécute un serveur DNS chiffré local (`127.0.0.1` / `::1`) qui transmet vos requêtes via **DoH, DoT, DoQ ou DNSCrypt** vers le résolveur vérifié le plus rapide. Lorsque le réseau perturbe les connexions chiffrées par inspection approfondie des paquets (DPI), Ghostline associe le DNS chiffré à des moteurs de contournement DPI intégrés et vérifiés par empreinte (**zapret2**, **GoodbyeDPI**, ou le TUN sélectif **SpoofDPI** sur macOS) ainsi qu'à une fragmentation web automatique. Surtout, il est conçu pour **toujours restaurer votre DNS d'origine**, même après un plantage, une mise en quarantaine par un antivirus ou une coupure de courant.

> ⚖️ En téléchargeant ou en utilisant Ghostline, vous acceptez l'[Avertissement](#avertissement) et la [licence GPL-3.0](../LICENSE). Ghostline est conçu pour la confidentialité, la sécurité et la recherche ; vous êtes responsable de son utilisation conforme à la loi.

<p align="center">
  <img src="../docs/screenshots/simple-en.png" height="360" alt="Interface Simple de Ghostline">
  &nbsp;
  <img src="../docs/screenshots/overview-en.png" height="360" alt="Interface Complète de Ghostline">
</p>

## 📦 Installation et mise à jour

### Installation en une ligne

**Windows 10 / 11 (x64)** — dans PowerShell :

```powershell
irm https://hashcott.github.io/ghostline/install.ps1 | iex
```

**Linux (x86_64) et macOS (Apple Silicon, macOS 26+)** — dans le Terminal :

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
```

Pour installer une version bêta précise sur Linux ou macOS :

```bash
curl -fsSL https://hashcott.github.io/ghostline/install.sh | GHOSTLINE_VERSION=<version> sh
```

Les deux scripts vérifient le SHA-256 par rapport à `SHA256SUMS` avant l'installation ([install.ps1](../site/install.ps1), [install.sh](../site/install.sh)).

### Téléchargements manuels

Obtenez l'installateur détecté automatiquement sur la **[page de téléchargement](https://hashcott.github.io/ghostline/)** ou choisissez-le dans les **[GitHub Releases](https://github.com/hashcott/ghostline/releases)** :

| Plateforme | Paquet | Notes |
| --- | --- | --- |
| **Windows 10/11 x64** | `ghostline-amd64-installer.exe` / `Ghostline-<ver>-portable.zip` | L'installateur prend en charge les mises à jour en 1 clic ; la version portable stocke les données dans `data\` |
| **macOS 26+ (Apple Silicon)** | `Ghostline-<ver>-macos-arm64.dmg` | Glissez dans `/Applications` pour profiter des mises à jour en 1 clic sans mot de passe |
| **Ubuntu 24.04+ / Debian 13+** | `ghostline_<ver>_amd64.deb` | `sudo apt install ./ghostline_<ver>_amd64.deb` |
| **Fedora 41+** | `ghostline-<ver>-1.x86_64.rpm` | `sudo dnf install ./ghostline-<ver>-1.x86_64.rpm` |
| **Arch / Manjaro / Autres Linux** | `ghostline-<ver>-linux-amd64.tar.gz` / `.AppImage` / `PKGBUILD` | Exécutez `sudo ./install.sh`, `makepkg -si` ou `chmod +x *.AppImage` |

### Mise à jour

- **macOS (`/Applications/Ghostline.app`) et Windows (installateur) :** lorsqu'une nouvelle version est disponible, Ghostline affiche une fenêtre de mise à jour — cliquez sur **Mettre à jour maintenant** pour télécharger, vérifier `ed25519` + SHA-256 (+ `codesign` sur macOS), installer, redémarrer et reconnecter automatiquement.
- **Linux :** la fenêtre propose un bouton de téléchargement direct du paquet ainsi qu'une commande de mise à jour en 1 ligne adaptée à votre type d'installation (`.deb`, `.rpm`, `tar.gz`, `AppImage` ou `PKGBUILD`).

Les instructions complètes d'installation, de vérification, de dépannage et de désinstallation figurent dans **[Install & Update](../docs/start/install-and-update.md)**.

## ⚡ Pourquoi Ghostline

| | Ghostline | DNS système par défaut | VPN traditionnel |
| --- | --- | --- | --- |
| **DNS chiffré** | DoH, DoT, DoQ et DNSCrypt à l'échelle du système | UDP port 53 en clair (visible et falsifiable par le FAI) | Chiffré, lié au fournisseur VPN |
| **Latence jeux & téléchargements** | **Vitesse native** — routage direct (le TUN sélectif sur macOS exclut `steamcontent.com` et les jeux) | Vitesse native | Saut supplémentaire et limitation de bande passante |
| **Interférences SNI / DPI** | **zapret2**, **GoodbyeDPI**, **SpoofDPI** intégrés et fragmentation proxy | Bloqué / réinitialisé | Contourné via un tunnel distant |
| **Filet de sécurité DNS** | **Restauration à 5 couches** sous Windows ; restauration `systemd` / `launchd` sous Linux et macOS | N/A | Le kill-switch peut bloquer le réseau local ou Internet |
| **Vie privée & coût** | **Gratuit, open source (GPL-3.0), zéro télémétrie** | Le FAI journalise les requêtes | Abonnement et confiance envers le fournisseur |

## ✨ Fonctionnalités

<table>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/servers-en.png" alt="Serveurs"><br><b>Sélection intelligente de serveurs</b> : analyse en parallèle les résolveurs DoH, DoT, DoQ et DNSCrypt, filtre les réponses empoisonnées et mémorise les serveurs sains les plus rapides pour chaque réseau.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/dpi-en.png" alt="Contournement DPI"><br><b>Contournement DPI vérifié par empreinte</b> : <b>zapret2</b> et <b>GoodbyeDPI</b> intégrés (Windows/Linux) avec stratégies quotidiennes signées et réglage automatique, plus le TUN sélectif <b>SpoofDPI</b> (macOS) avec groupes prédéfinis (Steam, Discord, YouTube, X) pour préserver le ping natif en jeu.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/proxy-en.png" alt="Proxy"><br><b>Proxy local et auto-fragmentation</b> : proxy HTTP/HTTPS/SOCKS4/5 avec découpage automatique du TLS ClientHello, intégration au proxy système et partage Wi-Fi sur le réseau local via code QR.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/rules-en.png" alt="Règles et listes"><br><b>Règles et listes communautaires</b> : bloquer, autoriser, faux DNS, fragmenter ou router via un proxy en amont. Importez des listes hosts, AdBlock/AdGuard, dnsmasq, RPZ, Clash, v2ray, sing-box ou CIDR avec mises à jour planifiées.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/dnsserver-en.png" alt="Serveur DNS"><br><b>Serveur DNS pour réseau local</b> <i>(Windows et Linux)</i> : partagez le DNS chiffré avec les téléphones, téléviseurs, consoles et routeurs sur votre Wi-Fi via le port 53 ou DoH, avec page de configuration par QR code et profil iOS.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/fakesni-en.png" alt="Fake SNI"><br><b>Fake SNI</b> <i>(Windows et Linux, optionnel)</i> : domain fronting pour les domaines choisis derrière des CDN compatibles, à l'aide d'un certificat local strictement limité et supprimé à la déconnexion.</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="../docs/screenshots/lookup-en.png" alt="Recherche DNS"><br><b>Outils de diagnostic</b> : requête DNS multi-sources avec détection d'empoisonnement, évaluateur avancé de serveurs (latence, perte, DNSSEC, filtrage publicitaire) et lecteur/générateur de DNS stamps.</td>
<td width="50%" valign="top"><img src="../docs/screenshots/cfscan-en.png" alt="Recherche d'IP Cloudflare"><br><b>Recherche d'IP propres Cloudflare</b> : mesure la latence réelle et la vitesse de téléchargement sur les plages Cloudflare et convertit les IP propres en règles <code>ip=</code> prêtes à l'emploi.</td>
</tr>
</table>

<table>
<tr>
<td width="50%" valign="top"><b>🛡️ Ne perdez jamais Internet</b><br>Sauvegarde le DNS d'origine avant chaque modification. 5 couches de récupération sous Windows (déconnexion propre, chien de garde, restauration au démarrage, tâche à l'ouverture de session, Network Guard SYSTEM) ; récupération <code>systemd</code> et <code>launchd</code> sous Linux et macOS.</td>
<td width="50%" valign="top"><b>🚀 Mises à jour en 1 clic</b><br>Fenêtre de mise à jour intégrée avec progression en direct, vérifiée via <code>ed25519</code> <code>SHA256SUMS.sig</code> + SHA-256 + <code>codesign</code>. Redémarre et se reconnecte automatiquement sur macOS et Windows ; propose le téléchargement direct + une commande en 1 ligne sous Linux.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>🌐 14 langues et RTL</b><br>Interface complète et menus de barre des tâches/barre de menus traduits dans 14 langues, dont le vietnamien, l'anglais, le chinois (simplifié/traditionnel), le japonais, le coréen, les langues européennes et une mise en page arabe RTL complète.</td>
<td width="50%" valign="top"><b>🔐 Confiance cryptographique</b><br>Listes quotidiennes de serveurs et de stratégies signées avec <code>ed25519</code> ; résolveurs DNSCrypt vérifiés avec <code>minisign</code> ; moteurs DPI intégrés contrôlés par empreintes SHA-256 épinglées avant chaque lancement.</td>
</tr>
<tr>
<td width="50%" valign="top"><b>💾 Sauvegarde et restauration sûres</b><br>Exportez réglages, règles, listes et serveurs personnalisés dans un seul fichier JSON portable. Les secrets et valeurs liées à la machine ne sont jamais exportés, et l'importation n'active jamais silencieusement Fake SNI ni le partage LAN.</td>
<td width="50%" valign="top"><b>🖥️ Modes Simple et Complet</b><br>Vue Simple compacte à un bouton pour le quotidien et tableau de bord Complet extensible avec courbes de latence en temps réel, contrôles rapides dans la barre d'état et journaux de requêtes uniquement en RAM.</td>
</tr>
</table>

## 🎬 Visite guidée en vidéo

Une présentation commentée de 3 minutes couvrant la connexion, les niveaux de protection, les serveurs, le contournement DPI, le proxy, les règles, le DNS local + configuration iPhone, Fake SNI, les outils de diagnostic et la sauvegarde. Cliquez sur l'aperçu pour voir la vidéo complète avec le son ([Tiếng Việt](../docs/videos/guide-vi.mp4)).

<p align="center">
  <a href="../docs/videos/guide-en.mp4"><img src="../docs/videos/guide-en.webp" width="720" alt="Visite guidée vidéo de Ghostline (cliquer pour la vidéo complète)"></a>
</p>

## 🔒 Vie privée

Ghostline fonctionne entièrement sur votre appareil, **sans télémétrie, sans compte et sans suivi analytique**. Les domaines visités et les destinations du proxy ne sont jamais écrits sur le disque (les journaux de requêtes et de connexions en direct restent uniquement en RAM). Consultez **[PRIVACY.md](../PRIVACY.md)** pour la liste complète des requêtes réseau et des garanties de sécurité.

## 📚 Documentation

| Document | Aperçu |
| --- | --- |
| [Index de la documentation](../docs/README.md) ([Tiếng Việt](../docs/vi/README.md)) | Carte complète de tous les guides et références techniques de Ghostline |
| [Démarrage rapide](../docs/start/quick-start.md) ([Tiếng Việt](../docs/vi/start/quick-start.md)) | Premier lancement, connexion en 1 clic, déblocage de sites et restauration DNS d'urgence |
| [Installation, mise à jour et désinstallation](../docs/start/install-and-update.md) ([Tiếng Việt](../docs/vi/start/install-and-update.md)) | Prérequis système, paquets, vérification SHA-256, mise à jour intégrée et suppression propre |
| [Guide utilisateur](../docs/user-guide.md) ([Tiếng Việt](../docs/huong-dan-su-dung.md)) | Présentation détaillée de chaque écran, contournement DPI, proxy, règles, DNS local, Fake SNI et outils |
| [Architecture et filet de sécurité](../docs/architecture.md) ([Tiếng Việt](../docs/vi/architecture.md)) | Flux de données, récupération Windows à 5 couches / systemd / launchd, compilation depuis les sources et structure du projet |
| [Matrice des plateformes](../docs/platforms.md) | Carte destinée aux mainteneurs recensant chaque implémentation spécifique à Windows, Linux et macOS |
| [Politique de confidentialité](../PRIVACY.md) | Engagement zéro télémétrie, stockage local des données et vérification des listes signées |
| [Contribuer](../CONTRIBUTING.md) et [Sécurité](../SECURITY.md) | Signaler un bug, contribuer aux traductions ou PR et divulguer une vulnérabilité de manière responsable |

## ⚠️ Limitations connues

- **macOS :** nécessite macOS 26+ sur Apple Silicon (M1+) ; Fake SNI et le serveur DNS local ne sont pas inclus sur macOS ; SpoofDPI fonctionne uniquement en liste noire (IPv4) afin que le trafic de jeu reste hors du TUN ; désactivez le Relais privé iCloud et le DNS sécurisé intégré au navigateur si des requêtes contournent Ghostline. Glisser `Ghostline.app` vers la Corbeille ne supprime pas le LaunchDaemon — désinstallez d'abord via **Paramètres → Désinstaller le service**.
- **Windows :** les versions ne sont pas encore signées avec Authenticode (vérifiez le SHA-256, puis cliquez sur *Informations complémentaires → Exécuter quand même* dans SmartScreen) ; certains antivirus signalent WinDivert (ajoutez `bin\zapret2` aux exclusions) ; le partage sur le réseau local exige un profil réseau **Privé**.
- **Linux :** nécessite systemd, GTK 4 et WebKitGTK 6.0 (l'AppImage requiert glibc 2.39+) ; GNOME n'a pas de zone de notification par défaut ; la configuration automatique du proxy système prend en charge GNOME et KDE ; Fake SNI sous Chromium/Ubuntu nécessite `libnss3-tools`.
- **DNS local (LAN) :** les appareils utilisant le DNS de votre PC perdent l'accès à Internet lorsque le PC se déconnecte ou se met en veille (Ghostline demande confirmation avant de se déconnecter si des clients LAN sont actifs).

## ⚖️ Avertissement

Ghostline est fourni à des fins de confidentialité, de sécurité, de recherche et d'éducation. Vous êtes seul responsable du respect des lois de votre juridiction et des conditions de votre fournisseur réseau. Ghostline ne distribue, ne recommande ni ne maintient de listes de sites bloqués par les autorités. Fourni « tel quel », sans garantie d'aucune sorte — voir [LICENSE](../LICENSE).

## 📄 Licence et crédits

Publié sous licence **[GNU GPL-3.0-only](../LICENSE)** (les versions v0.1.0–v0.1.1 étaient sous licence MIT). Basé sur [AdGuard dnsproxy](https://github.com/AdguardTeam/dnsproxy), [zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert) et [Wails v3](https://v3.wails.io), et inspiré par [DNSveil / SecureDNSClient](https://github.com/msasanmh/SecureDNSClient). Les licences tierces sont listées dans [NOTICE](../NOTICE).

## 💖 Faire un don

Ghostline est gratuit et open source. Pensez d'abord à soutenir les moteurs en amont sur lesquels il s'appuie ([zapret2](https://github.com/bol-van/zapret2), [GoodbyeDPI](https://github.com/ValdikSS/GoodbyeDPI), [SpoofDPI](https://github.com/xvzc/SpoofDPI), [WinDivert](https://github.com/basil00/WinDivert), [dnsproxy](https://github.com/AdguardTeam/dnsproxy), [Wails](https://wails.io)). Pour soutenir directement Ghostline :

<p align="center">
  <a href="https://paypal.me/hashcott"><img src="https://img.shields.io/badge/PayPal-hashcott-00457C?logo=paypal&logoColor=white" alt="Faire un don avec PayPal"></a>
  <a href="https://buymeacoffee.com/hashcott"><img src="https://img.shields.io/badge/Buy%20Me%20a%20Coffee-hashcott-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy Me a Coffee"></a>
</p>

**Stablecoins (USDT / USDC — BNB Smart Chain BEP20 ou Arc uniquement) :**

```
0x3C0E297cC77416DA2Ac108F09360d7Bf7C4E2c8e
```

<details>
<summary><b>MoMo / VietQR</b> (cliquer pour afficher le code QR)</summary>
<br>
À scanner avec MoMo ou toute application bancaire vietnamienne (VietQR / Napas 247).
<p align="center"><img src="../docs/donate-momo.png" width="240" alt="Code QR de don MoMo / VietQR"></p>
</details>
