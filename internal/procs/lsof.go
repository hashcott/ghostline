package procs

import (
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// parseLsof reads `lsof -F pcPn` output: a "p" line starts a process, "c"
// names it, "P" is a socket's protocol and "n" its address. As on Linux, a
// process is listed once per protocol, and sockets on another loopback
// address are left out. So are connected sockets ("a->b"): lsof also lists
// the clients of the port.
func parseLsof(out string) []PortOwner {
	var owners []PortOwner
	var o PortOwner
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		v := line[1:]
		switch line[0] {
		case 'p':
			pid, _ := strconv.ParseUint(v, 10, 32)
			o = PortOwner{PID: uint32(pid)}
		case 'c':
			o.Name = v
		case 'P':
			o.Proto = strings.ToLower(v)
		case 'n':
			if strings.Contains(v, "->") {
				continue
			}
			host, _, err := net.SplitHostPort(v)
			if err != nil {
				continue
			}
			// "*" does not parse and is kept.
			if a, err := netip.ParseAddr(host); err == nil && otherLoopback(a) {
				continue
			}
			if !slices.Contains(owners, o) {
				owners = append(owners, o)
			}
		}
	}
	return owners
}
