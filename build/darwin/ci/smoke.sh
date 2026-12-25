#!/bin/bash
# Installs, connects (best effort: needs the internet), kills, stops,
# disconnects, updates and purges Ghostline, and checks each time that DNS is as
# before. It changes this Mac's real DNS; whatever happens, it removes Ghostline
# and puts DNS back.
# Usage: smoke.sh [ghostlined]   (default ./ghostlined; not as root)
set -euo pipefail
PATH=/usr/bin:/bin:/usr/sbin:/sbin # macOS's own tools, not Homebrew's
unset GHOSTLINE_SOCKET             # status and connect must reach the installed daemon
label=io.github.hashcott.ghostline
plist=/Library/LaunchDaemons/$label.plist
support="/Library/Application Support/Ghostline"
logs=/Library/Logs/Ghostline
run=/var/run/ghostline
step() { echo "::group::$*"; }
end() { echo "::endgroup::"; }
die() { echo "FAIL: $*" >&2; exit 1; }
refuse() { echo "REFUSED, nothing was changed: $*" >&2; exit 1; }
quote() { printf "'%s'" "$(printf %s "$1" | sed "s/'/'\\\\''/g")"; }

within() { # within <seconds> <command...>: until it succeeds
	local deadline=$((SECONDS + $1))
	shift
	until "$@"; do
		[ "$SECONDS" -lt "$deadline" ] || return 1
		sleep 0.2
	done
}

net() { # networksetup, which can report an error and exit 0
	local out rc=0
	out=$(networksetup "$@" 2>&1) || rc=$?
	case $out in *"** Error"*) rc=1 ;; esac
	[ "$rc" -eq 0 ] || { echo "networksetup $1: $out" >&2; return 1; }
	printf '%s\n' "$out"
}

list_services() { # number (* = disabled)|device|name, from "(1) Wi-Fi", "(Hardware Port: Wi-Fi, Device: en0)"
	local out
	out=$(net -listnetworkserviceorder) || return 1
	sed -nE '/^\((\*|[0-9]+)\) ./{N;s/^\((\*|[0-9]+)\) (.*)\n\(.*Device: (.*)\)$/\1|\3|\2/p;}' <<<"$out"
}

ip='^([0-9]{1,3}(\.[0-9]{1,3}){3}|[0-9A-Fa-f]*:[0-9A-Fa-f.]*:[0-9A-Fa-f:.]*(%[^ ]+)?)$'
dns_of() { # a service's servers on one line; empty when not set, which is a localised sentence
	local out line servers=
	out=$(net -getdnsservers "$1") || return 1
	[ -n "$out" ] || return 1
	while read -r line; do
		if [[ $line =~ $ip ]]; then servers="$servers $line"; fi
	done <<<"$out"
	echo "${servers# }"
}

on_loopback() { case " $1 " in *" 127."* | *" ::1 "*) ;; *) return 1 ;; esac; }

same() { # same <index>: that service's DNS is as before
	local now
	now=$(dns_of "${services[$1]}") && [ "$now" = "${before[$1]}" ]
}

changed() { # what is not as before, one line each
	local i name now
	for i in "${!services[@]}"; do
		same "$i" || echo "${services[i]}: $(dns_of "${services[i]}" || echo unreadable) (before: ${before[i]:-not set})"
	done
	# A service that appeared meanwhile must not be left on Ghostline's DNS.
	list_services | while IFS='|' read -r _ _ name; do
		if ! printf '%s\n' "${services[@]}" | grep -Fx -- "$name" >/dev/null &&
			now=$(dns_of "$name") && on_loopback "$now"; then
			echo "$name: $now (new)"
		fi
	done
}
dns_back() { [ -z "$(changed)" ]; }

gone() { # launchd does not know the label: only exit 113 says so
	local rc=0
	launchctl print "system/$label" >/dev/null 2>&1 || rc=$?
	[ "$rc" -eq 113 ]
}
daemon_pid() { launchctl print "system/$label" 2>/dev/null | sed -n 's/^[[:space:]]*pid = \([0-9][0-9]*\)$/\1/p' | head -1 || true; }
answers() { "$bin" status >/dev/null 2>&1; }
leftovers() {
	local p
	for p in "$plist" "$support" "$logs" "$run"; do
		if [ -e "$p" ] || [ -L "$p" ]; then echo "$p"; fi
	done
}

# --- Refusals: only reads, before the trap and before any sudo. ---

[ "$(uname)" = Darwin ] || refuse "this is for macOS"
[ "$(id -u)" -ne 0 ] || refuse "run it as yourself, an administrator; it calls sudo where it must"
bin=${1:-./ghostlined}
case $bin in /*) ;; *) bin=$PWD/$bin ;; esac
[ -f "$bin" ] && [ -x "$bin" ] || refuse "no program at $bin: CGO_ENABLED=0 go build -o ghostlined ./cmd/ghostlined"
[ -z "$(leftovers)" ] || refuse "Ghostline is installed, or was: $(leftovers)"
gone || refuse "launchd knows $label, or cannot tell"

services=() before=() numbers=() devices=()
list=$(list_services) || refuse "cannot list the network services"
while IFS='|' read -r number device name; do
	[ -n "$name" ] || continue
	servers=$(dns_of "$name") || refuse "cannot read the DNS of $name"
	if on_loopback "$servers"; then
		refuse "$name already points at this Mac ($servers); if an earlier run did that, see $HOME/ghostline-dns-recovery.*"
	fi
	services+=("$name") before+=("$servers") numbers+=("$number") devices+=("$device")
done <<<"$list"
[ "${#services[@]}" -gt 0 ] || refuse "networksetup lists no network services"

# The services Ghostline manages (internal/sysdns: Services, managed): enabled,
# with an ID, not a VPN. The ID is the only one with the service's name, else
# the only one on its device. The backend also leaves out, on a device, IDs
# that another service has by name, and services that share a name or a device;
# this does not. Only connect's check depends on it: every service is compared with before.
show() { scutil <<<"show Setup:/Network/Service/$1"; }
field() { sed -n "s/^  $1 : //p" <<<"$2"; } # field <key> <dictionary>
sc_names=() sc_devices=() sc_types=()
for id in $(scutil <<<'list Setup:/Network/Service/[^/]+/Interface' |
	sed -n 's|.*Setup:/Network/Service/\([^/]*\)/Interface$|\1|p'); do
	iface=$(show "$id/Interface") && dict=$(show "$id") || refuse "scutil cannot show the service $id"
	sc_names+=("$(field UserDefinedName "$dict")")
	sc_devices+=("$(field DeviceName "$iface")")
	sc_types+=("$(field Type "$iface")/$(field SubType "$iface")")
done
[ "${#sc_names[@]}" -gt 0 ] || refuse "scutil lists no network services"

managed() { # managed <index>
	local i hit= n=0
	[ "${numbers[$1]}" != "*" ] || return 1
	for i in "${!sc_names[@]}"; do
		if [ "${sc_names[i]}" = "${services[$1]}" ]; then hit=$i n=$((n + 1)); fi
	done
	if [ "$n" -eq 0 ] && [ -n "${devices[$1]}" ]; then
		for i in "${!sc_devices[@]}"; do
			if [ "${sc_devices[i]}" = "${devices[$1]}" ]; then hit=$i n=$((n + 1)); fi
		done
	fi
	[ "$n" -eq 1 ] || return 1
	case ${sc_types[hit]} in VPN/* | IPSec/* | PPP/L2TP | PPP/PPTP) return 1 ;; esac
}
ours=()
for i in "${!services[@]}"; do
	if managed "$i"; then ours+=("$i"); fi
done
[ "${#ours[@]}" -gt 0 ] || refuse "no network service that Ghostline manages"

# --- The way back, before anything changes. ---

recovery=$(mktemp "$HOME/ghostline-dns-recovery.XXXXXX") || refuse "cannot write to $HOME"
{
	echo "# This Mac's DNS before Ghostline's smoke test of $(date). To put it back:"
	echo "#   bash $(quote "$recovery")"
	echo "# If Ghostline is still installed, remove it first:"
	echo "#   sudo $(quote "$bin") --uninstall-system --purge"
	for i in "${!services[@]}"; do
		echo "sudo /usr/sbin/networksetup -setdnsservers $(quote "${services[i]}") ${before[i]:-Empty}"
	done
} >"$recovery" || refuse "cannot write $recovery"

tell() { # finish's messages; if their reader is gone (Ctrl-C ends a "| tee" too), to the terminal
	echo "$*" 2>/dev/null && return
	{ exec >/dev/tty; } 2>/dev/null || exec >/dev/null
	exec 2>&1
	# This also empties bash 3.2's buffer: what could not be written would
	# otherwise turn up in the next $(...), and pass for a DNS server.
	echo "$*"
}

still_installed() {
	tell "GHOSTLINE IS STILL INSTALLED and can still change DNS. Run these, in this order:"
	tell "  sudo $(quote "$bin") --uninstall-system --purge"
	tell "  bash $(quote "$recovery")"
}

exited() { ! kill -0 "$1" 2>/dev/null; }
disconnect() { # for 15 s at most: the daemon may be what is stuck. Prints why it failed
	local pid
	"$bin" disconnect 2>&1 &
	pid=$!
	if within 15 exited "$pid"; then
		wait "$pid"
	else
		{ kill -9 "$pid"; wait "$pid"; } 2>/dev/null # bash's "Killed" too
		echo "no answer in 15 s"
		return 1
	fi
}

installed=0 verdict=
finish() { # finish <exit code>: Ghostline removed, DNS as before; on every way out
	# Ignored here and, by inheritance, in what this runs: a second Ctrl-C must
	# not cut off the uninstall, nor a closed pipe this function.
	trap '' INT TERM HUP PIPE QUIT TTOU
	trap - EXIT
	set +e
	exec >&2
	local rc=$1 i out stuck=0 tty=
	# A Go program dies of SIGQUIT even if it inherits it ignored, so Ctrl-\ is
	# taken off the keyboard until the end.
	{ tty=$(stty -g </dev/tty) && stty quit undef </dev/tty; } 2>/dev/null
	tell "cleaning up"
	if [ "$installed" = 1 ]; then
		# Captured, so that it never writes to a closed pipe itself.
		if ! out=$(sudo "$bin" --uninstall-system --purge 2>&1); then
			tell "FAIL: could not remove Ghostline: $out"
			stuck=1
			[ "$rc" -ne 0 ] || rc=1
			still_installed # at once, and again at the end
			# A Connect outlives its client; this stops it, and needs no sudo.
			out=$(disconnect) || tell "disconnect: $out"
		fi
	fi
	out=$(changed)
	if [ -n "$out" ]; then
		tell "FAIL: DNS is not as before; putting it back: $out"
		[ "$rc" -ne 0 ] || rc=1
		for _ in 1 2 3; do
			for i in "${!services[@]}"; do
				# before unquoted: one argument per server.
				same "$i" || out=$(sudo networksetup -setdnsservers "${services[i]}" ${before[i]:-Empty} 2>&1) || tell "$out"
			done
			dns_back && break
			sleep 1
		done
		out=$(changed)
	fi
	if [ -n "$out" ]; then
		tell "FAIL: DNS IS STILL NOT AS BEFORE: $out"
	else
		tell "DNS is as before"
	fi
	if [ "$stuck" = 1 ]; then
		still_installed
	elif [ -n "$out" ]; then
		tell "put it back with: bash $(quote "$recovery")"
	else
		rm -f "$recovery"
	fi
	[ "$rc" -eq 0 ] || verdict="NOT PASSED (exit $rc): see above"
	tell "$verdict"
	[ -z "$tty" ] || { stty "$tty" </dev/tty; } 2>/dev/null
	exit "$rc"
}
trap 'finish $?' EXIT
trap 'finish 129' HUP
trap 'finish 130' INT
trap 'finish 131' QUIT
trap 'finish 141' PIPE
trap 'finish 143' TERM

echo "This installs Ghostline as a system service, points the DNS of these services at it,"
echo "kills, stops, disconnects, updates and removes it, and puts DNS back:"
for i in "${ours[@]}"; do echo "  ${services[i]} (now: ${before[i]:-not set})"; done
echo "Until it ends, keep this window open and leave Wi-Fi, VPNs and the network location alone."
echo "If DNS is broken afterwards: bash $(quote "$recovery")"
sudo -v || die "sudo is needed"

online=1
connect() { # best effort: the network, or a VPN that holds DNS, decides; then every managed service is on 127.0.0.1
	[ "$online" = 1 ] || return 1
	local out i now
	if out=$("$bin" connect 2>&1); then
		echo "connected"
		"$bin" status || die "no status after connect"
		for i in "${ours[@]}"; do
			now=$(dns_of "${services[i]}") || die "cannot read the DNS of ${services[i]}"
			case $now in 127.0.0.1 | "127.0.0.1 ::1") ;; *) die "connected, but ${services[i]} has ${now:-no DNS}, not 127.0.0.1" ;; esac
		done
		return 0
	fi
	online=0
	echo "::warning::connect failed: $out"
	within 10 dns_back || die "the failed connect left DNS changed: $(changed)"
	return 1
}

recovered() { # a new daemon runs, answers, and DNS is as before
	local now
	now=$(daemon_pid)
	[ -n "$now" ] && [ "$now" != "$pid" ] && answers && dns_back
}

start() { gone || return 0; sudo launchctl bootstrap system "$plist"; }

step "1. install"
installed=1
sudo "$bin" --install-system || die "--install-system failed"
within 10 test -S "$run/ctl.sock" || die "no $run/ctl.sock after 10 s"
within 5 answers || die "the daemon does not answer: $("$bin" status 2>&1)"
status=$("$bin" status)
echo "$status"
# The whole output: a warning or a reason would be a line of its own.
[ "$status" = "status: disconnected" ] || die "not disconnected, or with a warning, after the install"
end

unproven= idle=
step "2. connect"
if connect; then
	end
	step "3. DNS goes through Ghostline"
	# connect has checked that every managed service has 127.0.0.1, and has just
	# flushed the cache, so this answer is not from it.
	dscacheutil -q host -a name example.com | grep 'address: ' || die "example.com has no address through Ghostline"
	end
	step "4. kill -9"
	pid=$(daemon_pid)
	[ -n "$pid" ] || die "launchd shows no PID for $label"
	killed=$SECONDS
	sudo kill -9 "$pid" || die "could not kill the daemon ($pid)"
	within 20 recovered || die "20 s after kill -9 of $pid: daemon '$(daemon_pid)', $("$bin" status 2>&1), DNS not as before: '$(changed)'"
	echo "a new daemon ($(daemon_pid), was $pid) restored DNS; recovery took $((SECONDS - killed)) s"
	end
	step "5. stop"
	if connect; then
		sudo launchctl bootout "system/$label" || echo "bootout returned $?; waiting for the daemon to be gone"
		within 30 gone || die "$label is still loaded 30 s after bootout"
		dns_back || die "the stopped daemon left DNS changed: $(changed)"
		echo "DNS is as before"
		within 10 start || die "could not start $label again"
		within 10 answers || die "the daemon does not answer after the restart"
	else
		unproven="steps 5 and 6"
	fi
else
	unproven="steps 3-6"
fi
end

step "6. disconnect"
if connect; then
	out=$("$bin" disconnect 2>&1) || die "disconnect failed: $out"
	dns_back || die "the disconnect left DNS changed: $(changed)"
	status=$("$bin" status) || die "no status after the disconnect"
	echo "$status"
	# The first line only: a warning about something else may follow.
	[ "${status%%$'\n'*}" = "status: disconnected" ] || die "not disconnected after the disconnect"
	echo "DNS is as before"
else
	unproven=${unproven:-step 6}
fi
end

# Connected again before 7 and 8: otherwise there is no DNS to bring back.
step "7. update"
connect || idle=1
sudo "$bin" --install-system || die "--install-system over an installed Ghostline failed"
within 10 answers || die "the daemon does not answer after the update"
dns_back || die "the update left DNS changed: $(changed)"
"$bin" status
end

step "8. uninstall --purge"
connect || idle=1
sudo "$bin" --uninstall-system --purge || die "--uninstall-system --purge failed"
dns_back || die "the uninstall left DNS changed: $(changed)"
[ -z "$(leftovers)" ] || die "left behind: $(leftovers)"
gone || die "launchd still knows $label"
installed=0
end

if [ -n "$unproven" ]; then
	verdict="PASSED IN PART: $unproven NOT PROVEN, because connect failed (see the warning)."
else
	verdict="PASSED: steps 3-6 proven, DNS came back after kill -9, after a stop and after a disconnect."
fi
if [ -n "$idle" ]; then
	verdict="$verdict The update or the uninstall was checked only while disconnected."
else
	verdict="$verdict It also came back after an update and an uninstall while connected."
fi
