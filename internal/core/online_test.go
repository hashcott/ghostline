package core

import (
	"errors"
	"net"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"
)

type routedConn struct {
	net.Conn
	local netip.Addr
}

func (c routedConn) LocalAddr() net.Addr {
	return net.UDPAddrFromAddrPort(netip.AddrPortFrom(c.local, 50000))
}
func (routedConn) Close() error { return nil }

func TestOnline(t *testing.T) {
	for _, c := range []struct {
		name   string
		v4, v6 string // source address the route picks, "" when there is no route
		want   bool
	}{
		{"IPv4 only", "192.168.1.10", "", true},
		{"IPv6 only", "", "2001:db8::10", true},
		{"neither", "", "", false},
		{"link-local IPv4 source", "169.254.3.4", "", false},
		{"link-local IPv6 source", "", "fe80::1", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := online(func(network, address string) (net.Conn, error) {
				require.Equal(t, "udp", network)
				to, err := netip.ParseAddrPort(address)
				require.NoError(t, err, "a name would send a DNS query")
				require.True(t, to.Addr().IsGlobalUnicast() && !to.Addr().IsPrivate())
				local := c.v4
				if to.Addr().Is6() {
					local = c.v6
				}
				if local == "" {
					return nil, errors.New("no route to host")
				}
				return routedConn{local: netip.MustParseAddr(local)}, nil
			})
			require.Equal(t, c.want, got)
		})
	}
}
