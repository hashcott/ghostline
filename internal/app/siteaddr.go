package app

import (
	"context"
	"net/netip"
	"sync"

	"github.com/hashcott/ghostline/internal/probe"
)

// reprobeTicks is how many health ticks lie between two checks of the test
// sites (5 minutes).
const reprobeTicks = 10

// rerouteSites looks for a working address for each test site that failed
// every round at TLS, or at any stage when it already uses a replacement: a
// server that hangs looks just like DPI, but another address gets past it.
// It also asks every DNS server about a name that did not resolve, as the one
// that answered may filter it. Sites the user blocks are left alone.
// It returns the sites it fixed.
func (o *Orchestrator) rerouteSites(ctx context.Context, rounds [][]probe.Result) map[string]bool {
	failed := map[string]int{}
	for _, round := range rounds {
		for _, r := range round {
			replaced := o.d.Engine.SiteAddr(r.Site).IsValid()
			if o.d.Engine.Blocks(r.Site) {
				continue
			}
			if r.Stage == probe.StageTLS || r.Stage == probe.StageDNS || (replaced && r.Stage != probe.StageOK) {
				failed[r.Site]++
			}
		}
	}
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		fixed   = map[string]bool{}
		changed bool
	)
	for site, n := range failed {
		if n < len(rounds) {
			continue
		}
		wg.Go(func() {
			ip := o.workingAddr(ctx, site)
			if ctx.Err() != nil || (!ip.IsValid() && !o.d.Engine.SiteAddr(site).IsValid()) {
				return
			}
			o.d.Engine.SetSiteAddr(site, ip)
			mu.Lock()
			defer mu.Unlock()
			changed = true
			if ip.IsValid() {
				fixed[site] = true
			}
		})
	}
	wg.Wait()
	if changed {
		warnIgnored("dns flush", o.d.DNS.Flush()) // the system still has the old answer
	}
	if len(fixed) > 0 {
		o.log("ok", "SITES_REROUTED", "count", len(fixed)) // names stay out of the log
	}
	return fixed
}

// workingAddr returns the first address of site that passes every attempt,
// certificate included, or the zero Addr.
func (o *Orchestrator) workingAddr(ctx context.Context, site string) netip.Addr {
	ips := o.d.Engine.Alternates(ctx, site)
	ok := make([]bool, len(ips))
	var wg sync.WaitGroup
	for i, ip := range ips {
		wg.Go(func() {
			for range probeAttempts {
				if o.d.Prober.ProbeAt(ctx, site, ip).Stage != probe.StageOK {
					return
				}
			}
			ok[i] = true
		})
	}
	wg.Wait()
	for i, ip := range ips {
		if ok[i] {
			return ip
		}
	}
	return netip.Addr{}
}
