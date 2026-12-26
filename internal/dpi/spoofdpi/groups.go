package spoofdpi

import (
	"maps"
	"slices"
	"strings"
)

// DomainGroup is a curated set of domains routed through SpoofDPI's selective
// TUN on macOS.
type DomainGroup struct {
	ID      string            `json:"id"`
	Name    map[string]string `json:"name"`
	Domains []string          `json:"domains"`
}

func brandNames(label string) map[string]string {
	return map[string]string{
		"vi": label, "en": label, "zh": label, "zh-TW": label,
		"es": label, "de": label, "ja": label, "ko": label,
		"fr": label, "ru": label, "tr": label, "pt-BR": label,
		"uk": label, "ar": label,
	}
}

// domainGroups lists the verified service groups. Steam intentionally excludes
// steamcontent.com so game downloads bypass the TUN at full line speed.
var domainGroups = []DomainGroup{
	{
		ID:      "steam",
		Name:    brandNames("Steam"),
		Domains: []string{"steampowered.com", "steamcommunity.com", "steamstatic.com", "steam-chat.com", "s.team"},
	},
	{
		ID:      "discord",
		Name:    brandNames("Discord"),
		Domains: []string{"discord.com", "discordapp.com", "discordapp.net", "discord.gg", "discord.media"},
	},
	{
		ID:      "youtube",
		Name:    brandNames("YouTube"),
		Domains: []string{"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "ggpht.com", "youtube-nocookie.com"},
	},
	{
		ID:      "x",
		Name:    brandNames("X (Twitter)"),
		Domains: []string{"x.com", "twitter.com", "t.co", "twimg.com"},
	},
}

func cloneGroup(g DomainGroup) DomainGroup {
	return DomainGroup{
		ID:      g.ID,
		Name:    maps.Clone(g.Name),
		Domains: slices.Clone(g.Domains),
	}
}

// Groups returns the built-in domain groups in display order.
func Groups() []DomainGroup {
	out := make([]DomainGroup, len(domainGroups))
	for i, g := range domainGroups {
		out[i] = cloneGroup(g)
	}
	return out
}

// GroupForDomain returns the group containing domain (exact or subdomain match).
func GroupForDomain(domain string) (DomainGroup, bool) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if d == "" {
		return DomainGroup{}, false
	}
	for _, g := range domainGroups {
		for _, dom := range g.Domains {
			if d == dom || strings.HasSuffix(d, "."+dom) {
				return cloneGroup(g), true
			}
		}
	}
	return DomainGroup{}, false
}
