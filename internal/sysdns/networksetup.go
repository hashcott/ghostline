package sysdns

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"regexp"
	"slices"
	"strings"
)

// runFunc runs a system command with stdin and returns what it printed.
type runFunc func(stdin, name string, args ...string) (string, error)

// networkSetup is servicesAPI over macOS's command line tools. Their output
// is read by structure only: messages can be localised.
type networkSetup struct{ run runFunc }

const (
	scutilPath  = "/usr/sbin/scutil"
	preferences = "/Library/Preferences/SystemConfiguration/preferences.plist"
)

// networksetup runs networksetup, which can report an error and exit 0.
func (n *networkSetup) networksetup(args ...string) (string, error) {
	out, err := n.run("", "/usr/sbin/networksetup", args...)
	if err == nil && strings.Contains(out, "** Error") {
		err = errors.New(strings.TrimSpace(out))
	}
	if err != nil {
		return "", fmt.Errorf("networksetup %s: %w", args[0], err)
	}
	return out, nil
}

// lines is out's lines that are not blank.
func lines(out string) []string {
	return slices.DeleteFunc(strings.Split(out, "\n"), func(l string) bool { return strings.TrimSpace(l) == "" })
}

// "(1) Wi-Fi", or "(*) Wi-Fi" when disabled, then "(Hardware Port: …, Device: en0)".
var serviceEntry = regexp.MustCompile(`(?m)^\((\*|\d+)\) (.+)\n\(.*Device: (.*)\)$`)

// scService is what the system configuration knows about a service.
type scService struct{ id, name, typ, subtype, device string }

// isVPN reports a VPN, the built-in IPSec and L2TP ones included; PPP is
// also how a DSL line (PPPoE) connects.
func (s scService) isVPN() bool {
	return s.typ == "VPN" || s.typ == "IPSec" || s.typ == "PPP" && (s.subtype == "L2TP" || s.subtype == "PPTP")
}

// show is the values of a dictionary of the system configuration; none if
// scutil printed no dictionary.
func (n *networkSetup) show(key string) (map[string]string, error) {
	out, err := n.run("show "+key+"\n", scutilPath)
	if err != nil {
		return nil, fmt.Errorf("scutil show: %w", err)
	}
	values := map[string]string{}
	for _, l := range lines(out) {
		if k, v, ok := strings.Cut(l, " : "); ok {
			values[strings.TrimSpace(k)] = v
		}
	}
	return values, nil
}

var interfaceKey = regexp.MustCompile(`Setup:/Network/Service/([^/\s]+)/Interface`)

func (n *networkSetup) scServices() ([]scService, error) {
	out, err := n.run("list Setup:/Network/Service/[^/]+/Interface\n", scutilPath)
	if err != nil {
		return nil, fmt.Errorf("scutil list: %w", err)
	}
	var svcs []scService
	for _, m := range interfaceKey.FindAllStringSubmatch(out, -1) {
		key := "Setup:/Network/Service/" + m[1]
		iface, err := n.show(key + "/Interface")
		if err != nil {
			return nil, err
		}
		if len(iface) == 0 {
			return nil, fmt.Errorf("scutil show %s/Interface: no dictionary", key)
		}
		// A service need not have a name of its own: its device then
		// identifies it.
		dict, err := n.show(key)
		if err != nil {
			return nil, err
		}
		svcs = append(svcs, scService{id: m[1], name: dict["UserDefinedName"], typ: iface["Type"], subtype: iface["SubType"], device: iface["DeviceName"]})
	}
	if len(svcs) == 0 {
		return nil, errors.New("scutil lists no network services")
	}
	return svcs, nil
}

// savedServices is the current location's services that are not in known, from
// macOS's saved settings.
func (n *networkSetup) savedServices(known []scService) ([]scService, error) {
	set, err := n.plist("CurrentSet", "raw")
	if err != nil {
		return nil, err
	}
	set, ok := strings.CutPrefix(strings.TrimSpace(set), "/Sets/")
	if !ok {
		return nil, errors.New("the saved settings name no current location")
	}
	ids, err := n.plist("Sets."+set+".Network.Service", "raw")
	if err != nil {
		return nil, err
	}
	saved, err := n.plist("NetworkServices", "raw")
	if err != nil {
		return nil, err
	}
	var svcs []scService
	for _, id := range lines(ids) {
		if slices.ContainsFunc(known, func(k scService) bool { return k.id == id }) || !slices.Contains(lines(saved), id) {
			continue
		}
		path := "NetworkServices." + id
		keys, err := n.plist(path, "raw")
		if err != nil {
			return nil, err
		}
		if !slices.Contains(lines(keys), "Interface") {
			continue // it cannot be told from a VPN; scutil lists none like it either
		}
		s := scService{id: id}
		if slices.Contains(lines(keys), "UserDefinedName") {
			name, err := n.plist(path+".UserDefinedName", "raw")
			if err != nil {
				return nil, err
			}
			s.name = strings.TrimSuffix(name, "\n")
		}
		out, err := n.plist(path+".Interface", "json")
		if err != nil {
			return nil, err
		}
		var iface struct{ Type, SubType, DeviceName string }
		if err := json.Unmarshal([]byte(out), &iface); err != nil {
			return nil, fmt.Errorf("plutil %s.Interface: %w", path, err)
		}
		s.typ, s.subtype, s.device = iface.Type, iface.SubType, iface.DeviceName
		svcs = append(svcs, s)
	}
	return svcs, nil
}

// Services lists the current location's services. A service gets the ID
// that has its name, failing that the one unclaimed ID on its device, and
// none where either is shared: better left alone than taken for another.
// configd does not publish a disabled service, so scutil's IDs are for the
// enabled ones; what is then still without an ID is looked up in the saved
// settings too.
func (n *networkSetup) Services() ([]service, error) {
	out, err := n.networksetup("-listnetworkserviceorder")
	if err != nil {
		return nil, err
	}
	entries := serviceEntry.FindAllStringSubmatch(out, -1)
	if len(entries) == 0 {
		return nil, errors.New("networksetup lists no network services")
	}
	known, err := n.scServices()
	if err != nil {
		return nil, err
	}

	names := map[string]int{}
	for _, e := range entries {
		names[e[2]]++
	}
	found := make([]scService, len(entries)) // zero: no ID
	claimed := map[string]bool{}
	// claim gives entry i the one unclaimed service that matches.
	claim := func(i int, match func(scService) bool) {
		var hits []scService
		for _, k := range known {
			if !claimed[k.id] && match(k) {
				hits = append(hits, k)
			}
		}
		if len(hits) == 1 {
			found[i], claimed[hits[0].id] = hits[0], true
		}
	}
	// assign looks for the IDs still missing in known, and reports whether
	// any that can be told by name is missing afterwards.
	assign := func(disabledToo bool) (missing bool) {
		wanted := func(i int) bool {
			e := entries[i]
			return found[i].id == "" && names[e[2]] == 1 && (disabledToo || e[1] != "*")
		}
		for i, e := range entries {
			if wanted(i) {
				claim(i, func(k scService) bool { return k.name == e[2] })
			}
		}
		devices := map[string]int{} // of the services still without an ID
		for i, e := range entries {
			if found[i].id == "" {
				devices[e[3]]++
			}
		}
		for i, e := range entries {
			if wanted(i) && e[3] != "" && devices[e[3]] == 1 {
				claim(i, func(k scService) bool { return k.device == e[3] })
			}
			missing = missing || found[i].id == "" && names[e[2]] == 1
		}
		return missing
	}
	if assign(false) {
		saved, err := n.savedServices(known)
		if err != nil {
			return nil, err
		}
		known = append(known, saved...)
		assign(true)
	}

	svcs := make([]service, len(entries))
	for i, e := range entries {
		svcs[i] = service{ID: found[i].id, Name: e[2], Enabled: e[1] != "*", VPN: found[i].isVPN()}
	}
	return svcs, nil
}

func (n *networkSetup) Locations() (string, []string, error) {
	current, err := n.networksetup("-getcurrentlocation")
	if err != nil {
		return "", nil, err
	}
	all, err := n.networksetup("-listlocations")
	if err != nil {
		return "", nil, err
	}
	if len(lines(current)) != 1 || len(lines(all)) == 0 {
		return "", nil, errors.New("networksetup names no network location")
	}
	return lines(current)[0], lines(all), nil
}

// DNS reads a service's servers, one per line; a message instead of
// addresses means none are set.
func (n *networkSetup) DNS(name string) ([]string, error) {
	out, err := n.networksetup("-getdnsservers", name)
	if err != nil {
		return nil, err
	}
	if len(lines(out)) == 0 {
		return nil, errors.New("networksetup -getdnsservers printed nothing")
	}
	var servers []string
	for _, l := range lines(out) {
		if _, err := netip.ParseAddr(strings.TrimSpace(l)); err == nil {
			servers = append(servers, strings.TrimSpace(l))
		}
	}
	return servers, nil
}

// SetDNS reads the list back: networksetup does not always say it failed.
func (n *networkSetup) SetDNS(name string, servers []string) error {
	args := append([]string{"-setdnsservers", name}, servers...)
	if len(servers) == 0 {
		args = append(args, "Empty")
	}
	if _, err := n.networksetup(args...); err != nil {
		return err
	}
	got, err := n.DNS(name)
	if err != nil {
		return err
	}
	if !slices.Equal(got, servers) {
		return fmt.Errorf("networksetup: DNS of %s is %v after setting %v", name, got, servers)
	}
	return nil
}

// plist extracts path from macOS's saved settings.
func (n *networkSetup) plist(path, format string) (string, error) {
	out, err := n.run("", "/usr/bin/plutil", "-extract", path, format, "-o", "-", preferences)
	if err != nil {
		return "", fmt.Errorf("plutil %s: %w", path, err)
	}
	return out, nil
}

// Saved walks down the keys: plutil exits 1 alike for a key that is not
// there and a file it cannot read.
func (n *networkSetup) Saved(id string) ([]string, bool, error) {
	ids, err := n.plist("NetworkServices", "raw")
	if err != nil {
		return nil, false, err
	}
	if len(lines(ids)) == 0 {
		return nil, false, errors.New("no network services are saved")
	}
	if !slices.Contains(lines(ids), id) {
		return nil, false, nil
	}
	path := "NetworkServices." + id
	for _, key := range []string{"DNS", "ServerAddresses"} {
		keys, err := n.plist(path, "raw")
		if err != nil {
			return nil, false, err
		}
		if !slices.Contains(lines(keys), key) {
			return nil, true, nil
		}
		path += "." + key
	}
	out, err := n.plist(path, "json")
	if err != nil {
		return nil, false, err
	}
	var servers []string
	if err := json.Unmarshal([]byte(out), &servers); err != nil {
		return nil, false, fmt.Errorf("plutil %s: %w", path, err)
	}
	return servers, true, nil
}

func (n *networkSetup) Flush() error {
	if _, err := n.run("", "/usr/bin/dscacheutil", "-flushcache"); err != nil {
		return err
	}
	_, err := n.run("", "/usr/bin/killall", "-HUP", "mDNSResponder")
	return err
}

// scutilDNS is the system's resolver configuration.
func (n *networkSetup) scutilDNS() (string, error) { return n.run("", scutilPath, "--dns") }

func (n *networkSetup) VPNOwnsDNS() bool {
	out, err := n.scutilDNS()
	if err != nil {
		slog.Warn("sysdns: read resolver configuration failed", "err", err)
		return false
	}
	return vpnOwnsDNS(out)
}

// vpnOwnsDNS reports whether a resolver for every name (no domain, not
// mDNS) uses a server elsewhere over a tunnel. The resolvers after "for
// scoped queries" serve only what is bound to their interface.
func vpnOwnsDNS(scutilDNS string) bool {
	global, _, _ := strings.Cut(scutilDNS, "DNS configuration (for scoped queries)")
	for _, resolver := range strings.Split(global, "resolver #") {
		var domain, mdns, remote, tunnel bool
		for _, l := range lines(resolver) {
			key, value, _ := strings.Cut(l, " : ")
			switch key = strings.TrimSpace(key); {
			case key == "domain":
				domain = true
			case key == "options":
				mdns = strings.Contains(value, "mdns")
			case strings.HasPrefix(key, "nameserver["):
				addr, err := netip.ParseAddr(value)
				remote = remote || err == nil && !addr.IsLoopback()
			case key == "if_index": // "37 (utun10)"
				_, iface, _ := strings.Cut(value, "(")
				tunnel = slices.ContainsFunc([]string{"utun", "ipsec", "ppp", "tun", "tap"},
					func(p string) bool { return strings.HasPrefix(iface, p) })
			}
		}
		if !domain && !mdns && remote && tunnel {
			return true
		}
	}
	return false
}

// dnsFingerprint is the part of the resolver configuration that says which
// server is asked for what; reachability and order change on their own.
func dnsFingerprint(scutilDNS string) string {
	var b strings.Builder
	for _, l := range lines(scutilDNS) {
		key, _, _ := strings.Cut(strings.TrimSpace(l), " ")
		if strings.HasPrefix(key, "nameserver[") || key == "domain" || key == "if_index" {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}
