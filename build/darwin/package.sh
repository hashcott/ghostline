#!/bin/bash
# Assembles Ghostline.app (with Contents/MacOS/ghostlined, appicon.icns and
# Info.plist), signs it (Developer ID when APPLE_SIGNING_IDENTITY is set, else
# ad-hoc), wraps it in a compressed UDZO DMG with an Applications symlink, and
# optionally signs, notarizes and staples the DMG.
#
# Env vars (with defaults):
#   VERSION                  (default: dev)
#   ARCH                     (default: arm64; arm64 or amd64)
#   APP_BIN                  (default: bin/darwin/Ghostline)
#   DAEMON_BIN               (default: bin/darwin/ghostlined)
#   ICON_PNG                 (default: build/darwin/appicon.png)
#   OUT_DIR                  (default: bin)
#   APPLE_SIGNING_IDENTITY   (optional; empty = ad-hoc --sign -)
#   APPLE_NOTARY_APPLE_ID    (optional; requires team id + password)
#   APPLE_NOTARY_TEAM_ID     (optional)
#   APPLE_NOTARY_PASSWORD    (optional)
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
plist_tmpl="$here/Info.plist.tmpl"

VERSION="${VERSION:-dev}"
ARCH="${ARCH:-arm64}"
APP_BIN="${APP_BIN:-bin/darwin/Ghostline}"
DAEMON_BIN="${DAEMON_BIN:-bin/darwin/ghostlined}"
ICON_PNG="${ICON_PNG:-build/darwin/appicon.png}"
OUT_DIR="${OUT_DIR:-bin}"
APPLE_SIGNING_IDENTITY="${APPLE_SIGNING_IDENTITY:-}"
APPLE_NOTARY_APPLE_ID="${APPLE_NOTARY_APPLE_ID:-}"
APPLE_NOTARY_TEAM_ID="${APPLE_NOTARY_TEAM_ID:-}"
APPLE_NOTARY_PASSWORD="${APPLE_NOTARY_PASSWORD:-}"

die() {
	echo "error: $*" >&2
	exit 1
}

xml_escape() {
	local s="$1"
	s="${s//&/&amp;}"
	s="${s//</&lt;}"
	s="${s//>/&gt;}"
	printf '%s' "$s"
}

# Literal replacement (avoids sed delimiters and bash 5.2+ patsub_replacement & expansion).
replace_all() {
	local s="$1" find="$2" rep="$3" out=""
	while [[ "$s" == *"$find"* ]]; do
		out+="${s%%"$find"*}${rep}"
		s="${s#*"$find"}"
	done
	printf '%s' "${out}${s}"
}

case "$VERSION" in
	""|*/*|.|..) die "invalid VERSION: '$VERSION'" ;;
esac
case "$ARCH" in
	arm64|amd64) ;;
	*) die "invalid ARCH: '$ARCH' (expected arm64 or amd64)" ;;
esac
[ -f "$plist_tmpl" ] || die "missing template: $plist_tmpl"
[ -f "$APP_BIN" ] || die "missing app binary: $APP_BIN"
[ -f "$DAEMON_BIN" ] || die "missing daemon binary: $DAEMON_BIN"
[ -f "$ICON_PNG" ] || die "missing icon PNG: $ICON_PNG"

if [ -z "$APPLE_SIGNING_IDENTITY" ] && { [ -n "$APPLE_NOTARY_APPLE_ID" ] || [ -n "$APPLE_NOTARY_TEAM_ID" ] || [ -n "$APPLE_NOTARY_PASSWORD" ]; }; then
	die "notarization requires APPLE_SIGNING_IDENTITY"
fi

short_version="${VERSION%%[-+]*}"
if ! [[ "$short_version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then
	short_version="0.0.0"
fi
bundle_version="$VERSION"
if [ "$bundle_version" = "dev" ]; then
	bundle_version="0.0.0"
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

iconset="$work/appicon.iconset"
stage="$work/stage"
app="$stage/Ghostline.app"
mkdir -p "$iconset" "$app/Contents/MacOS" "$app/Contents/Resources"

# Generate appicon.icns using built-in macOS tools (no Homebrew or Wails CLI dependency).
for spec in \
	"16 icon_16x16.png" \
	"32 icon_16x16@2x.png" \
	"32 icon_32x32.png" \
	"64 icon_32x32@2x.png" \
	"128 icon_128x128.png" \
	"256 icon_128x128@2x.png" \
	"256 icon_256x256.png" \
	"512 icon_256x256@2x.png" \
	"512 icon_512x512.png" \
	"1024 icon_512x512@2x.png"; do
	read -r size name <<<"$spec"
	/usr/bin/sips -s format png -z "$size" "$size" "$ICON_PNG" --out "$iconset/$name" >/dev/null
done
/usr/bin/iconutil -c icns "$iconset" -o "$app/Contents/Resources/appicon.icns"

install -m 0755 "$APP_BIN" "$app/Contents/MacOS/Ghostline"
install -m 0755 "$DAEMON_BIN" "$app/Contents/MacOS/ghostlined"

plist_content=$(<"$plist_tmpl")
plist_content=$(replace_all "$plist_content" "@SHORT_VERSION@" "$(xml_escape "$short_version")")
plist_content=$(replace_all "$plist_content" "@VERSION@" "$(xml_escape "$bundle_version")")
printf '%s\n' "$plist_content" > "$app/Contents/Info.plist"
/usr/bin/plutil -lint "$app/Contents/Info.plist" >/dev/null

# Sign the nested daemon before the outer bundle (avoids --deep signing issues).
if [ -n "$APPLE_SIGNING_IDENTITY" ]; then
	/usr/bin/codesign --force --options runtime --timestamp --sign "$APPLE_SIGNING_IDENTITY" "$app/Contents/MacOS/ghostlined"
	/usr/bin/codesign --force --options runtime --timestamp --sign "$APPLE_SIGNING_IDENTITY" "$app"
else
	/usr/bin/codesign --force --sign - "$app/Contents/MacOS/ghostlined"
	/usr/bin/codesign --force --sign - "$app"
fi
/usr/bin/codesign --verify --deep --strict "$app"

ln -s /Applications "$stage/Applications"

dmg_name="Ghostline-${VERSION}-macos-${ARCH}.dmg"
tmp_dmg="$work/$dmg_name"
rm -f "$tmp_dmg"
if [ -x /usr/sbin/diskutil ] && /usr/sbin/diskutil image create --help >/dev/null 2>&1; then
	/usr/sbin/diskutil image create from "$stage" --volumeName "Ghostline" --format UDZO "$tmp_dmg" >/dev/null
else
	/usr/bin/hdiutil create -volname "Ghostline" -srcfolder "$stage" -ov -format UDZO "$tmp_dmg" >/dev/null
fi

if [ -n "$APPLE_SIGNING_IDENTITY" ]; then
	/usr/bin/codesign --force --timestamp --sign "$APPLE_SIGNING_IDENTITY" "$tmp_dmg"
fi

if [ -n "$APPLE_SIGNING_IDENTITY" ] && [ -n "$APPLE_NOTARY_APPLE_ID" ] && [ -n "$APPLE_NOTARY_TEAM_ID" ] && [ -n "$APPLE_NOTARY_PASSWORD" ]; then
	/usr/bin/xcrun notarytool submit "$tmp_dmg" \
		--apple-id "$APPLE_NOTARY_APPLE_ID" \
		--team-id "$APPLE_NOTARY_TEAM_ID" \
		--password "$APPLE_NOTARY_PASSWORD" \
		--wait
	/usr/bin/xcrun stapler staple "$tmp_dmg"
fi

mkdir -p "$OUT_DIR"
mv -f "$tmp_dmg" "$OUT_DIR/$dmg_name"
echo "Created $OUT_DIR/$dmg_name"
