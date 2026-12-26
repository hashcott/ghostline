package engine_test

import (
	"context"
	"net/netip"
	"testing"

	"github.com/AdguardTeam/dnsproxy/upstream"
	"github.com/hashcott/ghostline/internal/engine"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/require"
)

const site = "store.example"

func siteUp(ip string) *zoneUp {
	return &zoneUp{v4: map[string]string{site + ".": ip}, v6: map[string]string{site + ".": "2001:db8::1"}}
}

func TestAlternates_AsksEveryUpstream(t *testing.T) {
	e := start(t, nil, siteUp("8.8.8.1"), siteUp("8.8.8.2"), siteUp("8.8.8.1"), errUp{}, siteUp("192.168.1.1"), siteUp("0.0.0.0"))
	require.Equal(t, []netip.Addr{netip.MustParseAddr("8.8.8.1"), netip.MustParseAddr("8.8.8.2")},
		e.Alternates(context.Background(), site), "in server order, without duplicates or non-public addresses")
}

func TestAlternates_FollowsSwap(t *testing.T) {
	e := start(t, nil, siteUp("8.8.8.1"))
	require.NoError(t, e.Swap(context.Background(), []upstream.Upstream{siteUp("8.8.8.2")}))
	require.Equal(t, []netip.Addr{netip.MustParseAddr("8.8.8.2")}, e.Alternates(context.Background(), site))
}

func TestAlternates_NoneWhenARuleDecides(t *testing.T) {
	e := startRules(t, site+" ip=9.9.9.9", "zero", siteUp("8.8.8.1"))
	require.Empty(t, e.Alternates(context.Background(), site))
}

func TestSiteAddr_AnswersThatNameOnly(t *testing.T) {
	up := siteUp("8.8.8.1")
	up.v4["www."+site+"."] = "8.8.8.3"
	e := start(t, nil, up)
	good := netip.MustParseAddr("8.8.8.2")
	e.SetSiteAddr("Store.Example", good)
	require.Equal(t, good, e.SiteAddr(site))

	r := ask(t, e, site+".", dns.TypeA)
	require.Len(t, r.Answer, 1)
	require.Equal(t, "8.8.8.2", r.Answer[0].(*dns.A).A.String())
	for _, qt := range []uint16{dns.TypeAAAA, dns.TypeHTTPS} {
		r = ask(t, e, site+".", qt)
		require.Equal(t, dns.RcodeSuccess, r.Rcode)
		require.Empty(t, r.Answer, "another address must not win over the working one")
	}
	require.Equal(t, "8.8.8.3", ask(t, e, "www."+site+".", dns.TypeA).Answer[0].(*dns.A).A.String())

	e.SetSiteAddr(site, netip.Addr{})
	require.Equal(t, "8.8.8.1", ask(t, e, site+".", dns.TypeA).Answer[0].(*dns.A).A.String())
}

func TestSiteAddr_UserRuleWins(t *testing.T) {
	e := startRules(t, site+" ip=9.9.9.9", "zero", siteUp("8.8.8.1"))
	e.SetSiteAddr(site, netip.MustParseAddr("8.8.8.2"))
	require.Equal(t, "9.9.9.9", ask(t, e, site+".", dns.TypeA).Answer[0].(*dns.A).A.String())
}

func TestSiteAddr_KeptBySwapForgottenByStop(t *testing.T) {
	ctx := context.Background()
	e := engine.New(nil)
	e.SetSiteAddr(site, netip.MustParseAddr("8.8.8.2"))
	require.False(t, e.SiteAddr(site).IsValid(), "nothing is kept while stopped")
	require.NoError(t, e.Start(ctx, engine.Config{ListenV4: netip.MustParseAddrPort("127.0.0.1:0"), Upstreams: []upstream.Upstream{siteUp("8.8.8.1")}}))
	e.SetSiteAddr(site, netip.MustParseAddr("8.8.8.2"))
	require.NoError(t, e.Swap(ctx, []upstream.Upstream{siteUp("8.8.8.1")}))
	require.True(t, e.SiteAddr(site).IsValid())
	require.NoError(t, e.Stop(ctx))
	require.False(t, e.SiteAddr(site).IsValid())
}

func TestBlocks_OnlyWhatAUserRuleBlocks(t *testing.T) {
	e := startRules(t, "ads.example block\n"+site+" ip=9.9.9.9", "zero", siteUp("8.8.8.1"))
	require.True(t, e.Blocks("Ads.Example"))
	require.False(t, e.Blocks(site))
	require.False(t, start(t, nil, siteUp("8.8.8.1")).Blocks("ads.example"))
}
