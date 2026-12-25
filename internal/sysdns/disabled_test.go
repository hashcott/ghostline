package sysdns

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// macService is a network service of a fakeMac.
type macService struct {
	id, name    string // name "" for one without a name of its own
	shown       string // what networksetup calls it; "" for name
	typ, device string // typ is Type or Type/SubType
	dns         []string
	disabled    bool // then configd does not publish it
	elsewhere   bool // of another network location
}

func (s *macService) title() string {
	if s.shown != "" {
		return s.shown
	}
	return s.name
}

// fakeMac answers networksetup, scutil and plutil from its services, which
// a test changes as the user would.
type fakeMac struct {
	services []*macService
	calls    []string
}

func (m *fakeMac) run(stdin, name string, args ...string) (string, error) {
	if len(args) > 2 && args[0] == "-setdnsservers" {
		i := slices.IndexFunc(m.services, func(s *macService) bool { return !s.elsewhere && s.title() == args[1] })
		m.services[i].dns = nil
		if args[2] != "Empty" {
			m.services[i].dns = slices.Clone(args[2:])
		}
		return "", nil
	}
	out := map[string]string{
		"networksetup -getcurrentlocation": "Home\n",
		"networksetup -listlocations":      "Home\nOffice\n",
		"dscacheutil -flushcache":          "", "killall -HUP mDNSResponder": "",
		listIDs: "",
	}
	order := "header\n"
	for _, s := range m.services {
		addSaved(out, s.id, s.name, s.typ, s.device, s.elsewhere)
		if s.dns != nil {
			out[plistKey("."+s.id, "raw")] += "DNS\n"
			out[plistKey("."+s.id+".DNS", "raw")] = "ServerAddresses\n"
			out[plistKey("."+s.id+".DNS.ServerAddresses", "json")] = `["` + strings.Join(s.dns, `","`) + `"]`
		}
		if s.elsewhere {
			continue
		}
		mark := "1"
		if s.disabled {
			mark = "*"
		} else {
			addSCService(out, s.id, s.name, s.typ, s.device)
			if typ, sub, ok := strings.Cut(s.typ, "/"); ok {
				out["scutil < show Setup:/Network/Service/"+s.id+"/Interface"] = "<dictionary> {\n  SubType : " + sub + "\n  Type : " + typ + "\n}\n"
			}
		}
		order += "(" + mark + ") " + s.title() + "\n(Hardware Port: X, Device: " + s.device + ")\n"
		out["networksetup -getdnsservers "+s.title()] = strings.Join(append(slices.Clone(s.dns), "a message"), "\n") + "\n"
	}
	out[serviceOrder] = order
	f := &fakeRun{out: out}
	answer, err := f.run(stdin, name, args...)
	m.calls = append(m.calls, f.calls...)
	return answer, err
}

func (m *fakeMac) backend() (*networkSetup, Backend) {
	n := &networkSetup{run: m.run}
	return n, newServices(n, func(time.Duration) {}, nil)
}

func (m *fakeMac) readPreferences() bool {
	return slices.ContainsFunc(m.calls, func(c string) bool { return strings.HasPrefix(c, "plutil") })
}

// ids is the ID of each service networksetup lists, by the name it shows.
func ids(t *testing.T, m *fakeMac) map[string]string {
	t.Helper()
	n, _ := m.backend()
	svcs, err := n.Services()
	require.NoError(t, err)
	out := map[string]string{}
	for _, s := range svcs {
		out[s.Name] += s.ID
	}
	return out
}

// Review Focus 2, down to the commands: a service disabled while connected
// is not among scutil's, and is restored all the same.
func TestMac_RestoresServiceDisabledWhileConnected(t *testing.T) {
	for name, dock := range map[string]*macService{
		"by name":                 {id: "DOCK", name: "Dock", typ: "Ethernet", device: "en7", dns: []string{"192.0.2.7"}},
		"by device":               {id: "DOCK", shown: "USB LAN", typ: "Ethernet", device: "en7", dns: []string{"192.0.2.7"}},
		"by name, without device": {id: "DOCK", name: "Modem", typ: "PPP/PPPoE", dns: []string{"192.0.2.7"}},
	} {
		t.Run(name, func(t *testing.T) {
			m := &fakeMac{services: []*macService{
				{id: "WIFI", name: "Wi-Fi", typ: "Ethernet", device: "en0"},
				dock,
				{id: "VPN", name: "Corp VPN", typ: "VPN/com.example.vpn", dns: []string{"10.0.0.1"}},
			}}
			_, b := m.backend()
			s, err := b.Snapshot(Selection{})
			require.NoError(t, err)
			require.Len(t, s.Services, 2)
			require.NoError(t, b.Apply(s, true))
			require.Equal(t, []string{"127.0.0.1", "::1"}, dock.dns)
			require.False(t, m.readPreferences(), "every service has its ID: the file is not read")

			dock.disabled = true
			next, toApply, changes, err := b.Reconcile(s, Selection{})
			require.NoError(t, err)
			require.Equal(t, s, next)
			require.True(t, toApply.Empty())
			require.Empty(t, changes)
			require.Equal(t, s, b.StillOurs(s))

			require.Empty(t, b.Restore(s))
			require.Equal(t, []string{"192.0.2.7"}, dock.dns)
			require.Empty(t, m.services[0].dns)
			require.Equal(t, []string{"10.0.0.1"}, m.services[2].dns)
			require.True(t, b.StillOurs(s).Empty())
		})
	}
}

// Without a record, by RestoreDefault: a disabled VPN is still a VPN.
func TestMac_RestoreDefaultKnowsDisabledVPN(t *testing.T) {
	for _, typ := range []string{"VPN/com.example.vpn", "IPSec", "PPP/L2TP"} {
		m := &fakeMac{services: []*macService{
			{id: "WIFI", name: "Wi-Fi", typ: "Ethernet", device: "en0", dns: []string{"127.0.0.1"}},
			{id: "OLD", name: "Old LAN", typ: "Ethernet", device: "en3", dns: []string{"127.0.0.1"}, disabled: true},
			{id: "VPN", name: "Corp VPN", typ: typ, dns: []string{"127.0.0.1"}, disabled: true},
		}}
		n, b := m.backend()
		svcs, err := n.Services()
		require.NoError(t, err)
		require.Equal(t, service{ID: "VPN", Name: "Corp VPN", VPN: true}, svcs[2], typ)
		require.NoError(t, b.RestoreDefault())
		require.Empty(t, m.services[0].dns)
		require.Empty(t, m.services[1].dns)
		require.Equal(t, []string{"127.0.0.1"}, m.services[2].dns, "Ghostline never changes a VPN's")
	}
}

// A saved ID is taken only when it can be no other service's.
func TestMac_SavedIDs(t *testing.T) {
	wifi := &macService{id: "WIFI", name: "Wi-Fi", typ: "Ethernet", device: "en0"}
	for name, c := range map[string]struct {
		services []*macService
		want     map[string]string
	}{
		"two services with one name": {
			[]*macService{
				{id: "A", name: "LAN", typ: "Ethernet", device: "en1"},
				{id: "B", name: "LAN", typ: "Ethernet", device: "en2", disabled: true},
			},
			map[string]string{"LAN": ""},
		},
		"the name is saved twice": {
			[]*macService{
				{id: "A", name: "LAN", typ: "Ethernet", device: "en1", disabled: true},
				{id: "B", name: "LAN", shown: "LAN 2", typ: "Ethernet", device: "en1", disabled: true},
			},
			map[string]string{"LAN": "", "LAN 2": ""},
		},
		"the name is another location's": {
			[]*macService{
				{id: "A", name: "LAN", typ: "Ethernet", device: "en1", elsewhere: true},
				{id: "B", name: "Renamed", shown: "LAN", typ: "Ethernet", device: "en2", disabled: true},
				{id: "C", name: "Gone", shown: "Dock", typ: "VPN", disabled: true},
			},
			map[string]string{"LAN": "B", "Dock": ""},
		},
		"the device is an enabled service's": {
			[]*macService{
				{id: "A", shown: "USB", typ: "Ethernet", device: "en7"},
				{id: "B", name: "Old USB", typ: "Ethernet", device: "en7", disabled: true},
			},
			map[string]string{"USB": "A", "Old USB": "B"},
		},
		"the device cannot tell two apart": {
			[]*macService{
				{id: "A", shown: "USB", typ: "Ethernet", device: "en7"},
				{id: "B", shown: "Old USB", typ: "Ethernet", device: "en7", disabled: true},
			},
			map[string]string{"USB": "", "Old USB": ""},
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := &fakeMac{services: append([]*macService{wifi}, c.services...)}
			c.want["Wi-Fi"] = "WIFI"
			require.Equal(t, c.want, ids(t, m))
		})
	}
}

// networksetup can leave a published service out (Hidden here): a disabled
// one on the same device must not get its ID.
func TestNetworkSetup_DisabledServiceTakesNoPublishedID(t *testing.T) {
	out := map[string]string{serviceOrder: "header\n(*) USB\n(Hardware Port: USB, Device: en7)\n"}
	addSCService(out, "HIDDEN", "Hidden", "Ethernet", "en7")
	addSaved(out, "HIDDEN", "Hidden", "Ethernet", "en7", false)
	addSaved(out, "USB", "", "Ethernet", "en7", false)
	n, _ := fakeSystem(out)
	got, err := n.Services()
	require.NoError(t, err)
	require.Equal(t, []service{{Name: "USB"}}, got)

	addSaved(out, "USB", "USB", "Ethernet", "en7", false)
	delete(out, plistKey(".GONE", "raw"))
	out[prefKey("Sets.SET.Network.Service", "raw")] = "HIDDEN\nGONE\nUSB\n" // GONE is linked, not saved
	got, err = n.Services()
	require.NoError(t, err)
	require.Equal(t, []service{{ID: "USB", Name: "USB"}}, got)
}
