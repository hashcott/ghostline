//go:build darwin && integration_root

package sysdns

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

// These change the Mac's real DNS and put it back. VPNs off, then, from the
// repository root:
//
//	go test -c -tags integration_root -o /tmp/ghostline-sysdns.test ./internal/sysdns
//	sudo /tmp/ghostline-sysdns.test -test.v -test.run TestRoot
//
// so that root never writes to the Go cache and no test timeout skips the
// restore. -test.v shows, as it happens, how to put each service back by
// hand, and the file that says so too.

type macOSRoot struct {
	Backend
	before Snapshot
	apply  func()
}

// newMacOSRoot skips, changing nothing, unless the Mac is safe to test on.
// Its DNS is restored when the test ends, also when it is interrupted.
func newMacOSRoot(t *testing.T) macOSRoot {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	b := NewMacOS()
	n := &networkSetup{run: runCommand}
	// Not VPNOwnsDNS: it says no when scutil fails.
	resolvers, err := n.scutilDNS()
	require.NoError(t, err)
	if vpnOwnsDNS(resolvers) {
		t.Skip("a VPN owns DNS: turn it off")
	}
	file := filepath.Join(os.TempDir(), "ghostline-dns-recovery.txt")
	svcs, err := n.Services()
	require.NoError(t, err)
	for _, s := range svcs {
		servers, err := n.DNS(s.Name)
		require.NoError(t, err)
		if slices.ContainsFunc(servers, func(a string) bool {
			addr, err := netip.ParseAddr(a)
			return err == nil && addr.IsLoopback()
		}) {
			var hint string
			if _, err := os.Stat(file); err == nil {
				hint = "; an earlier run left how to restore it in " + file
			}
			t.Skipf("%s already points at loopback%s", s.Name, hint)
		}
	}
	before, err := b.Snapshot(Selection{})
	require.NoError(t, err)

	var recovery []string
	for _, s := range before.Services {
		servers := strings.Join(s.Servers, " ")
		if servers == "" {
			servers = "Empty"
		}
		cmd := fmt.Sprintf("sudo /usr/sbin/networksetup -setdnsservers '%s' %s",
			strings.ReplaceAll(s.Name, "'", `'\''`), servers)
		recovery = append(recovery, cmd)
		t.Logf("original DNS of %q: %v; to put it back: %s", s.Name, s.Servers, cmd)
	}

	byHand := strings.Join(recovery, "\n")
	guard, err := newRestoreGuard(file, byHand, func() []RestoreError { return b.Restore(before) })
	require.NoError(t, err)
	t.Logf("the commands are also in %s until DNS is restored", file)
	t.Cleanup(func() {
		if errs := guard.close(); len(errs) > 0 {
			t.Errorf("RESTORE FAILED: %v\nput DNS back by hand (%s):\n%s", errs, file, byHand)
		}
	})
	return macOSRoot{Backend: b, before: before, apply: func() {
		guard.apply(func() { require.NoError(t, b.Apply(before, false)) })
	}}
}

func TestRoot_MacOSRoundTrip(t *testing.T) {
	b := newMacOSRoot(t)
	b.apply()
	require.False(t, b.StillOurs(b.before).Empty(), "Ghostline's configuration is in place")

	n := &networkSetup{run: runCommand}
	for _, s := range b.before.Services {
		saved, exists, err := n.Saved(s.ID)
		require.NoError(t, err)
		require.True(t, exists, s.Name)
		require.Equal(t, loopbackServers(false), saved, s.Name)
	}
	require.Eventually(t, func() bool {
		out, err := n.scutilDNS()
		return err == nil && strings.Contains(out, ": 127.0.0.1\n")
	}, 5*time.Second, 200*time.Millisecond, "scutil --dns shows 127.0.0.1")

	require.Empty(t, b.Restore(b.before))
	after, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	require.Equal(t, b.before, after)
}

// Connect's leak check relies on this: the system resolver asks 127.0.0.1
// for a name under .test.
func TestRoot_SystemResolverReachesLoopback(t *testing.T) {
	const zone = "verify.ghostline.test."
	udp, err := net.ListenPacket("udp", "127.0.0.1:53")
	if err != nil {
		t.Skipf("port 53 is taken: %v", err)
	}
	tcp, err := net.Listen("tcp", "127.0.0.1:53")
	if err != nil {
		udp.Close()
		t.Skipf("port 53 is taken: %v", err)
	}
	// Other names fail rather than get a made-up answer that is cached.
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg).SetReply(r)
		switch q := r.Question[0]; {
		case !strings.HasSuffix(strings.ToLower(q.Name), "."+zone):
			m.Rcode = dns.RcodeServerFailure
		case q.Qtype == dns.TypeA:
			m.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET}, A: net.ParseIP("192.0.2.1")}}
		}
		_ = w.WriteMsg(m)
	})
	for _, s := range []*dns.Server{{PacketConn: udp, Handler: handler}, {Listener: tcp, Handler: handler}} {
		go func() { _ = s.ActivateAndServe() }()
		t.Cleanup(func() { _ = s.Shutdown() })
	}

	b := newMacOSRoot(t) // restores before the servers stop
	b.apply()
	require.NoError(t, b.Flush())

	name := fmt.Sprintf("%x.%s", rand.Uint64(), strings.TrimSuffix(zone, "."))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(ctx, name)
	require.NoError(t, err)
	require.Contains(t, addrs, "192.0.2.1")
}

func TestRoot_WatchSeesDNSChange(t *testing.T) {
	b := newMacOSRoot(t)
	changed := make(chan struct{}, 1)
	stop, err := b.Watch(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	require.NoError(t, err)
	defer stop()
	b.apply()
	select {
	case <-changed:
	case <-time.After(8 * time.Second):
		t.Fatal("the change was not seen within 8 s")
	}
}
