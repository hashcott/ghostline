# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Primary:** Everyday desktop users and PC/Mac gamers who want one-click encrypted DNS and DPI interference protection, then leave Ghostline running quietly in the background without losing internet access or adding game latency.
- **Secondary:** Technical and power users who actively inspect latency and query logs, pick or pin DNS servers, tune DPI strategies and blacklists, configure local proxy/rules/lists/LAN DNS server, or run network diagnostics.

## Product Purpose

Ghostline protects system-wide DNS privacy and keeps encrypted connections working on networks that tamper with DNS or inspect TLS/QUIC traffic (DPI), while guaranteeing the machine's original DNS configuration is always restored on disconnect, crash, or power loss. Success means a casual user connects in one click with zero friction and negligible RAM overhead, while an advanced user has clear, trustworthy controls and diagnostics when needed.

## Positioning

- **Guaranteed DNS recovery:** Snapshots original network DNS before changing anything and enforces multi-layer crash/boot recovery (5 layers on Windows; systemd on Linux; LaunchDaemon on macOS), so users never lose internet access even if the app crashes or is killed.
- **Dual-depth single tool:** Combines a one-click Simple interface (for everyday users/gamers) with a full-featured Full interface (Servers, DPI, Proxy, Rules/Lists, LAN DNS Server, Fake SNI, Diagnostic Tools, Backup/Restore) powered by a single lightweight Go core (`AdGuard dnsproxy` + bundled hash-pinned DPI engines).
- **Transparent and verifiable:** Open-source (GPL-3.0), signed server and strategy catalogs, local-only logs, and explicit Terms of Use gate on first launch.

## Operating Context

- Desktop utility running on **Windows 10/11**, **Linux**, and **macOS** (Apple Silicon, in progress on `feat/macos`).
- Most sessions spend 99% of their time minimized to the system tray / menu bar; the UI window is opened briefly to connect, verify status, switch protection levels, or troubleshoot.
- Two window modes: **Simple mode** (compact ~380×580 default) and **Full mode** (resizable ≥900×600 workspace with sidebar navigation).
- Bilingual **Vietnamese (`vi`)** and **English (`en`)** interface with platform-specific copy overrides (`vi.linux.json`, `en.linux.json`, planned `darwin`).

## Capabilities and Constraints

- **Confirmed features to preserve across the React UI (`frontend/src/`):**
  - First-run **Terms** acceptance screen (`Terms.tsx`).
  - **Simple mode** (`SimpleView.tsx`): Connect/Disconnect/Cancel action, connection status & connect step progress, Protection Levels (`Chỉ DNS`, `DNS + vượt DPI`, `Tối đa`, `Tuỳ chỉnh`), first-run probe & DPI auto-tune feedback, live status summary (server, latency, DPI, uptime, proxy/LAN DNS), update action, warnings & connect error recovery actions.
  - **Full mode** (`FullView.tsx`): Overview (metrics, latency sparkline, live query feed), Servers (searchable/filterable table, scan all, pin/unpin, add custom URLs/stamps), DPI (engine/strategy selector, custom args, scope all vs blacklist, auto-hostlist, DoH fragmentation, probe sites, auto-tune), Proxy & Fake SNI tabs (local proxy, system proxy, LAN share QR, upstream proxies, Fake SNI domains/warning), Rules & Lists (table/text rule editor, community lists), DNS Server (LAN DoH/plain DNS + setup QR), Tools & Logs (DNS Lookup, Advanced Scanner, Cloudflare Clean IP, Stamp builder, structured Logs), Settings & Backup/Restore.
- **Technical constraints:**
  - React 18 + TypeScript + Vite frontend talking to the Go backend through `frontend/src/app/api.ts` and `frontend/src/app/bridge.ts` (currently Wails v3; keeping the UI lightweight in RAM/CPU and avoiding heavy visual/GPU effects is a priority).
  - Must respect `prefers-reduced-motion` and keep existing Vitest/Testing Library testability and accessibility semantics (`role`, `aria-*`, keyboard focus).
  - Platform capability flags (e.g., available DPI engines, system proxy info, OS wording) come from the Go backend rather than hardcoded OS checks.
- **Open decisions (undecided):**
  - Whether the UI shell later migrates from Wails WebView to a tray + `localhost` browser tab (the React redesign stays compatible with both since `api.ts` and `bridge.ts` isolate transport).
  - Exact visual identity / replacement look (to be decided during the redesign flow; the old neon-terminal look is explicitly replaceable).

## Brand Commitments

- **Product name:** Ghostline.
- **Language:** Bilingual Vietnamese (`vi`) and English (`en`), plain direct tone matching `frontend/src/i18n/vi.json` and `en.json`.
- **Legal & honesty commitment:** Clear GPL-3.0 open-source privacy/research framing; first-run Terms screen and Fake SNI risk warning must stay clear and unburied.
- **Visual identity:** No obligation to retain the legacy `#05070a` neon-green terminal theme; user requested a full UI redesign.

## Evidence on Hand

- Incumbent React UI & styles: `frontend/src/` (`SimpleView.tsx`, `FullView.tsx`, `pages/*`, `components/neon/*`, `styles/tokens.css`, `styles/global.css`).
- Copy & translations: `frontend/src/i18n/vi.json`, `en.json`, `vi.linux.json`, `en.linux.json`.
- Existing app icon & screenshots (for reference/anti-reference): `build/appicon.png`, `docs/screenshots/*.png`.
- Product docs: `README.md`, `README.vi.md`, `docs/user-guide.md`, `docs/superpowers/specs/2026-12-25-ghostline-macos-design.md`.

## Product Principles

1. **Zero-anxiety safety:** Never leave the user wondering whether their internet is protected, broken, or still modified — state and recovery paths are unmistakable.
2. **One click for everyone, full power on demand:** Everyday users and gamers finish in Simple mode without wading through networking jargon; power users reach every table, rule, and tool in Full mode without friction.
3. **Featherweight footprint:** Avoid gratuitous visual effects, heavy animations, and bloated chrome so Ghostline stays fast to open and easy on RAM/GPU.
4. **Honest utility over theatrics:** Every indicator, warning, and action reflects real backend state (no fake progress, no decorative noise).

## Accessibility & Inclusion

- Must render Vietnamese diacritics cleanly at compact UI sizes (12–14px) and data tables.
- Preserve keyboard navigation, `:focus-visible` indicators, `aria-*` labels, and `prefers-reduced-motion: reduce`.
