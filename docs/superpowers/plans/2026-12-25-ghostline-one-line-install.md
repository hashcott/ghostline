# One-line Install Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** One pasted line installs or updates Ghostline on Linux and Windows.

**Architecture:** Two static scripts in `site/` (GitHub Pages already publishes `site/*`). Each finds the latest stable release, checks the file against `SHA256SUMS`, and hands it to what already installs Ghostline: apt, dnf, the tar.gz's `install.sh`, or the NSIS installer. The download page and the docs show the line.

**Tech Stack:** POSIX sh, Windows PowerShell 5.1+, curl, plain HTML/CSS/JS, GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-12-25-ghostline-one-line-install-design.md`

## Global Constraints

- Work in the worktree `/Users/nguyenhanh/orca/workspaces/ghostline/one-line-install`, branch `feat/one-line-install`. Do not touch the main checkout: another session works there.
- No AI attribution trailers in commits or PR text. Do not push or deploy without the owner's yes.
- Commands, verbatim: `curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh` and `irm https://hashcott.github.io/ghostline/install.ps1 | iex`.
- Script messages: English, ASCII only. `install.ps1` has no BOM.
- Stable releases only. The version comes from the `/releases/latest` redirect (`.../releases/tag/v<version>`), never the GitHub API.
- Test-only variables, not documented for users: `GHOSTLINE_RELEASES_URL` (default `https://github.com/hashcott/ghostline/releases`, no trailing slash), `GHOSTLINE_VERSION` (skips the redirect), and `GHOSTLINE_TEST_ROOT` (sh only: prefixes absolute system paths).
- Files are fetched from `$releases/download/v$version/<name>`. `<name>` is taken from `SHA256SUMS` by suffix, not built from the version.
- Every failure says why, and what to do next, and changes nothing if it happens before the install step. Failures that mean "not supported here" include `https://hashcott.github.io/ghostline/`.
- New shell and test code uses tabs, like the scripts in `build/linux/`.

## Review Focus

1. The connection drops halfway through `curl | sh`: nothing runs. (Task 2, "truncated")
2. Debian without `sudo`, not root: a message says to run it as root, before any download. (Task 2, "no sudo")
3. Ubuntu 22.04 or Mint 21, where apt cannot satisfy `libwebkitgtk-6.0-4`: the message names the oldest supported versions. (Task 2, "apt fails")
4. Arch with stale package lists, or SteamOS with its read-only system: no half install. (Task 2, "pacman fails", "steamos")
5. The Windows installer opens Ghostline, which keeps running: the script must still return to the prompt. (Task 3, "returns while the app is open")

---

### Task 1: The tar.gz install keeps its uninstaller

**Files:**
- Modify: `build/linux/tarball/install.sh`, `build/linux/tarball/uninstall.sh`
- Test: `build/linux/ci/smoke.sh` (`tarball` case)

**Interfaces:**
- Produces: `$PREFIX/lib/ghostline/uninstall.sh` (0755), run as `sudo /usr/local/lib/ghostline/uninstall.sh [--purge]`. Task 5 documents it.

- [ ] **Step 1: Make the smoke test use the installed copy**

In the `tarball` case, after the existing service checks, add `[ -x /usr/local/lib/ghostline/uninstall.sh ] || die "no installed uninstall.sh"`. Replace `sudo "$dir/uninstall.sh" --purge` with `sudo /usr/local/lib/ghostline/uninstall.sh --purge`. After it, add `[ ! -e /usr/local/lib/ghostline ] || die "/usr/local/lib/ghostline left"`.

- [ ] **Step 2: Write the quick local check and see it fail**

The smoke test needs a systemd runner, so check the file handling in a container with a stub daemon:

```bash
docker run --rm -v "$PWD/build/linux/tarball:/src:ro" debian:trixie-slim sh -euc '
mkdir /t; cp /src/*.sh /t; cd /t
printf "#!/bin/sh\n" > ghostlined; chmod +x ghostlined; cp ghostlined ghostline
touch ghostline.desktop ghostline.png io.github.hashcott.ghostline.metainfo.xml
sh install.sh
test -x /usr/local/lib/ghostline/uninstall.sh
/usr/local/lib/ghostline/uninstall.sh --purge
test ! -e /usr/local/lib/ghostline && test ! -e /usr/local/bin/ghostline && echo PASS'
```

Expected: exits non-zero after "Ghostline is installed", no `PASS`.

- [ ] **Step 3: Implement**

`install.sh`: one more `install -Dm755` line. `uninstall.sh`: add the path to the existing `rm -f` list, before the `rmdir`.

- [ ] **Step 4: Run the Step 2 command again.** Expected: `PASS`.

- [ ] **Step 5: Commit** `feat(linux): keep uninstall.sh after a tar.gz install`

---

### Task 2: `install.sh` for Linux

**Files:**
- Create: `site/install.sh`, `build/linux/ci/install_test.sh`
- Modify: `build/linux/ci/smoke.sh` (new kind `script`), `.github/workflows/ci.yml` (job `linux`)

**Interfaces:**
- Consumes: the tar.gz layout `ghostline-<ver>-linux-amd64/install.sh`.
- Produces: `site/install.sh`, no arguments, exit 0 when installed, 1 otherwise. Errors go to stderr as `ghostline: <message>`.

Everything lives in `main()`; the last line is `main "$@"`. Commands that install get `</dev/null`. `sudo` is used only when `id -u` is not 0. `$R` below is `GHOSTLINE_TEST_ROOT`.

Decision order; the first match wins, and all of it comes before any download:

| Check | Result | Message contains |
| --- | --- | --- |
| `uname -s` is `Darwin` | fail | `no macOS version yet` |
| `uname -s` is not `Linux` | fail | `Linux only` |
| `uname -m` is not `x86_64` | fail | `x86_64 only` |
| `ID=steamos` in `$R/etc/os-release` | fail | `SteamOS` |
| `$R/run/ostree-booted` exists | fail | `image-based` |
| no `$R/run/systemd/system` | fail | `needs systemd` |
| not root and no `sudo` | fail | `as root` |
| `pacman` present and `$R/usr/lib/systemd/system/ghostline.service` exists | fail | `PKGBUILD` |
| `$R/usr/local/lib/ghostline/ghostlined` exists and that package unit does not | tar.gz | |
| `apt-get` | suffix `_amd64.deb`, `apt-get install -y <file>` | |
| `dnf` | suffix `.x86_64.rpm`, `dnf install -y <file>` | |
| `pacman` | tar.gz | |
| otherwise | fail | `AppImage` |

The tar.gz path (suffix `-linux-amd64.tar.gz`): when `pacman` exists, first `pacman -S --needed --noconfirm gtk4 webkitgtk-6.0`; then unpack and run the inner `install.sh` with `sh` as root.

Install failures: apt runs `apt-get update` and retries once, then fails with `Ubuntu 24.04` and `Debian 13` in the message; dnf fails with `Fedora 41`; pacman fails with `pacman -Syu` and does not go on to the tar.gz. Hash failure: `checksum mismatch`.

The temp dir comes from `mktemp -d`, is removed by an `EXIT` trap, and is made 0755 so apt's `_apt` user can read the package. Before installing, print the version, the file and `By installing you agree to https://hashcott.github.io/ghostline/disclaimer.html`. At the end print `Ghostline <version> is installed. Open it from your applications menu.`

- [ ] **Step 1: Write the failing tests** in `build/linux/ci/install_test.sh`

Same style as `build/linux/nfpm/scripts/scripts_test.sh` (`setup`, `run`, `expect`, exit `$fail`). `PATH` is only `$tmp/bin`, so the host's own apt-get is never found: symlink the real tools the script needs, and write stubs for the rest.

- `uname` prints `$FAKE_OS` for `-s` and `$FAKE_ARCH` for `-m`; `id` prints `$FAKE_UID` (default 1000); `sudo` runs `exec "$@"`.
- `apt-get`, `dnf` and `pacman` (each test creates only those its distribution has) append their name and arguments to `$tmp/log`, arguments reduced to their basename, read all of stdin, and exit with `$FAKE_PM_EXIT` (default 0).
- The release is `file://$tmp/rel`, version `9.9.9`: `ghostline_9.9.9_amd64.deb`, `ghostline-9.9.9-1.x86_64.rpm`, `ghostline-9.9.9-linux-amd64.tar.gz` (its `install.sh` logs `install.sh`) and a true `SHA256SUMS`.
- `run` pipes the script in: `cat site/install.sh | sh`, with `SH` choosing the shell (default `sh`).

| Test | Setup | Expected log | Expected result |
| --- | --- | --- | --- |
| ubuntu | apt-get | `apt-get install -y ghostline_9.9.9_amd64.deb` | 0, stdout has `Ghostline 9.9.9 is installed` |
| root | apt-get, uid 0, no sudo | same | 0 |
| fedora | dnf | `dnf install -y ghostline-9.9.9-1.x86_64.rpm` | 0 |
| arch | pacman | `pacman -S --needed --noconfirm gtk4 webkitgtk-6.0`, `install.sh` | 0 |
| tar.gz stays tar.gz | apt-get, self-install daemon | `install.sh` | 0 |
| package beside an old tar.gz | apt-get, self-install daemon, package unit | the ubuntu line | 0 |
| arch package | pacman, package unit | empty | 1, `PKGBUILD` |
| latest | apt-get, no `GHOSTLINE_VERSION`, a `curl` stub that prints `https://x/releases/tag/v9.9.9` when its arguments contain `%{url_effective}` and otherwise runs the real curl | the ubuntu line | 0 |
| bad hash | apt-get, one byte appended to the deb | empty | 1, `checksum mismatch` |
| truncated | apt-get, script cut to half its bytes | empty | log only |
| no sudo | apt-get, no sudo | empty | 1, `as root` |
| apt fails | apt-get, `FAKE_PM_EXIT=1` | install, `apt-get update`, install | 1, `Ubuntu 24.04` |
| pacman fails | pacman, `FAKE_PM_EXIT=1` | the pacman line only | 1, `pacman -Syu` |
| steamos, ostree, no systemd, mac, arm (`aarch64`), no package manager | one each | empty | 1, the message from the table |

- [ ] **Step 2: Run** `bash build/linux/ci/install_test.sh`. Expected: `FAIL` lines, exit 1 (no `site/install.sh`).

- [ ] **Step 3: Implement `site/install.sh`** from the table above. Start it with a comment holding the command, what it does on each distribution, and that running it again updates.

- [ ] **Step 4: Run** `bash build/linux/ci/install_test.sh` and `SH=/bin/dash bash build/linux/ci/install_test.sh`. Expected: every line `ok`, exit 0. Then `docker run --rm -v "$PWD:/m:ro" koalaman/shellcheck:stable /m/site/install.sh`: no findings.

- [ ] **Step 5: Add the real install to CI**

`smoke.sh script`: copy `bin/*.deb`, `bin/*.rpm` and `bin/*.tar.gz` to `$tmp/rel/download/v0.0.0-ci/`, write `SHA256SUMS`, run `cat site/install.sh | GHOSTLINE_RELEASES_URL="file://$tmp/rel" GHOSTLINE_VERSION=0.0.0-ci sh`, then check the service is active and `wait_socket`; `sudo apt-get purge -y ghostline`, `clean`, `purged`. Update the usage lines. In `ci.yml`, job `linux`: run `install_test.sh` after "Package scripts", and `smoke.sh script` after the tar.gz smoke step.

- [ ] **Step 6: Run** `bash -n build/linux/ci/smoke.sh`. Expected: no output. The smoke test itself runs in CI after the push.

- [ ] **Step 7: Commit** `feat(install): one-line install for Linux`

---

### Task 3: `install.ps1` for Windows

**Files:**
- Create: `site/install.ps1`, `build/windows/ci/install_test.ps1`
- Modify: `.github/workflows/ci.yml` (new job `install-ps1`)

**Interfaces:**
- Consumes: release asset `ghostline-amd64-installer.exe`; NSIS flags `/S /UPDATE` (`build/windows/nsis/project.nsi`).
- Produces: `site/install.ps1`. Failures are `throw "ghostline: <message>"`.

The body sits in `& { ... }` so `iex` does not leak variables. In order:

1. `PROCESSOR_ARCHITEW6432`, else `PROCESSOR_ARCHITECTURE`, is not `AMD64`: throw, `x64 only`.
2. `Get-Process ghostline` finds one: throw, `is running`, telling the user to press update in the app, or quit it from the tray and run the line again.
3. No `curl.exe`: throw, `Windows 10 1803`. Every download uses `curl.exe`, and `$LASTEXITCODE` is checked each time.
4. Version, `SHA256SUMS`, disclaimer line, download, hash (.NET `SHA256`, not `Get-FileHash`). Mismatch: throw, `checksum mismatch`.
5. `Start-Process -PassThru` with `/S /UPDATE`, then `$p.WaitForExit()`. **Not `-Wait`:** it also waits for child processes, so it would hang until the user closes Ghostline. Read `$p.Handle` right after starting, or `ExitCode` can be empty. An exception from `Start-Process` (UAC answered No): throw, `nothing was installed`.
6. A non-zero exit code, or no `$env:ProgramW6432\Ghostline\Ghostline\ghostline.exe`: throw, `setup failed`.
7. Print `Ghostline <version> is installed and opening.` The temp folder is removed in `finally`.

- [ ] **Step 1: Write the failing test** `build/windows/ci/install_test.ps1`

It runs the script as `irm | iex` would: `Invoke-Expression (Get-Content -Raw site/install.ps1)`. A helper `ExpectThrow($name, $pattern)` fails the run if nothing is thrown or the message does not match. In this order:

| Test | Setup | Expected |
| --- | --- | --- |
| arm | `$env:PROCESSOR_ARCHITECTURE = "ARM64"`, restored after | throws `*x64 only*` |
| bad hash | `GHOSTLINE_RELEASES_URL` is a `file:///` folder with a dummy installer and a `SHA256SUMS` line of 64 zeros, version `9.9.9` | throws `*checksum mismatch*`; `ghostline.exe` is not in Program Files |
| installs | both variables removed: the real latest release | `ghostline.exe` is in Program Files |
| returns while the app is open | straight after | a `ghostline` process appears within 20 s |
| already running | run again | throws `*is running*` |

At the end, stop the process and run `uninstall.exe /S`.

- [ ] **Step 2: Add the CI job**: `install-ps1` on `windows-latest`, `timeout-minutes: 10` (it catches the `-Wait` hang), checkout, then the test with `shell: powershell` (5.1).

- [ ] **Step 3: Implement `site/install.ps1`** as listed above, with a header comment like `install.sh`'s.

- [ ] **Step 4: Check locally what can be checked without Windows**

```bash
LC_ALL=C grep -n '[^ -~	]' site/install.ps1 build/windows/ci/install_test.ps1; docker run --rm -v "$PWD:/m:ro" mcr.microsoft.com/powershell pwsh -NoProfile -c '
foreach ($f in "/m/site/install.ps1","/m/build/windows/ci/install_test.ps1") { $e=$null
[void][Management.Automation.Language.Parser]::ParseFile($f,[ref]$null,[ref]$e); if($e){$e;exit 1} }; "PARSED"'
```

Expected: no grep output, then `PARSED`. The behaviour is proven only by the CI job, after the push: do not report this task as working before that.

- [ ] **Step 5: Commit** `feat(install): one-line install for Windows`

---

### Task 4: The command on the download page

**Files:**
- Modify: `site/index.html`

**Interfaces:**
- Consumes: the page's `os`, `T`, `render()` and `$()`.

- [ ] **Step 1: Add the markup** between `#beta` and `.terms`: a `div#cmd` with `hidden`, holding `p#cmd-label`, `code#cmd-text` and `button#cmd-copy type="button"`.

- [ ] **Step 2: Add the copy and the behaviour**

| Key | vi | en |
| --- | --- | --- |
| `cmdWin` | `Hoặc dán vào PowerShell:` | `Or paste into PowerShell:` |
| `cmdLinux` | `Hoặc dán vào Terminal (chạy lại để cập nhật):` | `Or paste into a terminal (run it again to update):` |
| `copy` | `Sao chép` | `Copy` |
| `copied` | `Đã chép` | `Copied` |

`render()` shows the box for `win` and `linux` only, with the command from Global Constraints set through `textContent`. The button uses `navigator.clipboard.writeText`, shows `copied` for 2 s, and if copying fails selects the command text instead. Style it with the page's variables (`--surface`, `--line`, `--mono`). The command scrolls sideways inside its box rather than widening the page, and has `user-select: all`.

- [ ] **Step 3: Check in a browser**: serve `site/` with `python3 -m http.server`, and override the user agent for each case.

Expected: Windows shows the `irm` line; Linux shows the `curl` line; Mac and iPhone show no box. VI/EN switches the label and button. Copy puts the exact command on the clipboard. At 360 px wide with a Windows user agent the page does not scroll sideways. No console errors.

- [ ] **Step 4: Commit** `feat(site): show the one-line install on the download page`

---

### Task 5: Docs and release checklist

**Files:**
- Modify: `README.md`, `README.vi.md`, `docs/user-guide.md`, `docs/huong-dan-su-dung.md`, `docs/release-checklist.md`

**Interfaces:**
- Consumes: both commands; `/usr/local/lib/ghostline/uninstall.sh` (Task 1).

- [ ] **Step 1: README, both languages.** At the top of Install, above the file table: both commands in code blocks, and one sentence each on what they do (Windows asks for administrator rights once and opens the app; Linux picks the `.deb`, `.rpm` or tar.gz and asks for the password). Say they check the SHA-256 and link to both scripts for people who read first. Linux **Update**: running the line again comes first, except for an install from the `PKGBUILD` or AppImage, whose instructions stay. Linux **Uninstall**, tar.gz: `sudo /usr/local/lib/ghostline/uninstall.sh [--purge]`, with the unpacked folder for 0.8.1 and older.

- [ ] **Step 2: User guides, both languages.** The same three facts in the install, updating and uninstall sections.

- [ ] **Step 3: Release checklist (Vietnamese).** Add a section "Cài bằng một lệnh", to run before the page is deployed: a real Windows 11 machine (UAC Yes and No, whether SmartScreen appears, antivirus, app already open); Fedora 41+; Arch (fresh, then run again to update); Ubuntu 24.04 (run again to update). To test before deploying, pipe the file from the branch: `https://raw.githubusercontent.com/hashcott/ghostline/feat/one-line-install/site/install.sh` (and `.ps1`).

- [ ] **Step 4: Check the commands are identical everywhere**

```bash
grep -rhoE '(curl -fsSL|irm) https://hashcott[^ ]*/install\.(sh|ps1) \| (sh|iex)' README*.md docs/user-guide.md docs/huong-dan-su-dung.md site/ | sort | uniq -c
```

Expected: exactly two distinct lines.

- [ ] **Step 5: Commit** `docs: one-line install, update and uninstall`

---

## After the tasks (each needs the owner's yes)

1. Push the branch; CI must be green, including `install-ps1` and `smoke.sh script`.
2. The owner runs the new checklist section on real machines.
3. Merge, then run the `pages` workflow by hand at once: the README is live as soon as it is merged, and its commands return 404 until the page is deployed.
4. Run both public commands once.
