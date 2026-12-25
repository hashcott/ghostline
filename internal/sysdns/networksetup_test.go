package sysdns

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// fakeRun answers each command from out, keyed by the program's base name,
// its arguments and its stdin. Anything else fails.
type fakeRun struct {
	out   map[string]string
	calls []string
}

func (f *fakeRun) run(stdin, name string, args ...string) (string, error) {
	key := name[strings.LastIndex(name, "/")+1:]
	if len(args) > 0 {
		key += " " + strings.Join(args, " ")
	}
	if stdin != "" {
		key += " < " + strings.TrimSpace(stdin)
	}
	f.calls = append(f.calls, key)
	out, ok := f.out[key]
	if !ok {
		return "", errors.New("exit status 1: " + key)
	}
	return out, nil
}

func fakeSystem(out map[string]string) (*networkSetup, *fakeRun) {
	f := &fakeRun{out: out}
	return &networkSetup{run: f.run}, f
}

const (
	serviceOrder = "networksetup -listnetworkserviceorder"
	listIDs      = "scutil < list Setup:/Network/Service/[^/]+/Interface"
)

// addSCService adds the two scutil answers about one service.
func addSCService(out map[string]string, id, name, typ, device string) {
	show := "scutil < show Setup:/Network/Service/" + id
	out[show] = "<dictionary> {\n  UserDefinedName : " + name + "\n}\n"
	out[show+"/Interface"] = "<dictionary> {\n  DeviceName : " + device + "\n  Type : " + typ + "\n  UserDefinedName : other\n}\n"
	out[listIDs] += "  subKey [0] = Setup:/Network/Service/" + id + "/Interface\n"
}

// addSaved adds what preferences.plist holds about a service of the current
// location, or with elsewhere of another one.
func addSaved(out map[string]string, id, name, typ, device string, elsewhere bool) {
	out[prefKey("CurrentSet", "raw")] = "/Sets/SET\n"
	out[plistKey("", "raw")] += id + "\n"
	if !elsewhere {
		out[prefKey("Sets.SET.Network.Service", "raw")] += id + "\n"
	}
	out[plistKey("."+id, "raw")] = "Interface\n"
	if name != "" {
		out[plistKey("."+id, "raw")] += "UserDefinedName\n"
		out[plistKey("."+id+".UserDefinedName", "raw")] = name + "\n"
	}
	typ, subtype, _ := strings.Cut(typ, "/")
	out[plistKey("."+id+".Interface", "json")] = fmt.Sprintf(
		`{"Type":%q,"SubType":%q,"DeviceName":%q,"UserDefinedName":"other","HiddenConfiguration":true}`, typ, subtype, device)
}

func servicesOutput() map[string]string {
	out := map[string]string{serviceOrder: `An asterisk (*) denotes that a network service is disabled.
(1) Wi-Fi
(Hardware Port: Wi-Fi, Device: en0)

(*) Old LAN
(Hardware Port: Ethernet Adapter (en3), Device: en3)

(2) Corp VPN
(Hardware Port: com.example.vpn, Device: )

(3) USB
(Hardware Port: USB 10/100 LAN, Device: en7)

(4) iPhone USB
(Hardware Port: iPhone USB, Device: en5)

`}
	addSCService(out, "ID-WIFI", "Wi-Fi", "Ethernet", "en0")
	addSCService(out, "ID-VPN", "Corp VPN", "VPN", "")
	addSCService(out, "ID-PHONE", "iPhone", "Ethernet", "en5")
	addSaved(out, "ID-WIFI", "Wi-Fi", "Ethernet", "en0", false)
	// configd does not publish a disabled service: scutil knows none.
	addSaved(out, "ID-OLD", "Old LAN", "Ethernet", "en3", false)
	addSaved(out, "ID-VPN", "Corp VPN", "VPN", "", false)
	addSaved(out, "ID-PHONE", "iPhone", "Ethernet", "en5", false)
	return out
}

func TestNetworkSetup_Services(t *testing.T) {
	n, _ := fakeSystem(servicesOutput())
	got, err := n.Services()
	require.NoError(t, err)
	require.Equal(t, []service{
		{ID: "ID-WIFI", Name: "Wi-Fi", Enabled: true},
		{ID: "ID-OLD", Name: "Old LAN"},
		{ID: "ID-VPN", Name: "Corp VPN", Enabled: true, VPN: true},
		{Name: "USB", Enabled: true},
		{ID: "ID-PHONE", Name: "iPhone USB", Enabled: true},
	}, got)
}

// A shared name or device leaves the service without an ID, not with a guess.
func TestNetworkSetup_ServicesAmbiguous(t *testing.T) {
	out := map[string]string{serviceOrder: `header
(1) LAN
(Hardware Port: A, Device: en1)
(2) LAN
(Hardware Port: B, Device: en2)
(3) Dock
(Hardware Port: C, Device: en3)
(4) Phone
(Hardware Port: D, Device: en4)
(5) Tablet
(Hardware Port: E, Device: en4)
`}
	addSCService(out, "1", "LAN", "Ethernet", "en1")
	addSCService(out, "2", "Hidden", "Ethernet", "en3")
	addSCService(out, "3", "Hidden too", "Ethernet", "en3")
	addSCService(out, "4", "Other", "Ethernet", "en4")
	addSaved(out, "5", "Hidden as well", "Ethernet", "en3", false)
	n, _ := fakeSystem(out)
	got, err := n.Services()
	require.NoError(t, err)
	require.Len(t, got, 5)
	for _, s := range got {
		require.Empty(t, s.ID, s.Name)
	}
}

// An error must never look like a service without an ID, or like no services.
func TestNetworkSetup_ServicesFail(t *testing.T) {
	for name, breakIt := range map[string]func(map[string]string){
		"networksetup fails":   func(o map[string]string) { delete(o, serviceOrder) },
		"networksetup empty":   func(o map[string]string) { o[serviceOrder] = "" },
		"networksetup error":   func(o map[string]string) { o[serviceOrder] += "** Error: no\n" },
		"scutil list fails":    func(o map[string]string) { delete(o, listIDs) },
		"scutil lists nothing": func(o map[string]string) { o[listIDs] = "  no keys.\n" },
		"scutil show fails":    func(o map[string]string) { delete(o, "scutil < show Setup:/Network/Service/ID-WIFI") },
		"scutil shows nothing": func(o map[string]string) { o["scutil < show Setup:/Network/Service/ID-WIFI/Interface"] = "" },
		"no current set":       func(o map[string]string) { delete(o, prefKey("CurrentSet", "raw")) },
		"strange current set":  func(o map[string]string) { o[prefKey("CurrentSet", "raw")] = "SET\n" },
		"no list of the set":   func(o map[string]string) { delete(o, prefKey("Sets.SET.Network.Service", "raw")) },
		"no saved services":    func(o map[string]string) { delete(o, plistKey("", "raw")) },
		"saved service fails":  func(o map[string]string) { delete(o, plistKey(".ID-OLD", "raw")) },
		"saved name fails":     func(o map[string]string) { delete(o, plistKey(".ID-OLD.UserDefinedName", "raw")) },
		"interface fails":      func(o map[string]string) { delete(o, plistKey(".ID-OLD.Interface", "json")) },
		"interface is no JSON": func(o map[string]string) { o[plistKey(".ID-OLD.Interface", "json")] = "?" },
	} {
		out := servicesOutput()
		breakIt(out)
		n, _ := fakeSystem(out)
		got, err := n.Services()
		require.Error(t, err, name)
		require.Empty(t, got, name)
	}
}

func TestNetworkSetup_Locations(t *testing.T) {
	out := map[string]string{
		"networksetup -getcurrentlocation": "Home\n",
		"networksetup -listlocations":      "Automatic\nHome\n",
	}
	n, _ := fakeSystem(out)
	cur, all, err := n.Locations()
	require.NoError(t, err)
	require.Equal(t, "Home", cur)
	require.Equal(t, []string{"Automatic", "Home"}, all)

	out["networksetup -getcurrentlocation"] = ""
	_, _, err = n.Locations()
	require.Error(t, err)
}

func prefKey(path, format string) string {
	return "plutil -extract " + path + " " + format + " -o - /Library/Preferences/SystemConfiguration/preferences.plist"
}

func plistKey(path, format string) string { return prefKey("NetworkServices"+path, format) }

func TestNetworkSetup_Saved(t *testing.T) {
	out := map[string]string{
		plistKey("", "raw"):                             "ID-SET\nID-BARE\nID-EMPTY\n",
		plistKey(".ID-SET", "raw"):                      "DNS\nInterface\n",
		plistKey(".ID-SET.DNS", "raw"):                  "ServerAddresses\n",
		plistKey(".ID-SET.DNS.ServerAddresses", "json"): `["192.0.2.1","2001:db8::1"]`,
		plistKey(".ID-BARE", "raw"):                     "Interface\n",
		plistKey(".ID-EMPTY", "raw"):                    "DNS\nInterface\n",
		plistKey(".ID-EMPTY.DNS", "raw"):                "\n",
	}
	n, _ := fakeSystem(out)

	servers, exists, err := n.Saved("ID-SET")
	require.NoError(t, err)
	require.True(t, exists)
	require.Equal(t, []string{"192.0.2.1", "2001:db8::1"}, servers)

	for _, id := range []string{"ID-BARE", "ID-EMPTY"} {
		servers, exists, err = n.Saved(id)
		require.NoError(t, err, id)
		require.True(t, exists, id)
		require.Empty(t, servers, id)
	}

	_, exists, err = n.Saved("ID-GONE")
	require.NoError(t, err)
	require.False(t, exists)

	delete(out, plistKey(".ID-SET.DNS.ServerAddresses", "json"))
	_, _, err = n.Saved("ID-SET")
	require.Error(t, err)

	delete(out, plistKey("", "raw")) // the file cannot be read
	_, _, err = n.Saved("ID-SET")
	require.Error(t, err)
}

const getDNS = "networksetup -getdnsservers Wi-Fi"

func TestNetworkSetup_DNS(t *testing.T) {
	out := map[string]string{getDNS: "192.0.2.1\n2001:db8::1\n"}
	n, _ := fakeSystem(out)
	got, err := n.DNS("Wi-Fi")
	require.NoError(t, err)
	require.Equal(t, []string{"192.0.2.1", "2001:db8::1"}, got)

	out[getDNS] = "There aren't any DNS Servers set on Wi-Fi.\n"
	got, err = n.DNS("Wi-Fi")
	require.NoError(t, err)
	require.Empty(t, got)

	for _, bad := range []string{"", "** Error: The parameters were not valid.\n"} {
		out[getDNS] = bad
		_, err = n.DNS("Wi-Fi")
		require.Error(t, err)
	}
}

func TestNetworkSetup_SetDNSReadsBack(t *testing.T) {
	const set = "networksetup -setdnsservers Wi-Fi 127.0.0.1 ::1"
	const empty = "networksetup -setdnsservers Wi-Fi Empty"
	out := map[string]string{set: "", empty: "", getDNS: "127.0.0.1\n::1\n"}
	n, f := fakeSystem(out)

	require.NoError(t, n.SetDNS("Wi-Fi", []string{"127.0.0.1", "::1"}))
	require.Equal(t, []string{set, getDNS}, f.calls)

	require.Error(t, n.SetDNS("Wi-Fi", nil), "still set after Empty")

	out[getDNS] = "There aren't any DNS Servers set on Wi-Fi.\n"
	require.NoError(t, n.SetDNS("Wi-Fi", nil))
	require.Error(t, n.SetDNS("Wi-Fi", []string{"127.0.0.1", "::1"}), "nothing was set")

	out[set] = "** Error: The parameters were not valid.\n" // with exit 0
	out[getDNS] = "127.0.0.1\n::1\n"
	require.Error(t, n.SetDNS("Wi-Fi", []string{"127.0.0.1", "::1"}))
}

func TestNetworkSetup_Flush(t *testing.T) {
	n, f := fakeSystem(map[string]string{"dscacheutil -flushcache": "", "killall -HUP mDNSResponder": ""})
	require.NoError(t, n.Flush())
	require.Equal(t, []string{"dscacheutil -flushcache", "killall -HUP mDNSResponder"}, f.calls)
}

const vpnFirst = `DNS configuration

resolver #1
  search domain[0] : corp.example
  nameserver[0] : 192.0.2.53
  if_index : 37 (utun10)
  flags    : Supplemental, Request A records, Request AAAA records

resolver #2
  nameserver[0] : 127.0.0.1
  flags    : Request A records
`

func TestVPNOwnsDNS(t *testing.T) {
	require.True(t, vpnOwnsDNS(vpnFirst))
	edit := func(old, new string) string { return strings.Replace(vpnFirst, old, new, 1) }
	for name, out := range map[string]string{
		"split DNS":    edit("  if_index", "  domain   : corp.example\n  if_index"),
		"not a tunnel": edit("utun10", "en0"),
		"loopback":     edit("192.0.2.53", "::1"),
		"mDNS":         edit("  flags", "  options  : mdns\n  flags"),
		"scoped":       "DNS configuration\n\nresolver #1\n  nameserver[0] : 192.0.2.1\n  if_index : 11 (en0)\n\nDNS configuration (for scoped queries)\n" + vpnFirst,
		"empty":        "",
	} {
		require.False(t, vpnOwnsDNS(out), name)
	}

	n, _ := fakeSystem(map[string]string{"scutil --dns": vpnFirst})
	require.True(t, n.VPNOwnsDNS())
}

func TestDNSFingerprint_IgnoresReachability(t *testing.T) {
	const a = "resolver #1\n  domain   : corp.example\n  nameserver[0] : 192.0.2.1\n  if_index : 11 (en0)\n  flags    : Request A records\n  reach    : 0x00000002 (Reachable)\n  order    : 200000\n"
	b := strings.NewReplacer("Request A records", "Scoped", "0x00000002 (Reachable)", "0x00000000 (Not Reachable)", "200000", "200001").Replace(a)
	require.Equal(t, dnsFingerprint(a), dnsFingerprint(b))
	for _, change := range [][2]string{{"192.0.2.1", "127.0.0.1"}, {"corp.example", "home.example"}, {"en0", "en1"}} {
		require.NotEqual(t, dnsFingerprint(a), dnsFingerprint(strings.Replace(a, change[0], change[1], 1)), change[0])
	}
}

func TestNetworkSetup_ServicesVPNTypes(t *testing.T) {
	for _, c := range []struct {
		typ, subtype string
		vpn          bool
	}{
		{"VPN", "com.example.vpn", true},
		{"IPSec", "", true},
		{"PPP", "L2TP", true},
		{"PPP", "PPTP", true},
		{"PPP", "PPPoE", false},
		{"Ethernet", "", false},
	} {
		out := map[string]string{serviceOrder: "header\n(1) Link\n(Hardware Port: Link, Device: )\n"}
		addSCService(out, "ID", "Link", c.typ, "")
		if c.subtype != "" {
			out["scutil < show Setup:/Network/Service/ID/Interface"] = "<dictionary> {\n  SubType : " + c.subtype + "\n  Type : " + c.typ + "\n}\n"
		}
		n, _ := fakeSystem(out)
		got, err := n.Services()
		require.NoError(t, err)
		require.Equal(t, c.vpn, got[0].VPN, "%s %s", c.typ, c.subtype)
	}
}
