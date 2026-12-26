# DPI: find a working strategy by itself, off the user's traffic

**Why.** The user presses Connect and wants every site to open without touching
DPI. Today auto-tune runs once after install, takes about 38 s, tries each
strategy on all traffic, and rejects every strategy if one test site is down.

## Goals

- Detect blocking and pick a strategy without a click.
- Trying strategies does not touch the user's connections (Linux).
- One dead site does not spoil the result for the others.

**Not in scope.** Parallel lanes on Windows and macOS (they keep trying one at
a time, with the new scoring), new strategies, per-site strategies, QUIC tests.

**Must not happen.** Changing DPI when the user turned it off or typed custom
arguments; leaving engines or nftables rules behind; switching back and forth.

## Approaches

1. Keep trying one at a time and fix only the scoring: little work, still slow,
   still on the user's traffic.
2. **Chosen: parallel lanes.** One engine per strategy on its own queue, fed
   only by Ghostline's marked probe connections.
3. zapret2's own per-host switching: covers every site, but a site must fail
   several times first, and it is hard to control. Not tried.

## Behaviour

1. The test sites are checked after connecting and every 5 minutes, as now. A
   hanging site first tries another address (site-address fallback).
2. Sites that still fail at TLS start a tune: one lane per strategy plus one
   lane with no bypass, all test sites, two attempts each, 3 s per attempt.
3. A strategy's score is the number of sites that pass both attempts. The best
   score wins; ties keep the current strategy, then follow the list order.
4. Switch only when the winner beats the current strategy's lane. If the lane
   with no bypass scores as well as the winner, change nothing.
5. A site that fails in every lane is reported as "unreachable", not as blocked.
6. After a tune that changed nothing, wait one hour or for a network change.
7. DPI off or custom arguments: report only. The manual button still tunes.
8. With scope "blacklist", a switch helps only listed sites; others are
   reported only.

## Linux lanes

- Queues 211 and up, one nfqws2 each; the main engine keeps queue 200.
- Probe sockets carry a mark (SO_MARK). Rules for marked connections come
  before the main queue rules and end with accept, so the two never mix. The
  mark is copied to conntrack so that replies reach the same lane.
- The rules live in Ghostline's own table, so existing cleanup and crash
  recovery remove them. Lane engines are killed on finish, cancel and
  Disconnect, and recovery must kill leftovers.
- Engine start waits until the queue is bound instead of a fixed 2 s.

## Findings of the spike (isolated network, simulated censor, 4 runs)

- Four extra engines were ready in 24-57 ms, about 1.4 MB of memory each.
- A tune took 6 s with a 3 s timeout, 10 s with 5 s.
- User connections during a tune: no failure in about 400 new connections;
  the open connection was never late. One at a time took 35 s and about 20% of
  new connections failed, nearly all while `z-fake-ttl` was being tried.
- The lanes told the strategies apart: `z-split` passed the simple censor only,
  `z-disorder` and `z-fake` also the one that joins packets.
- `z-fake-ttl` as shipped broke even the open site, on the main queue too: the
  server reset the connection. Adding a TTL limit to its second step was not
  enough. Fix or remove it separately.

Not tested: a real ISP's blocking, and this on an installed Ghostline.

## Left to the builder

Mark value, names, log codes and texts (14 languages), and how the current
auto-tune progress display shows lanes.
