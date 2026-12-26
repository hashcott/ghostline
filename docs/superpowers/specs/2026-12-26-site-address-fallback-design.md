# Test sites: use another address when the resolved one hangs

**Why.** `store.steampowered.com` resolved to an edge that hangs on large TLS
ClientHellos while other edges work. The engine keeps the fastest answer of
its servers, so the site stayed broken and auto-tune looked for a DPI
strategy that could not exist.

**Behaviour**

- After connecting, and every 5 minutes, the test sites are probed twice. A
  site that fails at TLS both times (or in any way, when it already uses a
  replacement) is looked up on each DNS server in use separately.
- Each public IPv4 address is probed. One that passes twice, with a valid
  certificate for the site, becomes the engine's answer for that exact name.
  AAAA and HTTPS queries for it get an empty answer, so clients use it.
- If no address works, any replacement is dropped and the site is reported as
  blocked, as before.
- User rules win: a site they block or map is left alone.
- Replacements live in memory and end with the connection. The log has only
  the number of sites, never names.

**Limits.** Test sites only, IPv4 only, and only addresses that the DNS
servers in use return.

**Approaches.** (A, chosen) test sites only: fixes the fault with little extra
traffic. (B) check every name: slows DNS and connects to every site visited.
(C) built-in Steam addresses: breaks when they change.
