package spoofdpi

import (
	"runtime"
	"slices"
	"testing"

	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/stretchr/testify/require"
)

func TestEngine_Metadata(t *testing.T) {
	e := New()
	require.Equal(t, "spoofdpi", e.ID())
	require.Equal(t, "spoofdpi", e.Exe())
	require.True(t, e.HotReloadsLists())
	require.Equal(t, "1.8.2", Version)
	require.Equal(t, "fba6eebe87468a3d583578e8f3cbcf45781f96e7598482e553d3f8f9c61e0925", Arm64Pins["spoofdpi"])
	require.Equal(t, "3b6f9a14b837ab157cb20c9fa36434535a7101067cd866f2e2cbc509061dab09", TarballSHA256Arm64)

	if runtime.GOARCH == "arm64" {
		require.Equal(t, Arm64Pins["spoofdpi"], e.Files()["spoofdpi"])
	}
	require.Equal(t, Arm64Pins, pinsForArch("arm64"))
	require.Empty(t, pinsForArch("amd64"))
}

func TestEngine_StrategiesOrder(t *testing.T) {
	strats := New().Strategies()
	ids := make([]string, 0, len(strats))
	for _, s := range strats {
		ids = append(ids, s.ID)
		require.NotEmpty(t, s.Name["vi"], s.ID)
		require.NotEmpty(t, s.Name["en"], s.ID)
	}
	require.Equal(t, []string{"s-split", "s-disorder", "s-fake", "s-fake-disorder"}, ids)
}

func TestEngine_PresetArgs(t *testing.T) {
	base := []string{
		"serve", "--clean", "--app-mode", "tun", "--no-tui", "--ipv6=false",
		"--desync-safe-sni", "www.google.com",
	}
	cases := []struct {
		id   string
		tail []string
	}{
		{
			id:   "s-split",
			tail: []string{"--desync-tls-split-mode", "sni", "--desync-quic-mode", "drop"},
		},
		{
			id:   "s-disorder",
			tail: []string{"--desync-tls-split-mode", "chunk:3", "--desync-tls-disorder", "--desync-quic-mode", "drop"},
		},
		{
			id: "s-fake",
			tail: []string{
				"--desync-tls-split-mode", "sni",
				"--desync-tls-fake-preflight", "2",
				"--desync-tls-syn-ack-timeout", "300",
				"--desync-quic-mode", "fake",
				"--desync-quic-fake-preflight", "2",
			},
		},
		{
			id: "s-fake-disorder",
			tail: []string{
				"--desync-tls-split-mode", "chunk:3",
				"--desync-tls-disorder",
				"--desync-tls-fake-preflight", "2",
				"--desync-tls-syn-ack-timeout", "300",
				"--desync-quic-mode", "drop",
			},
		},
	}

	e := New()
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, err := e.Args(dpi.Plan{Strategy: tc.id, Scope: dpi.ScopeBlacklist, Blacklist: "blacklist.txt"})
			require.NoError(t, err)
			want := append(slices.Clone(base), tc.tail...)
			require.Equal(t, want, got)
			require.NotContains(t, got, "--auto-configure-network")
		})
	}

	_, err := e.Args(dpi.Plan{Strategy: "bogus"})
	require.Error(t, err)
}

func TestEngine_ValidateCustom(t *testing.T) {
	e := New()

	valid := []string{
		"--desync-tls-split-mode sni",
		"--desync-tls-split-mode=random",
		"--desync-tls-split-mode chunk",
		"--desync-tls-split-mode chunk:3",
		"--desync-tls-split-mode=chunk:1",
		"--desync-tls-split-mode=chunk:65535",
		"--desync-tls-split-mode first-byte",
		"--desync-tls-split-mode=none",
		"--desync-tls-disorder",
		"--desync-tls-disorder=true",
		"--desync-tls-disorder=false",
		"--desync-tls-skip",
		"--desync-tls-fake-preflight 0",
		"--desync-tls-fake-preflight=20",
		"--desync-tls-fake-preflight-data 0x16,0x03,0x01",
		"--desync-tls-fake-preflight-data=16,03,01,ff",
		"--desync-tls-fake-stutter 0",
		"--desync-tls-fake-stutter=10",
		"--desync-tls-fake-seq-offset -10000",
		"--desync-tls-fake-seq-offset=10000",
		"--desync-tls-fake-ack-offset -500",
		"--desync-tls-fake-ack-offset=500",
		"--desync-tls-fake-bad-md5sig",
		"--desync-tls-syn-ack-timeout 0",
		"--desync-tls-syn-ack-timeout=65535",
		"--desync-fake-ttl-default 1",
		"--desync-fake-ttl-default=255",
		"--desync-fake-ttl-min 1",
		"--desync-fake-ttl-min=255",
		"--desync-fake-ttl-max 1",
		"--desync-fake-ttl-max=255",
		"--desync-fake-ttl-offset -255",
		"--desync-fake-ttl-offset=255",
		"--desync-quic-mode fake",
		"--desync-quic-mode=drop",
		"--desync-quic-skip",
		"--desync-quic-fake-preflight 0",
		"--desync-quic-fake-preflight=20",
		"--desync-udp-fake-preflight 0",
		"--desync-udp-fake-preflight=20",
		"--desync-udp-fake-preflight-data 0xde,0xad,0xbe,0xef",
		"--desync-udp-fake-preflight-data=00,ff",
		"--desync-udp-skip",
		"--desync-safe-sni example.com",
		"--desync-safe-sni=sub.example.co.uk",
		"--desync-tls-split-mode chunk:3 --desync-tls-disorder --desync-quic-mode drop",
	}
	for _, s := range valid {
		require.NoError(t, e.ValidateCustom(s), "expected valid: %s", s)
	}

	forbidden := []string{
		"--app-mode tun",
		"--app-mode=socks",
		"--auto-configure-network",
		"--config /etc/spoofdpi.toml",
		"-c /etc/spoofdpi.toml",
		"--dns-addr 1.1.1.1",
		"--dns-mode https",
		"--dns-https-url https://1.1.1.1/dns-query",
		"--listen-addr 127.0.0.1:8080",
		"--log-level debug",
		"--ipv6",
		"--ipv6=true",
		"--clean",
		"--unknown-flag",
		"--desync-unknown",
		"serve",
		"positional",
	}
	for _, s := range forbidden {
		err := e.ValidateCustom(s)
		require.ErrorIs(t, err, dpi.ErrForbiddenFlag, "expected ErrForbiddenFlag: %s", s)
	}

	invalid := []string{
		"",
		"   ",
		`"--desync-tls-disorder`,
		"--desync-tls-split-mode",
		"--desync-tls-split-mode invalid",
		"--desync-tls-split-mode chunk:0",
		"--desync-tls-split-mode chunk:99999",
		"--desync-tls-split-mode chunk:-1",
		"--desync-tls-split-mode chunk:abc",
		"--desync-tls-split-mode chunk:",
		"--desync-tls-fake-preflight -1",
		"--desync-tls-fake-preflight 21",
		"--desync-tls-fake-preflight abc",
		"--desync-tls-fake-preflight-data=",
		"--desync-tls-fake-preflight-data zz",
		"--desync-tls-fake-preflight-data 0x100",
		"--desync-tls-fake-preflight-data 0x16,",
		"--desync-tls-fake-stutter -1",
		"--desync-tls-fake-stutter 11",
		"--desync-tls-fake-seq-offset abc",
		"--desync-tls-fake-ack-offset abc",
		"--desync-tls-syn-ack-timeout -1",
		"--desync-tls-syn-ack-timeout 65536",
		"--desync-fake-ttl-default 0",
		"--desync-fake-ttl-default 256",
		"--desync-fake-ttl-min 0",
		"--desync-fake-ttl-min 256",
		"--desync-fake-ttl-max 0",
		"--desync-fake-ttl-max 256",
		"--desync-fake-ttl-offset -256",
		"--desync-fake-ttl-offset 256",
		"--desync-quic-mode invalid",
		"--desync-quic-fake-preflight -1",
		"--desync-quic-fake-preflight 21",
		"--desync-udp-fake-preflight -1",
		"--desync-udp-fake-preflight 21",
		"--desync-udp-fake-preflight-data nothex",
		"--desync-safe-sni",
		"--desync-safe-sni=",
		"--desync-safe-sni -bad.com",
		`--desync-safe-sni "a b"`,
		"--desync-safe-sni localhost",
		"--desync-safe-sni 1.2.3.4",
		"--desync-tls-disorder=maybe",
	}
	for _, s := range invalid {
		require.Error(t, e.ValidateCustom(s), "expected invalid: %q", s)
	}

	// Custom args without --desync-safe-sni keep the default.
	gotDefault, err := e.Args(dpi.Plan{
		Strategy: "custom",
		Custom:   "--desync-tls-split-mode sni --desync-quic-mode drop",
	})
	require.NoError(t, err)
	require.Equal(t, []string{
		"serve", "--clean", "--app-mode", "tun", "--no-tui", "--ipv6=false",
		"--desync-safe-sni", "www.google.com",
		"--desync-tls-split-mode", "sni", "--desync-quic-mode", "drop",
	}, gotDefault)

	// Custom args with --desync-safe-sni replace the default instead of duplicating it.
	gotReplaceSpace, err := e.Args(dpi.Plan{
		Strategy: "custom",
		Custom:   "--desync-tls-split-mode sni --desync-safe-sni example.com",
	})
	require.NoError(t, err)
	require.NotContains(t, gotReplaceSpace, "www.google.com")
	require.Equal(t, []string{
		"serve", "--clean", "--app-mode", "tun", "--no-tui", "--ipv6=false",
		"--desync-tls-split-mode", "sni", "--desync-safe-sni", "example.com",
	}, gotReplaceSpace)

	gotReplaceEq, err := e.Args(dpi.Plan{
		Strategy: "custom",
		Custom:   "--desync-safe-sni=Example.COM --desync-quic-mode=drop --desync-fake-ttl-offset -2",
	})
	require.NoError(t, err)
	require.NotContains(t, gotReplaceEq, "www.google.com")
	require.Equal(t, []string{
		"serve", "--clean", "--app-mode", "tun", "--no-tui", "--ipv6=false",
		"--desync-safe-sni=example.com", "--desync-quic-mode=drop", "--desync-fake-ttl-offset=-2",
	}, gotReplaceEq)
}

func TestGroups(t *testing.T) {
	groups := Groups()
	ids := make([]string, 0, len(groups))
	byID := make(map[string]DomainGroup, len(groups))
	for _, g := range groups {
		ids = append(ids, g.ID)
		byID[g.ID] = g
		require.NotEmpty(t, g.Name["vi"], g.ID)
		require.NotEmpty(t, g.Name["en"], g.ID)
		require.NotEmpty(t, g.Domains, g.ID)
	}
	require.Equal(t, []string{"steam", "discord", "youtube", "x"}, ids)

	steam := byID["steam"]
	require.Contains(t, steam.Domains, "steampowered.com")
	require.Contains(t, steam.Domains, "steamcommunity.com")
	require.NotContains(t, steam.Domains, "steamcontent.com")

	g, ok := GroupForDomain("store.steampowered.com")
	require.True(t, ok)
	require.Equal(t, "steam", g.ID)

	g, ok = GroupForDomain("STEAMPOWERED.COM.")
	require.True(t, ok)
	require.Equal(t, "steam", g.ID)

	_, ok = GroupForDomain("steamcontent.com")
	require.False(t, ok)

	_, ok = GroupForDomain("notsteampowered.com")
	require.False(t, ok)

	g, ok = GroupForDomain("cdn.discordapp.com")
	require.True(t, ok)
	require.Equal(t, "discord", g.ID)

	g, ok = GroupForDomain("www.youtube.com")
	require.True(t, ok)
	require.Equal(t, "youtube", g.ID)

	g, ok = GroupForDomain("api.x.com")
	require.True(t, ok)
	require.Equal(t, "x", g.ID)

	_, ok = GroupForDomain("example.com")
	require.False(t, ok)

	// Verify defensive copy.
	groups[0].Domains[0] = "mutated.example"
	groups[0].Name["en"] = "Mutated"
	fresh := Groups()
	require.Equal(t, "steampowered.com", fresh[0].Domains[0])
	require.NotEqual(t, "Mutated", fresh[0].Name["en"])
}
