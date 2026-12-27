#!/bin/bash
# Tests the macOS branch of site/install.sh the way people run it (piped into
# sh), with stubbed system tools and a release served from file://, plus a real
# hdiutil/ditto round-trip when running on Darwin. Never uses sudo or touches
# /Applications.
# Run: [SH=/bin/dash] bash build/darwin/ci/install_test.sh
set -u
script=$(cd "$(dirname "$0")/../../.." && pwd)/site/install.sh
shell=$(command -v "${SH:-sh}")
curl=$(command -v curl)
fail=0
tmp=

cleanup_test() {
	if [ -n "$tmp" ] && [ -d "$tmp" ]; then
		if command -v hdiutil >/dev/null 2>&1; then
			for m in "$tmp"/tmp/ghostline.*/mnt; do
				[ -d "$m" ] || continue
				hdiutil detach "$m" -quiet >/dev/null 2>&1 || hdiutil detach "$m" -force -quiet >/dev/null 2>&1 || true
			done
		fi
		rm -rf "$tmp"
	fi
}
trap cleanup_test EXIT

stub() { # stub <name> <body>
	printf '#!/bin/sh\n%s\n' "$2" > "$tmp/bin/$1"
	chmod +x "$tmp/bin/$1"
}

make_app() { # make_app <dir> <marker>
	mkdir -p "$1/Contents/MacOS"
	printf '#!/bin/sh\necho "%s"\n' "$2" > "$1/Contents/MacOS/ghostlined"
	chmod +x "$1/Contents/MacOS/ghostlined"
	printf '%s\n' "$2" > "$1/Contents/marker"
}

setup() { # setup [real_dmg]
	tmp=$(mktemp -d)
	mkdir -p "$tmp/bin" "$tmp/tmp" "$tmp/root" "$tmp/apps" "$tmp/src_app"
	: > "$tmp/log"
	for c in sh cat sed grep awk tr cut head tail basename dirname mktemp mkdir rm mv cp chmod ls curl; do
		ln -s "$(command -v "$c")" "$tmp/bin/$c"
	done
	# Exercise the shasum -a 256 fallback (no sha256sum in PATH).
	if command -v shasum >/dev/null 2>&1; then
		ln -s "$(command -v shasum)" "$tmp/bin/shasum"
	else
		stub shasum 'shift; shift; exec sha256sum "$@"'
	fi
	stub uname 'case "$1" in -s) echo "${FAKE_OS:-Darwin}" ;; -m) echo "${FAKE_ARCH:-arm64}" ;; esac'
	stub sw_vers 'echo "${FAKE_MACOS:-26.0}"'
	stub sysctl 'case "$*" in *hw.optional.arm64*) echo "${FAKE_HW_ARM64:-0}" ;; *) exit 1 ;; esac'
	stub id 'echo "${FAKE_UID:-1000}"'
	stub sudo "[ -z \"\$(cat)\" ] || echo 'read the script from stdin' >> '$tmp/log'
line=sudo; for a; do line=\"\$line \$a\"; done; echo \"\$line\" >> '$tmp/log'
exit \${FAKE_SUDO_EXIT:-0}"

	make_app "$tmp/src_app" "new"
	rel=$tmp/rel/download/v9.9.9
	mkdir -p "$rel"
	dmg="$rel/Ghostline-9.9.9-macos-arm64.dmg"
	dmg_amd64="$rel/Ghostline-9.9.9-macos-amd64.dmg"

	if [ "${1:-}" = real_dmg ]; then
		ln -s "$(command -v hdiutil)" "$tmp/bin/hdiutil"
		if command -v diskutil >/dev/null 2>&1; then
			ln -s "$(command -v diskutil)" "$tmp/bin/diskutil"
		fi
		ln -s "$(command -v ditto)" "$tmp/bin/ditto"
		mkdir -p "$tmp/dmg_stage"
		cp -R "$tmp/src_app" "$tmp/dmg_stage/Ghostline.app"
		ln -s /Applications "$tmp/dmg_stage/Applications"
		if command -v diskutil >/dev/null 2>&1 && diskutil image create --help >/dev/null 2>&1; then
			diskutil image create from "$tmp/dmg_stage" --volumeName "Ghostline" --format UDZO "$dmg" >/dev/null
		else
			hdiutil create -volname "Ghostline" -srcfolder "$tmp/dmg_stage" -ov -format UDZO "$dmg" >/dev/null
		fi
		cp "$dmg" "$dmg_amd64"
	else
		stub hdiutil "case \"\$1\" in
attach)
	mnt_arg=
	prev=
	for a; do
		[ \"\$prev\" != -mountpoint ] || mnt_arg=\"\$a\"
		prev=\"\$a\"
	done
	mkdir -p \"\$mnt_arg\"
	cp -R '$tmp/src_app' \"\$mnt_arg/Ghostline.app\"
	echo 'hdiutil attach' >> '$tmp/log'
	;;
detach)
	rm -rf \"\$2\"
	echo 'hdiutil detach' >> '$tmp/log'
	;;
*) exit 1 ;;
esac"
		stub ditto "echo 'ditto' >> '$tmp/log'
if [ -n \"\${FAKE_DITTO_FAIL:-}\" ]; then
	mkdir -p \"\$2/Contents\"
	echo partial > \"\$2/Contents/partial\"
	exit 1
fi
cp -R \"\$1\" \"\$2\""
		echo dmg-arm64 > "$dmg"
		echo dmg-amd64 > "$dmg_amd64"
	fi
	(cd "$rel" && PATH="$tmp/bin" shasum -a 256 Ghostline-9.9.9-macos-arm64.dmg Ghostline-9.9.9-macos-amd64.dmg > SHA256SUMS)
}

piped() { # piped [NAME=value…]: runs stdin as the script, sees only the stubs
	(
		export TMPDIR="$tmp/tmp" GHOSTLINE_TEST_ROOT="$tmp/root" GHOSTLINE_TEST_APPS="$tmp/apps" GHOSTLINE_RELEASES_URL="file://$tmp/rel" GHOSTLINE_VERSION=9.9.9
		for v in "$@"; do export "${v?}"; done
		PATH="${FAKE_PATH:-$tmp/bin}" "$shell"
	) > "$tmp/out" 2>&1
}

run() { # run [NAME=value…]: long enough that the shell has not read it all
	{ cat "$script"; awk 'BEGIN { for (i = 0; i < 9000; i++) print "# end of the script" }'; } | piped "$@"
	code=$?
}

check_clean() { # check_clean -> prints reason or empty
	local reasons=
	[ -z "$(ls -A "$tmp/tmp")" ] || reasons="${reasons} temporary files left;"
	for f in "$tmp/apps"/.Ghostline.app.*; do
		[ ! -e "$f" ] || reasons="${reasons} staging dir left: ${f##*/};"
	done
	printf '%s' "$reasons"
}

expect() { # expect <name> <log> <exit code> [text in the output…]
	local name="$1" want_log="$2" want_code="$3" got why= clean
	shift 3
	got=$(cat "$tmp/log")
	[ "$got" = "$want_log" ] || why="log: want $(echo "$want_log" | tr '\n' '|') got $(echo "$got" | tr '\n' '|')"
	[ "$want_code" = any ] || [ "$code" = "$want_code" ] || why="$why exit: want $want_code got $code"
	for text in "$@"; do
		grep -qF -- "$text" "$tmp/out" || why="$why output lacks: $text"
	done
	clean=$(check_clean)
	[ -z "$clean" ] || why="$why$clean"
	if [ -n "$why" ]; then
		echo "FAIL $name: $why"; sed 's/^/     | /' "$tmp/out" | head -8; fail=1
	else
		echo "ok   $name"
	fi
	rm -rf "$tmp"
	tmp=
}

assert_marker() { # assert_marker <expected> <reason-var-not-used>
	local got=""
	[ -f "$tmp/apps/Ghostline.app/Contents/marker" ] && got=$(cat "$tmp/apps/Ghostline.app/Contents/marker")
	[ "$got" = "$1" ]
}

install_log='hdiutil attach
ditto
hdiutil detach'
sudo_line() { printf 'sudo %s/apps/Ghostline.app/Contents/MacOS/ghostlined --install-system' "$tmp"; }

# 1. fresh install
setup
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run
if ! assert_marker "new" || [ ! -x "$tmp/apps/Ghostline.app/Contents/MacOS/ghostlined" ]; then
	echo "FAIL fresh install: Ghostline.app missing, wrong marker, or ghostlined not executable"
	sed 's/^/     | /' "$tmp/out" | head -8
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "fresh install" "$want_log" 0 "administrator password" "Ghostline 9.9.9 is installed"
fi

# 2. update over existing app
setup
make_app "$tmp/apps/Ghostline.app" "old"
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run
if ! assert_marker "new"; then
	echo "FAIL update over existing app: marker was not updated to 'new'"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "update over existing app" "$want_log" 0 "Ghostline 9.9.9 is installed"
fi

# 3. latest redirect resolution (no GHOSTLINE_VERSION)
setup
rm "$tmp/bin/curl"
stub curl "case \"\$*\" in *'%{url_effective}'*) echo https://x/releases/tag/v9.9.9 ;; *) exec '$curl' \"\$@\" ;; esac"
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run GHOSTLINE_VERSION=
if ! assert_marker "new"; then
	echo "FAIL latest: marker was not 'new'"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "latest" "$want_log" 0 "Ghostline 9.9.9 is installed"
fi

# 4. rosetta (uname -m = x86_64, sysctl hw.optional.arm64 = 1) -> picks arm64 dmg
setup
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run FAKE_ARCH=x86_64 FAKE_HW_ARM64=1
if ! assert_marker "new"; then
	echo "FAIL rosetta: marker was not 'new'"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "rosetta" "$want_log" 0 "Ghostline-9.9.9-macos-arm64.dmg" "Ghostline 9.9.9 is installed"
fi

# 5. intel mac on Sonoma 14 (uname -m = x86_64, sysctl hw.optional.arm64 = 0) -> picks amd64 dmg
setup
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run FAKE_MACOS=14.8.9 FAKE_ARCH=x86_64 FAKE_HW_ARM64=0
if ! assert_marker "new"; then
	echo "FAIL intel mac sonoma: marker was not 'new'"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "intel mac sonoma" "$want_log" 0 "Ghostline-9.9.9-macos-amd64.dmg" "Ghostline 9.9.9 is installed"
fi

# 5b. unsupported mac arch
setup
run FAKE_ARCH=ppc64
expect "unsupported mac arch" "" 1 "Apple Silicon (arm64) and Intel (x86_64)"

# 6. macos 13 too old
setup
run FAKE_MACOS=13.6
expect "macos 13 too old" "" 1 "macOS 14 (Sonoma) or newer"

# 7. no macos asset
setup
echo "deadbeef  ghostline-9.9.9-linux-amd64.tar.gz" > "$rel/SHA256SUMS"
run
expect "no macos asset" "" 1 "no macOS release yet" "GHOSTLINE_VERSION"

# 8. bad hash
setup
make_app "$tmp/apps/Ghostline.app" "old"
echo corrupt >> "$dmg"
run
if ! assert_marker "old"; then
	echo "FAIL bad hash: existing app was modified"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "bad hash" "" 1 "checksum mismatch"
fi

# 9. copy failure keeps existing app
setup
make_app "$tmp/apps/Ghostline.app" "old"
run FAKE_DITTO_FAIL=1
if ! assert_marker "old"; then
	echo "FAIL copy failure keeps existing app: existing app was modified"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "copy failure keeps existing app" "$install_log" 1 "left untouched"
fi

# 9b. mv failure and interrupted swap both restore existing app
setup_mv_stub() {
	local real_mv
	real_mv=$(command -v mv)
	rm "$tmp/bin/mv"
	stub mv "case \"\$1\" in
\"$tmp/apps/Ghostline.app\")
	'$real_mv' \"\$@\"
	[ -z \"\${FAKE_MV_INT:-}\" ] || kill -TERM \$PPID
	;;
\"$tmp/apps/.Ghostline.app.new.\"*)
	[ -z \"\${FAKE_MV_FAIL:-}\" ] || exit 1
	'$real_mv' \"\$@\"
	;;
*)
	'$real_mv' \"\$@\"
	;;
esac"
}

setup
make_app "$tmp/apps/Ghostline.app" "old"
setup_mv_stub
run FAKE_MV_FAIL=1
if ! assert_marker "old"; then
	echo "FAIL mv failure restores existing app: existing app was not restored"
	sed 's/^/     | /' "$tmp/out" | head -8
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "mv failure restores existing app" "$install_log" 1 "previous app was restored"
fi

setup
make_app "$tmp/apps/Ghostline.app" "old"
setup_mv_stub
run FAKE_MV_INT=1
if ! assert_marker "old"; then
	echo "FAIL interrupted swap restores existing app: existing app was not restored"
	sed 's/^/     | /' "$tmp/out" | head -8
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "interrupted swap restores existing app" "$install_log" 1
fi

# 10. sudo declined keeps app
setup
want_sudo=$(sudo_line)
want_log="$install_log"$'\n'"$want_sudo"
run FAKE_SUDO_EXIT=1
if ! assert_marker "new"; then
	echo "FAIL sudo declined keeps app: app was not kept"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "sudo declined keeps app" "$want_log" 0 "from the window"
fi

# 11. no sudo keeps app
setup
rm "$tmp/bin/sudo"
run
if ! assert_marker "new"; then
	echo "FAIL no sudo keeps app: app was not kept"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "no sudo keeps app" "$install_log" 0 "from the window"
fi

# 12. cut halfway and cut before the last line
setup
head -c $(($(wc -c < "$script") / 2)) "$script" | piped
code=any
expect "cut halfway" "" any

setup
sed '$d' "$script" | piped
code=any
expect "cut before the last line" "" any

# 13. update closes a running Ghostline GUI app and reopens it afterwards
setup
make_app "$tmp/apps/Ghostline.app" "old"
touch "$tmp/gui_running"
stub pgrep "[ -f '$tmp/gui_running' ]"
stub pkill "rm -f '$tmp/gui_running'; echo 'pkill' >> '$tmp/log'"
stub open "echo \"open \$1\" >> '$tmp/log'"
want_reopen="hdiutil attach
ditto
pkill
hdiutil detach
$(sudo_line)
open $tmp/apps/Ghostline.app"
run
if ! assert_marker "new"; then
	echo "FAIL update closes and reopens running app: marker not updated"
	fail=1; rm -rf "$tmp"; tmp=
else
	expect "update closes and reopens running app" "$want_reopen" 0 "Closing the running Ghostline app" "Reopened Ghostline 9.9.9"
fi

# 14. real DMG round-trip (only on Darwin)
if [ "$(uname -s)" = Darwin ]; then
	setup real_dmg
	want_sudo=$(sudo_line)
	saved_tmp="$tmp"
	run
	still_mounted=0
	if hdiutil info | grep -qF "$saved_tmp"; then
		still_mounted=1
	fi
	if ! assert_marker "new"; then
		echo "FAIL real hdiutil round-trip: Ghostline.app missing or wrong marker"
		fail=1; cleanup_test; tmp=
	elif [ "$still_mounted" -ne 0 ]; then
		echo "FAIL real hdiutil round-trip: DMG still mounted in hdiutil info"
		fail=1; cleanup_test; tmp=
	else
		expect "real hdiutil round-trip" "$want_sudo" 0 "administrator password" "Ghostline 9.9.9 is installed"
	fi
fi

exit $fail
