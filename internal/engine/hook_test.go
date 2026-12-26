package engine_test

import (
	"context"
	"net"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AdguardTeam/dnsproxy/upstream"
	"github.com/hashcott/ghostline/internal/engine"
	"github.com/hashcott/ghostline/internal/rules"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

type hookUp struct {
	calls atomic.Int32
	fn    func(req *dns.Msg) *dns.Msg
}

func (h *hookUp) Exchange(_ context.Context, req *dns.Msg) (*dns.Msg, error) {
	h.calls.Add(1)
	return h.fn(req), nil
}
func (h *hookUp) Address() string { return "hookup" }
func (h *hookUp) Close() error    { return nil }

var _ upstream.Upstream = (*hookUp)(nil)

func startWithConfig(t *testing.T, cfg engine.Config) *engine.Engine {
	t.Helper()
	var err error
	for range 10 {
		e := engine.New(nil)
		c := cfg
		c.ListenV4 = netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), freeDualPort(t))
		if err = e.Start(context.Background(), c); err == nil {
			t.Cleanup(func() { _ = e.Stop(context.Background()) })
			return e
		}
	}
	require.NoError(t, err)
	return nil
}

func TestEngine_OnResponseCalledForUpstreamAndCache(t *testing.T) {
	up := &hookUp{fn: func(req *dns.Msg) *dns.Msg {
		m := new(dns.Msg).SetReply(req)
		hdr := func(name string, rrtype uint16) dns.RR_Header {
			return dns.RR_Header{Name: name, Rrtype: rrtype, Class: dns.ClassINET, Ttl: 60}
		}
		m.Answer = []dns.RR{
			&dns.CNAME{Hdr: hdr(req.Question[0].Name, dns.TypeCNAME), Target: "target.example.org."},
			&dns.A{Hdr: hdr("target.example.org.", dns.TypeA), A: net.IPv4(192, 0, 2, 55)},
		}
		return m
	}}

	type call struct {
		qname   string
		answers int
	}
	var mu sync.Mutex
	var calls []call

	e := startWithConfig(t, engine.Config{
		Upstreams:    []upstream.Upstream{up},
		CacheEnabled: true,
		OnResponse: func(qname string, msg *dns.Msg) {
			mu.Lock()
			calls = append(calls, call{qname: qname, answers: len(msg.Answer)})
			mu.Unlock()
		},
	})

	r1 := ask(t, e, "Alias.Example.Org.", dns.TypeA)
	require.Len(t, r1.Answer, 2)
	r2 := ask(t, e, "Alias.Example.Org.", dns.TypeA)
	require.Len(t, r2.Answer, 2)

	require.EqualValues(t, 1, up.calls.Load(), "second query must be served from cache")
	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []call{
		{qname: "alias.example.org.", answers: 2},
		{qname: "alias.example.org.", answers: 2},
	}, calls)
}

func TestEngine_OnResponseDoesNotMutateCache(t *testing.T) {
	up := &hookUp{fn: func(req *dns.Msg) *dns.Msg {
		m := new(dns.Msg).SetReply(req)
		m.Answer = []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: req.Question[0].Name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
			AAAA: net.ParseIP("2001:db8::42"),
		}}
		return m
	}}

	var active atomic.Bool
	active.Store(true)

	e := startWithConfig(t, engine.Config{
		Upstreams:    []upstream.Upstream{up},
		CacheEnabled: true,
		OnResponse: func(_ string, msg *dns.Msg) {
			if active.Load() {
				msg.Answer = slices.DeleteFunc(msg.Answer, func(rr dns.RR) bool {
					return rr.Header().Rrtype == dns.TypeAAAA
				})
			}
		},
	})

	r1 := ask(t, e, "dual.example.org.", dns.TypeAAAA)
	require.Equal(t, dns.RcodeSuccess, r1.Rcode)
	require.Empty(t, r1.Answer)
	require.EqualValues(t, 1, up.calls.Load())

	active.Store(false)
	r2 := ask(t, e, "dual.example.org.", dns.TypeAAAA)
	require.EqualValues(t, 1, up.calls.Load(), "second query must be served from cache")
	require.Len(t, r2.Answer, 1)
	require.Equal(t, "2001:db8::42", r2.Answer[0].(*dns.AAAA).AAAA.String())
}

func TestEngine_OnResponseCalledForRuleIP(t *testing.T) {
	up := &fakeUp{ip: net.IPv4(192, 0, 2, 80), name: "up"}
	rs, errs := rules.ParseText("steam.test ip=198.51.100.10\n", nil)
	require.Empty(t, errs)
	c, err := rules.Compile(rs, nil)
	require.NoError(t, err)

	var mu sync.Mutex
	var gotQname string
	var gotIPs []string

	e := startWithConfig(t, engine.Config{
		Upstreams: []upstream.Upstream{up},
		Rules:     func() *rules.Compiled { return c },
		OnResponse: func(qname string, msg *dns.Msg) {
			mu.Lock()
			gotQname = qname
			for _, rr := range msg.Answer {
				if a, ok := rr.(*dns.A); ok {
					gotIPs = append(gotIPs, a.A.String())
				}
			}
			mu.Unlock()
		},
	})

	r := ask(t, e, "steam.test.", dns.TypeA)
	require.Len(t, r.Answer, 1)
	require.Equal(t, "198.51.100.10", r.Answer[0].(*dns.A).A.String())
	require.Zero(t, up.calls.Load())

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, "steam.test.", gotQname)
	require.Equal(t, []string{"198.51.100.10"}, gotIPs)
}

func TestEngine_OnResponseSkippedForVerifySuffix(t *testing.T) {
	up := &fakeUp{ip: net.IPv4(192, 0, 2, 80), name: "up"}
	var called atomic.Int32

	e := startWithConfig(t, engine.Config{
		Upstreams: []upstream.Upstream{up},
		OnResponse: func(_ string, _ *dns.Msg) {
			called.Add(1)
		},
	})

	e.ExpectVerify("n1")
	r := ask(t, e, "n1.verify.ghostline.test.", dns.TypeA)
	require.Equal(t, "192.0.2.1", r.Answer[0].(*dns.A).A.String())
	require.True(t, e.SawVerify("n1"))
	require.Zero(t, called.Load())
	require.Zero(t, up.calls.Load())
}

func TestEngine_OnResponseNilIsNoop(t *testing.T) {
	up := &fakeUp{ip: net.IPv4(192, 0, 2, 80), name: "up"}
	e := startWithConfig(t, engine.Config{
		Upstreams:  []upstream.Upstream{up},
		OnResponse: nil,
	})
	r := ask(t, e, "example.org.", dns.TypeA)
	require.Len(t, r.Answer, 1)
	require.Equal(t, "192.0.2.80", r.Answer[0].(*dns.A).A.String())
}

func TestEngine_OnResponseSkippedForServe(t *testing.T) {
	up := &fakeUp{ip: net.IPv4(192, 0, 2, 81), name: "up"}
	var called atomic.Int32

	e := startWithConfig(t, engine.Config{
		Upstreams: []upstream.Upstream{up},
		OnResponse: func(_ string, _ *dns.Msg) {
			called.Add(1)
		},
	})

	plain := servePlain(t, e, newLANCert(t))
	c := &dns.Client{Net: "udp", Timeout: 2 * time.Second}
	r, _, err := c.Exchange(new(dns.Msg).SetQuestion("lan.example.org.", dns.TypeA), plain.String())
	require.NoError(t, err)
	require.Equal(t, "192.0.2.81", r.Answer[0].(*dns.A).A.String())
	require.Zero(t, called.Load(), "serve.go queries must never invoke OnResponse")
}
