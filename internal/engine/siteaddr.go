package engine

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// alternatesTimeout bounds one server's answer in Alternates.
const alternatesTimeout = 3 * time.Second

// SetSiteAddr makes ip the only address of host (that exact name) until Stop;
// a zero ip forgets it. User rules go first. It does nothing while stopped.
func (e *Engine) SetSiteAddr(host string, ip netip.Addr) {
	host = strings.ToLower(host)
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case e.p == nil:
	case ip.IsValid():
		e.siteAddrs[host] = ip
	default:
		delete(e.siteAddrs, host)
	}
}

// SiteAddr is the address SetSiteAddr set for host, or the zero Addr.
func (e *Engine) SiteAddr(host string) netip.Addr {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.siteAddrs[strings.ToLower(host)]
}

// Blocks reports whether a user rule or block list blocks host.
func (e *Engine) Blocks(host string) bool {
	e.mu.Lock()
	get := e.cfg.Rules
	e.mu.Unlock()
	return get != nil && get().Match(strings.ToLower(host), netip.Addr{}).Block
}

// Alternates asks each server in use for host, past the cache and the race
// between servers, and returns the distinct public IPv4 addresses in server
// order. It returns none when a user rule decides host.
func (e *Engine) Alternates(ctx context.Context, host string) []netip.Addr {
	e.mu.Lock()
	ups, get := e.ups, e.cfg.Rules
	e.mu.Unlock()
	if get != nil {
		if dec := get().Match(strings.ToLower(host), netip.Addr{}); dec.Block || len(dec.IPs) > 0 {
			return nil
		}
	}
	ctx, cancel := context.WithTimeout(ctx, alternatesTimeout)
	defer cancel()
	answers := make([][]netip.Addr, len(ups))
	var wg sync.WaitGroup
	for i, u := range ups {
		wg.Go(func() {
			r, err := u.Exchange(ctx, new(dns.Msg).SetQuestion(dns.Fqdn(strings.ToLower(host)), dns.TypeA))
			if err != nil || r == nil {
				return
			}
			for _, rr := range r.Answer {
				if a, ok := rr.(*dns.A); ok {
					if ip, ok := netip.AddrFromSlice(a.A.To4()); ok && ip.IsGlobalUnicast() && !ip.IsPrivate() {
						answers[i] = append(answers[i], ip)
					}
				}
			}
		})
	}
	wg.Wait()
	var out []netip.Addr
	for _, ips := range answers {
		for _, ip := range ips {
			if !slices.Contains(out, ip) {
				out = append(out, ip)
			}
		}
	}
	return out
}

// applySiteAddr answers req from SetSiteAddr, or returns nil to forward it.
// AAAA and HTTPS (whose hints carry addresses) get an empty answer, so that
// clients cannot pick another address.
func (e *Engine) applySiteAddr(req *dns.Msg, name string) *dns.Msg {
	ip := e.SiteAddr(strings.TrimSuffix(name, "."))
	q := req.Question[0]
	if !ip.IsValid() || (q.Qtype != dns.TypeA && q.Qtype != dns.TypeAAAA && q.Qtype != dns.TypeHTTPS) {
		return nil
	}
	m := new(dns.Msg).SetReply(req)
	if q.Qtype == dns.TypeA {
		m.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: q.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: ruleTTL}, A: ip.AsSlice()}}
	}
	if e.onQuery != nil {
		e.onQuery(QueryEvent{Time: time.Now(), Domain: q.Name, Type: dns.TypeToString[q.Qtype], Action: "rewritten"})
	}
	return m
}
