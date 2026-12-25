//go:build darwin && integration_root

package sysdns

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

// These change the Mac's real DNS and put it back. VPNs off, then:
//
//	sudo -E "$(which go)" test -count=1 -v -tags integration_root ./internal/sysdns/
//
// -v shows, as it happens, how to put each service back by hand.

type macOSRoot struct {
	Backend
	before Snapshot
	apply  func()
}

// newMacOSRoot skips, changing nothing, unless the Mac is safe to test on.
// Its DNS is restored when the test ends, also on Ctrl-C.
func newMacOSRoot(t *testing.T) macOSRoot {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	b := NewMacOS()
	if b.(interface{ VPNOwnsDNS() bool }).VPNOwnsDNS() {
		t.Skip("a VPN owns DNS: turn it off")
	}
	n := &networkSetup{run: runCommand}
	svcs, err := n.Services()
	require.NoError(t, err)
	for _, s := range svcs {
		servers, err := n.DNS(s.Name)
		require.NoError(t, err)
		if slices.ContainsFunc(servers, func(a string) bool {
			addr, err := netip.ParseAddr(a)
			return err == nil && addr.IsLoopback()
		}) {
			t.Skipf("%s already points at loopback", s.Name)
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

	var mu sync.Mutex // no restore in the middle of an apply
	restore := func() {
		if errs := b.Restore(before); len(errs) > 0 {
			t.Errorf("RESTORE FAILED: %v\nput DNS back by hand:\n%s", errs, strings.Join(recovery, "\n"))
		}
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-signals:
			mu.Lock() // kept: nothing may be applied after this
			errs := b.Restore(before)
			fmt.Fprintf(os.Stderr, "interrupted; restore errors: %v\nto put DNS back by hand:\n%s\n", errs, strings.Join(recovery, "\n"))
			os.Exit(1)
		case <-done:
		}
	}()
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		restore()
		signal.Stop(signals)
		close(done)
	})
	return macOSRoot{Backend: b, before: before, apply: func() {
		mu.Lock()
		defer mu.Unlock()
		require.NoError(t, b.Apply(before, false))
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
