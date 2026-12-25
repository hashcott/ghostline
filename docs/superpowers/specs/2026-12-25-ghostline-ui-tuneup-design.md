# Ghostline interface tune-up

**Why:** the neutral redesign was dropped (60b2f48). The neon terminal look stays; this makes it easier to read, less repetitive and lighter.

**Goals**

- Secondary text over 4.5:1 contrast; nothing under 11.5px; the grid only behind the Simple view.
- Settings labels read as active; Settings is split into General, Network and Updates.
- Overview lists the servers once and puts proxy, DNS server and Fake SNI in one panel.
- The Servers table starts higher: the "pass" explanation opens on demand.
- Simple: a smaller power button, and the view scrolls when several warnings stack up.
- The ring around the power button turns only while connecting.
- Labels in sentence case, like the tray menu.

**Not changing:** colours, JetBrains Mono, navigation, features, the Go backend, dependencies.

**Approaches**

1. CSS only: smallest, but leaves the repetition on Overview and Servers.
2. **Chosen:** CSS plus small layout changes on Overview, Servers and Settings.
3. A new navigation structure: too much for a tune-up.

**Delivery:** two commits, layout first and wording second, so the wording can be reverted alone. Log lines and text joined into a longer line keep their lower case.

**Checks:** the frontend tests, plus screenshots at the real window sizes (380x580 and 900x600) in both languages.
