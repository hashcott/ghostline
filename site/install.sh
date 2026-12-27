#!/bin/sh
# Installs Ghostline on Linux or macOS, or updates it when run again:
#
#   curl -fsSL https://hashcott.github.io/ghostline/install.sh | sh
#
# It downloads the latest release from GitHub, checks its SHA-256, and hands it
# to what your system already uses:
#   Debian, Ubuntu, Mint   the .deb, with apt
#   Fedora                 the .rpm, with dnf
#   Arch                   GTK and WebKitGTK with pacman, then the tar.gz
#   macOS 14+ (arm64/x64)  Ghostline.app from the .dmg, then ghostlined --install-system
# An install made from the tar.gz stays one. Only the install step uses sudo.
set -eu

site=https://hashcott.github.io/ghostline/

say() { printf '%s\n' "$*"; }
fail() {
	printf 'ghostline: %s\n' "$*" >&2
	exit 1
}

# Everything is in functions called from main on the last line, so a download
# cut halfway runs nothing. What installs reads /dev/null: stdin is this script.
main() {
	umask 022
	root=${GHOSTLINE_TEST_ROOT:-}
	releases=${GHOSTLINE_RELEASES_URL:-https://github.com/hashcott/ghostline/releases}
	version=${GHOSTLINE_VERSION:-}

	case $(uname -s) in
	Linux) install_linux ;;
	Darwin) install_macos ;;
	*) fail "this script is for Linux and macOS only. See $site" ;;
	esac
}

install_linux() {
	[ "$(uname -m)" = x86_64 ] || fail "Ghostline for Linux is x86_64 only. See $site"
	if grep -q '^ID="\{0,1\}steamos' "$root/etc/os-release" 2>/dev/null; then
		fail "SteamOS keeps its system read-only, so Ghostline cannot be installed there. See $site"
	fi
	[ ! -e "$root/run/ostree-booted" ] || fail "image-based systems (Silverblue, Bazzite) are not supported by this script. See $site"
	[ -d "$root/run/systemd/system" ] || fail "Ghostline needs systemd, which is not running here. See $site"

	# Older releases have WebKitGTK 6.0, so the package installs, but not GTK
	# 4.14, so the window never opens. Their C library is older too.
	glibc=$(getconf GNU_LIBC_VERSION 2>/dev/null) || glibc=
	case ${glibc##* } in
	2.[0-9] | 2.[12][0-9] | 2.3[0-8]) fail "this system is too old: Ghostline needs Ubuntu 24.04, Mint 22, Debian 13, Fedora 41 or newer." ;;
	esac
	case $(command -v curl) in
	"") fail "curl is not installed. Install it (Ubuntu, Debian, Mint: sudo apt install curl), then run the line again." ;;
	"$root"/snap/*) fail "the curl snap cannot save files where this script needs them. Run: sudo snap remove curl; sudo apt install curl. Then run the line again." ;;
	esac

	sudo=
	if [ "$(id -u)" -ne 0 ]; then
		has sudo || fail "there is no sudo here: run the same line as root."
		sudo=sudo
		as_root true || fail "sudo did not work for this account. Run the line again, or run it as root."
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

	resolve_version

	tmp=$(mktemp -d "${TMPDIR:-/tmp}/ghostline.XXXXXX")
	trap 'rm -rf "$tmp"' EXIT
	trap 'exit 1' HUP INT TERM
	chmod 755 "$tmp" # apt reads the package as another user

	get SHA256SUMS
	line=$(awk -v s="$suffix" 'length($2) >= length(s) && substr($2, length($2) - length(s) + 1) == s { print; exit }' "$tmp/SHA256SUMS")
	want=${line%% *}
	name=${line##*[ *]}
	case $name in
	"" | */*) fail "SHA256SUMS of version $version lists no file ending in $suffix. See $site" ;;
	esac

	say "Ghostline $version: $name"
	say "By installing you agree to ${site}disclaimer.html"
	get "$name"
	got=$(sha256_file "$tmp/$name")
	[ "$got" = "$want" ] || fail "checksum mismatch: the download is damaged, and nothing was installed. Run the line again."

	case $kind in
	deb)
		as_root apt-get install -y -o DPkg::Lock::Timeout=300 "$tmp/$name" || {
			as_root apt-get update || :
			as_root apt-get install -y -o DPkg::Lock::Timeout=300 "$tmp/$name" || fail "apt could not install it. The reason is above; run the line again after fixing it."
		}
		;;
	rpm) as_root dnf install -y "$tmp/$name" || fail "dnf could not install it. The reason is above. Ghostline needs Fedora 41 or newer." ;;
	tarball)
		# Only when they are missing: -S could upgrade these two alone.
		if has pacman && ! pacman -T 'gtk4>=4.14' webkitgtk-6.0 </dev/null >/dev/null 2>&1; then
			as_root pacman -S --needed --noconfirm gtk4 webkitgtk-6.0 || fail "pacman could not install GTK and WebKitGTK. Update the system with: sudo pacman -Syu, then run the line again."
		fi
		tar -C "$tmp" -xzf "$tmp/$name"
		as_root sh "$tmp/${name%.tar.gz}/install.sh" || fail "the install did not finish. The reason is above; run the line again after fixing it."
		;;
	esac
	say "Ghostline $version is installed. Open it from your applications menu."
}

attach_dmg() {
	mkdir -p "$2"
	if has diskutil && diskutil image attach --help >/dev/null 2>&1; then
		diskutil image attach --mountOptions nobrowse --readOnly --mountPoint "$2" "$1" </dev/null >/dev/null
	else
		hdiutil attach -nobrowse -readonly -mountpoint "$2" "$1" </dev/null >/dev/null
	fi
}

detach_dmg() {
	if has diskutil && diskutil image attach --help >/dev/null 2>&1; then
		diskutil eject "$1" >/dev/null 2>&1 || diskutil unmount force "$1" >/dev/null 2>&1 || hdiutil detach "$1" -force -quiet >/dev/null 2>&1
	else
		hdiutil detach "$1" -quiet >/dev/null 2>&1 || hdiutil detach "$1" -force -quiet >/dev/null 2>&1
	fi
}

cleanup_macos() {
	if [ -n "${backup_app:-}" ] && [ ! -e "$target_app" ] && [ ! -L "$target_app" ] && [ -e "$backup_app" ]; then
		mv "$backup_app" "$target_app" >/dev/null 2>&1 || true
	fi
	if [ -n "${mnt:-}" ]; then
		detach_dmg "$mnt" || true
		mnt=
	fi
	if [ -n "${stage_app:-}" ]; then
		rm -rf "$stage_app" || true
		stage_app=
	fi
	if [ -n "${tmp:-}" ]; then
		rm -rf "$tmp" || true
	fi
}

install_macos() {
	ver=$(sw_vers -productVersion 2>/dev/null) || ver=
	major=${ver%%.*}
	case $major in
	"" | *[!0-9]*) fail "could not determine the macOS version. Ghostline requires macOS 14 (Sonoma) or newer. See $site" ;;
	esac
	[ "$major" -ge 14 ] || fail "Ghostline requires macOS 14 (Sonoma) or newer (this Mac is running macOS $ver). See $site"

	arch=$(uname -m)
	case $arch in
	arm64) suffix=-macos-arm64.dmg ;;
	x86_64)
		hw_arm64=$(sysctl -n hw.optional.arm64 2>/dev/null) || hw_arm64=0
		if [ "$hw_arm64" = 1 ]; then
			suffix=-macos-arm64.dmg
		else
			suffix=-macos-amd64.dmg
		fi
		;;
	*) fail "Ghostline for macOS supports Apple Silicon (arm64) and Intel (x86_64) only (detected $arch). See $site" ;;
	esac

	has curl || fail "curl is not installed. See $site"

	apps=${GHOSTLINE_TEST_APPS:-/Applications}
	[ -d "$apps" ] || fail "$apps does not exist."
	[ -w "$apps" ] || fail "cannot write to $apps. Run this from an administrator account, or drag Ghostline.app from the DMG into $apps."

	resolve_version

	tmp=
	mnt=
	stage_app=
	backup_app=
	tmp=$(mktemp -d "${TMPDIR:-/tmp}/ghostline.XXXXXX")
	trap 'cleanup_macos' EXIT
	trap 'exit 1' HUP INT TERM

	get SHA256SUMS
	line=$(awk -v s="$suffix" 'length($2) >= length(s) && substr($2, length($2) - length(s) + 1) == s { print; exit }' "$tmp/SHA256SUMS")
	want=${line%% *}
	name=${line##*[ *]}
	case $name in
	"" | */*) fail "version $version has no macOS release yet ($suffix). For beta builds, set GHOSTLINE_VERSION=<version> and run the line again. See $site" ;;
	esac

	say "Ghostline $version: $name"
	say "By installing you agree to ${site}disclaimer.html"
	get "$name"
	got=$(sha256_file "$tmp/$name")
	[ "$got" = "$want" ] || fail "checksum mismatch: the download is damaged, and nothing was installed. Run the line again."

	mnt=$tmp/mnt
	attach_dmg "$tmp/$name" "$mnt" || fail "could not open $name. Run the line again."
	[ -d "$mnt/Ghostline.app" ] || fail "the disk image $name does not contain Ghostline.app."

	target_app=$apps/Ghostline.app
	stage_app=$apps/.Ghostline.app.new.$$
	backup_app=$apps/.Ghostline.app.old.$$
	rm -rf "$stage_app" "$backup_app"
	ditto "$mnt/Ghostline.app" "$stage_app" </dev/null || fail "could not copy Ghostline.app into $apps. Any existing app was left untouched."
	[ -d "$stage_app" ] || fail "could not copy Ghostline.app into $apps. Any existing app was left untouched."

	was_running=0
	gui_pat="$target_app/Contents/MacOS/Ghostline(\$|[[:space:]])"
	if [ -e "$target_app" ] && has pgrep && pgrep -f "$gui_pat" >/dev/null 2>&1; then
		was_running=1
		say "Closing the running Ghostline app before updating..."
		if has pkill; then
			pkill -TERM -f "$gui_pat" >/dev/null 2>&1 || true
			i=0
			while [ "$i" -lt 3 ]; do
				pgrep -f "$gui_pat" >/dev/null 2>&1 || break
				sleep 1
				i=$((i + 1))
			done
			if pgrep -f "$gui_pat" >/dev/null 2>&1; then
				pkill -KILL -f "$gui_pat" >/dev/null 2>&1 || true
			fi
		fi
	fi

	if [ -e "$target_app" ] || [ -L "$target_app" ]; then
		mv "$target_app" "$backup_app" || fail "could not replace the existing $target_app. It was left untouched."
		if ! mv "$stage_app" "$target_app"; then
			mv "$backup_app" "$target_app" || true
			backup_app=
			fail "could not move the new Ghostline.app into place. The previous app was restored."
		fi
		stage_app=
		old_app=$backup_app
		backup_app=
		rm -rf "$old_app" || true
	else
		mv "$stage_app" "$target_app" || fail "could not move Ghostline.app into $apps."
		stage_app=
		backup_app=
	fi

	if detach_dmg "$mnt"; then
		mnt=
	fi

	if [ "$(id -u)" -eq 0 ]; then
		sudo=
		if as_root "$target_app/Contents/MacOS/ghostlined" --install-system; then
			say "Ghostline $version is installed. Open it from Applications."
		else
			say "Ghostline.app is installed in $target_app, but the background service could not be installed."
			say "Open Ghostline from Applications to install the background service from the window."
		fi
	else
		say "Ghostline.app is installed in $target_app."
		sudo=sudo
		installed_service=0
		if has sudo; then
			say "Installing the background service requires your administrator password (sudo)."
			if as_root "$target_app/Contents/MacOS/ghostlined" --install-system; then
				installed_service=1
			fi
		fi
		if [ "$installed_service" -eq 1 ]; then
			say "Ghostline $version is installed. Open it from Applications."
		else
			say "Skipped installing the background service. Ghostline.app is still installed in $target_app."
			say "Open Ghostline from Applications to install the background service from the window."
		fi
	fi

	if [ "$was_running" -eq 1 ] && [ "$(id -u)" -ne 0 ] && has open; then
		open "$target_app" >/dev/null 2>&1 || true
		say "Reopened Ghostline $version."
	fi
}

has() { command -v "$1" >/dev/null 2>&1; }
as_root() { $sudo "$@" </dev/null; }
get() { curl -fSL --proto-redir =https --retry 3 --progress-bar -o "$tmp/$1" "$releases/download/v$version/$1" || fail "could not download $1. Check the connection and run the line again."; }

resolve_version() {
	if [ -z "$version" ]; then
		url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || fail "could not reach GitHub. Check the connection and run the line again."
		case $url in
		*/tag/v?*) version=${url##*/tag/v} ;;
		*) fail "could not find the latest version. See $site" ;;
		esac
	fi
}

sha256_file() {
	if has sha256sum; then
		out=$(sha256sum "$1") || fail "could not compute SHA-256 of $1."
	elif has shasum; then
		out=$(shasum -a 256 "$1") || fail "could not compute SHA-256 of $1."
	else
		fail "neither sha256sum nor shasum is installed to verify the download."
	fi
	printf '%s\n' "${out%% *}"
}

main "$@"
