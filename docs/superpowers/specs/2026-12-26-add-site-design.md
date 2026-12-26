# "Add a site you want to open"

**Why.** Most people will never find or understand the "test sites" list. They
know one thing: a site does not open. They should be able to name it and have
Ghostline do the rest. Approved with a clickable prototype on 2026-12-26.

## Behaviour

- Simple view, connected: a link "+ Add a site you want to open" replaces the
  latency graph (which stays on Overview). It opens a panel in place of the
  info table: paste a link or a name, press Add.
- Full view: the "Test sites" panel on the DPI page becomes "Sites you want to
  open": an add box, one row per site with its state, and Fix / Remove.
  Overview shows a banner only when a site does not open.
- Ghostline checks the site, tries another address, then tries bypass
  strategies, and says one of:

| Outcome | Meaning | Offer |
|---|---|---|
| fine | opens already | Done |
| address / bypass | fixed | Done |
| down | the site itself fails (DNS, TCP or no reply) | Try again |
| blocked | still fails at TLS after everything | Try again |
| off | fails at TLS and DPI bypass is off | Turn on and fix |
| rule | the user's own rules or block lists block it | Close |

- "blocked" is worded as a likelihood: a server that hangs looks the same.
- Added sites join `probeSites` and are checked every 5 minutes.
- The state lives in the daemon's snapshot, so both views, a closed window and
  a reopened one agree. Only the daemon changes `probeSites`; a stale copy of
  the settings in the UI cannot undo it.
- Site names never go to the log.
- Simple view uses no technical words here; it must not scroll in any language.

## Auto-tune changes (all systems)

- Strategies are scored by the number of test sites that pass. The first one
  that passes all wins at once; otherwise the best one wins if it beats what
  was running before. One dead site no longer fails the whole run.
- `z-fake-ttl` is skipped: it broke even unblocked sites in the lab. It can
  still be chosen by hand.
- `custom` strategies are never replaced by Fix.
- With scope "blacklist", fixing a site adds it to the list; the list is
  restored when nothing worked.

## Defaults

`store.steampowered.com` joins the default sites; an untouched old default list
moves to the new one.

**Later:** parallel lanes and tuning by itself (2026-12-26-dpi-parallel-tune).
