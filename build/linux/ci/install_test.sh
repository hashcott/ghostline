#!/bin/bash
# Tests site/install.sh the way people run it (piped into sh), with stub
# uname, id, getconf, sudo, apt-get, dnf and pacman that log their calls, and a
# release served from a folder. Run: [SH=/bin/dash] bash build/linux/ci/install_test.sh
set -u
script=$(cd "$(dirname "$0")/../../.." && pwd)/site/install.sh
shell=$(command -v "${SH:-sh}")
curl=$(command -v curl)
fail=0

stub() { # stub <name> <body>
	printf '#!/bin/sh\n%s\n' "$2" > "$tmp/bin/$1"
	chmod +x "$tmp/bin/$1"
}

setup() { # setup [package manager…]
	tmp=$(mktemp -d)
	mkdir -p "$tmp/bin" "$tmp/tmp" "$tmp/root/etc" "$tmp/root/run/systemd/system"
	echo 'ID=test' > "$tmp/root/etc/os-release"
	: > "$tmp/log"
	for c in sh cat sed grep awk tr cut head tail basename dirname mktemp mkdir rm chmod tar gzip curl; do
		ln -s "$(command -v "$c")" "$tmp/bin/$c"
	done
	if command -v sha256sum > /dev/null; then ln -s "$(command -v sha256sum)" "$tmp/bin/sha256sum"; else stub sha256sum 'exec /usr/bin/shasum -a 256 "$@"'; fi
	stub uname 'case "$1" in -s) echo "${FAKE_OS:-Linux}" ;; -m) echo "${FAKE_ARCH:-x86_64}" ;; esac'
	stub id 'echo "${FAKE_UID:-1000}"'
	stub getconf 'echo "glibc ${FAKE_GLIBC:-2.39}"'
	stub sudo '[ -z "${FAKE_NO_SUDO:-}" ] || exit 1; exec "$@"'
	stub true 'exit 0'
	for c in "$@"; do
		# Anything left on stdin is the rest of the piped script.
		stub "$c" "[ -z \"\$(cat)\" ] || echo 'read the script from stdin' >> '$tmp/log'
[ \"\$1\" != -T ] || exit \${FAKE_DEPS:-127} # pacman: are these installed?
line=$c; for a; do line=\"\$line \${a##*/}\"; done; echo \"\$line\" >> '$tmp/log'
exit \${FAKE_PM_EXIT:-0}"
	done

	rel=$tmp/rel/download/v9.9.9
	mkdir -p "$rel" "$tmp/pkg/ghostline-9.9.9-linux-amd64"
	echo deb > "$rel/ghostline_9.9.9_amd64.deb"
	echo rpm > "$rel/ghostline-9.9.9-1.x86_64.rpm"
	printf 'echo install.sh >> "%s/log"\n' "$tmp" > "$tmp/pkg/ghostline-9.9.9-linux-amd64/install.sh"
	tar -C "$tmp/pkg" -czf "$rel/ghostline-9.9.9-linux-amd64.tar.gz" ghostline-9.9.9-linux-amd64
	(cd "$rel" && PATH="$tmp/bin:$PATH" sha256sum ghostline* > ../SUMS && mv ../SUMS SHA256SUMS)
}

piped() { # piped [NAME=value…]: runs stdin as the script, sees only the stubs
	(
		export TMPDIR="$tmp/tmp" GHOSTLINE_TEST_ROOT="$tmp/root" GHOSTLINE_RELEASES_URL="file://$tmp/rel" GHOSTLINE_VERSION=9.9.9
		for v in "$@"; do export "${v?}"; done
		PATH="${FAKE_PATH:-$tmp/bin}" "$shell"
	) > "$tmp/out" 2>&1
}

run() { # run [NAME=value…]: long enough that the shell has not read it all
	{ cat "$script"; awk 'BEGIN { for (i = 0; i < 9000; i++) print "# end of the script" }'; } | piped "$@"
	code=$?
}

expect() { # expect <name> <log> <exit code> [text in the output]
	got=$(cat "$tmp/log")
	why=
	[ "$got" = "$2" ] || why="log: want $(echo "$2" | tr '\n' '|') got $(echo "$got" | tr '\n' '|')"
	[ "$code" = "$3" ] || why="$why exit: want $3 got $code"
	grep -qF -- "${4:-}" "$tmp/out" || [ -z "${4:-}" ] || why="$why output lacks: $4"
	[ -z "$(ls -A "$tmp/tmp")" ] || why="$why temporary files left"
	if [ -n "$why" ]; then
		echo "FAIL $1: $why"; sed 's/^/     | /' "$tmp/out" | head -5; fail=1
	else
		echo "ok   $1"
	fi
	rm -rf "$tmp"
}

selfinstall() { mkdir -p "$tmp/root/usr/local/lib/ghostline"; : > "$tmp/root/usr/local/lib/ghostline/ghostlined"; }
packaged() { mkdir -p "$tmp/root/usr/lib/systemd/system"; : > "$tmp/root/usr/lib/systemd/system/ghostline.service"; }

deb='apt-get install -y -o DPkg::Lock::Timeout=300 ghostline_9.9.9_amd64.deb'
gtk='pacman -S --needed --noconfirm gtk4 webkitgtk-6.0'

setup apt-get; run; expect "ubuntu" "$deb" 0 "Ghostline 9.9.9 is installed"
setup apt-get; rm "$tmp/bin/sudo"; run FAKE_UID=0; expect "root" "$deb" 0
setup dnf; run; expect "fedora" "dnf install -y ghostline-9.9.9-1.x86_64.rpm" 0
setup pacman; run; expect "arch" "$gtk"$'\n'"install.sh" 0
setup apt-get; selfinstall; run; expect "tar.gz stays tar.gz" "install.sh" 0
setup apt-get; selfinstall; packaged; run; expect "package beside an old tar.gz" "$deb" 0
# Asking for packages that are there could upgrade them alone, or miss the mirror.
setup pacman; run FAKE_DEPS=0; expect "arch with GTK" "install.sh" 0
setup pacman; packaged; run; expect "arch package" "" 1 "PKGBUILD"
setup apt-get; rm "$tmp/bin/curl"
stub curl "case \"\$*\" in *'%{url_effective}'*) echo https://x/releases/tag/v9.9.9 ;; *) exec '$curl' \"\$@\" ;; esac"
run GHOSTLINE_VERSION=; expect "latest" "$deb" 0
setup apt-get; rm "$tmp/bin/curl"; stub curl 'echo https://x/releases'
run GHOSTLINE_VERSION=; expect "no latest release" "" 1 "could not find the latest version"

setup apt-get; echo x >> "$rel/ghostline_9.9.9_amd64.deb"; run; expect "bad hash" "" 1 "checksum mismatch"
setup apt-get; rm "$rel/ghostline_9.9.9_amd64.deb"; run; expect "download fails" "" 1 "could not download"
setup apt-get; : > "$rel/SHA256SUMS"; run; expect "file not listed" "" 1 "SHA256SUMS"
# The connection drops halfway, or just before the last line.
setup apt-get; head -c $(($(wc -c < "$script") / 2)) "$script" | piped; code=any; expect "cut halfway" "" any
setup apt-get; sed '$d' "$script" | piped; code=any; expect "cut before the last line" "" any
setup apt-get; rm "$tmp/bin/sudo"; run; expect "no sudo" "" 1 "as root"
setup apt-get; run FAKE_NO_SUDO=1; expect "sudo refuses" "" 1 "sudo did not work"
# Ubuntu 22.04 and Debian 12: the package installs, but the window needs GTK 4.14.
setup apt-get; run FAKE_GLIBC=2.35; expect "ubuntu 22.04" "" 1 "Ubuntu 24.04"
setup apt-get; run FAKE_GLIBC=2.36; expect "debian 12" "" 1 "Debian 13"
setup apt-get; run FAKE_GLIBC=2.41; expect "debian 13" "$deb" 0
# Started with wget, for example.
setup apt-get; rm "$tmp/bin/curl"; run; expect "no curl" "" 1 "curl is not installed"
# The curl snap cannot write to /tmp.
setup apt-get; mkdir -p "$tmp/root/snap/bin"; mv "$tmp/bin/curl" "$tmp/root/snap/bin/"
run FAKE_PATH="$tmp/root/snap/bin:$tmp/bin"; expect "curl snap" "" 1 "sudo apt install curl"
setup apt-get; run FAKE_PM_EXIT=1; expect "apt fails" "$deb"$'\napt-get update\n'"$deb" 1 "The reason is above"
setup dnf; run FAKE_PM_EXIT=1; expect "dnf fails" "dnf install -y ghostline-9.9.9-1.x86_64.rpm" 1 "Fedora 41"
setup pacman; run FAKE_PM_EXIT=1; expect "pacman fails" "$gtk" 1 "pacman -Syu"

setup pacman; echo 'ID=steamos' > "$tmp/root/etc/os-release"; run; expect "steamos" "" 1 "SteamOS"
setup dnf; : > "$tmp/root/run/ostree-booted"; run; expect "ostree" "" 1 "image-based"
setup apt-get; rm -r "$tmp/root/run/systemd"; run; expect "no systemd" "" 1 "needs systemd"
setup; stub sw_vers 'echo "${FAKE_MACOS:-13.6}"'; stub sysctl 'echo "${FAKE_HW_ARM64:-0}"'
run FAKE_OS=Darwin FAKE_ARCH=x86_64; expect "mac ventura too old" "" 1 "macOS 14"
setup apt-get; run FAKE_OS=FreeBSD; expect "freebsd" "" 1 "Linux and macOS only"
setup apt-get; run FAKE_ARCH=aarch64; expect "arm" "" 1 "x86_64 only"
setup; run; expect "no package manager" "" 1 "AppImage"
exit $fail
