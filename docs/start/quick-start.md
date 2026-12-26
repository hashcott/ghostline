# Quick Start

[← Documentation Index](../README.md) · [Tiếng Việt](../vi/start/quick-start.md)

## 1. Install and launch

Install Ghostline with the [one-line command or package](install-and-update.md), then launch it:
- **Windows:** approve the UAC prompt (administrator rights are required for DNS and WinDivert).
- **Linux / macOS:** if the background service (`ghostlined`) is not installed yet, click **Install service** and enter your administrator password once.

## 2. One-click connect

1. Press the central **Power** button.
2. Ghostline scans verified resolvers in parallel, picks the fastest clean servers for your current network, switches system DNS to `127.0.0.1` / `::1`, and runs a leak check.
3. Once status shows **`[ Protected ]`**, all system DNS queries are encrypted.

## 3. When a site still won't load (DPI interference)

If a website resets or times out even with encrypted DNS:

- **Quickest — Add & fix one site:** in the **Simple** view while connected, click **`+ Add a site you want to open`**, paste the link or domain, and click **Add**. Ghostline checks it, tries alternate server addresses across all active encrypted resolvers (accepting only valid certificates), and then tries DPI bypass strategies automatically.
- **Option A — Local Proxy (no kernel driver):** open **Full → Proxy**, enable the local proxy and **Use for this PC**. Ghostline automatically splits TLS ClientHello packets when SNI filtering is detected and remembers the fix per network.
- **Option B — DPI Bypass engine:** open **Full → DPI bypass**, turn it on, manage your watched sites, or click **Auto-tune**:
  - **Windows / Linux:** uses **zapret2** (recommended) or **GoodbyeDPI** (Windows fallback).
  - **macOS (Apple Silicon):** uses **SpoofDPI** in **selective TUN mode** — pick built-in domain groups (**Steam**, **Discord**, **YouTube**, **X**) or add custom domains. Game traffic and `steamcontent.com` downloads stay on your physical interface with native ping.

## 4. Quick controls & switching languages

- Click the **menu bar icon (macOS)** or **system tray icon (Windows / Linux)** to view live protection status, connect/disconnect, toggle DPI or proxy, open **Settings**, or trigger updates.
- Ghostline supports **14 languages** (including Arabic RTL) — switch anytime in **Settings → Language** or from the title bar.

## 5. Disconnect & emergency DNS restore

Press **Disconnect** (or quit from the tray) to restore your original DNS immediately.

If system DNS ever looks wrong after a crash or network change, open **Settings → Restore DNS now**, or run:

- **Windows:** `ghostline.exe --restore`
- **Linux:** `sudo systemctl stop ghostline`
- **macOS:** `sudo "/Library/Application Support/Ghostline/bin/ghostlined" --restore`

Next: explore every screen in the **[Full User Guide](../user-guide.md)**.
