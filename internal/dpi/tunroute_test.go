package dpi

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

type fakeTunOS struct {
	mu sync.Mutex

	defaultRoute    RouteInfo
	defaultRouteErr error
	localAddrs      []netip.Prefix
	localAddrsErr   error

	configureErr error
	addErr       error
	deleteErr    error
	flushErr     error

	onAddRoute    func(netip.Addr, string)
	onDeleteRoute func(netip.Addr)

	configuredUTUN  string
	configuredLocal netip.Addr
	configuredPeer  netip.Addr
	configureCalls  int
	addedRoutes     []netip.Addr
	addedUTUNs      []string
	deletedRoutes   []netip.Addr
	flushCalls      int
}

func (f *fakeTunOS) DefaultRoute() (RouteInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.defaultRoute, f.defaultRouteErr
}

func (f *fakeTunOS) ConfigureUTUN(name string, local, peer netip.Addr) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.configureCalls++
	f.configuredUTUN = name
	f.configuredLocal = local
	f.configuredPeer = peer
	return f.configureErr
}

func (f *fakeTunOS) AddRoute(ip netip.Addr, utun string) error {
	f.mu.Lock()
	hook := f.onAddRoute
	f.mu.Unlock()
	if hook != nil {
		hook(ip, utun)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.addedRoutes = append(f.addedRoutes, ip)
	f.addedUTUNs = append(f.addedUTUNs, utun)
	return f.addErr
}

func (f *fakeTunOS) DeleteRoute(ip netip.Addr) error {
	f.mu.Lock()
	hook := f.onDeleteRoute
	f.mu.Unlock()
	if hook != nil {
		hook(ip)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedRoutes = append(f.deletedRoutes, ip)
	return f.deleteErr
}

func (f *fakeTunOS) FlushDNS() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flushCalls++
	return f.flushErr
}

func (f *fakeTunOS) LocalAddrs() ([]netip.Prefix, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]netip.Prefix(nil), f.localAddrs...), f.localAddrsErr
}

func newActiveTestRouter(t *testing.T, osOps *fakeTunOS, blacklist string, upstreams func() []netip.Addr) *TunRouter {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, blacklistName), []byte(blacklist), 0o644))
	r := NewTunRouter(osOps, upstreams)
	require.NoError(t, r.Prepare(dir))
	r.SetUTUN("utun11")
	require.True(t, r.Ready(1234))
	return r
}

func makeAResp(qname string, ips ...string) *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(qname), dns.TypeA)
	m.Response = true
	m.Rcode = dns.RcodeSuccess
	for _, ip := range ips {
		m.Answer = append(m.Answer, &dns.A{
			Hdr: dns.RR_Header{Name: dns.Fqdn(qname), Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.ParseIP(ip),
		})
	}
	return m
}

func makeAAAAResp(qname string, ips ...string) *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion(dns.Fqdn(qname), dns.TypeAAAA)
	m.Response = true
	m.Rcode = dns.RcodeSuccess
	for _, ip := range ips {
		m.Answer = append(m.Answer, &dns.AAAA{
			Hdr:  dns.RR_Header{Name: dns.Fqdn(qname), Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
			AAAA: net.ParseIP(ip),
		})
	}
	return m
}

func TestTunRouter_DomainMatching(t *testing.T) {
	domains := parseBlacklist(`
# comment line
   # indented comment

  SteamPowered.com.
discord.com
`)
	require.True(t, matchDomain(normalizeDomain("steampowered.com"), domains))
	require.True(t, matchDomain(normalizeDomain("steampowered.com."), domains))
	require.True(t, matchDomain(normalizeDomain("store.steampowered.com"), domains))
	require.True(t, matchDomain(normalizeDomain("A.B.STEAMpowered.COM."), domains))
	require.True(t, matchDomain(normalizeDomain("cdn.discord.com."), domains))

	require.False(t, matchDomain(normalizeDomain("notsteampowered.com"), domains))
	require.False(t, matchDomain(normalizeDomain("steampowered.com.evil.org"), domains))
	require.False(t, matchDomain(normalizeDomain("example.com"), domains))
	require.False(t, matchDomain(normalizeDomain(""), domains))
}

func TestTunRouter_PrepareRejectsVPNDefaultRoute(t *testing.T) {
	for _, iface := range []string{"utun3", "ppp0", "ipsec0"} {
		t.Run("vpn_"+iface, func(t *testing.T) {
			osOps := &fakeTunOS{
				defaultRoute: RouteInfo{Interface: iface, IsVPN: true},
			}
			r := NewTunRouter(osOps, nil)
			err := r.Prepare(t.TempDir())
			require.ErrorIs(t, err, ErrVPNActive)
		})
	}

	t.Run("physical_en0_with_split_tunnel_utun", func(t *testing.T) {
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{
				Interface: "en0",
				Gateway:   netip.MustParseAddr("192.168.1.1"),
				IsVPN:     false,
			},
			localAddrs: []netip.Prefix{
				netip.MustParsePrefix("192.168.1.50/24"),
				netip.MustParsePrefix("100.100.10.2/32"), // Tailscale utun10 split-tunnel
			},
		}
		dir := t.TempDir()
		exePath := filepath.Join(dir, "spoofdpi")
		require.NoError(t, os.WriteFile(exePath, []byte("bin"), 0o644))
		r := NewTunRouter(osOps, nil)
		require.NoError(t, r.Prepare(dir))

		fi, err := os.Stat(exePath)
		require.NoError(t, err)
		if runtime.GOOS != "windows" {
			require.Equal(t, os.FileMode(0o755), fi.Mode().Perm())
		}
	})

	t.Run("parse_darwin_route_output", func(t *testing.T) {
		en0Out := "   route to: default\ndestination: default\n       mask: default\n    gateway: 192.168.1.1\n  interface: en0\n"
		rt, err := parseDarwinDefaultRoute(en0Out)
		require.NoError(t, err)
		require.Equal(t, "en0", rt.Interface)
		require.Equal(t, netip.MustParseAddr("192.168.1.1"), rt.Gateway)
		require.False(t, rt.IsVPN)

		vpnOut := "   route to: default\ndestination: default\n    gateway: link#15\n  interface: utun3\n"
		rt, err = parseDarwinDefaultRoute(vpnOut)
		require.NoError(t, err)
		require.Equal(t, "utun3", rt.Interface)
		require.False(t, rt.Gateway.IsValid())
		require.True(t, rt.IsVPN)

		pppOut := "  interface: ppp0\n"
		rt, err = parseDarwinDefaultRoute(pppOut)
		require.NoError(t, err)
		require.True(t, rt.IsVPN)
	})
}

func TestTunRouter_ReadyConfiguresUTUNAndFlushesDNS(t *testing.T) {
	t.Run("picks_unused_pair_and_flushes", func(t *testing.T) {
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
			localAddrs: []netip.Prefix{
				netip.MustParsePrefix("192.168.1.50/24"),
				netip.MustParsePrefix("198.18.0.1/24"), // collides with 198.18.0.0/30
			},
		}
		r := NewTunRouter(osOps, nil)
		require.NoError(t, r.Prepare(t.TempDir()))

		require.False(t, r.Ready(100), "not ready before SetUTUN")
		require.NoError(t, r.ReadyErr())

		r.SetUTUN("utun11")
		require.True(t, r.Ready(100))
		require.NoError(t, r.ReadyErr())
		require.Equal(t, 1, osOps.configureCalls)
		require.Equal(t, "utun11", osOps.configuredUTUN)
		require.Equal(t, netip.MustParseAddr("198.18.1.1"), osOps.configuredLocal)
		require.Equal(t, netip.MustParseAddr("198.18.1.2"), osOps.configuredPeer)
		require.Equal(t, 1, osOps.flushCalls)
		require.Equal(t, InterceptorStatus{TUN: "utun11", Routes: 0}, r.Status())

		// Subsequent Ready calls are idempotent.
		require.True(t, r.Ready(100))
		require.Equal(t, 1, osOps.configureCalls)
	})

	t.Run("configure_failure_records_ErrRouteFailed", func(t *testing.T) {
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
			configureErr: errors.New("ifconfig failed"),
		}
		r := NewTunRouter(osOps, nil)
		require.NoError(t, r.Prepare(t.TempDir()))
		r.SetUTUN("utun11")
		require.False(t, r.Ready(100))
		require.ErrorIs(t, r.ReadyErr(), ErrRouteFailed)
		require.Equal(t, 0, osOps.flushCalls)
		require.Equal(t, InterceptorStatus{}, r.Status())
	})
}

func TestTunRouter_HandleDNS_A_AAAA_HTTPS(t *testing.T) {
	osOps := &fakeTunOS{
		defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
	}
	r := NewTunRouter(osOps, nil)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, blacklistName), []byte("steampowered.com\n"), 0o644))
	require.NoError(t, r.Prepare(dir))

	// Inactive router does not touch msg or add routes.
	inactiveAAAA := makeAAAAResp("store.steampowered.com", "2606:4700::1")
	r.HandleDNS("store.steampowered.com.", inactiveAAAA)
	require.Len(t, inactiveAAAA.Answer, 1)
	require.Empty(t, osOps.addedRoutes)

	inactiveA := makeAResp("store.steampowered.com", "23.45.67.89")
	r.HandleDNS("store.steampowered.com.", inactiveA)
	require.Empty(t, osOps.addedRoutes)

	// Activate router.
	r.SetUTUN("utun11")
	require.True(t, r.Ready(42))

	// Unmatched domain is ignored.
	unmatched := makeAResp("example.com", "93.184.216.34")
	r.HandleDNS("example.com.", unmatched)
	require.Empty(t, osOps.addedRoutes)

	// Matched A response adds host routes for each allowed IPv4.
	aMsg := makeAResp("store.steampowered.com", "23.45.67.89", "23.45.67.90")
	r.HandleDNS("store.steampowered.com.", aMsg)
	require.Equal(t, []netip.Addr{
		netip.MustParseAddr("23.45.67.89"),
		netip.MustParseAddr("23.45.67.90"),
	}, osOps.addedRoutes)
	require.Equal(t, []string{"utun11", "utun11"}, osOps.addedUTUNs)
	require.Len(t, aMsg.Answer, 2)
	require.Equal(t, 2, r.Status().Routes)

	// Matched AAAA query clears msg.Answer (empty NOERROR, preserving header/rcode).
	aaaaMsg := makeAAAAResp("store.steampowered.com", "2606:4700::1")
	aaaaMsg.Id = 0x1234
	aaaaMsg.RecursionAvailable = true
	r.HandleDNS("store.steampowered.com.", aaaaMsg)
	require.Empty(t, aaaaMsg.Answer)
	require.Equal(t, dns.RcodeSuccess, aaaaMsg.Rcode)
	require.Equal(t, uint16(0x1234), aaaaMsg.Id)
	require.True(t, aaaaMsg.RecursionAvailable)
	require.Len(t, aaaaMsg.Question, 1)

	// Matched HTTPS response strips SVCBIPv6Hint, keeps other SvcParams, adds IPv4 hints.
	httpsMsg := new(dns.Msg)
	httpsMsg.SetQuestion("store.steampowered.com.", dns.TypeHTTPS)
	httpsMsg.Response = true
	httpsRR := &dns.HTTPS{
		SVCB: dns.SVCB{
			Hdr:      dns.RR_Header{Name: "store.steampowered.com.", Rrtype: dns.TypeHTTPS, Class: dns.ClassINET, Ttl: 60},
			Priority: 1,
			Target:   ".",
			Value: []dns.SVCBKeyValue{
				&dns.SVCBAlpn{Alpn: []string{"h2", "h3"}},
				&dns.SVCBIPv4Hint{Hint: []net.IP{net.ParseIP("104.16.1.1"), net.ParseIP("104.16.1.2")}},
				&dns.SVCBIPv6Hint{Hint: []net.IP{net.ParseIP("2606:4700::1")}},
				&dns.SVCBPort{Port: 443},
			},
		},
	}
	httpsMsg.Answer = []dns.RR{httpsRR}
	osOps.addedRoutes = nil
	r.HandleDNS("store.steampowered.com.", httpsMsg)
	require.Equal(t, []netip.Addr{
		netip.MustParseAddr("104.16.1.1"),
		netip.MustParseAddr("104.16.1.2"),
	}, osOps.addedRoutes)
	require.Len(t, httpsRR.Value, 3)
	for _, kv := range httpsRR.Value {
		_, isV6 := kv.(*dns.SVCBIPv6Hint)
		require.False(t, isV6, "SVCBIPv6Hint must be stripped")
	}

	// Matched SVCB response also strips SVCBIPv6Hint and routes SVCBIPv4Hint.
	svcbMsg := new(dns.Msg)
	svcbMsg.SetQuestion("store.steampowered.com.", dns.TypeSVCB)
	svcbMsg.Response = true
	svcbRR := &dns.SVCB{
		Hdr:      dns.RR_Header{Name: "store.steampowered.com.", Rrtype: dns.TypeSVCB, Class: dns.ClassINET, Ttl: 60},
		Priority: 1,
		Target:   ".",
		Value: []dns.SVCBKeyValue{
			&dns.SVCBAlpn{Alpn: []string{"h2"}},
			&dns.SVCBIPv4Hint{Hint: []net.IP{net.ParseIP("104.16.2.1")}},
			&dns.SVCBIPv6Hint{Hint: []net.IP{net.ParseIP("2606:4700::2")}},
		},
	}
	svcbMsg.Answer = []dns.RR{svcbRR}
	osOps.addedRoutes = nil
	r.HandleDNS("store.steampowered.com.", svcbMsg)
	require.Equal(t, []netip.Addr{netip.MustParseAddr("104.16.2.1")}, osOps.addedRoutes)
	require.Len(t, svcbRR.Value, 2)

	// Route add error is swallowed/logged and never panics or drops the DNS answer.
	osOps.addErr = errors.New("route failed")
	errMsg := makeAResp("store.steampowered.com", "104.16.9.9")
	require.NotPanics(t, func() {
		r.HandleDNS("store.steampowered.com.", errMsg)
	})
	require.Len(t, errMsg.Answer, 1, "DNS answer must be preserved even when AddRoute fails")
}

func TestTunRouter_ForbidsUnsafeIPs(t *testing.T) {
	osOps := &fakeTunOS{
		defaultRoute: RouteInfo{
			Interface: "en0",
			Gateway:   netip.MustParseAddr("203.0.113.1"), // public gateway IP
		},
		localAddrs: []netip.Prefix{
			netip.MustParsePrefix("198.51.100.10/24"), // public local host interface IP
		},
	}
	upstreams := func() []netip.Addr {
		return []netip.Addr{
			netip.MustParseAddr("1.1.1.1"),
			netip.MustParseAddr("9.9.9.9"),
		}
	}
	r := newActiveTestRouter(t, osOps, "example.com\n", upstreams)

	forbidden := []string{
		"127.0.0.1",       // loopback
		"10.0.0.1",        // RFC1918
		"172.16.5.4",      // RFC1918
		"192.168.1.50",    // RFC1918
		"100.64.1.2",      // CGNAT
		"169.254.10.20",   // link-local
		"224.0.0.1",       // multicast
		"0.0.0.0",         // unspecified
		"255.255.255.255", // broadcast
		"203.0.113.1",     // default gateway IP
		"198.51.100.10",   // local host interface IP
		"1.1.1.1",         // active upstream DNS IP
		"9.9.9.9",         // active upstream DNS IP
	}
	for _, ip := range forbidden {
		osOps.addedRoutes = nil
		r.HandleDNS("example.com.", makeAResp("example.com", ip))
		require.Empty(t, osOps.addedRoutes, "expected %s to be forbidden", ip)
	}

	// Normal public IPv4 must be allowed.
	osOps.addedRoutes = nil
	r.HandleDNS("example.com.", makeAResp("example.com", "104.16.10.20"))
	require.Equal(t, []netip.Addr{netip.MustParseAddr("104.16.10.20")}, osOps.addedRoutes)
}

func TestTunRouter_SharedIPRefcount(t *testing.T) {
	osOps := &fakeTunOS{
		defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
	}
	r := newActiveTestRouter(t, osOps, "a.com\nb.com\n", nil)

	// Both a.com and b.com resolve to 1.2.3.4.
	r.HandleDNS("a.com.", makeAResp("a.com", "1.2.3.4"))
	r.HandleDNS("b.com.", makeAResp("b.com", "1.2.3.4"))
	require.Equal(t, []netip.Addr{netip.MustParseAddr("1.2.3.4")}, osOps.addedRoutes, "duplicate AddRoute avoided")
	require.Equal(t, 1, r.Status().Routes)

	blPath := filepath.Join(t.TempDir(), "blacklist.txt")

	// Remove a.com -> b.com still references 1.2.3.4, so route stays.
	osOps.flushCalls = 0
	require.NoError(t, os.WriteFile(blPath, []byte("b.com\n"), 0o644))
	require.NoError(t, r.RefreshBlacklist(blPath))
	require.Empty(t, osOps.deletedRoutes)
	require.Equal(t, 1, r.Status().Routes)
	require.Equal(t, 0, osOps.flushCalls, "removing only does not require DNS flush")

	// Remove b.com and add c.com -> 1.2.3.4 has no remaining owners so route is deleted, and FlushDNS runs for new c.com.
	require.NoError(t, os.WriteFile(blPath, []byte("c.com\n"), 0o644))
	require.NoError(t, r.RefreshBlacklist(blPath))
	require.Equal(t, []netip.Addr{netip.MustParseAddr("1.2.3.4")}, osOps.deletedRoutes)
	require.Equal(t, 0, r.Status().Routes)
	require.Equal(t, 1, osOps.flushCalls)
}

func TestTunRouter_LRU4096Cap(t *testing.T) {
	osOps := &fakeTunOS{
		defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
	}
	r := newActiveTestRouter(t, osOps, "example.com\n", nil)

	firstIP := netip.AddrFrom4([4]byte{45, 0, 0, 1})
	for i := 1; i <= 4097; i++ {
		ip := netip.AddrFrom4([4]byte{45, 0, byte(i >> 8), byte(i & 0xff)})
		r.HandleDNS("example.com.", makeAResp("example.com", ip.String()))
	}

	require.Equal(t, 4096, r.Status().Routes)
	require.Equal(t, []netip.Addr{firstIP}, osOps.deletedRoutes)
}

func TestTunRouter_CleanupIsIdempotent(t *testing.T) {
	osOps := &fakeTunOS{
		defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
	}
	r := newActiveTestRouter(t, osOps, "example.com\n", nil)
	r.HandleDNS("example.com.", makeAResp("example.com", "23.45.67.1", "23.45.67.2"))
	require.Equal(t, 2, r.Status().Routes)

	osOps.flushCalls = 0
	osOps.deleteErr = errors.New("not in table")
	require.NoError(t, r.Cleanup())
	require.Equal(t, InterceptorStatus{}, r.Status())
	require.Len(t, osOps.deletedRoutes, 2)
	require.Equal(t, 1, osOps.flushCalls)

	// Second Cleanup is a clean no-op with no error.
	osOps.deletedRoutes = nil
	require.NoError(t, r.Cleanup())
	require.Empty(t, osOps.deletedRoutes)
	require.Equal(t, InterceptorStatus{}, r.Status())
}

func TestTunRouter_NonBlacklistedDNSNotBlockedBySlowRouteOps(t *testing.T) {
	t.Run("slow_AddRoute", func(t *testing.T) {
		entered := make(chan struct{})
		release := make(chan struct{})
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
			onAddRoute: func(netip.Addr, string) {
				close(entered)
				<-release
			},
		}
		r := newActiveTestRouter(t, osOps, "example.com\n", nil)

		slowDone := make(chan struct{})
		go func() {
			defer close(slowDone)
			r.HandleDNS("example.com.", makeAResp("example.com", "23.45.67.89"))
		}()

		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for AddRoute")
		}

		// Non-blacklisted DNS query and Status() must not block behind AddRoute.
		fastDone := make(chan struct{})
		go func() {
			defer close(fastDone)
			r.HandleDNS("unlisted.org.", makeAResp("unlisted.org", "93.184.216.34"))
			_ = r.Status()
		}()
		select {
		case <-fastDone:
		case <-time.After(500 * time.Millisecond):
			close(release)
			t.Fatal("non-blacklisted HandleDNS stalled while AddRoute was in-flight")
		}

		close(release)
		select {
		case <-slowDone:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for slow HandleDNS to finish")
		}
		require.Equal(t, 1, r.Status().Routes)
	})

	t.Run("slow_Cleanup_DeleteRoute", func(t *testing.T) {
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
		}
		r := newActiveTestRouter(t, osOps, "example.com\n", nil)
		r.HandleDNS("example.com.", makeAResp("example.com", "23.45.67.89"))
		require.Equal(t, 1, r.Status().Routes)

		entered := make(chan struct{})
		release := make(chan struct{})
		osOps.mu.Lock()
		osOps.onDeleteRoute = func(netip.Addr) {
			close(entered)
			<-release
		}
		osOps.mu.Unlock()

		cleanupDone := make(chan error, 1)
		go func() { cleanupDone <- r.Cleanup() }()

		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for Cleanup DeleteRoute")
		}

		// Both non-blacklisted and blacklisted HandleDNS must return immediately
		// because Cleanup cleared r.active and unlocked r.mu before DeleteRoute.
		fastDone := make(chan struct{})
		go func() {
			defer close(fastDone)
			r.HandleDNS("unlisted.org.", makeAResp("unlisted.org", "93.184.216.34"))
			r.HandleDNS("example.com.", makeAResp("example.com", "23.45.67.90"))
		}()
		select {
		case <-fastDone:
		case <-time.After(500 * time.Millisecond):
			close(release)
			t.Fatal("HandleDNS stalled while Cleanup DeleteRoute was in-flight")
		}

		close(release)
		require.NoError(t, <-cleanupDone)
		require.Equal(t, InterceptorStatus{}, r.Status())
	})

	t.Run("slow_RefreshBlacklist_DeleteRoute", func(t *testing.T) {
		osOps := &fakeTunOS{
			defaultRoute: RouteInfo{Interface: "en0", Gateway: netip.MustParseAddr("192.168.1.1")},
		}
		r := newActiveTestRouter(t, osOps, "example.com\n", nil)
		r.HandleDNS("example.com.", makeAResp("example.com", "23.45.67.89"))

		blPath := filepath.Join(t.TempDir(), "blacklist.txt")
		require.NoError(t, os.WriteFile(blPath, []byte(""), 0o644))

		entered := make(chan struct{})
		release := make(chan struct{})
		osOps.mu.Lock()
		osOps.onDeleteRoute = func(netip.Addr) {
			close(entered)
			<-release
		}
		osOps.mu.Unlock()

		refreshDone := make(chan error, 1)
		go func() { refreshDone <- r.RefreshBlacklist(blPath) }()

		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for RefreshBlacklist DeleteRoute")
		}

		fastDone := make(chan struct{})
		go func() {
			defer close(fastDone)
			r.HandleDNS("unlisted.org.", makeAResp("unlisted.org", "93.184.216.34"))
		}()
		select {
		case <-fastDone:
		case <-time.After(500 * time.Millisecond):
			close(release)
			t.Fatal("non-blacklisted HandleDNS stalled while RefreshBlacklist DeleteRoute was in-flight")
		}

		close(release)
		require.NoError(t, <-refreshDone)
		require.Equal(t, 0, r.Status().Routes)
	})
}

func TestParseUTUNLine_StripsANSI(t *testing.T) {
	utun, ok := parseUTUNLine("\x1b[32mINF\x1b[0m 12:34:56 \x1b[1mserver started on utun11;\x1b[0m")
	require.True(t, ok)
	require.Equal(t, "utun11", utun)

	utun, ok = parseUTUNLine("server started on \x1b[36mutun4\x1b[0m; mode=tun")
	require.True(t, ok)
	require.Equal(t, "utun4", utun)

	_, ok = parseUTUNLine("\x1b[33mWRN\x1b[0m listening on utun11")
	require.False(t, ok)

	_, ok = parseUTUNLine("random log line")
	require.False(t, ok)
}

type pollingIC struct {
	c            *calls
	prepareErr   error
	readyAtPoll  int
	readyCalls   int
	readyErr     error
	readyErrPoll int
	timeout      time.Duration
	refreshed    string
	status       InterceptorStatus
}

func (p *pollingIC) Prepare(string) error {
	p.c.log = append(p.c.log, "prepare")
	return p.prepareErr
}
func (p *pollingIC) Ready(pid int) bool {
	p.readyCalls++
	p.c.log = append(p.c.log, fmt.Sprintf("ready:%d", p.readyCalls))
	if p.readyErrPoll > 0 && p.readyCalls >= p.readyErrPoll {
		return false
	}
	return p.readyAtPoll > 0 && p.readyCalls >= p.readyAtPoll
}
func (p *pollingIC) ReadyTimeout() time.Duration { return p.timeout }
func (p *pollingIC) ReadyErr() error {
	if p.readyErrPoll > 0 && p.readyCalls >= p.readyErrPoll {
		return p.readyErr
	}
	return nil
}
func (p *pollingIC) Cleanup() error { p.c.log = append(p.c.log, "cleanup"); return nil }
func (p *pollingIC) Info() InterceptorInfo {
	return InterceptorInfo{Mechanism: "Selective TUN (utun)", ScopeLocked: true}
}
func (p *pollingIC) RefreshBlacklist(path string) error {
	p.refreshed = path
	return nil
}
func (p *pollingIC) Status() InterceptorStatus { return p.status }

func TestManager_PollingReadyTimeout(t *testing.T) {
	newMgr := func(t *testing.T, ic *pollingIC) (*Manager, *fakeRunner, *[]time.Duration) {
		t.Helper()
		eng := &fakeEngine{id: "spoofdpi", files: map[string]string{"spoofdpi.exe": sha("s")}}
		r := &fakeRunner{c: ic.c}
		var sleeps []time.Duration
		m := NewManager(
			t.TempDir(),
			[]Installed{{Engine: eng, Assets: fstest.MapFS{"spoofdpi.exe": {Data: []byte("s")}}}},
			r,
			ic,
			func(d time.Duration) { sleeps = append(sleeps, d) },
		)
		return m, r, &sleeps
	}

	t.Run("succeeds_on_3rd_poll_and_refreshes_and_reports_status", func(t *testing.T) {
		ic := &pollingIC{
			c:           &calls{},
			readyAtPoll: 3,
			timeout:     8 * time.Second,
			status:      InterceptorStatus{TUN: "utun11", Routes: 5},
		}
		m, _, sleeps := newMgr(t, ic)
		pid, err := m.Start(context.Background(), "spoofdpi", Plan{})
		require.NoError(t, err)
		require.Equal(t, 100, pid)
		require.Equal(t, 3, ic.readyCalls)
		require.Len(t, *sleeps, 2)
		require.Equal(t, 100*time.Millisecond, (*sleeps)[0])
		require.Equal(t, InterceptorStatus{TUN: "utun11", Routes: 5}, m.Status())

		src := filepath.Join(t.TempDir(), "bl.txt")
		require.NoError(t, os.WriteFile(src, []byte("steampowered.com\n"), 0o644))
		require.NoError(t, m.RefreshLists(Plan{Scope: ScopeBlacklist, Blacklist: src}))
		require.Equal(t, src, ic.refreshed)
	})

	t.Run("propagates_ErrVPNActive", func(t *testing.T) {
		ic := &pollingIC{c: &calls{}, prepareErr: ErrVPNActive, timeout: 8 * time.Second}
		m, r, _ := newMgr(t, ic)
		_, err := m.Start(context.Background(), "spoofdpi", Plan{})
		require.ErrorIs(t, err, ErrVPNActive)
		require.Empty(t, r.procs)
	})

	t.Run("propagates_ErrRouteFailed_and_kills", func(t *testing.T) {
		ic := &pollingIC{
			c:            &calls{},
			timeout:      8 * time.Second,
			readyErrPoll: 2,
			readyErr:     fmt.Errorf("%w: ifconfig failed", ErrRouteFailed),
		}
		m, r, _ := newMgr(t, ic)
		_, err := m.Start(context.Background(), "spoofdpi", Plan{})
		require.ErrorIs(t, err, ErrRouteFailed)
		require.Len(t, r.procs, 1)
		require.True(t, r.procs[0].killed)
		require.Equal(t, "cleanup", ic.c.log[len(ic.c.log)-1])
	})

	t.Run("timeout_terminates_deterministically_with_noop_sleep", func(t *testing.T) {
		ic := &pollingIC{c: &calls{}, timeout: 8 * time.Second}
		m, r, sleeps := newMgr(t, ic)
		_, err := m.Start(context.Background(), "spoofdpi", Plan{})
		require.ErrorIs(t, err, ErrStartFailed)
		require.Len(t, *sleeps, 80, "8s / 100ms = 80 sleep steps")
		require.Len(t, r.procs, 1)
		require.True(t, r.procs[0].killed)
	})
}
