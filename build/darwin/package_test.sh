#!/bin/bash
# Tests build/darwin/package.sh and build/darwin/Info.plist.tmpl in ad-hoc mode
# using tiny dummy executables and a temp output directory. Never uses sudo or
# touches /Applications.
# Run: bash build/darwin/package_test.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
package_sh="$here/package.sh"
plist_tmpl="$here/Info.plist.tmpl"
icon_png="$repo/build/darwin/appicon.png"

tmp=$(mktemp -d)
mnt=""

detach_dmg() {
	if [ -x /usr/sbin/diskutil ] && /usr/sbin/diskutil image attach --help >/dev/null 2>&1; then
		/usr/sbin/diskutil eject "$1" >/dev/null 2>&1 || /usr/sbin/diskutil unmount force "$1" >/dev/null 2>&1 || /usr/bin/hdiutil detach "$1" -force -quiet >/dev/null 2>&1
	else
		/usr/bin/hdiutil detach "$1" -quiet >/dev/null 2>&1 || /usr/bin/hdiutil detach "$1" -force -quiet >/dev/null 2>&1
	fi
}

attach_dmg() {
	if [ -x /usr/sbin/diskutil ] && /usr/sbin/diskutil image attach --help >/dev/null 2>&1; then
		/usr/sbin/diskutil image attach --mountOptions nobrowse --readOnly --mountPoint "$2" "$1" >/dev/null 2>&1
	else
		/usr/bin/hdiutil attach -nobrowse -readonly -mountpoint "$2" "$1" >/dev/null 2>&1
	fi
}

cleanup() {
	if [ -n "$mnt" ] && [ -d "$mnt" ]; then
		detach_dmg "$mnt" || true
		mnt=""
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT

fail() {
	echo "FAIL: $*" >&2
	exit 1
}

assert_plist() {
	local plist="$1" key="$2" want="$3" got
	got=$(/usr/bin/plutil -extract "$key" raw -o - "$plist") || fail "missing plist key $key in $plist"
	[ "$got" = "$want" ] || fail "$key: want '$want', got '$got'"
}

[ -f "$plist_tmpl" ] || fail "missing $plist_tmpl"
[ -f "$package_sh" ] || fail "missing $package_sh"
[ -f "$icon_png" ] || fail "missing $icon_png"

# Build tiny real Mach-O executables so codesign matches production bundles.
mkdir -p "$tmp/src" "$tmp/out"
printf 'package main\nfunc main() {}\n' > "$tmp/src/main.go"
go build -o "$tmp/src/Ghostline" "$tmp/src/main.go"
cp "$tmp/src/Ghostline" "$tmp/src/ghostlined"
chmod 0755 "$tmp/src/Ghostline" "$tmp/src/ghostlined"

verify_package() {
	local ver="$1" want_short="$2" want_bundle_ver="$3" arch="${4:-arm64}"
	local dmg="$tmp/out/Ghostline-${ver}-macos-${arch}.dmg"

	VERSION="$ver" \
		ARCH="$arch" \
		APP_BIN="$tmp/src/Ghostline" \
		DAEMON_BIN="$tmp/src/ghostlined" \
		ICON_PNG="$icon_png" \
		OUT_DIR="$tmp/out" \
		APPLE_SIGNING_IDENTITY="" \
		APPLE_NOTARY_APPLE_ID="" \
		APPLE_NOTARY_TEAM_ID="" \
		APPLE_NOTARY_PASSWORD="" \
		bash "$package_sh"

	[ -f "$dmg" ] || fail "expected DMG not created: $dmg"

	mnt=$(mktemp -d "$tmp/mnt.XXXXXX")
	attached=0
	for _ in 1 2 3 4 5; do
		if attach_dmg "$dmg" "$mnt"; then
			attached=1
			break
		fi
		sleep 1
	done
	[ "$attached" -eq 1 ] || fail "failed to attach DMG: $dmg"

	local app="$mnt/Ghostline.app"
	[ -x "$app/Contents/MacOS/Ghostline" ] || fail "missing executable Ghostline ($ver)"
	[ -x "$app/Contents/MacOS/ghostlined" ] || fail "missing executable ghostlined ($ver)"
	[ -s "$app/Contents/Resources/appicon.icns" ] || fail "missing or empty appicon.icns ($ver)"
	[ -f "$app/Contents/Info.plist" ] || fail "missing Info.plist ($ver)"
	[ -L "$mnt/Applications" ] || fail "missing Applications symlink ($ver)"
	local link_target
	link_target=$(readlink "$mnt/Applications")
	[ "$link_target" = "/Applications" ] || fail "Applications symlink: want '/Applications', got '$link_target'"

	/usr/bin/plutil -lint "$app/Contents/Info.plist" >/dev/null || fail "plutil -lint failed ($ver)"
	assert_plist "$app/Contents/Info.plist" CFBundleIdentifier "io.github.hashcott.ghostline"
	assert_plist "$app/Contents/Info.plist" CFBundleExecutable "Ghostline"
	assert_plist "$app/Contents/Info.plist" CFBundleIconFile "appicon"
	assert_plist "$app/Contents/Info.plist" LSMinimumSystemVersion "14.0"
	assert_plist "$app/Contents/Info.plist" CFBundleShortVersionString "$want_short"
	assert_plist "$app/Contents/Info.plist" CFBundleVersion "$want_bundle_ver"
	assert_plist "$app/Contents/Info.plist" NSHighResolutionCapable "true"
	assert_plist "$app/Contents/Info.plist" NSSupportsAutomaticGraphicsSwitching "true"

	/usr/bin/codesign --verify --deep --strict "$app" || fail "codesign verify failed ($ver)"

	detach_dmg "$mnt" || fail "failed to detach DMG: $mnt"
	rmdir "$mnt"
	mnt=""
	echo "ok   package $ver"
}

verify_package "0.9.0" "0.9.0" "0.9.0" "arm64"
verify_package "0.9.0" "0.9.0" "0.9.0" "amd64"
verify_package "0.9.0-beta.1" "0.9.0" "0.9.0-beta.1" "arm64"
verify_package "dev" "0.0.0" "0.0.0" "arm64"

# Guard: notarization env vars without APPLE_SIGNING_IDENTITY must fail fast.
mkdir -p "$tmp/out-guard"
guard_err=""
if guard_err=$(VERSION="0.9.0" \
	APP_BIN="$tmp/src/Ghostline" \
	DAEMON_BIN="$tmp/src/ghostlined" \
	ICON_PNG="$icon_png" \
	OUT_DIR="$tmp/out-guard" \
	APPLE_SIGNING_IDENTITY="" \
	APPLE_NOTARY_APPLE_ID="user@example.com" \
	APPLE_NOTARY_TEAM_ID="TEAM123456" \
	APPLE_NOTARY_PASSWORD="secret" \
	bash "$package_sh" 2>&1); then
	fail "expected failure when notarization env vars are set without APPLE_SIGNING_IDENTITY"
fi
case "$guard_err" in
	*"notarization requires APPLE_SIGNING_IDENTITY"*) ;;
	*) fail "unexpected error message for notarization guard: $guard_err" ;;
esac
[ ! -e "$tmp/out-guard/Ghostline-0.9.0-macos-arm64.dmg" ] || fail "DMG should not be created when notarization guard rejects input"
echo "ok   notarization guard"
