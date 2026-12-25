package netid

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/hashcott/ghostline/internal/scanner"
)

type macosRunFunc func(name string, args ...string) (string, error)

type macosSource struct {
	run      macosRunFunc
	ifaceMAC func(iface string) string
}

func newMacOS(run macosRunFunc, ifaceMAC func(iface string) string) Source {
	return &macosSource{run: run, ifaceMAC: ifaceMAC}
}

func (s *macosSource) networksetup(args ...string) (string, error) {
	out, err := s.run("/usr/sbin/networksetup", args...)
	if err == nil && strings.Contains(out, "** Error") {
		err = errors.New(strings.TrimSpace(out))
	}
	if err != nil {
		return "", fmt.Errorf("networksetup %s: %w", args[0], err)
	}
	return out, nil
}

func (s *macosSource) NetworkKey() string {
	out, err := s.run("/sbin/route", "-n", "get", "default")
	if err != nil {
		return scanner.NetworkKey("none", "none")
	}
	gw, iface, ok := parseDefaultRoute(out)
	if !ok {
		return scanner.NetworkKey("none", "none")
	}
	var mac string
	if arpOut, err := s.run("/usr/sbin/arp", "-n", gw); err == nil {
		mac = parseARPMAC(arpOut)
	}
	if mac == "" && s.ifaceMAC != nil && iface != "" {
		mac = s.ifaceMAC(iface)
	}
	return scanner.NetworkKey(gw, mac)
}

func (s *macosSource) CurrentSSID() (string, error) {
	return "", errUnsupported
}

func (s *macosSource) WifiNames() ([]string, error) {
	portsOut, err := s.networksetup("-listallhardwareports")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, dev := range parseWifiDevices(portsOut) {
		prefOut, err := s.networksetup("-listpreferredwirelessnetworks", dev)
		if err != nil {
			return nil, err
		}
		for _, name := range parsePreferredNetworks(prefOut) {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

func (s *macosSource) LiveAdapters() []LiveAdapter {
	out, err := s.run("/sbin/route", "-n", "get", "default")
	if err != nil {
		return nil
	}
	gw, _, ok := parseDefaultRoute(out)
	if !ok {
		return nil
	}
	var dns []string
	if dnsOut, err := s.run("/usr/sbin/scutil", "--dns"); err == nil {
		dns = parseScutilDNSResolver1(dnsOut)
	}
	return []LiveAdapter{{
		DNS:     dns,
		Gateway: gw,
	}}
}

func parseDefaultRoute(out string) (gw, iface string, ok bool) {
	for _, line := range strings.Split(out, "\n") {
		k, v, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "gateway":
			gw = v
		case "interface":
			iface = v
		}
	}
	return gw, iface, gw != ""
}

var macosARPMACRe = regexp.MustCompile(`at ([0-9a-fA-F:]+)`)

func parseARPMAC(out string) string {
	m := macosARPMACRe.FindStringSubmatch(out)
	if len(m) < 2 {
		return ""
	}
	return normaliseMAC(m[1])
}

func normaliseMAC(raw string) string {
	parts := strings.Split(raw, ":")
	if len(parts) < 6 {
		return ""
	}
	for i, p := range parts {
		if len(p) == 0 || len(p) > 2 {
			return ""
		}
		if len(p) == 1 {
			p = "0" + p
		}
		parts[i] = strings.ToLower(p)
	}
	return strings.Join(parts, ":")
}

func parseWifiDevices(out string) []string {
	var devs []string
	inWifi := false
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			inWifi = false
			continue
		}
		if port, ok := strings.CutPrefix(trimmed, "Hardware Port:"); ok {
			port = strings.TrimSpace(port)
			inWifi = port == "Wi-Fi" || port == "AirPort"
			continue
		}
		if inWifi {
			if dev, ok := strings.CutPrefix(trimmed, "Device:"); ok {
				dev = strings.TrimSpace(dev)
				if dev != "" && !slices.Contains(devs, dev) {
					devs = append(devs, dev)
				}
				inWifi = false
			}
		}
	}
	return devs
}

func parsePreferredNetworks(out string) []string {
	var names []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "Preferred networks on ") || strings.HasPrefix(trimmed, "There are no preferred wireless networks") {
			continue
		}
		name := trimmed
		if strings.HasPrefix(line, "\t") {
			name = strings.TrimPrefix(line, "\t")
		}
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func parseScutilDNSResolver1(out string) []string {
	var inResolver1 bool
	var servers []string
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "DNS configuration") {
			if inResolver1 {
				break
			}
			continue
		}
		if strings.HasPrefix(trimmed, "resolver #") {
			if trimmed == "resolver #1" {
				inResolver1 = true
				continue
			}
			if inResolver1 {
				break
			}
			continue
		}
		if !inResolver1 {
			continue
		}
		k, v, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if strings.HasPrefix(k, "nameserver[") && v != "" {
			servers = append(servers, v)
		}
	}
	return servers
}
