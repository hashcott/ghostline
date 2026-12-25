#!/bin/sh
# Installs Ghostline on Linux, or updates it when run again:
#
#   curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
#
# It downloads the latest release from GitHub, checks its SHA-256, and hands it
# to what your system already uses:
#   Debian, Ubuntu, Mint   the .deb, with apt
#   Fedora                 the .rpm, with dnf
#   Arch                   GTK and WebKitGTK with pacman, then the tar.gz
# An install made from the tar.gz stays one. Only the install step uses sudo.
set -eu

site=https://hashcott.github.io/ghostline/

say() { printf '%s\n' "$*"; }
fail() {
	printf 'ghostline: %s\n' "$*" >&2
	exit 1
}

# Everything is in a function called on the last line, so a download cut
# halfway runs nothing. What installs reads /dev/null: stdin is this script.
main() {
	umask 022
	root=${GHOSTLINE_TEST_ROOT:-}
	releases=${GHOSTLINE_RELEASES_URL:-https://github.com/hashcott/ghostline/releases}
	version=${GHOSTLINE_VERSION:-}

	case $(uname -s) in
	Linux) ;;
	Darwin) fail "there is no macOS version yet. See $site" ;;
	*) fail "this script is for Linux only. See $site" ;;
	esac
	[ "$(uname -m)" = x86_64 ] || fail "Ghostline for Linux is x86_64 only. See $site"
	if grep -q '^ID="\{0,1\}steamos' "$root/etc/os-release" 2>/dev/null; then
		fail "SteamOS keeps its system read-only, so Ghostline cannot be installed there. See $site"
	fi
	[ ! -e "$root/run/ostree-booted" ] || fail "image-based systems (Silverblue, Bazzite) are not supported by this script. See $site"
	[ -d "$root/run/systemd/system" ] || fail "Ghostline needs systemd, which is not running here. See $site"

	sudo=
	if [ "$(id -u)" -ne 0 ]; then
		has sudo || fail "there is no sudo here: run the same line as root."
		sudo=sudo
	fi

	unit=$root/usr/lib/systemd/system/ghostline.service
	if has pacman && [ -e "$unit" ]; then
		fail "Ghostline was installed from the PKGBUILD: update it the same way, with makepkg -si."
	elif [ -e "$root/usr/local/lib/ghostline/ghostlined" ] && [ ! -e "$unit" ]; then
		kind=tarball
	elif has apt-get; then
		kind=deb
	elif has dnf; then
		kind=rpm
	elif has pacman; then
		kind=tarball
	else
		fail "no apt, dnf or pacman here. The AppImage may work: $site"
	fi
	case $kind in
	deb) suffix=_amd64.deb ;;
	rpm) suffix=.x86_64.rpm ;;
	tarball) suffix=-linux-amd64.tar.gz ;;
	esac

	if [ -z "$version" ]; then
		url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || fail "could not reach GitHub. Check the connection and run the line again."
		case $url in
		*/tag/v?*) version=${url##*/tag/v} ;;
		*) fail "could not find the latest version. See $site" ;;
		esac
	fi

	tmp=$(mktemp -d "${TMPDIR:-/tmp}/ghostline.XXXXXX")
	trap 'rm -rf "$tmp"' EXIT
	trap 'exit 1' HUP INT TERM
	chmod 755 "$tmp" # apt reads the package as another user

	get SHA256SUMS
	line=$(awk -v s="$suffix" 'substr($2, length($2) - length(s) + 1) == s { print; exit }' "$tmp/SHA256SUMS")
	want=${line%% *}
	name=${line##*[ *]}
	case $name in
	"" | */*) fail "SHA256SUMS of version $version lists no file ending in $suffix. See $site" ;;
	esac

	say "Ghostline $version: $name"
	say "By installing you agree to ${site}disclaimer.html"
	get "$name"
	got=$(sha256sum "$tmp/$name")
	[ "${got%% *}" = "$want" ] || fail "checksum mismatch: the download is damaged, and nothing was installed. Run the line again."

	case $kind in
	deb)
		as_root apt-get install -y "$tmp/$name" || {
			as_root apt-get update || :
			as_root apt-get install -y "$tmp/$name" || fail "apt could not install it. Ghostline needs Ubuntu 24.04, Mint 22, Debian 13 or newer."
		}
		;;
	rpm) as_root dnf install -y "$tmp/$name" || fail "dnf could not install it. Ghostline needs Fedora 41 or newer." ;;
	tarball)
		if has pacman; then
			as_root pacman -S --needed --noconfirm gtk4 webkitgtk-6.0 || fail "pacman could not install GTK and WebKitGTK. Update the system with: sudo pacman -Syu, then run the line again."
		fi
		tar -C "$tmp" -xzf "$tmp/$name"
		as_root sh "$tmp/${name%.tar.gz}/install.sh" || fail "the install did not finish. The reason is above; run the line again after fixing it."
		;;
	esac
	say "Ghostline $version is installed. Open it from your applications menu."
}

has() { command -v "$1" >/dev/null 2>&1; }
as_root() { $sudo "$@" </dev/null; }
get() { curl -fSL --proto-redir =https --retry 3 --progress-bar -o "$tmp/$1" "$releases/download/v$version/$1" || fail "could not download $1. Check the connection and run the line again."; }

main "$@"
