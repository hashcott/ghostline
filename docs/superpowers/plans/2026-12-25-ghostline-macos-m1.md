# Ghostline macOS M1 (Daemon, DNS, Recovery) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `ghostlined` runs on macOS as a launchd service, sends the whole machine's DNS through Ghostline on Connect, and always gives it back: on Disconnect, crash, `kill -9`, power loss and uninstall. It is driven from the command line; there is no GUI and no DPI yet.

**Architecture:**
- `internal/platform/platform_darwin.go` picks the macOS implementations. Everything M2 and M3 bring (DPI, system proxy, firewall, network identity) is wired to the existing `Unsupported` stubs.
- System DNS is a new `sysdns` backend over *network services* (`networksetup`), because macOS keeps one DNS list per service for IPv4 and IPv6 together. The Windows adapter backend keeps two lists, so it does not fit.
- Recovery reuses `watchdog.RestoreIfOrphaned`: launchd's `KeepAlive`/`RunAtLoad` restarts the daemon, whose first act is already to restore.
- A leak watch in `internal/app`, switched on only by macOS, repeats Connect's leak check during a session.

**Tech Stack:** Go (go.mod 1.26.8, CI 1.27), `golang.org/x/sys/unix`, `networksetup`, `scutil`, `launchctl`, GitHub Actions `macos-26` (arm64).

**Spec:** `docs/superpowers/specs/2026-12-25-ghostline-macos-design.md` (§ numbers below refer to it; M1 covers §4, §5 and the M1 row of §10).

## Global Constraints

- **Windows and Linux behave exactly as before.** Their tests pass unmodified, except the test-only fixes named in Task 1.
- macOS 26+ on Apple Silicon. `ghostlined` builds with `CGO_ENABLED=0`.
- **No new Go module dependencies.**
- Shared code never uses `runtime.GOOS`. Logic lives in unsuffixed files; `_darwin.go` files only call the system. Only `internal/platform` picks implementations.
- Code shared by Linux and macOS goes in a file tagged `//go:build linux || darwin`.
- Every system command runs by absolute path with a 10 s timeout. Its output is never parsed by message text, which can be localised; only by structure (IP addresses, `key : value`, a leading `*`, `** Error`).
- Paths: data `/Library/Application Support/Ghostline/data` (0700), binaries `/Library/Application Support/Ghostline/bin` (0755), logs `/Library/Logs/Ghostline` (0750), run `/var/run/ghostline` (0755). Label `io.github.hashcott.ghostline`.
- **The user decided on 2026-12-25: no push, tests run locally.** Ordinary tests run on the development Mac. The `integration_root` tests and the smoke script change that Mac's real DNS and need `sudo`, so **only the user runs them**, after being told what they change and how to undo it. Agents never call `sudo` and never change DNS, routes or launchd themselves.
- Commits: `type(scope): sentence`, on branch `feat/macos`. **Never** add a `Co-Authored-By` trailer or a "Generated with" line. **Do not push.** The CI jobs are written, but stay unproven until the user pushes.

## Decisions made in this plan

The spec leaves these open; change them here if you disagree.

- A restore that cannot reach another network location's services fails by name and is retried, rather than being skipped. Whether such a service still needs it is read from macOS's saved settings (`preferences.plist`), so the retry ends once each location has had its turn.
- Uninstall stops when DNS cannot be restored. On Linux it carries on.
- A network service without an ID in macOS's saved settings is not managed. If it carries the traffic, Connect's leak check fails and rolls back.
- After a network change, a failed leak check is repeated after 3 s instead of waiting for the next 30 s tick.
- The `GOOS=darwin` build check runs in the `linux` job only; the spec also names the Windows job, which would repeat it.

## Review Focus

1. **The user switches network location while connected.** The old location's services keep `127.0.0.1` but `networksetup` no longer shows them; switching back later would leave the Mac without DNS. Expected: the restore says which location still needs it and keeps the state for a retry. Test: Task 4, `TestServices_RestoreNamesAnotherLocation`.
2. **The user disables a service while connected.** Expected: it is restored too, or DNS is dead when it is enabled again. Test: Task 4, `TestServices_RestoresDisabledService`.
3. **`networksetup` reports success but changes nothing** (it can exit 0 on an error, and a profile can lock the setting). Expected: Connect fails and rolls back. Test: Task 5, `TestNetworkSetup_SetDNSReadsBack`.
4. **The user types their own DNS in System Settings while connected.** Expected: Disconnect keeps what they typed. Test: Task 4, `TestServices_RestoreKeepsUserChange`.
5. **DNS cannot be restored during uninstall.** Expected: the service and the daemon stay, so recovery is still possible. Test: Task 8, `TestLaunchd_UninstallKeepsEverythingWhenRestoreFails`.

## What was checked before writing this

Checked on macOS 27.2.1 with read-only commands and a throwaway copy of the repo. Other macOS versions are unproven.

| Fact | Consequence |
|---|---|
| `networksetup -listallnetworkservices` lists VPN services too | Filter them by the interface type from `scutil`: `VPN`, `IPSec`, or `PPP` with subtype `L2TP` or `PPTP` |
| Some Ethernet services in `scutil` are missing from `networksetup`, and the reverse | `networksetup` decides what is managed; no `scutil` entry means "ID unknown, not a VPN" |
| `/Library/Preferences/SystemConfiguration/preferences.plist` is world-readable and keeps every location's services by ID, with `DNS.ServerAddresses` when set | Read (never write) it with `plutil` to learn whether another location's service is still on loopback |
| `networksetup` can show another name than `UserDefinedName` ("iPhone USB" for "iPhone"), with the same device | Match a service to its ID by name, then by device |
| "Not set" prints a sentence and exits 0 | Keep only lines that parse as an IP address |
| `unix.Recvfrom` on an `AF_ROUTE` socket returns `EAFNOSUPPORT` for every message | Use `unix.Read` |
| The route socket is mostly `RTM_MISS` (28 in 12 s, idle) | React only to `RTM_NEWADDR`, `RTM_DELADDR`, `RTM_IFINFO` |
| `t.TempDir()` exceeds macOS's 104-byte Unix socket path limit | Tests need a short socket path |
| `internal/rpc/client` and `internal/shell` import Wails, which needs cgo on macOS | Leave them out of `CGO_ENABLED=0` checks |
| With stub wiring, `TestDaemon_EndToEnd` passes on macOS | The daemon's life cycle needs no redesign |

**Still unproven:** that macOS's resolver forwards `*.verify.ghostline.test` to `127.0.0.1`. Connect depends on it. Task 5's root test proves it; if it fails, stop and tell the user before going on.

---

### Task 1: The repo builds and tests on macOS

**Files:**
- Create: `internal/dpi/lists_darwin.go`, `internal/dpi/zapret2/args_darwin.go`, `internal/platform/platform_darwin.go`, `internal/testutil/sock.go`
- Rename: `internal/platform/flock_linux.go` → `flock_unix.go` and `flock_linux_test.go` → `flock_unix_test.go` (tag `linux || darwin`)
- Modify: `internal/proxy/mitm/mitm_test.go:110`, `internal/engine/serve_test.go:182`, socket paths in `internal/rpc/rpc_test.go:29,131,254` and `internal/rpc/client/service_test.go:98,127,145,194`, `tools/depcheck/rules.go`, `.github/workflows/ci.yml`

**Interfaces:**
- Produces: `platform.New(exe string) (Deps, error)`, `platform.NewDev(dir string) (Deps, error)`, `platform.ClientSocket() string` for darwin, with the same meaning as on Linux (`$GHOSTLINE_SOCKET` included). `Deps.Name` is `"darwin"`, `UsesDaemon` is true.
- Produces: `testutil.SockPath(t testing.TB) string`: a `ctl.sock` inside `os.MkdirTemp("", "gl")`, removed on cleanup.

- [ ] **Step 1: See it fail.** `CGO_ENABLED=0 go build ./internal/platform ./internal/core` → `undefined: autoHostlistName`, then `undefined: exeName`.
- [ ] **Step 2: Add the per-OS constants.**
  - `lists_darwin.go`: `const autoHostlistName = "auto/autohostlist.txt"` (nothing writes it on macOS).
  - `args_darwin.go`: `const exeName = "nfqws2"` (never started on macOS), `var Pinned = PinsFor(nil)`, `func interceptArgs(bool) []string { return nil }`.
- [ ] **Step 3: Write `platform_darwin.go`** as `newDarwin(dataDir, logDir, runDir string) (Deps, error)`, following `newLinux`. `Paths.BinDir` is `bin` beside `data`. Values:
  - `DNS: sysdns.UnsupportedBackend{}`, `Procs: procs.Unsupported{}` (replaced in Task 6)
  - `SysProxy`, `Certs`, `Firewall`, `NetID`: their packages' `Unsupported{}`
  - `DPIRunner: dpi.UnsupportedRunner{}`, `DPIInterceptor: dpi.NoInterceptor{}`, `DPIEngines` returning nil
  - `Startup: startup.ServiceManaged{}`, a no-op `StartWatchdog`, a no-op `AttachConsole`, and the file key for `UserSecrets` and `MachineSecrets`, all as on Linux
- [ ] **Step 4: Fix the tests that assume Linux or Windows.**
  - `mitm_test.go:110` has a precedence bug that depends on the ClientHello's length: `n := 5 + (int(hdr[3])<<8 | int(hdr[4]))`.
  - `TestServe_SkipsBusyAddr`: listen on `127.0.0.2:0`; if that fails (macOS has only `127.0.0.1`), on `[::1]:0`.
  - Use `testutil.SockPath(t)` for every socket listed above.
- [ ] **Step 5: Run the tests.** `CGO_ENABLED=0 go test $(go list ./internal/... ./tools/... | grep -v -e internal/shell -e internal/rpc/client)` and `go test ./internal/rpc/client` → all `ok`.
- [ ] **Step 6: Add the depcheck rules** for `GOOS: "darwin"`, `Pkg` `./internal/app` and `./internal/core`: forbid Wails, `internal/winutil`, `golang.org/x/sys/windows`, `github.com/google/nftables`, `github.com/godbus/dbus`. Run `go run ./tools/depcheck` → `11 rules ok`.
- [ ] **Step 7: Add the CI job `macos`** (`runs-on: macos-26`): checkout, Go 1.27, then `go vet` and `go test` on `./internal/... ./cmd/... ./tools/...` without `internal/shell`, then golangci-lint v2.15.0 on `./internal/netwatch ./internal/platform ./internal/procs ./internal/rpc ./internal/sysdns ./internal/sysinstall`. No frontend build: the GUI is M3.
- [ ] **Step 8: Commit.** `build(macos): compile and test the shared packages on macOS, with a CI job`

### Task 2: Only root and administrators may control the daemon

**Files:**
- Create: `internal/rpc/peer_unix.go` (`linux || darwin`), `internal/rpc/peer_darwin.go`
- Modify: `internal/rpc/peer.go`, `internal/rpc/peer_linux.go`, `internal/rpc/peer_other.go` (tag `!linux && !darwin`), `internal/rpc/peer_test.go`
- Rename: `internal/rpc/peer_linux_test.go` → `internal/rpc/peer_unix_test.go` (`linux || darwin`)

**Interfaces:**
- Produces: `peerUID(fd int) (uint32, error)` per OS. `AllowGroups` and `groupNames` move unchanged to `peer_unix.go` and call it.
- Produces: `DefaultGroups` per OS: Linux keeps `{"wheel", "sudo", "admin", "ghostline"}`, macOS is `{"admin"}`, elsewhere nil.

- [ ] **Step 1: Write the failing tests.**
  - `peer_test.go`: replace `DefaultGroups` with the literal Linux list, so the table runs on every OS.
  - `peer_unix_test.go`, beside the existing tests:
  ```go
  func TestPeerUID_IsTheConnectingUser(t *testing.T) // a socketpair or a dialled SockPath; require.EqualValues(t, os.Getuid(), uid)
  ```
  - `peer_darwin_test.go`:
  ```go
  func TestDefaultGroups_AdminOnly(t *testing.T) {
      require.Equal(t, []string{"admin"}, DefaultGroups) // wheel holds only root on macOS
  }
  ```
- [ ] **Step 2: Run them.** `CGO_ENABLED=0 go test ./internal/rpc` → FAIL (`undefined: peerUID`).
- [ ] **Step 3: Implement** `peerUID` for darwin with `unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)`.
- [ ] **Step 4: Run them again** → PASS, and `GOOS=linux go vet ./internal/rpc`, `GOOS=windows go vet ./internal/rpc` → no output.
- [ ] **Step 5: Commit.** `feat(rpc): authorise macOS peers by LOCAL_PEERCRED, admins only`

### Task 3: Processes and port owners

**Files:**
- Create: `internal/procs/lsof.go`, `internal/procs/lsof_test.go`, `internal/procs/procs_darwin.go`, `internal/procs/procs_darwin_test.go`

**Interfaces:**
- Produces: `procs.NewDarwin() Inspector`; `parseLsof(out string) []PortOwner` (neutral).

- [ ] **Step 1: Write the failing tests.**
  ```go
  func TestParseLsof(t *testing.T) {
      out := "p312\ncmDNSResponder\nf7\nPUDP\nn*:53\nf8\nPTCP\nn*:53\np900\ncdnsmasq\nf4\nPUDP\nn127.0.0.1:53\n"
      require.Equal(t, []PortOwner{
          {PID: 312, Name: "mDNSResponder", Proto: "udp"},
          {PID: 312, Name: "mDNSResponder", Proto: "tcp"},
          {PID: 900, Name: "dnsmasq", Proto: "udp"},
      }, parseLsof(out))
      require.Empty(t, parseLsof(""))
  }
  ```
  In `procs_darwin_test.go`:
  - `TestDarwin_AliveIsThisProcess`: `Alive(os.Getpid(), StartTime(os.Getpid()))` is true; the same PID with a start time one hour earlier is false.
  - `TestDarwin_PortOwnersFindsListener`: listen on `127.0.0.1:0`; `PortOwners(port)` has our PID with proto `tcp`. A free port gives an empty list and no error.
  - `TestDarwin_WaitForExit`: returns within 2 s after a started `/bin/sleep 0.2` ends.
- [ ] **Step 2: Run them** → FAIL (`undefined: parseLsof`).
- [ ] **Step 3: Implement.**
  - `PortOwners`: `/usr/sbin/lsof -nP -iTCP:<port> -sTCP:LISTEN -iUDP:<port> -F pcPn`. Exit code 1 with no output means nobody.
  - `StartTime`: `unix.SysctlKinfoProc("kern.proc.pid", pid)`, field `Proc.P_starttime`. `Alive`: within one second, as on Linux. `ProcessNames`: `SysctlKinfoProcSlice("kern.proc.all")`, field `P_comm`.
  - `WaitForExit`: poll `unix.Kill(pid, 0)` every 200 ms until `ESRCH`.
  - `StopService`: `errUnsupported`. The UI names the process instead (§4).
- [ ] **Step 4: Run them again** → PASS.
- [ ] **Step 5: Commit.** `feat(procs): inspect processes and port owners on macOS`

### Task 4: DNS backend over network services

**Files:**
- Create: `internal/sysdns/services.go`, `internal/sysdns/services_test.go`
- Modify: `internal/model/dns.go`; its tests

**Interfaces:**
- Produces, in `model`:
  ```go
  // ServiceDNS is a macOS network service's DNS list before Ghostline changed it.
  type ServiceDNS struct {
      ID       string   `json:"id"`
      Name     string   `json:"name"`
      Location string   `json:"location"`          // the network location it belongs to
      Servers  []string `json:"servers,omitempty"` // empty: not set, DHCP decides
  }
  // DNSSnapshot gains: Services []ServiceDNS `json:"services,omitempty"`
  ```
  `Empty`, `Label` (first service's name) and `Servers` cover it. `state.json` stays version 5: the field is only added.
- Produces, in `sysdns`:
  ```go
  type service struct {
      ID, Name     string
      Enabled, VPN bool
  }
  type servicesAPI interface {
      Services() ([]service, error)                   // the current location's, disabled ones included
      Locations() (current string, all []string, err error)
      DNS(name string) ([]string, error)              // empty: not set
      SetDNS(name string, servers []string) error     // empty: back to not set
      // Saved reads the DNS macOS has saved for a service of any location.
      Saved(id string) (servers []string, exists bool, err error)
      Flush() error
      VPNOwnsDNS() bool
  }
  func newServices(api servicesAPI, sleep func(time.Duration), watch netwatch.WatchFunc) Backend
  ```
  The backend also has `VPNOwnsDNS() bool` (used by Task 7). `Name()` is `"macos"`; `Info()` has `Chain: "macOS"` and `AdapterPick: false`.

- [ ] **Step 1: Write the failing tests** over a fake `servicesAPI` (a map from name to servers per location, plus a list of failing names):
  ```go
  func TestServices_RoundTripKeepsOrderAndNotSet(t *testing.T) {
      // Wi-Fi: ["2606:4700:4700::1111", "1.1.1.1"]; Ethernet: not set; "Corp VPN" (VPN): ["10.0.0.1"]; "Old" disabled: ["9.9.9.9"]
      // Snapshot records exactly Wi-Fi and Ethernet.
      // Apply(s, true): both are ["127.0.0.1", "::1"]; Apply(s, false): both are ["127.0.0.1"].
      // Restore: Wi-Fi is back in its original order, Ethernet is not set, VPN and "Old" were never written.
  }
  ```
  One test each for:
  - `TestServices_SnapshotNeverRecordsLoopback`: a service already at `["127.0.0.1"]` is recorded as not set.
  - `TestServices_SnapshotWithoutServicesFails`.
  - `TestServices_ReconcileRecordsOnlyNew`: a new service lands in both `next` and `toApply`, with `Change{Target: name, Added: true}`; known ones only in `next`; nothing is written.
  - `TestServices_ApplyNamesFailures`: one failing service gives `*ApplyError{Failed: ["Ethernet"]}` and Wi-Fi is still set.
  - `TestServices_RestoreByIDAfterRename`: renamed from "Wi-Fi" to "Home"; "Home" is restored.
  - `TestServices_RestoresDisabledService` (Review Focus 2).
  - `TestServices_RestoreKeepsUserChange`: the current list is `["8.8.8.8"]`; it is not written (Review Focus 4).
  - `TestServices_RestoreNamesAnotherLocation`: snapshot in "Home", current "Office", both exist → one `RestoreError` whose `Target` is `Wi-Fi (Home)`. With "Home" deleted, or the service deleted from the current location → no error (Review Focus 1).
  - `TestServices_RestoreEndsAfterEachLocation`: both locations were applied. Restore in "Office" restores it and names `Wi-Fi (Home)`; after switching, Restore in "Home" restores it and returns no error, because `Saved` shows Office's service is no longer on loopback.
  - `TestServices_RenamedLocationIsRestored`: "Home" is renamed; its service is matched by ID and restored.
  - `TestServices_StillOurs`: keeps services on loopback, those whose DNS cannot be read, and those of another location; drops the rest.
  - `TestServices_RestoreDefaultClearsEveryLoopbackService`: disabled ones too.
- [ ] **Step 2: Run them.** `go test ./internal/sysdns -run TestServices` → FAIL (`undefined: newServices`).
- [ ] **Step 3: Implement.** Use `loopbackServers(v6)` from `nm.go`. "Ours" means a non-empty list holding only `127.0.0.1` and `::1`. Restore tries three times, 200 ms apart, then calls `Flush`. Only services with an ID are managed; one without is left alone, with a logged warning. A recorded service is a current one when the IDs match, whatever it or its location is called now. For any other, `Saved` decides: gone or not on loopback means nothing to do, on loopback or unreadable means still to restore. The current location is read again before each write, and `Restore` ends by checking every recorded ID with `Saved`: an empty error list makes its callers delete the only record.
- [ ] **Step 4: Run them again**, plus `go test ./internal/model ./internal/store ./internal/watchdog` → PASS.
- [ ] **Step 5: Commit.** `feat(sysdns): DNS backend over macOS network services`

### Task 5: `networksetup`, `scutil` and the network watch

**Files:**
- Create: `internal/sysdns/networksetup.go`, `internal/sysdns/networksetup_test.go`, `internal/sysdns/macos_darwin.go`, `internal/sysdns/root_integration_darwin_test.go`, `internal/netwatch/netwatch_unix.go` (`linux || darwin`), `internal/netwatch/netwatch_darwin.go`, `internal/netwatch/netwatch_darwin_test.go`
- Modify: `internal/netwatch/netwatch.go`, `internal/netwatch/netwatch_test.go`, `internal/netwatch/netwatch_linux.go`, `.github/workflows/ci.yml`

**Interfaces:**
- Consumes: `servicesAPI`, `newServices` (Task 4).
- Produces: `sysdns.NewMacOS() Backend`; `netwatch.Watch(onChange func()) (func(), error)` for darwin; `netwatch.Poll(every time.Duration, read func() (string, error)) WatchFunc`, which calls `onChange` when the text differs from the last successful read and ignores read errors.
- Internal: `type runFunc func(stdin, name string, args ...string) (string, error)`; `type networkSetup struct{ run runFunc }` implements `servicesAPI`; `vpnOwnsDNS(scutilDNS string) bool`; `dnsFingerprint(scutilDNS string) string` (only the `nameserver`, `domain` and `if_index` lines); `watchFD(fd int, onChange func(), read func(fd int, buf []byte) bool) (func(), error)`, the loop now inside the Linux `Watch`.

- [ ] **Step 1: Write the failing tests** with a fake `runFunc`:
  - `TestNetworkSetup_Services`: header line, `Wi-Fi`, `Old LAN` (disabled), `Corp VPN`, `USB`, `iPhone USB`; `scutil` knows IDs for all but `USB`, `Type : VPN` for `Corp VPN`, and `iPhone USB` only as `iPhone` on the same device. Expect `Enabled: false` for `Old LAN`, `VPN: true` for `Corp VPN`, `ID: ""` for `USB`, and the ID of `iPhone` for `iPhone USB`.
  - `TestNetworkSetup_Saved`: a set list, a service without DNS, a missing service (`exists` false, no error), and an unreadable file (error).
  - `TestNetworkSetup_DNS`: two addresses, one per line, gives both; `There aren't any DNS Servers set on Wi-Fi.` gives none.
  - `TestNetworkSetup_SetDNSReadsBack`: exact arguments `-setdnsservers Wi-Fi 127.0.0.1 ::1`, and `-setdnsservers Wi-Fi Empty` for none. Output holding `** Error` with exit 0 is an error. A read-back that differs from what was set is an error (Review Focus 3).
  - `TestVPNOwnsDNS`:
  ```go
  const vpnFirst = `DNS configuration

  resolver #1
    search domain[0] : corp.example
    nameserver[0] : 192.0.2.53
    if_index : 37 (utun10)
    flags    : Supplemental, Request A records, Request AAAA records

  resolver #2
    nameserver[0] : 127.0.0.1
    flags    : Request A records
  `
  // true for vpnFirst. False when resolver #1 also has "domain   : corp.example" (split DNS),
  // when its interface is en0, when every nameserver is loopback, for "options  : mdns",
  // and when the VPN resolver appears only after "DNS configuration (for scoped queries)".
  ```
  - `TestDNSFingerprint_IgnoresReachability`: changing only `reach`, `flags` and `order` gives the same text.
  - `TestPoll_FiresOnlyOnChange`: reads `a, a, error, b` → one call.
  - `netwatch_darwin_test.go`: `TestRouteMessage`: types `0xc`, `0xd`, `0xe` trigger; `0x7` (RTM_MISS), `0x1`, and a 3-byte message do not. `TestWatch_StopsQuickly`: `stop()` returns within 1 s.
- [ ] **Step 2: Run them** → FAIL (undefined names).
- [ ] **Step 3: Implement the parsing and commands.**
  - `Services`: `/usr/sbin/networksetup -listnetworkserviceorder`: `(1) Name`, or `(*) Name` when disabled, then a line ending in `Device: en0)`. IDs from `/usr/sbin/scutil` with stdin `list Setup:/Network/Service/[^/]+/Interface`; then one `scutil` run per ID with stdin `show Setup:/Network/Service/<ID>` and `show Setup:/Network/Service/<ID>/Interface`. The first dictionary gives `UserDefinedName`, the second `Type`, `SubType` and `DeviceName`. A VPN is type `VPN` or `IPSec`, or `PPP` with subtype `L2TP` or `PPTP`. A service gets the ID with its name; failing that, the one unmatched ID with its device; failing that, none. When `scutil` fails or lists nothing, `Services` fails: it never returns a list without IDs because of an error.
  - `Saved`: `/usr/bin/plutil -extract NetworkServices.<ID> raw -o - /Library/Preferences/SystemConfiguration/preferences.plist` lists the service's keys, one per line, and exits 1 both for a missing service and an unreadable file; so first list `NetworkServices` the same way (failure is an error) and look for the ID. Without a `DNS` key, or a `ServerAddresses` key under `NetworkServices.<ID>.DNS`, it is not set; else `-extract NetworkServices.<ID>.DNS.ServerAddresses json` gives the list.
  - `Locations`: `-getcurrentlocation`, `-listlocations`.
  - `Flush`: `/usr/bin/dscacheutil -flushcache`, then `/usr/bin/killall -HUP mDNSResponder`.
  - `vpnOwnsDNS`: some resolver before the scoped section has no `domain`, is not mDNS, has a nameserver that is not loopback, and its `if_index` names `utun`, `ipsec`, `ppp`, `tun` or `tap`.
- [ ] **Step 4: Implement the watch.** `Watch` opens `unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)` with the Linux version's 250 ms receive timeout, and reads with **`unix.Read`** (see the table above). `NewMacOS` combines it with `Poll(5*time.Second, …)` over the fingerprint of `scutil --dns`.
- [ ] **Step 5: Run them again** on macOS, and `GOOS=linux go vet ./internal/netwatch ./internal/sysdns` → PASS, no output.
- [ ] **Step 6: Write the root tests** (`//go:build darwin && integration_root`, skipped unless root, always restoring in a `defer`):
  - `TestRoot_MacOSRoundTrip`: `NewMacOS()`; snapshot, apply; `StillOurs` is not empty, `Saved` shows loopback for every service with an ID at once, and `scutil --dns` shows `127.0.0.1`; restore; a new snapshot equals the first.
  - `TestRoot_SystemResolverReachesLoopback`: a `miekg/dns` server on `127.0.0.1:53` answers `192.0.2.1`; after apply and flush, `net.DefaultResolver` resolves `<random>.verify.ghostline.test` to `192.0.2.1`.
  - `TestRoot_WatchSeesDNSChange`: `onChange` runs within 8 s of an apply.
- [ ] **Step 7: Have the user run them.** Add to the `macos` CI job, for later: `sudo -E "$(which go)" test -count=1 -tags integration_root ./internal/sysdns/`. Compile them with `go vet -tags integration_root ./internal/sysdns`. The user builds the test with `go test -c` and runs only that binary with `sudo` and `-test.v`, VPNs off, so root never writes to the Go cache. Expected: PASS. **If `TestRoot_SystemResolverReachesLoopback` fails, stop and report**: Connect's leak check would need another test name.
- [ ] **Step 8: Commit.** `feat(sysdns): set and watch macOS DNS through networksetup and scutil`

### Task 6: Wire macOS, wake-up detection, no certificate features

**Files:**
- Create: `internal/platform/resume.go`, `internal/platform/resume_test.go`, `internal/platform/resume_darwin.go`, `internal/platform/platform_darwin_test.go`
- Modify: `internal/platform/platform.go`, `internal/platform/platform_darwin.go`, `internal/core/core.go`, a new `internal/core/certdeps_test.go`

**Interfaces:**
- Consumes: `sysdns.NewMacOS()`, `procs.NewDarwin()`.
- Produces, in `platform.Deps`:
  ```go
  // NoCerts is true where Ghostline has no certificate store (macOS): the
  // DNS server for the LAN and Fake SNI stay off whatever the settings say.
  NoCerts bool
  // LeakWatch repeats Connect's leak check while connected (macOS, where a
  // VPN can take DNS over without changing the services' settings).
  LeakWatch bool
  // RetryRestore repeats a startup restore that failed on every network
  // change (macOS, where another location's DNS can only be restored once
  // the user switches back to it).
  RetryRestore bool
  ```
- Produces, in `core`: `retryRestore(failed bool, recover func() error) func()`: each call runs `recover` until it succeeds once, never two at a time; with `failed` false it does nothing. `Core.Start`'s DNS watch calls it before `OnNetworkChange` when `RetryRestore` is set. A live session is safe: `RestoreIfOrphaned` leaves state alone while its owner runs.
- Produces, in `core`: `certDeps(p platform.Deps, dw app.DNSServer, cw app.Certs) (app.DNSServer, app.Certs)`, which returns untyped nils when `NoCerts`. The orchestrator already turns both features off for nil.

- [ ] **Step 1: Write the failing tests.**
  - `TestSlept`: `slept(wall, mono, limit time.Duration) bool` is true for `(60s, 5s, 10s)`; false for `(5s, 5s, 10s)`, `(12s, 5s, 10s)` and `(-3600s, 5s, 10s)` (the clock was set back).
  - `TestNew_DarwinLayout`: the four paths of the Global Constraints, `Socket` `/var/run/ghostline/ctl.sock`, `NoCerts`, `LeakWatch` and `RetryRestore` true, `WatchResume` set.
  - `TestCertDeps`: with `NoCerts` both results `== nil`; without it both are what was passed in.
  - `TestRetryRestore`: `recover` fails twice, then succeeds: four calls run it three times. With `failed` false it never runs.
  - `platform_linux_test.go`: add `require.False` for `NoCerts`, `LeakWatch` and `RetryRestore`.
- [ ] **Step 2: Run them** → FAIL.
- [ ] **Step 3: Implement.** `watchResume` ticks every 5 s and compares wall time (`Round(0)`) with monotonic time, which stops during sleep on macOS; limit 10 s. Replace Task 1's DNS and Procs stubs.
- [ ] **Step 4: Run them again**, plus `go test ./internal/core ./internal/platform ./internal/headless` → PASS.
- [ ] **Step 5: Commit.** `feat(platform): wire DNS, processes and wake-up on macOS`

### Task 7: Tell the user when a VPN holds DNS

**Files:**
- Create: `internal/app/leakwatch.go`, `internal/app/leakwatch_test.go`
- Modify: `internal/engine/engine.go` (`SawVerify`), `internal/app/errors.go`, `internal/app/deps.go`, `internal/app/orchestrator.go:473-495` and `disconnectLocked`, `internal/app/health.go` (`healthLoop`, `OnNetworkChange`), `internal/app/fakes_test.go`, `internal/core/core.go`, `frontend/src/i18n/en.json`, `frontend/src/i18n/vi.json`, `frontend/src/i18n/parity.test.ts`

**Interfaces:**
- Consumes: `platform.Deps.LeakWatch`; the backend's `VPNOwnsDNS() bool`.
- Produces: `CodeVPNOwnsDNS = "VPN_OWNS_DNS"`; `app.Deps.LeakWatch bool`; `app.Deps.Online func() bool` (nil: always online); `type DNSOwner interface{ VPNOwnsDNS() bool }`, an optional backend interface like `DNSReporter`; degraded reason `"dnsleak"`; `(o *Orchestrator) checkLeak(ctx context.Context)`.

- [ ] **Step 1: Write the failing tests** (`fDNS` gains a `vpn bool` field and `VPNOwnsDNS`):
  - `TestConnect_VPNOwnsDNS`: the lookup fails and `vpn` is true → the error code is `VPN_OWNS_DNS`, DNS is restored, status is not connected. With `vpn` false the code stays `VERIFY_LEAK`.
  - `TestLeakWatch_TwoFailuresDegrade`: connected with `LeakWatch`; the first failing check leaves `protected`; the second gives `degraded`, reason `dnsleak`, warning `VPN_OWNS_DNS`. DNS was not restored and the engine still runs. A passing check returns to `protected` with no warning.
  - `TestLeakWatch_WithoutVPNSaysLeak`: the same with `vpn` false → warning `VERIFY_LEAK`.
  - `TestLeakWatch_NetworkChangeChecksTwice`: one `OnNetworkChange` with a failing lookup is enough to degrade (`require.Eventually`).
  - `TestLeakWatch_DisconnectClears`: after degrading, Disconnect leaves no warning, and the next Connect starts from zero failures.
  - `TestLeakWatch_OfflineIsNotALeak`: with `Online` false, failing checks change nothing: no reason, no warning, and the count of failures stays as it was.
  - `TestLeakWatch_CancelledCheckDoesNotCount`: a check that Disconnect interrupts, or that ends in a later session, records nothing.
  - `TestLeakWatch_OffByDefault`: without the flag, a health tick and a network change run no `resolve` after Connect's own (count them in `rec`). This proves Windows and Linux are unchanged.
- [ ] **Step 2: Run them.** `go test ./internal/app -run 'LeakWatch|VPNOwns'` → FAIL.
- [ ] **Step 3: Implement.**
  - `checkLeak` does nothing unless `LeakWatch` is set and the connection is up. It calls `verifyLookup` with a 5 s timeout **without** `opMu`, then takes `opMu`, checks that it is still connected, and records the result.
  - Two failures in a row add the reason and one warning. If the cause changes, the new warning replaces the old one. Log the code once per episode.
  - `healthLoop` calls it on every tick. `OnNetworkChange` starts it in the background (through `o.background`), and after a failure checks again 3 s later.
  - A failed check while `Online` is false is ignored: without a network macOS has no resolver, and that is not a leak. A cancelled check, or one from an earlier session, is ignored too.
  - `Engine.SawVerify` forgets the nonce it is asked about, or a check every 30 s would grow the maps for ever.
  - `core.go` passes `LeakWatch: p.LeakWatch`, and `Online` as "the kernel has a default route": connecting a UDP socket to a public IPv4 or IPv6 address works and picks a global unicast source. No packet is sent. Interface addresses would not do: a VPN's tunnel stays up without a network.
  - A failure whose check started before the previous failure was recorded does not count: it is the same outage.
- [ ] **Step 4: Add the texts** and list the code in `parity.test.ts`:
  - vi: message `DNS đang do VPN quản lý`, action `Tắt VPN, hoặc tắt DNS của VPN, để dùng Ghostline`
  - en: message `A VPN is managing DNS`, action `Turn off the VPN, or the VPN's DNS, to use Ghostline`
- [ ] **Step 5: Run everything it touches.** `go test ./internal/app ./internal/core` and, in `frontend`, `npm test -- parity` → PASS.
- [ ] **Step 6: Commit.** `feat(app): report a VPN that holds DNS, at Connect and during a session`

### Task 8: Install and remove the launchd service

**Files:**
- Create: `internal/sysinstall/launchd.go`, `internal/sysinstall/launchd_test.go`, `internal/sysinstall/ghostline.plist.tmpl`, `internal/sysinstall/system_darwin.go`
- Modify: `internal/sysinstall/system_linux.go`

**Interfaces:**
- Produces:
  ```go
  type Service interface {
      Install() error
      Uninstall(purge bool, removeAll func() error) error
  }
  func New(self string) Service // per OS; Linux: Installer{Root: "/", Self: self, Sys: NewSystem()}

  type Launchctl interface {
      Loaded() (bool, error)        // `launchctl print system/<label>`: exit 0 is loaded, 113 is not, anything else an error
      Bootstrap(plist string) error // `launchctl enable`, then `bootstrap system <plist>`
      Bootout() error
  }
  type LaunchdInstaller struct {
      Root, Self string
      Ctl        Launchctl
      Sleep      func(time.Duration)
  }
  var ErrNotRunning error // Install stopped the old service, or had none, and could not start the new one
  ```
  `launchd.go` and its test are tagged `!windows`: the owner check needs `syscall.Stat_t`.

- [ ] **Step 1: Write the failing tests** (temporary `Root`, a fake `Launchctl` recording calls):
  - `TestLaunchd_Install`: the daemon is copied byte for byte with mode 0755; `data` is 0700, logs 0750, the plist 0644. The plist holds the label, `ProgramArguments` = the installed daemon and `--daemon`, `RunAtLoad`, `KeepAlive`, `ExitTimeOut` 20, `ProcessType` `Interactive`, and `StandardErrorPath` in the log directory. The only launchctl call is `bootstrap`.
  - `TestLaunchd_PlistNeverPointsAtSelf`: the plist does not contain `Self`.
  - `TestLaunchd_UpdateWaitsForTheOldDaemon`: loaded; after `Bootout`, `Loaded` stays true for three polls. `Bootstrap` comes only after it is false.
  - `TestLaunchd_UpdateGivesUp`: `Loaded` never turns false → an error after 30 s of fake sleep, and one `Bootstrap` attempt, in case the daemon went away at the last moment.
  - `TestLaunchd_Uninstall`: order is bootout, `removeAll`, then the plist and `bin` are gone; `data` stays. With purge, the support, log and run directories are gone too.
  - `TestLaunchd_UninstallKeepsEverythingWhenRestoreFails`: `removeAll` fails → that error, the plist and daemon are still there, and the service is bootstrapped again so that it goes on restoring (Review Focus 5).
  - `TestLaunchd_UninstallWaitsForTheDaemon`: `removeAll` runs only once `Loaded` is false; if it never is, an error after 30 s, and nothing is removed.
  - `TestLaunchd_RefusesSymlinks`: a support, log or run directory that is a symlink makes Install fail before anything is written.
  - `TestLaunchd_RefusesForeignDirectories`: a directory owned by another user makes Install fail before anything is written.
  - `TestLaunchd_StaleNewFile`: a `ghostlined.new` left as a symlink or a hard link is replaced, never written through.
  - `TestLaunchd_UnknownIsNotGone`: an error from `Loaded` never counts as stopped, neither before `Bootout` nor while waiting.
  - `TestLaunchd_StartFails`: every `Bootstrap` fails → `ErrNotRunning`; if one failed but the service is loaded, no error.
  - `TestLaunchd_UninstallTwice`: nothing installed → no error.
- [ ] **Step 2: Run them.** `go test ./internal/sysinstall` → FAIL.
- [ ] **Step 3: Implement.** Reuse `writeVerified`. Poll every 500 ms: `ExitTimeOut` gives a stopping daemon 20 s before launchd kills it. It must be set: the default was 5 s on macOS 27, too short to restore DNS. `Bootstrap` is retried up to 5 times, 1 s apart, because launchd can still be releasing the label.
- [ ] **Step 4: Run them again** on macOS, plus `GOOS=linux go vet ./internal/sysinstall` → PASS, no output.
- [ ] **Step 5: Commit.** `feat(sysinstall): install ghostlined as a launchd service`

### Task 9: `ghostlined` on macOS

**Files:**
- Create: `cmd/ghostlined/agent_darwin.go`
- Modify: `cmd/ghostlined/{args,daemon,listen,lock,main}.go` and `{args,listen}_test.go` (tag `linux || darwin`), `tools/depcheck/rules.go`, `.github/workflows/ci.yml`
- Rename: `cmd/ghostlined/daemon_linux_test.go` → `cmd/ghostlined/daemon_test.go` (`linux || darwin`)

**Interfaces:**
- Consumes: `sysinstall.New(self)`, `platform.New/NewDev/ClientSocket`, `rpc.DefaultGroups`, `testutil.SockPath`.
- Produces: the commands `--daemon`, `--restore`, `--export`, `--install-system`, `--uninstall-system [--purge]`, `status`, `connect`, `disconnect` on macOS.

- [ ] **Step 1: See it fail.** `CGO_ENABLED=0 go build ./cmd/ghostlined` on macOS → `build constraints exclude all Go files`.
- [ ] **Step 2: Change the tags**, use `sysinstall.New(self)` in `runSystemInstall`, and add `agent_darwin.go`: `runSessionAgent` prints that session agents are Linux only and returns 2. When `Install` returns `ErrNotRunning`, run the same restore as `--restore` before returning the error, or DNS could stay on 127.0.0.1 until a reboot; any other install error must not restore, because the old daemon still runs. When an install or uninstall fails, print `sudo ghostlined --restore` as the way back. Correct the comments that say the daemon is Linux's.
- [ ] **Step 3: Move the tests' sockets** to `testutil.SockPath(t)`.
- [ ] **Step 4: Run them.** `go test ./cmd/ghostlined` as a normal user → PASS, with `TestDaemon_EndToEnd` not skipped. `CGO_ENABLED=0 go build -o /dev/null ./cmd/ghostlined` → no output.
- [ ] **Step 5: Guard it.** A depcheck rule for darwin `./cmd/ghostlined`: forbid Wails, `internal/winutil`, `golang.org/x/sys/windows`, `assets/goodbyedpi`, `assets/zapret2`, `internal/session`, `github.com/google/nftables`, `github.com/godbus/dbus`. In CI, add `./cmd/ghostlined` to the lint list and `CGO_ENABLED=0 go build -o /dev/null ./cmd/ghostlined` to the `macos` job, and the same build with `GOOS=darwin GOARCH=arm64` to the `linux` job.
- [ ] **Step 6: Commit.** `feat(ghostlined): run the daemon on macOS`

### Task 10: Prove recovery on a real macOS

**Files:**
- Modify: `cmd/ghostlined/killrestore_integration_test.go` (tag `(linux || darwin) && integration_root`), `.github/workflows/ci.yml`
- Create: `build/darwin/ci/smoke.sh`

- [ ] **Step 1: Make the kill test portable.** `TestRoot_RestoreAfterKill` takes its backend from `depsFor(Args{DataDir: dir})` instead of `sysdns.DetectLinux`. On both systems it skips, changing nothing, when the DNS it would save is already on loopback, and logs the saved DNS before changing it. The rest is unchanged. In the `macos` job, the root tests of `./internal/sysdns` and `./cmd/ghostlined` are compiled by the normal user (`go test -c`) and only the binaries run under `sudo`, with `-test.run TestRoot` and `GHOSTLINED_BIN`: root then never writes to the Go cache, and it is what the user runs locally.
- [ ] **Step 2: Write `smoke.sh`**, in the style of `build/linux/ci/smoke.sh`, with a `trap` that always uninstalls. DNS before = `networksetup -getdnsservers` for every service. Steps, each with its own failure message:
  0. Before any change: refuse as in Step 3, print what will change, and write the commands that put each service's DNS back to a file, whose path is printed. The file stays when the script ends with DNS not as before. The `trap` (exit, Ctrl-C, SIGTERM) uninstalls, compares DNS with before, and if it still differs puts it back with those commands and fails.
  1. `sudo ./ghostlined --install-system`; the socket appears within 10 s; `ghostlined status` prints `status: disconnected`.
  2. `ghostlined connect`. If the runner's network prevents it, warn and go to 6, as the Linux script does.
  3. Every managed service has `127.0.0.1`; `dscacheutil -q host -a name example.com` gives an address.
  4. `sudo kill -9` the daemon: within 20 s DNS is as before and a new daemon answers `status`.
  5. Connect again, then `sudo launchctl bootout system/io.github.hashcott.ghostline`: DNS is as before. Bootstrap it again.
  6. `--install-system` again (the update): `status` answers.
  7. `--uninstall-system --purge`: DNS is as before; the plist, `/Library/Application Support/Ghostline`, `/Library/Logs/Ghostline` and `/var/run/ghostline` are gone; `launchctl print` no longer finds the label.
- [ ] **Step 3: Check the syntax** with `bash -n build/darwin/ci/smoke.sh` → no output (`shellcheck` too, if installed). The script must refuse to start when Ghostline is already installed or a service already points at loopback. Agents do not run it.
- [ ] **Step 4: Add it to the `macos` job** after the root tests: build with `CGO_ENABLED=0`, then `bash build/darwin/ci/smoke.sh`. The user runs it locally. Expected: it ends without an error, and **no "connect failed" warning**. With the warning, steps 3–5 were not proven; say so.
- [ ] **Step 5: Commit.** `ci(macos): install, connect, kill and uninstall on a real runner`

### After the final review

The review of the whole branch found three things to fix before merging:

- **A disabled service has no `Setup:` key**, because configd leaves out what is marked `__INACTIVE__`. `Services` then takes its ID from `preferences.plist`: among the services of the current set (`CurrentSet`, `Sets.<id>.Network.Service`), by `UserDefinedName`, then by device, and only when exactly one fits. The marker on a disabled service is inferred: it was seen on `Proxies` and `DNS`, and no service was disabled on the development Mac.
- **`ghostlined` says what it could not restore.** On macOS, `status` prints warnings and reasons, and `disconnect` prints them and exits 1 when the connection stayed up. Linux keeps its output; one constant per system decides.
- **A failed startup restore is retried every 15 s**, not only when the network changes, and each new failure is logged.

With them: Connect looks a second time before it reports a leak on macOS, where DNS changes are published asynchronously; a daemon that cannot open its log restores DNS before it gives up; and `smoke.sh` also proves `ghostlined disconnect` and prints how long recovery took.

## Done when

- The tests pass on this Mac, and Linux and Windows still type-check (`go vet`). Their own tests, and the CI jobs, are proven only once the user pushes; until then say so.
- Spec criteria 1 and 4 (DNS part) are proven by Tasks 5 and 10.
- **Criterion 6 and the items below need a personal Mac with no company management. Nobody has been named yet, so until then M1 is "tested on the development Mac only".** On macOS 26 and, if possible, 27:
  - [ ] Connect, hold the power button, start again: DNS is as before, or reconnected when both "start with the system" and "auto-connect" are on.
  - [ ] Sleep for 5 minutes and wake: names resolve within 10 s.
  - [ ] Switch Wi-Fi, and plug in a USB-C network adapter: `ghostlined status` stays `protected`.
  - [ ] Connect, make a service inactive in System Settings, disconnect: `ghostlined disconnect` exits 0, and the service has its own DNS when it is active again.
  - [ ] Connect, switch to another network location, disconnect: `ghostlined status` names the location that still needs its DNS, and names still resolve. After switching back, disconnecting again restores it and exits 0. (The connection stays up on purpose until everything is restored, so 127.0.0.1 is still answered.)
  - [ ] Turn on a VPN that manages DNS while connected: `degraded` within 45 s. Turn it off: `protected` again. Connect with it on: `VPN_OWNS_DNS`.

**Not in M1:** the GUI and its warnings (M3), system proxy, firewall and network identity (M3; until then every network shares one server ranking), DPI (M2; turning it on only logs an error), DMG and `install.sh` (M4).
