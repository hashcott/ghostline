package sysproxy

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hashcott/ghostline/internal/model"
)

const defaultMacOSPollInterval = 5 * time.Second

// macosAPI abstracts macOS networksetup/scutil proxy operations for unit tests.
type macosAPI interface {
	ActiveServices() ([]string, error)
	Get(service string) (model.MacOSServiceProxy, error)
	Set(service string, host string, port int, bypass []string) error
	Restore(service string, saved model.MacOSServiceProxy) error
}

type macosBackend struct {
	api          macosAPI
	pollInterval time.Duration
}

// newMacOS constructs a macOS system proxy Backend backed by api.
func newMacOS(api macosAPI, pollInterval time.Duration) Backend {
	if pollInterval <= 0 {
		pollInterval = defaultMacOSPollInterval
	}
	return &macosBackend{api: api, pollInterval: pollInterval}
}

func parseHostPort(addr string) (string, int, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return "", 0, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return "", 0, fmt.Errorf("sysproxy: invalid proxy port %q", portStr)
	}
	return host, port, nil
}

func entryMatches(e model.MacOSProxyEntry, host string, port int) bool {
	return e.Enabled && e.Server == host && e.Port == port
}

func serviceIsOurs(cur model.MacOSServiceProxy, host string, port int) bool {
	return !cur.AutoProxy.Enabled &&
		entryMatches(cur.Web, host, port) &&
		entryMatches(cur.SecureWeb, host, port) &&
		entryMatches(cur.SOCKS, host, port)
}

func isLeftoverOfOurs(cur model.MacOSServiceProxy, host string, port int) bool {
	if cur.AutoProxy.Enabled {
		return false
	}
	entries := []model.MacOSProxyEntry{cur.Web, cur.SecureWeb, cur.SOCKS}
	anyOurs := false
	for _, e := range entries {
		if !e.Enabled {
			continue
		}
		if e.Server == host && e.Port == port {
			anyOurs = true
		} else {
			return false
		}
	}
	return anyOurs
}

// Snapshot reads the proxy configuration of every active non-VPN service.
// A service already pointing at ours (crash leftover) is recorded as disabled.
func (m *macosBackend) Snapshot(ours string) (Snapshot, error) {
	services, err := m.api.ActiveServices()
	if err != nil {
		return Snapshot{}, err
	}
	ourHost, ourPort, err := parseHostPort(ours)
	hasOurs := err == nil

	recorded := make(map[string]model.MacOSServiceProxy, len(services))
	for _, svc := range services {
		cur, err := m.api.Get(svc)
		if err != nil {
			return Snapshot{}, err
		}
		if hasOurs && isLeftoverOfOurs(cur, ourHost, ourPort) {
			cur = model.MacOSServiceProxy{}
		}
		recorded[svc] = cur
	}
	return Snapshot{
		Backend: "macos",
		MacOS:   &model.MacOSProxy{Services: recorded},
	}, nil
}

// Existing reports a proxy server or PAC script enabled on any recorded service.
func (*macosBackend) Existing(snap Snapshot) (server, pac string, has bool) {
	if snap.MacOS == nil {
		return "", "", false
	}
	for _, svc := range slices.Sorted(maps.Keys(snap.MacOS.Services)) {
		s := snap.MacOS.Services[svc]
		if server == "" {
			for _, e := range []model.MacOSProxyEntry{s.Web, s.SecureWeb, s.SOCKS} {
				if e.Enabled && e.Server != "" {
					if e.Port > 0 {
						server = net.JoinHostPort(e.Server, strconv.Itoa(e.Port))
					} else {
						server = e.Server
					}
					break
				}
			}
		}
		if pac == "" && s.AutoProxy.Enabled && s.AutoProxy.URL != "" {
			pac = s.AutoProxy.URL
		}
		if server != "" && pac != "" {
			break
		}
	}
	return server, pac, server != "" || pac != ""
}

// Apply points every active non-VPN service at addr and verifies read-back.
// On any Set or read-back failure, every service touched so far is rolled
// back to its pre-Apply settings before returning the error.
func (m *macosBackend) Apply(addr string) error {
	host, port, err := parseHostPort(addr)
	if err != nil {
		return err
	}
	services, err := m.api.ActiveServices()
	if err != nil {
		return err
	}
	if len(services) == 0 {
		return errors.New("sysproxy: no active network services")
	}
	type savedService struct {
		name string
		prev model.MacOSServiceProxy
	}
	var touched []savedService
	rollback := func(cause error) error {
		errs := []error{cause}
		for i := len(touched) - 1; i >= 0; i-- {
			sv := touched[i]
			if rerr := m.api.Restore(sv.name, sv.prev); rerr != nil {
				errs = append(errs, fmt.Errorf("rollback %s: %w", sv.name, rerr))
			}
		}
		return errors.Join(errs...)
	}

	bypass := BypassMacOS()
	for _, svc := range services {
		prev, getErr := m.api.Get(svc)
		if getErr == nil {
			touched = append(touched, savedService{name: svc, prev: prev})
		} else {
			slog.Warn("sysproxy: read proxy before apply failed; rollback skipped for service", "err", getErr, "service", svc)
		}
		if err := m.api.Set(svc, host, port, bypass); err != nil {
			return rollback(err)
		}
	}
	ours, err := m.IsOurs(addr)
	if err != nil {
		return rollback(err)
	}
	if !ours {
		return rollback(ErrNotApplied)
	}
	return nil
}

// IsOurs reports whether every active non-VPN service has web, secureweb, and
// socks proxies enabled and pointing at addr.
func (m *macosBackend) IsOurs(addr string) (bool, error) {
	host, port, err := parseHostPort(addr)
	if err != nil {
		return false, err
	}
	services, err := m.api.ActiveServices()
	if err != nil {
		return false, err
	}
	if len(services) == 0 {
		return false, nil
	}
	for _, svc := range services {
		cur, err := m.api.Get(svc)
		if err != nil {
			return false, err
		}
		if !serviceIsOurs(cur, host, port) {
			return false, nil
		}
	}
	return true, nil
}

// RestoreIfOurs restores each service in snap that still points at addr (or
// whose current state is unreadable), leaving user-modified services untouched.
func (m *macosBackend) RestoreIfOurs(addr string, snap Snapshot) (bool, error) {
	if snap.MacOS == nil {
		return false, errors.New("sysproxy: no macOS snapshot to restore")
	}
	host, port, err := parseHostPort(addr)
	if err != nil {
		return false, err
	}
	restored := false
	var errs []error
	for _, svc := range slices.Sorted(maps.Keys(snap.MacOS.Services)) {
		saved := snap.MacOS.Services[svc]
		cur, err := m.api.Get(svc)
		if err == nil && !serviceIsOurs(cur, host, port) {
			continue
		}
		if err != nil {
			slog.Warn("sysproxy: read current proxy failed; restoring anyway", "err", err, "service", svc, "ours", addr)
		}
		if err := m.api.Restore(svc, saved); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", svc, err))
			continue
		}
		restored = true
	}
	return restored, errors.Join(errs...)
}

func (m *macosBackend) stateSnapshot() (map[string]model.MacOSServiceProxy, error) {
	services, err := m.api.ActiveServices()
	if err != nil {
		return nil, err
	}
	out := make(map[string]model.MacOSServiceProxy, len(services))
	for _, svc := range services {
		cur, err := m.api.Get(svc)
		if err != nil {
			return nil, err
		}
		out[svc] = cur
	}
	return out, nil
}

func serviceProxyEqual(a, b model.MacOSServiceProxy) bool {
	return a.Web == b.Web &&
		a.SecureWeb == b.SecureWeb &&
		a.SOCKS == b.SOCKS &&
		a.AutoProxy == b.AutoProxy &&
		slices.Equal(a.Bypass, b.Bypass)
}

func proxyMapsEqual(a, b map[string]model.MacOSServiceProxy) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || !serviceProxyEqual(va, vb) {
			return false
		}
	}
	return true
}

// Watch polls active services every pollInterval and invokes onChange when any
// service's proxy settings change.
func (m *macosBackend) Watch(onChange func()) (func(), error) {
	prev, err := m.stateSnapshot()
	hasPrev := err == nil

	stopCh := make(chan struct{})
	done := make(chan struct{})
	var once sync.Once
	stop := func() {
		once.Do(func() {
			close(stopCh)
			<-done
		})
	}

	go func() {
		defer close(done)
		ticker := time.NewTicker(m.pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				cur, err := m.stateSnapshot()
				if err != nil {
					continue
				}
				if !hasPrev {
					prev, hasPrev = cur, true
					continue
				}
				if !proxyMapsEqual(prev, cur) {
					prev = cur
					if onChange != nil {
						onChange()
					}
				}
			}
		}
	}()

	return stop, nil
}

func (*macosBackend) Info() Info { return Info{Supported: true} }

// runFunc runs a system command with stdin and returns stdout.
type runFunc func(stdin, name string, args ...string) (string, error)

const (
	networksetupPath = "/usr/sbin/networksetup"
	scutilPath       = "/usr/sbin/scutil"
)

// networkSetupProxy implements macosAPI via /usr/sbin/networksetup and /usr/sbin/scutil.
// Output is parsed strictly by structure rather than localised prose.
type networkSetupProxy struct {
	run runFunc
}

func (n *networkSetupProxy) networksetup(args ...string) (string, error) {
	out, err := n.run("", networksetupPath, args...)
	if err == nil && strings.Contains(out, "** Error") {
		err = errors.New(strings.TrimSpace(out))
	}
	if err != nil {
		return "", fmt.Errorf("networksetup %s: %w", args[0], err)
	}
	return out, nil
}

func nonBlankLines(out string) []string {
	return slices.DeleteFunc(strings.Split(out, "\n"), func(l string) bool {
		return strings.TrimSpace(l) == ""
	})
}

var (
	// "(1) Wi-Fi", or "(*) Wi-Fi" when disabled, then "(Hardware Port: …, Device: en0)".
	serviceOrderEntry = regexp.MustCompile(`(?m)^\((\*|\d+)\) (.+)\n\(.*Device: (.*)\)$`)
	scInterfaceKey    = regexp.MustCompile(`Setup:/Network/Service/([^/\s]+)/Interface`)
)

type scService struct {
	id, name, typ, subtype, device string
}

func (s scService) isVPN() bool {
	return s.typ == "VPN" || s.typ == "IPSec" || (s.typ == "PPP" && (s.subtype == "L2TP" || s.subtype == "PPTP"))
}

func (n *networkSetupProxy) scShow(key string) (map[string]string, error) {
	out, err := n.run("show "+key+"\n", scutilPath)
	if err != nil {
		return nil, fmt.Errorf("scutil show: %w", err)
	}
	values := map[string]string{}
	for _, l := range nonBlankLines(out) {
		if k, v, ok := strings.Cut(l, " : "); ok {
			values[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return values, nil
}

func (n *networkSetupProxy) scServices() ([]scService, error) {
	out, err := n.run("list Setup:/Network/Service/[^/]+/Interface\n", scutilPath)
	if err != nil {
		return nil, fmt.Errorf("scutil list: %w", err)
	}
	var svcs []scService
	for _, m := range scInterfaceKey.FindAllStringSubmatch(out, -1) {
		key := "Setup:/Network/Service/" + m[1]
		iface, err := n.scShow(key + "/Interface")
		if err != nil {
			return nil, err
		}
		if len(iface) == 0 {
			return nil, fmt.Errorf("scutil show %s/Interface: no dictionary", key)
		}
		dict, err := n.scShow(key)
		if err != nil {
			return nil, err
		}
		svcs = append(svcs, scService{
			id:      m[1],
			name:    dict["UserDefinedName"],
			typ:     iface["Type"],
			subtype: iface["SubType"],
			device:  iface["DeviceName"],
		})
	}
	if len(svcs) == 0 {
		return nil, errors.New("scutil lists no network services")
	}
	return svcs, nil
}

func (n *networkSetupProxy) ActiveServices() ([]string, error) {
	out, err := n.networksetup("-listnetworkserviceorder")
	if err != nil {
		return nil, err
	}
	entries := serviceOrderEntry.FindAllStringSubmatch(out, -1)
	if len(entries) == 0 {
		return nil, errors.New("networksetup lists no network services")
	}

	hasEnabled := false
	names := map[string]int{}
	for _, e := range entries {
		names[e[2]]++
		if e[1] != "*" {
			hasEnabled = true
		}
	}
	if !hasEnabled {
		return nil, nil
	}

	known, err := n.scServices()
	if err != nil {
		return nil, err
	}

	matched := make([]scService, len(entries))
	claimed := map[string]bool{}
	claim := func(i int, match func(scService) bool) {
		var hits []scService
		for _, k := range known {
			if !claimed[k.id] && match(k) {
				hits = append(hits, k)
			}
		}
		if len(hits) == 1 {
			matched[i], claimed[hits[0].id] = hits[0], true
		}
	}
	for i, e := range entries {
		if e[1] != "*" && names[e[2]] == 1 {
			claim(i, func(k scService) bool { return k.name == e[2] })
		}
	}
	devices := map[string]int{}
	for i, e := range entries {
		if matched[i].id == "" && e[3] != "" {
			devices[e[3]]++
		}
	}
	for i, e := range entries {
		if e[1] != "*" && matched[i].id == "" && names[e[2]] == 1 && e[3] != "" && devices[e[3]] == 1 {
			claim(i, func(k scService) bool { return k.device == e[3] })
		}
	}

	var active []string
	for i, e := range entries {
		if e[1] == "*" || matched[i].id == "" || matched[i].isVPN() {
			continue
		}
		active = append(active, e[2])
	}
	return active, nil
}

func parseProxyEntry(out string) (model.MacOSProxyEntry, error) {
	var entry model.MacOSProxyEntry
	sawEnabled := false
	for _, line := range nonBlankLines(out) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Enabled:"):
			v := strings.TrimSpace(strings.TrimPrefix(line, "Enabled:"))
			entry.Enabled = strings.EqualFold(v, "Yes")
			sawEnabled = true
		case strings.HasPrefix(line, "Server:"):
			entry.Server = strings.TrimSpace(strings.TrimPrefix(line, "Server:"))
		case strings.HasPrefix(line, "Port:"):
			v := strings.TrimSpace(strings.TrimPrefix(line, "Port:"))
			if v != "" {
				p, err := strconv.Atoi(v)
				if err != nil {
					return model.MacOSProxyEntry{}, fmt.Errorf("networksetup port %q: %w", v, err)
				}
				entry.Port = p
			}
		}
	}
	if !sawEnabled {
		return model.MacOSProxyEntry{}, errors.New("networksetup: missing Enabled: field")
	}
	return entry, nil
}

func parseAutoProxy(out string) (model.MacOSAutoProxy, error) {
	var ap model.MacOSAutoProxy
	sawEnabled := false
	for _, line := range nonBlankLines(out) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Enabled:"):
			v := strings.TrimSpace(strings.TrimPrefix(line, "Enabled:"))
			ap.Enabled = strings.EqualFold(v, "Yes")
			sawEnabled = true
		case strings.HasPrefix(line, "URL:"):
			u := strings.TrimSpace(strings.TrimPrefix(line, "URL:"))
			if u != "(null)" {
				ap.URL = u
			}
		}
	}
	if !sawEnabled {
		return model.MacOSAutoProxy{}, errors.New("networksetup: missing Enabled: field")
	}
	return ap, nil
}

func parseBypassDomains(out string) []string {
	var domains []string
	for _, line := range nonBlankLines(out) {
		d := strings.TrimSpace(line)
		// networksetup prints a sentence when none are set on older macOS; real entries never contain whitespace.
		if d != "" && !strings.ContainsAny(d, " \t") {
			domains = append(domains, d)
		}
	}
	return domains
}

func (n *networkSetupProxy) Get(service string) (model.MacOSServiceProxy, error) {
	var s model.MacOSServiceProxy
	webOut, err := n.networksetup("-getwebproxy", service)
	if err != nil {
		return s, err
	}
	if s.Web, err = parseProxyEntry(webOut); err != nil {
		return s, err
	}
	secOut, err := n.networksetup("-getsecurewebproxy", service)
	if err != nil {
		return s, err
	}
	if s.SecureWeb, err = parseProxyEntry(secOut); err != nil {
		return s, err
	}
	socksOut, err := n.networksetup("-getsocksfirewallproxy", service)
	if err != nil {
		return s, err
	}
	if s.SOCKS, err = parseProxyEntry(socksOut); err != nil {
		return s, err
	}
	autoOut, err := n.networksetup("-getautoproxyurl", service)
	if err != nil {
		return s, err
	}
	if s.AutoProxy, err = parseAutoProxy(autoOut); err != nil {
		return s, err
	}
	bypassOut, err := n.networksetup("-getproxybypassdomains", service)
	if err != nil {
		return s, err
	}
	s.Bypass = parseBypassDomains(bypassOut)
	return s, nil
}

func (n *networkSetupProxy) setBypass(service string, bypass []string) error {
	args := []string{"-setproxybypassdomains", service}
	if len(bypass) == 0 {
		args = append(args, "Empty")
	} else {
		args = append(args, bypass...)
	}
	_, err := n.networksetup(args...)
	return err
}

func (n *networkSetupProxy) Set(service string, host string, port int, bypass []string) error {
	portStr := strconv.Itoa(port)
	for _, flag := range []string{"-setwebproxy", "-setsecurewebproxy", "-setsocksfirewallproxy"} {
		if _, err := n.networksetup(flag, service, host, portStr); err != nil {
			return err
		}
	}
	if _, err := n.networksetup("-setautoproxystate", service, "off"); err != nil {
		return err
	}
	return n.setBypass(service, bypass)
}

func (n *networkSetupProxy) restoreEntry(service, setFlag, stateFlag string, e model.MacOSProxyEntry) error {
	if e.Enabled {
		_, err := n.networksetup(setFlag, service, e.Server, strconv.Itoa(e.Port))
		return err
	}
	if e.Server != "" {
		if _, err := n.networksetup(setFlag, service, e.Server, strconv.Itoa(e.Port)); err != nil {
			return err
		}
	}
	_, err := n.networksetup(stateFlag, service, "off")
	return err
}

func (n *networkSetupProxy) Restore(service string, saved model.MacOSServiceProxy) error {
	if err := n.restoreEntry(service, "-setwebproxy", "-setwebproxystate", saved.Web); err != nil {
		return err
	}
	if err := n.restoreEntry(service, "-setsecurewebproxy", "-setsecurewebproxystate", saved.SecureWeb); err != nil {
		return err
	}
	if err := n.restoreEntry(service, "-setsocksfirewallproxy", "-setsocksfirewallproxystate", saved.SOCKS); err != nil {
		return err
	}
	if saved.AutoProxy.Enabled && saved.AutoProxy.URL != "" {
		if _, err := n.networksetup("-setautoproxyurl", service, saved.AutoProxy.URL); err != nil {
			return err
		}
	} else {
		if saved.AutoProxy.URL != "" {
			if _, err := n.networksetup("-setautoproxyurl", service, saved.AutoProxy.URL); err != nil {
				return err
			}
		}
		if _, err := n.networksetup("-setautoproxystate", service, "off"); err != nil {
			return err
		}
	}
	return n.setBypass(service, saved.Bypass)
}
