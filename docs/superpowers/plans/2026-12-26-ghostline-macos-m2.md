# Ghostline macOS M2 (SpoofDPI Selective TUN) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add full macOS DPI bypass using bundled SpoofDPI v1.8.2 in selective TUN mode (`utunN`) with a DNS response hook, preset domain groups, macOS autotune, crash/network/VPN lifecycle handling, capability-driven DPI UI, and root integration tests.

**Architecture:** SpoofDPI v1.8.2 (`arm64`) runs as a root child of `ghostlined` in headless `--app-mode tun` without `--auto-configure-network`. A cross-platform selective TUN router (`internal/dpi/tunroute.go`) + thin darwin OS wrapper (`tunroute_darwin.go`, `runner_darwin.go`) configures `utunN` and hooks `internal/engine`'s DNS response path to add IPv4 host routes (and strip IPv6 answers/hints) exclusively for domains in the user's blacklist, leaving games and all other traffic on the physical NIC. Shared orchestrator/service/UI code stays OS-agnostic through capability fields (`DefaultDPIEngine`, `DPIBlacklistOnly`, `StrictAutotuneTLS`, `DPIInfo`).

**Tech Stack:** Go 1.27 (`CGO_ENABLED=0` for `ghostlined`), `miekg/dns`, `dnsproxy`, SpoofDPI v1.8.2 (Apache-2.0), React 19 + TypeScript + Vitest + i18next.

**Spec:** `docs/superpowers/specs/2026-12-25-ghostline-macos-design.md` (§5.2, §6, §7, §9, §10, §13) + M0 findings verified on macOS 27.2.1 (2026-12-26):
- SpoofDPI v1.8.2 starts without `--auto-configure-network`, logs `server started on utunN;` (with ANSI escapes when attached to a TTY), and forwards selective host routes (`route -n add -host <IP> -interface utunN`) **without** requiring a scoped default route (`IP_BOUND_IF` works out of the box).
- `kill -9` on `spoofdpi` automatically removes `utunN` and all routes through it.
- On VNPT SNI censorship, `chunk:3 + disorder + fake-preflight 2 + syn-ack-timeout 300 + quic drop` bypassed `bbc.com` (`301`) over selective `utunN`.

## Global Constraints

- Target OS: macOS 26+ Apple Silicon (`darwin/arm64`); code must not assume architecture so `amd64` can be added later with pins + build job.
- `ghostlined` must build with `CGO_ENABLED=0`; logic lives in non-suffixed files and `_darwin.go` files only perform OS syscalls/commands.
- Windows and Linux behavior must remain unchanged; `assets/spoofdpi` must never enter Windows or Linux binaries (`tools/depcheck` enforces this).
- No new Go or npm dependencies.
- Never bump `Settings.Version` (stays `5`); backups imported from any OS must stay valid; `Scope` in saved settings is ignored on macOS without overwriting it.
- Never run `sudo` or mutate the developer Mac's DNS, routes, proxy, firewall, `/Applications`, or `launchd` in automated unit tests (root tests are gated behind `//go:build darwin && integration_root`).
- Never add `Co-Authored-By:` or "Generated with" trailers to any commit message.
- Keep `Fake SNI` and `DNS server` hidden on macOS (`NoCerts: true`).

## Review Focus

1. **Mutating cached `*dns.Msg` in `dnsproxy`:** If `Engine.handle` strips `AAAA` records or `ipv6hint` parameters in-place on a `*dns.Msg` returned from `dnsproxy`'s cache, later queries after DPI stops (or non-matched queries) would see corrupted cached answers. Always clone `d.Res = d.Res.Copy()` before mutating in the hook. *(Pinned by Task 2 test `TestEngine_OnResponseDoesNotMutateCache`.)*
2. **ANSI codes and pipe backpressure on `spoofdpi` stdout/stderr:** `spoofdpi` writes ANSI color sequences around `server started on utunN;` and keeps writing logs for its entire lifetime. Failing to strip ANSI breaks `utunN` parsing, and stopping reads after `utunN` is found blocks `spoofdpi` once the OS pipe buffer fills. *(Pinned by Task 3 tests `TestParseUTUNLine_StripsANSI` and `TestDarwinRunner_DrainsPipe`.)*
3. **DNS spoofing / forbidden IP routing loops:** A malicious or misconfigured DNS answer for a blacklisted domain returning `127.0.0.1`, `192.168.1.1` (gateway), local NIC IP, RFC1918/CGNAT/link-local/multicast, or one of Ghostline's own encrypted upstream DNS server IPs must NEVER be routed into `utunN`, or Ghostline will cut off LAN/DNS connectivity. *(Pinned by Task 3 test `TestTunRouter_ForbidsUnsafeIPs`.)*
4. **Shared IP across two blacklisted domains + 4096 LRU eviction:** Removing domain A from the blacklist must NOT delete the route for IP X if domain B (still in the blacklist) also resolves to IP X; conversely, when no remaining domain references IP X, the route MUST be deleted. Adding the 4097th unique IP must evict and delete the oldest route. *(Pinned by Task 3 tests `TestTunRouter_SharedIPRefcount` and `TestTunRouter_LRU4096Cap`.)*
5. **macOS Autotune rollback & non-TLS failure handling:** If TUN setup or routing breaks during autotune (causing `StageDNS` or `StageTCP` failure instead of `StageTLS`), autotune must NOT treat that as a passing strategy; and if autotune fails or is cancelled, the user's original blacklist file must be restored verbatim. *(Pinned by Task 4 tests `TestAutotune_StrictTLSRejectsDNSAndTCPFailures` and `TestAutotune_RestoresBlacklistOnFailureOrCancel`.)*

---

### Task 1: SpoofDPI Engine, Domain Groups, Bundled Assets & Depcheck

**Files:**
- Create: `internal/dpi/spoofdpi/pins.go`
- Create: `internal/dpi/spoofdpi/engine.go`
- Create: `internal/dpi/spoofdpi/validate.go`
- Create: `internal/dpi/spoofdpi/groups.go`
- Create: `internal/dpi/spoofdpi/engine_test.go`
- Create: `assets/spoofdpi/doc.go`
- Create: `assets/spoofdpi/embed_darwin_arm64.go`
- Create: `assets/spoofdpi/embed_darwin_other.go`
- Create: `assets/spoofdpi/embed_darwin_test.go`
- Create: `assets/spoofdpi/spoofdpi` (via `tools/fetchdpi`)
- Create: `assets/spoofdpi/LICENSE-spoofdpi.txt` (via `tools/fetchdpi`)
- Modify: `tools/fetchdpi/main.go`
- Modify: `Taskfile.yml`
- Modify: `NOTICE`
- Modify: `tools/depcheck/rules.go`

**Interfaces:**
- Produces:
  - `spoofdpi.Version = "1.8.2"`
  - `spoofdpi.Arm64Pins = map[string]string{"spoofdpi": "fba6eebe87468a3d583578e8f3cbcf45781f96e7598482e553d3f8f9c61e0925"}`
  - `spoofdpi.TarballSHA256Arm64 = "3b6f9a14b837ab157cb20c9fa36434535a7101067cd866f2e2cbc509061dab09"`
  - `spoofdpi.New() dpi.Engine` (`ID() = "spoofdpi"`, `Exe() = "spoofdpi"`, `HotReloadsLists() = true`)
  - `spoofdpi.DomainGroup` struct `{ID string; Name map[string]string; Domains []string}`
  - `spoofdpi.Groups() []DomainGroup` (Steam, Discord, YouTube, X — verified domains, Steam excludes `steamcontent.com`)
  - `spoofdpi.GroupForDomain(domain string) (DomainGroup, bool)`
  - `assets/spoofdpi.FS` (`embed.FS` on `darwin && arm64`, empty on other darwin arches)

- [ ] **Step 1: Write failing unit tests in `internal/dpi/spoofdpi/engine_test.go`**

Test cases:
- `TestEngine_Metadata`: `ID() == "spoofdpi"`, `Exe() == "spoofdpi"`, `HotReloadsLists() == true`, `Files()["spoofdpi"] == Arm64Pins["spoofdpi"]` on arm64.
- `TestEngine_StrategiesOrder`: returns 4 strategies in order `s-split`, `s-disorder`, `s-fake`, `s-fake-disorder` with both `"vi"` and `"en"` names.
- `TestEngine_PresetArgs`: every strategy starts with `serve`, `--clean`, `--app-mode`, `tun`, `--no-tui`, `--ipv6=false`, `--desync-safe-sni`, `www.google.com`, never contains `--auto-configure-network`, and appends the M0-verified flags:
  - `s-split`: `--desync-tls-split-mode sni --desync-quic-mode drop`
  - `s-disorder`: `--desync-tls-split-mode chunk:3 --desync-tls-disorder --desync-quic-mode drop`
  - `s-fake`: `--desync-tls-split-mode sni --desync-tls-fake-preflight 2 --desync-tls-syn-ack-timeout 300 --desync-quic-mode fake --desync-quic-fake-preflight 2`
  - `s-fake-disorder`: `--desync-tls-split-mode chunk:3 --desync-tls-disorder --desync-tls-fake-preflight 2 --desync-tls-syn-ack-timeout 300 --desync-quic-mode drop`
- `TestEngine_ValidateCustom`:
  - Accepts valid `--desync-*` flags (both `--flag value` and `--flag=value` forms): `--desync-tls-split-mode` (`sni`, `random`, `chunk`, `chunk:3`, `first-byte`, `none`), `--desync-tls-disorder`, `--desync-tls-skip`, `--desync-tls-fake-preflight` (0..20), `--desync-tls-fake-preflight-data` (comma-separated hex bytes), `--desync-tls-fake-stutter` (0..10), `--desync-tls-fake-seq-offset`, `--desync-tls-fake-ack-offset`, `--desync-tls-fake-bad-md5sig`, `--desync-tls-syn-ack-timeout` (0..65535), `--desync-fake-ttl-default` (1..255), `--desync-fake-ttl-min` (1..255), `--desync-fake-ttl-max` (1..255), `--desync-fake-ttl-offset` (-255..255), `--desync-quic-mode` (`fake`, `drop`), `--desync-quic-skip`, `--desync-quic-fake-preflight` (0..20), `--desync-udp-fake-preflight` (0..20), `--desync-udp-fake-preflight-data`, `--desync-udp-skip`, `--desync-safe-sni` (valid hostname).
  - Rejects with `dpi.ErrForbiddenFlag`: `--app-mode`, `--auto-configure-network`, `--config`, `-c`, `--dns-addr`, `--dns-mode`, `--dns-https-url`, `--listen-addr`, `--log-level`, `--ipv6`, `--clean`, unknown flags, positional args.
  - Rejects out-of-range integers, malformed hex byte arrays, invalid hostnames, invalid `chunk:0` or `chunk:99999`, unbalanced quotes, and empty custom args.
  - When custom args specify `--desync-safe-sni example.com`, `Args` replaces the default `--desync-safe-sni www.google.com` instead of duplicating it.
- `TestGroups`: verifies the 4 groups (`steam`, `discord`, `youtube`, `x`), confirms `steam` contains `steampowered.com` and `steamcommunity.com` and does NOT contain `steamcontent.com`, and tests `GroupForDomain("store.steampowered.com")` returns `steam`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/dpi/spoofdpi/...`
Expected: FAIL (package does not exist yet).

- [ ] **Step 3: Implement `internal/dpi/spoofdpi/{pins,engine,validate,groups}.go`**

Exact verified groups in `groups.go`:
- `steam`: `steampowered.com`, `steamcommunity.com`, `steamstatic.com`, `steam-chat.com`, `s.team`
- `discord`: `discord.com`, `discordapp.com`, `discordapp.net`, `discord.gg`, `discord.media`
- `youtube`: `youtube.com`, `youtu.be`, `googlevideo.com`, `ytimg.com`, `ggpht.com`, `youtube-nocookie.com`
- `x`: `x.com`, `twitter.com`, `t.co`, `twimg.com`

Exact `pins.go` uses `runtime.GOARCH` to select `Arm64Pins` (returning empty map for unsupported arches so code never hardcodes arm64 outside pin selection).

- [ ] **Step 4: Extend `tools/fetchdpi/main.go`, fetch `assets/spoofdpi/`, update `Taskfile.yml`, `NOTICE`, and `tools/depcheck/rules.go`**

- Add `-what spoofdpi` to `tools/fetchdpi/main.go`: downloads `checksums.txt` and `spoofdpi_1.8.2_darwin_arm64.tar.gz` from `https://github.com/xvzc/SpoofDPI/releases/download/v1.8.2/`, verifies tarball SHA-256 against both `checksums.txt` and `spoofdpi.TarballSHA256Arm64`, extracts `spoofdpi` (verifying `Arm64Pins`) and `LICENSE` -> `LICENSE-spoofdpi.txt`.
- Run `go run ./tools/fetchdpi -what spoofdpi -out assets/spoofdpi`.
- Create `assets/spoofdpi/{doc.go,embed_darwin_arm64.go,embed_darwin_other.go,embed_darwin_test.go}` matching `assets/zapret2`'s pattern (test asserts every file in `spoofdpi.Arm64Pins` exists in `FS` and matches its SHA-256).
- Add `fetch-spoofdpi` task to `Taskfile.yml` and Apache-2.0 entry for SpoofDPI 1.8.2 to `NOTICE`.
- Update `tools/depcheck/rules.go`: add `mod + "/assets/spoofdpi"` to Windows and Linux Forbid rules, and update darwin's `Why` text.

- [ ] **Step 5: Run tests & depcheck to verify**

Run: `go test -v ./internal/dpi/spoofdpi/... ./assets/spoofdpi/... && go run ./tools/depcheck`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/dpi/spoofdpi assets/spoofdpi tools/fetchdpi/main.go Taskfile.yml NOTICE tools/depcheck/rules.go
git commit -m "feat(dpi): add SpoofDPI v1.8.2 engine, domain groups and macOS arm64 asset"
```

---

### Task 2: DNS Engine Response Hook (`internal/engine`)

**Files:**
- Modify: `internal/engine/engine.go`
- Create: `internal/engine/hook_test.go`

**Interfaces:**
- Produces:
  - `engine.Config.OnResponse func(qname string, msg *dns.Msg)` — optional callback invoked on every answer in `Engine.handle` (upstream, cached, and `applyRules`), never for `VerifySuffix`, never in `serve.go` (LAN DNS). Always receives a writable clone (`d.Res = d.Res.Copy()`) so `dnsproxy`'s internal cache is never mutated.

- [ ] **Step 1: Write failing tests in `internal/engine/hook_test.go`**

Test cases:
- `TestEngine_OnResponseCalledForUpstreamAndCache`: queries an A record twice with `CacheEnabled: true`; confirms `OnResponse` runs on both the upstream response and the cached response with the original `qname` (including CNAME chain answers).
- `TestEngine_OnResponseDoesNotMutateCache`: `OnResponse` strips `AAAA` answers while a flag `active == true`; queries `AAAA` (gets empty `NOERROR`), flips `active = false`, queries `AAAA` again from cache and asserts the real `AAAA` record is still intact in cache!
- `TestEngine_OnResponseCalledForRuleIP`: configures an `ip=` rule for `steam.test`; confirms `OnResponse` is invoked with the synthesised A answer before replying.
- `TestEngine_OnResponseSkippedForVerifySuffix`: queries `<nonce>.verify.ghostline.test`; confirms `OnResponse` is NOT called.
- `TestEngine_OnResponseNilIsNoop`: nil `OnResponse` behaves identically to before.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/engine -run TestEngine_OnResponse`
Expected: FAIL (`Config` has no field `OnResponse`).

- [ ] **Step 3: Implement `OnResponse` in `internal/engine/engine.go`**

In `Engine.handle`:
- Keep `VerifySuffix` returning immediately without calling `OnResponse`.
- After `applyRules` returns non-nil `m`, call `e.runOnResponse(name, m)` before returning.
- After `p.Resolve(ctx, d)` returns `err == nil && d.Res != nil`, if `e.cfg.OnResponse != nil`, clone `d.Res = d.Res.Copy()` and call `e.cfg.OnResponse(name, d.Res)`.
- Leave `serve.go` completely untouched so LAN queries never invoke `OnResponse`.

- [ ] **Step 4: Run tests to verify**

Run: `go test -race ./internal/engine/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/engine/engine.go internal/engine/hook_test.go
git commit -m "feat(engine): add optional OnResponse DNS hook with cache-safe cloning"
```

---

### Task 3: Selective TUN Router, macOS Runner, Interceptor & Manager Updates (`internal/dpi`)

**Files:**
- Modify: `internal/dpi/manager.go`
- Modify: `internal/dpi/interceptor.go`
- Create: `internal/dpi/tunroute.go`
- Create: `internal/dpi/tunroute_test.go`
- Create: `internal/dpi/tunroute_darwin.go`
- Create: `internal/dpi/runner_darwin.go`
- Create: `internal/dpi/runner_darwin_test.go`
- Create: `internal/dpi/kill_darwin.go`

**Interfaces:**
- Consumes: `engine.Config.OnResponse` signature `func(qname string, msg *dns.Msg)`
- Produces:
  - Sentinel errors in `internal/dpi`: `ErrVPNActive`, `ErrRouteFailed`
  - Optional interfaces on `Interceptor` checked by `Manager`:
    - `readyWaiter`: `ReadyTimeout() time.Duration` (default 2s single sleep when not implemented, preserving Windows/Linux tests; polling up to `ReadyTimeout()` when implemented)
    - `listRefresher`: `RefreshBlacklist(path string) error`
    - `statusReporter`: `Status() InterceptorStatus` (`TUN string`, `Routes int`)
  - `InterceptorInfo.ScopeLocked bool`, `InterceptorInfo.HasAutoHostlist bool`
  - `dpi.Manager.Status() InterceptorStatus`
  - `dpi.NewDarwinRunner(onUTUN func(string)) Runner`
  - `dpi.NewTunRouter(osOps TunOS, upstreamIPs func() []netip.Addr) *TunRouter` (implements `Interceptor`, `readyWaiter`, `listRefresher`, `statusReporter`, plus `HandleDNS(qname string, msg *dns.Msg)`, `DefaultRoute() (RouteInfo, error)`, `ResetUTUN()`)
  - `dpi.NewDarwinTunInterceptor(upstreamIPs func() []netip.Addr) (*TunRouter, Runner)` (wires `NewDarwinRunner` + `NewTunRouter` with real darwin OS commands)
  - `dpi.KillProcessIfExe(pid int, expectedExe string) error` (darwin: checks `sysctl`/`proc_pidpath` via `lsof` or `ps -p <pid> -o comm=` before `SIGKILL` — pure `CGO_ENABLED=0`)

- [ ] **Step 1: Write failing tests in `internal/dpi/tunroute_test.go` and `internal/dpi/runner_darwin_test.go`**

Test cases in `tunroute_test.go` (runs on ALL OSes via fake `TunOS`):
- `TestTunRouter_DomainMatching`: exact match, subdomain match, case-insensitive, trailing dot, non-matching suffix (`notsteampowered.com` must NOT match `steampowered.com`), `#` comments and blank lines skipped.
- `TestTunRouter_PrepareRejectsVPNDefaultRoute`: default interface `utun3` or `ppp0` -> `Prepare` returns `ErrVPNActive`; default interface `en0` (even when `utun10` exists for Tailscale split-tunnel) -> `Prepare` succeeds.
- `TestTunRouter_ReadyConfiguresUTUNAndFlushesDNS`: once `SetUTUN("utun11")` is called, `Ready(pid)` picks an unused `198.18.x.1`/`198.18.x.2` pair (skipping colliding local subnet), invokes `ConfigureUTUN`, invokes `FlushDNS`, and returns `true`; failure in `ConfigureUTUN` records `ErrRouteFailed`.
- `TestTunRouter_HandleDNS_A_AAAA_HTTPS`:
  - Inactive router does not touch `msg` or add routes.
  - Active router on matched `A` response adds host routes for each allowed IPv4.
  - Active router on matched `AAAA` query clears `msg.Answer` (empty `NOERROR`, preserving header/rcode).
  - Active router on matched `HTTPS`/`SVCB` response strips `SVCBIPv6Hint`, keeps other SvcParams, and adds host routes for `SVCBIPv4Hint` IPv4 addresses.
  - Route add error is swallowed/logged and never panics or drops the DNS answer.
- `TestTunRouter_ForbidsUnsafeIPs`: rejects loopback (`127.0.0.1`), RFC1918 (`10.x`, `172.16.x`, `192.168.x`), CGNAT (`100.64.x`), link-local (`169.254.x`), multicast (`224.x`), unspecified (`0.0.0.0`), broadcast (`255.255.255.255`), default gateway IP, local host interface IP, and active Ghostline upstream DNS server IPs.
- `TestTunRouter_SharedIPRefcount`: domains `a.com` and `b.com` both resolve to `1.2.3.4`; removing `a.com` via `RefreshBlacklist` keeps route `1.2.3.4`; removing `b.com` deletes route `1.2.3.4`. Adding a new domain `c.com` calls `FlushDNS`.
- `TestTunRouter_LRU4096Cap`: inserts 4097 distinct allowed IPv4s; asserts route count stays 4096 and the oldest IP's route was deleted via `DeleteRoute`.
- `TestTunRouter_CleanupIsIdempotent`: clears active flag, deletes tracked routes (ignoring missing-route errors), flushes DNS, calling `Cleanup()` twice returns nil.
- `TestParseUTUNLine_StripsANSI`: parses `\x1b[32mINF\x1b[0m ... \x1b[1mserver started on utun11;\x1b[0m` -> `"utun11"`; ignores unrelated lines.
- `TestManager_PollingReadyTimeout`: tests `Manager.Start` with an interceptor implementing `ReadyTimeout() == 8 * time.Second` where `Ready` turns true on the 3rd poll, and verifies `ErrVPNActive` / `ErrRouteFailed` propagate verbatim.

Test cases in `runner_darwin_test.go` (`//go:build darwin`):
- `TestDarwinRunner_CapturesUTUNAndDrainsPipe`: spawns a tiny `/bin/sh` script that prints ANSI-colored `server started on utun9;` followed by 100 KB of output (more than macOS 64 KB pipe buffer), verifies callback receives `"utun9"`, process does not block, and `Kill()` terminates it cleanly without setting `Setpgid`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/dpi/...`
Expected: FAIL (missing types/functions).

- [ ] **Step 3: Implement `tunroute.go`, `tunroute_darwin.go`, `runner_darwin.go`, `kill_darwin.go`, and update `manager.go` & `interceptor.go`**

Key implementation details:
- `manager.go`:
  - Add `ErrVPNActive = errors.New("dpi: VPN owns the default route")` and `ErrRouteFailed = errors.New("dpi: failed to configure TUN or route")`.
  - In `Start`: if `ic` implements `readyWaiter`, poll every `100ms` (using `m.sleep`) up to `ic.ReadyTimeout()` checking `proc.Exited()`, `ic.Ready(proc.PID())`, and optional `ic.ReadyErr() error` (so `ErrRouteFailed` surfaces cleanly instead of generic `ErrStartFailed`); otherwise keep the exact single `m.sleep(2 * time.Second)` path for Windows/Linux!
  - In `RefreshLists`: if `m.ic` implements `listRefresher`, call `lr.RefreshBlacklist(p.Blacklist)` after copying the file.
  - Note on `extractWith`: on Unix, `spoofdpi` binary must be executable (`0755` for `Exe()`, or `Prepare` chmods `0755` on `filepath.Join(dir, "spoofdpi")` — mirror `interceptor_linux.go` by doing `os.Chmod(filepath.Join(dir, "spoofdpi"), 0o755)` in `Prepare(dir)`!).
- `tunroute_darwin.go`:
  - `DefaultRoute`: runs `/sbin/route -n get default`, parses `interface:` and `gateway:`; VPN if interface has prefix `utun`, `ppp`, or `ipsec`.
  - `ConfigureUTUN(name, local, peer)`: runs `/sbin/ifconfig <name> inet <local> <peer> netmask 255.255.255.252 up`.
  - `AddRoute(ip, utun)`: runs `/sbin/route -n add -host <ip> -interface <utun>` (treats `"File exists"` as idempotent nil).
  - `DeleteRoute(ip)`: runs `/sbin/route -n delete -host <ip>` (treats `"not in table"` as idempotent nil).
  - `FlushDNS()`: runs `/usr/bin/dscacheutil -flushcache` and `/usr/bin/killall -HUP mDNSResponder` (best-effort).
  - `LocalAddrs()`: reads `net.InterfaceAddrs()`.
- `runner_darwin.go`:
  - Starts command with NO `Setpgid: true` (shares daemon process group per spec §5.2).
  - Combines stdout & stderr via `os.Pipe()` (or `cmd.StdoutPipe()` + `cmd.Stderr = cmd.Stdout`), scans with `bufio.Scanner`, strips ANSI CSI escapes (`\x1b\[[0-9;]*[a-zA-Z]`), matches `server started on (utun[0-9]+)` once and invokes `onUTUN`, then `io.Copy(io.Discard, ...)` until EOF.

- [ ] **Step 4: Run tests to verify**

Run: `go test -race ./internal/dpi/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/dpi/
git commit -m "feat(dpi): implement macOS selective TUN router, runner and manager ready polling"
```

---

### Task 4: Shared Store, Core, Orchestrator & Platform Wiring

**Files:**
- Modify: `internal/store/settings.go`
- Modify: `internal/store/v5_test.go` (or create `internal/store/spoofdpi_test.go`)
- Modify: `internal/platform/platform.go`
- Modify: `internal/platform/platform_darwin.go`
- Modify: `internal/platform/platform_darwin_test.go`
- Modify: `internal/platform/recovery.go`
- Modify: `internal/core/core.go`
- Modify: `internal/core/dpiinfo.go`
- Modify: `internal/app/deps.go`
- Modify: `internal/app/errors.go`
- Modify: `internal/app/status.go`
- Modify: `internal/app/dpi.go`
- Modify: `internal/app/autotune.go`
- Modify: `internal/app/health.go`
- Modify: `internal/app/orchestrator.go`
- Modify: `internal/app/service.go`
- Create: `internal/app/dpi_macos_test.go`
- Regenerate: `internal/rpc/client/service_gen.go` (via `go generate ./internal/rpc/client/`)

**Interfaces:**
- Consumes: `spoofdpi.New()`, `spoofdpi.Groups()`, `spoofdpi.GroupForDomain()`, `dpi.NewDarwinTunInterceptor()`, `dpi.KillProcessIfExe()`, `engine.Config.OnResponse`
- Produces:
  - `store.EngineSpoofDPI = "spoofdpi"`, `store.SpoofDPISettings{Strategy string, CustomArgs string}`, `store.DPISettings.SpoofDPI`
  - `app.CodeDPIVPNActive = "DPI_VPN_ACTIVE"`, `app.CodeDPIRouteFailed = "DPI_ROUTE_FAILED"`, `app.CodeDPICrashed = "DPI_ENGINE_CRASHED"`
  - `app.DPIStatus` adds `TUN string`, `Routes int`, `Error *AppError`
  - `app.DPIInfo` adds `ScopeLocked bool`, `HasAutoHostlist bool`, `Groups []DPIDomainGroup`
  - `app.Deps` adds:
    - `DefaultDPIEngine string` (defaults to `store.EngineZapret2` if empty)
    - `DPIBlacklistOnly bool`
    - `StrictAutotuneTLS bool`
    - `DPIRouteCheck func() (iface, gw string, isVPN bool, err error)` (optional: selective TUN route/VPN watcher)
    - `DPIDNSResponse func(qname string, msg *dns.Msg)` (wired to `engine.Config.OnResponse`)
    - `DPIStatus func() (tun string, routes int)` (refreshed into `Snapshot.DPI` on start/stats/refresh)
  - `app.Service.RetryDPI() error` (clears crash backoff / restarts DPI; `RetryZapret2` kept for backwards compat)
  - `app.Service.SaveDPIBlacklist(text string) error`: allows empty text when `o.d.DPIBlacklistOnly` is true (clears routes cleanly and shows UI prompt to pick a group; still refuses empty on Windows/Linux!).

- [ ] **Step 1: Write failing tests in `internal/store/spoofdpi_test.go` and `internal/app/dpi_macos_test.go`**

Test cases:
- `store`:
  - `TestMigrateSettings_PreservesSpoofDPI`: JSON with `"engine": "spoofdpi"`, `"spoofdpi": {"strategy": "s-fake", "customArgs": "--desync-tls-disorder"}` survives `MigrateSettings` with `Version == 5`, and Windows/Linux backups with `"engine": "zapret2"` or `"goodbyedpi"` remain unchanged.
- `app` (`dpi_macos_test.go`):
  - `TestStartDPI_UsesPlatformDefaultEngine`: on macOS (`DefaultDPIEngine: "spoofdpi"`), settings naming `"zapret2"` (or `"goodbyedpi"`) start `"spoofdpi"` without failing; on Windows/Linux (`DefaultDPIEngine: ""`), missing `"goodbyedpi"` still falls back to `"zapret2"`, and GoodbyeDPI fallback only happens when GoodbyeDPI is registered.
  - `TestStartDPI_BlacklistOnlyIgnoresScopeWithoutMutatingSettings`: with `DPIBlacklistOnly: true` and `s.DPI.Scope == "all"`, `planFor` passes `ScopeBlacklist` + `BlacklistPath` to `DPI.Start`, and `s.DPI.Scope` remains `"all"`.
  - `TestStartDPI_MapsVPNActiveAndRouteFailed`: `dpi.ErrVPNActive` -> `CodeDPIVPNActive`, `dpi.ErrRouteFailed` -> `CodeDPIRouteFailed`, stored on `Snapshot.DPI.Error` without disconnecting DNS.
  - `TestAutotune_StrictTLSRejectsDNSAndTCPFailures`: with `StrictAutotuneTLS: true`, a strategy where prober returns `StageDNS` or `StageTCP` is rejected; only when every site returns `StageOK` or `StageHTTP` does it succeed and save `s.DPI.SpoofDPI.Strategy`.
  - `TestAutotune_AddsGroupAndRestoresBlacklistOnFailureOrCancel`: when `store.steampowered.com` is blocked and not in blacklist, autotune temporarily adds the `steam` group domains before probing; when all strategies fail (`CodeAutotuneNoPreset`), blacklist file is restored to its exact prior content; when a strategy succeeds, the added domains stay saved.
  - `TestDPI_NetworkChangeAndVPNLifecycle`:
    - Default interface/gw unchanged -> `DPI.Start` NOT called again.
    - Default interface or gw changed -> DPI restarts.
    - VPN takes default route mid-session -> DPI stops, `DPI.Error.Code == CodeDPIVPNActive`, status stays `protected`.
    - VPN disconnects -> DPI starts automatically and `DPI.Error` clears.
  - `TestDPI_ResumeRestartsSelectiveTUN`: `OnResume` restarts running DPI when `DPIBlacklistOnly` is true.
  - `TestDPI_CrashRestartLimit3In10Min`: simulates `DPI.Running() == false` on health ticks; restarts 3 times within 10 minutes; 4th crash stops retrying, sets `DPI.Error.Code == CodeDPICrashed`, keeps `s.DPI.Enabled == true` in settings, and `RetryDPI()` resets counter and starts again.
  - `TestSaveDPIBlacklist_AllowsEmptyOnBlacklistOnly`: allows `""` when `DPIBlacklistOnly == true`, refuses with `CodeDPIBlacklistEmpty` when `false`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/store/... ./internal/app/...`
Expected: FAIL (new fields/codes/methods undefined).

- [ ] **Step 3: Implement changes across `store`, `app`, `core`, and `platform`**

Key details:
- `internal/core/core.go`:
  - When loading settings on a fresh macOS install (settings file didn't exist yet and `p.Name == "darwin"`), include `"store.steampowered.com"` in `ProbeSites` and set `DPI.Engine = store.EngineSpoofDPI` (without mutating existing user settings!).
  - When `p.EngineProber` is true (macOS), `Prober.Resolve` calls `eng.Resolve(ctx, host)` and filters to IPv4 addresses only (spec §6.6: "Trên macOS nó dùng `Engine.Resolve`, chỉ lấy IPv4").
  - Wire `eng` upstream IP lookup to `TunRouter` (by exposing `orch.ActiveUpstreamIPs()` or reading active `model.Server.IPs` + resolved upstream host IPs in `core.go`), and pass `TunRouter.HandleDNS` via `app.Deps.DPIDNSResponse` into `engine.Config.OnResponse`.
  - In `platform_darwin.go`: wire `NewDarwinTunInterceptor`, `spoofdpi.New()` + `spoofdpiFiles.FS`, `DefaultDPIEngine: store.EngineSpoofDPI`, `DPIBlacklistOnly: true`, `StrictAutotuneTLS: true`, `EngineProber: true`.
  - In `platform/recovery.go` & `watchdog/recover.go`: pass `KillDPIPID` (or let `stopDPI` in `platform_darwin.go` read `st.DPI.PID` and call `dpi.KillProcessIfExe(pid, filepath.Join(paths.BinDir, "spoofdpi", "spoofdpi"))` before `dpiMgr.Stop()` so orphaned `spoofdpi` after `kill -9 ghostlined` is safely verified by path and killed!).
  - Update `app.RunStats` to also sync `sn.DPI.TUN` and `sn.DPI.Routes` from `DPIStatus` when DPI is running so the UI route counter updates live!
- Regenerate RPC bindings:
  - Run `go generate ./internal/rpc/client/` and verify `git diff internal/rpc/client/service_gen.go` only reflects the new `RetryDPI` method.

- [ ] **Step 4: Run all Go tests, vet, and depcheck**

Run: `go test -race ./internal/store/... ./internal/app/... ./internal/core/... ./internal/platform/... ./internal/dpi/... && go vet ./... && go run ./tools/depcheck`
Expected: PASS across all packages.

- [ ] **Step 5: Commit**

```bash
git add internal/store internal/platform internal/core internal/app internal/rpc/client/service_gen.go
git commit -m "feat(macos): wire SpoofDPI selective TUN into store, orchestrator, core and recovery"
```

---

### Task 5: Frontend DPI UI, Domain Groups & Translations

**Files:**
- Modify: `frontend/src/modes/full/pages/Dpi.tsx`
- Modify: `frontend/src/modes/simple/SimpleView.tsx`
- Modify: `frontend/src/modes/simple/ProtectionLevels.tsx` (verify `dpiEnabled` + `max` level when `certs === false`!)
- Modify: `frontend/src/i18n/vi.json`
- Modify: `frontend/src/i18n/en.json`
- Modify: `frontend/src/i18n/vi.darwin.json`
- Modify: `frontend/src/i18n/en.darwin.json`
- Create: `frontend/src/modes/full/dpi-macos.test.tsx`
- Modify: `frontend/src/modes/full/capabilities.test.tsx` (keep Windows/Linux/macOS capability coverage green)
- Modify: `frontend/src/modes/simple/SimpleView.test.tsx`

**Interfaces:**
- Consumes: `DPIInfo` (`engines`, `mechanism`, `avExclusions`, `scopeLocked`, `hasAutoHostlist`, `groups`), `Snapshot.dpi` (`enabled`, `running`, `engine`, `preset`, `fallback`, `tun`, `routes`, `error`), `Settings.dpi.spoofdpi` (`strategy`, `customArgs`), `Service.RetryDPI()`.

- [ ] **Step 1: Write failing Vitest tests in `frontend/src/modes/full/dpi-macos.test.tsx`**

Test cases:
- `hides engine selector, scope selector, AV exclusions and auto-hostlist when capabilities say so`: mocks `DPIInfo` with single engine `spoofdpi`, `scopeLocked: true`, `avExclusions: false`, `hasAutoHostlist: false`, and 4 `groups` (`steam`, `discord`, `youtube`, `x`). Asserts:
  - Engine picker panel/buttons are hidden.
  - Scope All/Blacklist chips are hidden; blacklist textarea is always visible.
  - Auto-hostlist toggle is hidden.
  - Domain group chips (`Steam`, `Discord`, `YouTube`, `X`) are rendered.
- `toggling a domain group adds/removes its domains and saves`: clicking `Steam` adds `steampowered.com`, `steamcommunity.com`, `steamstatic.com`, `steam-chat.com`, `s.team` and calls `Service.SaveDPIBlacklist`; clicking `Steam` again removes them.
- `prompts user to pick a group when DPI is enabled with an empty list`: shows `dpi.emptyListHint` banner/note.
- `shows TUN interface and active route count while running`: mocks `snap.dpi = { enabled: true, running: true, engine: "spoofdpi", preset: "s-split", tun: "utun11", routes: 14 }` and asserts `utun11` and `14` are displayed.
- `shows DPI_VPN_ACTIVE, DPI_ROUTE_FAILED, and DPI_ENGINE_CRASHED with retry button`: clicking retry calls `Service.RetryDPI()`.
- `saves spoofdpi strategy and custom args to settings.dpi.spoofdpi`: selecting `s-fake` saves `settings.dpi.spoofdpi.strategy = "s-fake"`.
- `SimpleView`: shows strategy name for `spoofdpi`, shows `max` protection level only when `certs` is also available (or keeps `dns` + `dpi` + `custom` when `dpi: true, certs: false` — check `ProtectionLevels.tsx` so `max` doesn't try to enable Fake SNI when `certs === false`!).

- [ ] **Step 2: Run Vitest to verify new tests fail**

Run: `cd frontend && npm test -- --run src/modes/full/dpi-macos.test.tsx`
Expected: FAIL.

- [ ] **Step 3: Update `Dpi.tsx`, `SimpleView.tsx`, `ProtectionLevels.tsx`, and i18n JSON files**

Key details:
- `Dpi.tsx`:
  - Add `spoofdpi: "SpoofDPI"` to `ENGINE_NAME` and `spoofdpi: "spoofdpi"` to `ENGINE_EXE`.
  - Support `isSpoof = engine === "spoofdpi"` reading/writing `dpi.spoofdpi` (`{ strategy, customArgs }`) without touching `dpi.zapret2` or `dpi.preset`.
  - Hide engine picker chips & engine hint when `available.length <= 1` (keep mechanism/command preview visible inside the panel or compact footer).
  - When `info?.scopeLocked`: hide scope chips, always show domain group chips (`info.groups`) and blacklist editor; show `dpi.emptyListHint` when `dpi.enabled && entries(saved) === 0`.
  - Show TUN status (`dpi.tunStatus`, e.g., `TUN: utun11 · 14 routes`) when `snap.dpi?.tun` is set.
  - Render `snap.dpi?.error` (`DPI_VPN_ACTIVE`, `DPI_ROUTE_FAILED`, `DPI_ENGINE_CRASHED`), with a `Retry` chip calling `Service.RetryDPI()` on `DPI_ENGINE_CRASHED` / `DPI_ROUTE_FAILED`.
- `ProtectionLevels.tsx`:
  - Note: on macOS `info.dpi` is now `true`, while `info.certs` is `false`. Level `max` enables `dpi + proxy + systemProxy + fakeSni` — since Fake SNI requires `certs`, hide `max` when `!certsEnabled` (`info?.certs === false`) while showing `dns`, `dpi`, `custom`!
- Translations:
  - `vi.json` & `en.json`: `errors.DPI_VPN_ACTIVE`, `errors.DPI_ROUTE_FAILED`, `errors.DPI_ENGINE_CRASHED`, `dpi.engine.spoofdpi`, `dpi.engine.spoofdpiDesc`, `dpi.groups.*`, `dpi.tunStatus`, `dpi.emptyListHint`, `dpi.retry`, `log.DPI_VPN_ACTIVE`, `log.DPI_ENGINE_CRASHED`.
  - `vi.darwin.json` & `en.darwin.json`: override `errors.AUTOTUNE_NO_PRESET.message` to mention that the site may be blocked by IP (spec §6.6).

- [ ] **Step 4: Run full frontend test suite**

Run: `cd frontend && npm test -- --run`
Expected: ALL Vitest suites PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/
git commit -m "feat(ui): add SpoofDPI domain groups, TUN status and capability-driven macOS DPI UI"
```

---

### Task 6: macOS Root Integration Tests & CI Wiring

**Files:**
- Create: `internal/dpi/spoofdpi_root_darwin_test.go`
- Modify: `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: `dpi.NewManager`, `dpi.NewDarwinTunInterceptor`, `spoofdpi.New()`, `assets/spoofdpi.FS`

- [ ] **Step 1: Write `internal/dpi/spoofdpi_root_darwin_test.go` (`//go:build darwin && integration_root`)**

Tests (covering spec §1 criteria 2, 3, 5):
- `TestRootSpoofDPI_SelectiveRoutingAndKill9Recovery`:
  - Skips if `os.Geteuid() != 0`.
  - Extracts real embedded `spoofdpi` into `t.TempDir()`, writes a blacklist containing `example.com`, starts via `Manager.Start(ctx, "spoofdpi", Plan{Strategy: "s-split", Scope: ScopeBlacklist, Blacklist: bl})`.
  - Verifies `Status().TUN` matches `^utun\d+$` and `Manager.Running()` is true.
  - Feeds a synthetic DNS `A` answer for `example.com` -> `93.184.216.34` (or resolved IP of `example.com`) into `tun.HandleDNS`.
  - Runs `/sbin/route -n get <IP>` and asserts output contains `interface: <utunN>`.
  - Runs `/sbin/route -n get 8.8.8.8` and asserts output does NOT contain `interface: <utunN>`.
  - Sends `SIGKILL` (`kill -9`) directly to the `spoofdpi` PID, polls up to 5s verifying `/sbin/route -n get <IP>` no longer uses `<utunN>` and `ifconfig <utunN>` fails.
  - Calls `Manager.Stop()` and asserts nil error.

- [ ] **Step 2: Wire root DPI test into `.github/workflows/ci.yml`**

In the `macos` job's `Root integration` step:
- Compile `go test -c -tags integration_root -o "$RUNNER_TEMP/dpi.test" ./internal/dpi`
- Run `sudo "$RUNNER_TEMP/dpi.test" -test.v -test.run TestRoot`

- [ ] **Step 3: Verify compilation of root test binary (without running `sudo`)**

Run: `go test -c -tags integration_root -o /tmp/dpi.test ./internal/dpi && rm -f /tmp/dpi.test`
Expected: Compiles cleanly with exit code 0.

- [ ] **Step 4: Commit**

```bash
git add internal/dpi/spoofdpi_root_darwin_test.go .github/workflows/ci.yml
git commit -m "test(macos): add root integration test for SpoofDPI selective TUN and wire CI"
```

---

### Task 7: Documentation & Platform Matrix Updates

**Files:**
- Modify: `docs/platforms.md`
- Modify: `README.md`
- Modify: `README.vi.md`
- Modify: `docs/user-guide.md`
- Modify: `docs/huong-dan-su-dung.md`
- Modify: `docs/release-checklist.md`

- [ ] **Step 1: Update macOS DPI documentation across all 6 docs**

- `docs/platforms.md`: mark macOS DPI bypass as implemented (`SpoofDPI v1.8.2`, selective TUN `utunN`, blacklist-only + domain groups Steam/Discord/YouTube/X); keep Fake SNI and LAN DNS server marked not in v1.
- `README.md` & `README.vi.md`: update macOS feature bullets to include DPI bypass via selective TUN (games stay off TUN).
- `docs/user-guide.md` & `docs/huong-dan-su-dung.md`: document macOS DPI domain groups, VPN interaction (`DPI_VPN_ACTIVE`), and limitations (IP-based blocks, IPv6-only networks, browser DoH / iCloud Private Relay).
- `docs/release-checklist.md`: add macOS DPI verification checklist items (criteria 2, 3, 5, 8).

- [ ] **Step 2: Run full local verification suite**

Run:
```bash
go test ./... && go vet ./... && go run ./tools/depcheck && CGO_ENABLED=0 go build -o /dev/null ./cmd/ghostlined && (cd frontend && npm test -- --run)
```
Expected: Every check passes cleanly.

- [ ] **Step 3: Commit**

```bash
git add docs/platforms.md README.md README.vi.md docs/user-guide.md docs/huong-dan-su-dung.md docs/release-checklist.md
git commit -m "docs(macos): document SpoofDPI selective TUN DPI bypass and domain groups"
```
