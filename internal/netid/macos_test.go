package netid

import (
	"errors"
	"strings"
	"testing"

	"github.com/hashcott/ghostline/internal/scanner"
	"github.com/stretchr/testify/require"
)

type fakeMacOSRunner struct {
	outputs map[string]string
	errs    map[string]error
	calls   []string
}

func (f *fakeMacOSRunner) run(name string, args ...string) (string, error) {
	key := name
	if len(args) > 0 {
		key += " " + strings.Join(args, " ")
	}
	f.calls = append(f.calls, key)
	if err := f.errs[key]; err != nil {
		return f.outputs[key], err
	}
	if out, ok := f.outputs[key]; ok {
		return out, nil
	}
	return "", errors.New("unexpected command: " + key)
}

const macRouteDefaultFixture = `   route to: default
destination: default
       mask: default
    gateway: 192.168.2.1
  interface: en0
      flags: <UP,GATEWAY,DONE,STATIC,PRCLONING,GLOBAL>
`

const macHardwarePortsFixture = `
Hardware Port: Ethernet Adapter (en3)
Device: en3
Ethernet Address: 96:fa:6e:f2:13:41

Hardware Port: Wi-Fi
Device: en0
Ethernet Address: 2c:ca:16:16:68:06

Hardware Port: Thunderbolt Bridge
Device: bridge0
Ethernet Address: 36:84:de:d2:64:c0
`

const macScutilDNSFixture = `DNS configuration

resolver #1
  search domain[0] : home.arpa
  nameserver[0] : 192.168.2.1
  nameserver[1] : 1.1.1.1
  if_index : 11 (en0)
  flags    : Request A records
  reach    : 0x00000002 (Reachable)
  order    : 200000

resolver #2
  nameserver[0] : 8.8.8.8
  flags    : Request A records

DNS configuration (for scoped queries)

resolver #1
  nameserver[0] : 9.9.9.9
`

func TestMacOSNetID_NormalisesMACAndPreservesUnicodeSSID(t *testing.T) {
	f := &fakeMacOSRunner{
		outputs: map[string]string{
			"/sbin/route -n get default":                                macRouteDefaultFixture,
			"/usr/sbin/arp -n 192.168.2.1":                              "? (192.168.2.1) at 4:5f:a6:57:15:9b on en0 ifscope [ethernet]\n",
			"/usr/sbin/networksetup -listallhardwareports":              macHardwarePortsFixture,
			"/usr/sbin/networksetup -listpreferredwirelessnetworks en0": "Preferred networks on en0:\n\tUntil I Found You\n\tCheese🍒\n\tBun Rieu_5G\n",
		},
	}
	src := newMacOS(f.run, nil)

	require.Equal(t, scanner.NetworkKey("192.168.2.1", "04:5f:a6:57:15:9b"), src.NetworkKey())

	names, err := src.WifiNames()
	require.NoError(t, err)
	require.Equal(t, []string{"Until I Found You", "Cheese🍒", "Bun Rieu_5G"}, names)
}

func TestMacOSNetID_CurrentSSIDUnsupported(t *testing.T) {
	f := &fakeMacOSRunner{}
	src := newMacOS(f.run, nil)

	ssid, err := src.CurrentSSID()
	require.Empty(t, ssid)
	require.ErrorIs(t, err, errors.ErrUnsupported)
}

func TestMacOSNetID_OfflineFallback(t *testing.T) {
	f := &fakeMacOSRunner{
		errs: map[string]error{
			"/sbin/route -n get default": errors.New("route: writing to routing socket: not in table"),
		},
	}
	src := newMacOS(f.run, nil)

	require.Equal(t, scanner.NetworkKey("none", "none"), src.NetworkKey())
	require.Nil(t, src.LiveAdapters())
}

func TestMacOSNetID_LiveAdapters(t *testing.T) {
	f := &fakeMacOSRunner{
		outputs: map[string]string{
			"/sbin/route -n get default": macRouteDefaultFixture,
			"/usr/sbin/scutil --dns":     macScutilDNSFixture,
		},
	}
	src := newMacOS(f.run, nil)

	require.Equal(t, []LiveAdapter{{
		Gateway: "192.168.2.1",
		DNS:     []string{"192.168.2.1", "1.1.1.1"},
	}}, src.LiveAdapters())
}

func TestMacOSNetID_ARPFallbackAndEdgeCases(t *testing.T) {
	t.Run("incomplete arp falls back to interface MAC", func(t *testing.T) {
		f := &fakeMacOSRunner{
			outputs: map[string]string{
				"/sbin/route -n get default":   macRouteDefaultFixture,
				"/usr/sbin/arp -n 192.168.2.1": "? (192.168.2.1) at (incomplete) on en0 ifscope [ethernet]\n",
			},
		}
		src := newMacOS(f.run, func(iface string) string {
			if iface == "en0" {
				return "2c:ca:16:16:68:06"
			}
			return ""
		})
		require.Equal(t, scanner.NetworkKey("192.168.2.1", "2c:ca:16:16:68:06"), src.NetworkKey())
	})

	t.Run("AirPort port and empty preferred networks", func(t *testing.T) {
		f := &fakeMacOSRunner{
			outputs: map[string]string{
				"/usr/sbin/networksetup -listallhardwareports":              "Hardware Port: AirPort\nDevice: en1\nEthernet Address: 11:22:33:44:55:66\n",
				"/usr/sbin/networksetup -listpreferredwirelessnetworks en1": "There are no preferred wireless networks on en1.\n",
			},
		}
		src := newMacOS(f.run, nil)
		names, err := src.WifiNames()
		require.NoError(t, err)
		require.Empty(t, names)
	})

	t.Run("networksetup prints ** Error with exit 0", func(t *testing.T) {
		f := &fakeMacOSRunner{
			outputs: map[string]string{
				"/usr/sbin/networksetup -listallhardwareports":              macHardwarePortsFixture,
				"/usr/sbin/networksetup -listpreferredwirelessnetworks en0": "** Error: Error obtaining wireless information.\n",
			},
		}
		src := newMacOS(f.run, nil)
		_, err := src.WifiNames()
		require.Error(t, err)
	})

	t.Run("LiveAdapters keeps gateway when scutil fails", func(t *testing.T) {
		f := &fakeMacOSRunner{
			outputs: map[string]string{
				"/sbin/route -n get default": macRouteDefaultFixture,
			},
			errs: map[string]error{
				"/usr/sbin/scutil --dns": errors.New("scutil failed"),
			},
		}
		src := newMacOS(f.run, nil)
		require.Equal(t, []LiveAdapter{{Gateway: "192.168.2.1"}}, src.LiveAdapters())
	})
}

func TestMacOSNetID_PreferredNetworksNonEnglishAndVerbatimSSID(t *testing.T) {
	t.Run("localised empty-list message yields no SSIDs", func(t *testing.T) {
		out := "Không có mạng không dây ưu tiên nào trên en0.\r\n"
		require.Empty(t, parsePreferredNetworks(out))
	})

	t.Run("localised header skipped and tab-prefixed SSIDs preserved verbatim", func(t *testing.T) {
		out := strings.Join([]string{
			"Các mạng ưu tiên trên en0:",
			"Không có mạng không dây ưu tiên nào trên en0.",
			"\tPreferred networks on cafe",
			"\tThere are no preferred wireless networks here",
			"\t  Cà phê sữa 🍒  \r",
			"\t",
			"\t\r",
			"Non-tab line should be ignored",
		}, "\n")
		require.Equal(t, []string{
			"Preferred networks on cafe",
			"There are no preferred wireless networks here",
			"  Cà phê sữa 🍒  ",
		}, parsePreferredNetworks(out))
	})
}
