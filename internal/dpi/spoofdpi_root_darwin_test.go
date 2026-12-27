//go:build darwin && integration_root

package dpi_test

import (
	"context"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	spoofdpiFiles "github.com/hashcott/ghostline/assets/spoofdpi"
	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

// TestRootSpoofDPI_SelectiveRoutingAndKill9Recovery verifies macOS selective TUN
// routing with the real bundled SpoofDPI binary:
//   - Blacklisted domain IPs route via utunN (spec §1 criterion 2).
//   - Non-listed IPs (8.8.8.8) and non-listed UDP traffic stay off utunN (spec §1 criterion 3).
//   - SIGKILL on spoofdpi destroys utunN and purges its host route within 5s,
//     and Manager.Stop cleans up cleanly (spec §1 criterion 5).
func TestRootSpoofDPI_SelectiveRoutingAndKill9Recovery(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skip("spoofdpi embedded binary is darwin/arm64 and darwin/amd64 only")
	}

	tun, runner := dpi.NewDarwinTunInterceptor(nil)
	rt, err := tun.DefaultRoute()
	require.NoError(t, err)
	if rt.IsVPN {
		t.Skip("a VPN owns the default route: turn it off")
	}

	tmp := t.TempDir()
	bl := filepath.Join(tmp, "blacklist.txt")
	require.NoError(t, os.WriteFile(bl, []byte("example.com\n"), 0o644))

	m := dpi.NewManager(
		filepath.Join(tmp, "bin"),
		[]dpi.Installed{{Engine: spoofdpi.New(), Assets: spoofdpiFiles.FS}},
		runner,
		tun,
		nil,
	)

	var pid int
	t.Cleanup(func() {
		if pid > 0 && m.Running() {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		_ = m.Stop()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pid, err = m.Start(ctx, "spoofdpi", dpi.Plan{
		Strategy:  "s-split",
		Scope:     dpi.ScopeBlacklist,
		Blacklist: bl,
	})
	require.NoError(t, err)
	require.Greater(t, pid, 0)

	st := m.Status()
	require.Regexp(t, `^utun\d+$`, st.TUN)
	require.True(t, m.Running())
	utun := st.TUN

	const routedIP = "93.184.216.34"
	tun.HandleDNS("example.com.", syntheticDNSAnswer("example.com.", routedIP))

	// Non-listed domain must not install a host route.
	const unlistedIP = "8.8.8.8"
	tun.HandleDNS("unlisted.example.net.", syntheticDNSAnswer("unlisted.example.net.", unlistedIP))

	st = m.Status()
	require.Equal(t, 1, st.Routes)

	// Listed IP routes via utunN.
	out, err := exec.Command("/sbin/route", "-n", "get", routedIP).CombinedOutput()
	require.NoError(t, err, string(out))
	require.Equal(t, utun, routeInterface(string(out)), "route output:\n%s", string(out))

	// Non-listed IP (8.8.8.8) stays off utunN.
	out, err = exec.Command("/sbin/route", "-n", "get", unlistedIP).CombinedOutput()
	require.NoError(t, err, string(out))
	nonTunIface := routeInterface(string(out))
	require.NotEmpty(t, nonTunIface, "route output:\n%s", string(out))
	require.NotEqual(t, utun, nonTunIface, "route output:\n%s", string(out))

	// Kernel source-address selection for UDP to 8.8.8.8 must stay off the TUN subnet.
	tunPrefix := netip.MustParsePrefix("198.18.0.0/15")
	require.False(t, tunPrefix.Contains(udpSourceAddr(t, unlistedIP, 53)), "UDP to %s must not route via TUN", unlistedIP)
	require.True(t, tunPrefix.Contains(udpSourceAddr(t, routedIP, 443)), "UDP to %s should route via TUN", routedIP)

	// SIGKILL spoofdpi directly and verify utunN and its host route disappear within 5s.
	require.NoError(t, syscall.Kill(pid, syscall.SIGKILL))
	require.Eventually(t, func() bool {
		if m.Running() {
			return false
		}
		routeOut, routeErr := exec.Command("/sbin/route", "-n", "get", routedIP).CombinedOutput()
		if routeErr == nil && routeInterface(string(routeOut)) == utun {
			return false
		}
		if err := exec.Command("/sbin/ifconfig", utun).Run(); err == nil {
			return false
		}
		return true
	}, 5*time.Second, 100*time.Millisecond, "route and utun interface should disappear after SIGKILL")

	// Non-listed route stays on the non-TUN interface after spoofdpi dies.
	out, err = exec.Command("/sbin/route", "-n", "get", unlistedIP).CombinedOutput()
	require.NoError(t, err, string(out))
	require.NotEqual(t, utun, routeInterface(string(out)))

	require.NoError(t, m.Stop())
	require.NoError(t, m.Stop(), "second Stop must be idempotent")
	require.Equal(t, dpi.InterceptorStatus{}, m.Status())
}

func syntheticDNSAnswer(qname, ip string) *dns.Msg {
	msg := new(dns.Msg)
	msg.SetQuestion(qname, dns.TypeA)
	msg.Response = true
	msg.Answer = []dns.RR{
		&dns.A{
			Hdr: dns.RR_Header{
				Name:   qname,
				Rrtype: dns.TypeA,
				Class:  dns.ClassINET,
				Ttl:    60,
			},
			A: net.ParseIP(ip).To4(),
		},
	}
	return msg
}

func routeInterface(out string) string {
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if strings.TrimSpace(k) == "interface" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func udpSourceAddr(t *testing.T, ip string, port int) netip.Addr {
	t.Helper()
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.ParseIP(ip), Port: port})
	require.NoError(t, err)
	defer conn.Close()
	addr, ok := netip.AddrFromSlice(conn.LocalAddr().(*net.UDPAddr).IP)
	require.True(t, ok)
	return addr.Unmap()
}
