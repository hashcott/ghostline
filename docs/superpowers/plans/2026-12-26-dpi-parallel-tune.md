# DPI Parallel Tune Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Ghostline finds a working DPI strategy by itself, on Linux without touching the user's connections.

**Architecture:** `dpi.Manager` can run extra "lane" engines beside the main one, each on its own NFQUEUE fed only by sockets carrying that lane's mark. The orchestrator probes all test sites in every lane at once, scores the lanes, and restarts the main engine only for a better strategy. Systems without lanes keep trying one at a time, with the same scoring.

**Tech Stack:** Go 1.27, nftables over netlink, nfqws2, React + TypeScript.

**Spec:** `docs/superpowers/specs/2026-12-26-dpi-parallel-tune-design.md`

## Global Constraints

- Main queue stays 200; lane *i* (from 0) uses queue 211+*i* and mark `0x10000001`+*i*; the lane without bypass uses mark `0x10000000`.
- Lane probes: two attempts per site, 3 s each. Re-tune after no change: 1 hour, or a network change, or a new connection.
- Never change DPI by itself when it is off or the strategy is `custom`.
- `z-fake-ttl` is never an auto-tune candidate; it stays selectable by hand.
- Site names never go to the log. New texts exist in all 14 languages.
- No Claude attribution in commits.

## Review Focus

- Disconnect in the middle of a tune: lanes stop at once, DPI is not restarted (Task 3).
- One lane engine fails to start: its strategy is skipped, the others count (Task 1).
- DPI is off and the user presses the button: lanes work with no main engine, and the table is gone afterwards if nothing is chosen (Tasks 1, 3).
- Scope "blacklist" with a blocked site not listed: no switch for its sake (Task 4).
- The network goes down during a tune, so every lane scores 0: nothing changes and no site is called unreachable (Task 3).

---

### Task 1: Lanes in the DPI manager

**Files:** Create `internal/dpi/lanes.go`, `internal/dpi/lanes_test.go`. Modify `internal/dpi/{engine,nftrules,nft_linux,nftic,manager}.go`, `internal/dpi/zapret2/{engine,args_linux,args_windows,args_darwin}.go`. Tests also in `nftrules_test.go`, `nftic_test.go`, `nft_root_test.go`.

**Interfaces — produces:**
- `const LaneQueue = 211`, `const LaneMark = 0x10000000`; `func LaneMarkOf(i int) int` (= `LaneMark+1+i`)
- `Plan.Lane int` (0 = main engine; *n* = queue `LaneQueue+n-1`)
- `var ErrNoLanes error`
- `func (m *Manager) Trial(ctx context.Context, engine string, strategies []string, f func(marks map[string]int)) error`: starts one engine per strategy, calls `f` with the mark of each that is capturing, then always stops them and removes their rules. `ErrNoLanes` when the interceptor has no lanes.
- optional interceptor interface `laneCapturer { PrepareLanes(n int, main bool) error; LaneReady(i, pid int) bool; ClearLanes(main bool) error }`

- [ ] **Step 1: Failing tests.** `TestNftPlan_LanesComeBeforeMainQueue`: with 2 lanes, the rule for mark `0x10000000` accepts; each lane has set-ct-mark, queue 211/212 and accept in "post", queue and accept by ct mark in "pre"; all before the first queue-200 rule. `TestNftPlan_NoLanesUnchanged`. With a fake runner and interceptor: `TestTrial_StopsLanesAndKeepsMain`, `TestTrial_SkipsAnEngineThatExits`, `TestTrial_CleansUpOnCancel`, `TestTrial_WithoutMainRemovesTheTable`, `TestTrial_NoLanes`, `TestNftReady_PollsInsteadOfFixedWait` (start returns after one poll, not 2 s).
- [ ] **Step 2:** `go test ./internal/dpi/...` fails to build on the new names.
- [ ] **Step 3: Implement.** Lanes always use scope "all" and share the engine directory. Hold `m.mu` for the whole trial. `nftInterceptor` also gets `ReadyTimeout() time.Duration` = 3 s, which the manager already polls.
- [ ] **Step 4:** Same command passes; `go vet` with `GOOS=windows` and `GOOS=darwin` is clean.
- [ ] **Step 5: Root test** `TestRoot_LanesCarryOnlyMarkedTraffic` (tag `integration_root`, in a privileged container): start two lanes; a marked connection raises only its lane's packet counter, an unmarked one only the main queue's.
- [ ] **Step 6: Commit** `feat(dpi): run trial engines beside the main one on Linux`.

### Task 2: Probes that carry a mark

**Files:** Modify `internal/probe/probe.go`, `internal/platform/platform.go`, `internal/platform/platform_linux.go`, `internal/core/core.go`, `internal/app/deps.go`, `internal/app/fakes_test.go`. Create `internal/probe/mark_linux.go`. Test `internal/probe/probe_test.go`.

**Interfaces — produces:**
- `Prober.DialMark func(ctx context.Context, mark int, network, addr string) (net.Conn, error)`
- `func (p Prober) ProbeMarked(ctx context.Context, sites []string, mark int, timeout time.Duration) []Result`
- `func DialMark(...)` in `mark_linux.go` (SO_MARK set before connect); `platform.Deps.DialMark`, nil elsewhere

- [ ] **Step 1: Failing test** `TestProbeMarked_UsesMarkAndTimeout`: the dialer receives the mark; a silent server fails at `tls` within the given timeout.
- [ ] **Step 2:** `go test ./internal/probe` fails to build. **Step 3:** implement and wire. **Step 4:** passes.
- [ ] **Step 5: Commit** `feat(probe): probe sites through a marked socket`.

### Task 3: Scoring and the tune itself

**Files:** Create `internal/app/tunescore.go`, `internal/app/tunescore_test.go`, `internal/app/lanetune_test.go`. Modify `internal/app/{autotune,deps,status,errors,fakes_test}.go`.

**Interfaces — consumes:** `Trial`, `ErrNoLanes`, `LaneMark`, `ProbeMarked`. **Produces:**
- `type laneResult struct { ID string; Passed map[string]bool }`
- `func pickLane(lanes []laneResult, current string, bypassOff laneResult) (id string, change bool)`
- `func unreachable(sites []string, lanes []laneResult, bypassOff laneResult) []string` (nil when nothing passed anywhere)
- `func (o *Orchestrator) laneTune(ctx context.Context, sites []string, onProgress func(engine, preset string, i, n int)) (chosen string, err error)`
- `Snapshot.UnreachableSites []string`; log code `SITES_UNREACHABLE` with `count`

- [ ] **Step 1: Failing table test** `TestPickLane`: most sites wins; tie keeps current; tie without current takes list order; no bypass as good as the winner means no change; all zero means no change.
- [ ] **Step 2: Failing flow tests:** `TestLaneTune_SwitchesOnceToTheBest` (exactly one main restart), `TestLaneTune_NoRestartWhenCurrentIsBest`, `TestLaneTune_DeadSiteIsUnreachableNotBlocked`, `TestLaneTune_NeverTriesFakeTTL`, `TestLaneTune_DisconnectStopsIt`, `TestLaneTune_AllZeroChangesNothing`, `TestAutotune_FallsBackToOneByOne` (`ErrNoLanes`), `TestAutotune_OneByOneKeepsTheBestDespiteADeadSite`.
- [ ] **Step 3:** `go test ./internal/app -run 'PickLane|LaneTune|Autotune'` fails.
- [ ] **Step 4: Implement.** `Autotune` (the button) uses `laneTune` first and enables DPI if a strategy wins. One by one stops early at the first strategy that passes every site; otherwise it keeps the best one that beats the state it started from.
- [ ] **Step 5:** `go test -race ./internal/app` passes. **Step 6: Commit** `feat(dpi): score strategies and tune in parallel lanes`.

### Task 4: Tuning by itself

**Files:** Modify `internal/app/{health,orchestrator}.go`. Test `internal/app/lanetune_test.go`.

**Interfaces — consumes:** `laneTune`. **Produces:** `const retuneAfter = time.Hour`, `func (o *Orchestrator) mayTune(s store.Settings, blocked []string) bool`.

- [ ] **Step 1: Failing tests:** `TestAutoTune_BlockedSiteStartsIt`, `TestAutoTune_NotWhenOffOrCustom`, `TestAutoTune_NotWithoutLanes`, `TestAutoTune_WaitsAnHourAfterNoChange`, `TestAutoTune_NetworkChangeResetsTheWait`, `TestAutoTune_IgnoresUnlistedSitesInBlacklistScope`.
- [ ] **Step 2:** they fail. **Step 3:** call it from `probeBlocked` after `rerouteSites`; publish `BlockedSites` and `Probed` once the tune has ended. **Step 4:** `go test -race ./internal/app` passes.
- [ ] **Step 5: Commit** `feat(dpi): tune by itself when a test site is blocked`.

### Task 5: Showing it

**Files:** Modify `frontend/src/modes/simple/SimpleView.tsx`, `frontend/src/modes/full/pages/Dpi.tsx`, `frontend/src/app/store.ts`, 14 files in `frontend/src/i18n/`, `docs/user-guide.md`, `docs/huong-dan-su-dung.md`. Test `SimpleView.test.tsx`.

- [ ] **Step 1: Failing test:** with `unreachableSites: ["store.steampowered.com"]` and no blocked site, a neutral banner names the site and offers no auto-tune button.
- [ ] **Step 2:** implement; vi text: "Không vào được {{sites}}. Lỗi từ trang hoặc đường mạng, không phải do bị chặn DPI." Progress keeps its display, with all lanes as one step.
- [ ] **Step 3:** `npx vitest run` passes. **Step 4: Commit** `feat(ui): tell unreachable sites from blocked ones`.

### Task 6: Proof and package

- [ ] **Step 1:** full Go suite, `-race` on changed packages, lint, UI tests, vet for Windows and macOS, root tests in a container.
- [ ] **Step 2:** rebuild the spike's network (censor + six hops) around the real daemon: blocked sites open without a click, the dead site is reported as unreachable, the user's connections show no failure during a tune, and no engine or rule is left after Disconnect.
- [ ] **Step 3:** build `0.9.0-beta.6.2` from the branch and check that it upgrades beta.6.1.
