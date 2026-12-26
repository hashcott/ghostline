package dpi

import (
	"container/list"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

const (
	tunReadyTimeout = 8 * time.Second
	maxTunRoutes    = 4096
)

var (
	cgnatPrefix     = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix   = netip.MustParsePrefix("0.0.0.0/8")
	reservedPrefix  = netip.MustParsePrefix("240.0.0.0/4") // includes 255.255.255.255
	benchmarkPrefix = netip.MustParsePrefix("198.18.0.0/15")

	ansiCSIRe = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	utunRe    = regexp.MustCompile(`server started on (utun[0-9]+)`)
)

// RouteInfo describes the OS default IPv4 route.
type RouteInfo struct {
	Interface string
	Gateway   netip.Addr
	IsVPN     bool
}

// TunOS abstracts OS networking operations so TunRouter can be unit-tested
// on all operating systems without root privileges.
type TunOS interface {
	DefaultRoute() (RouteInfo, error)
	ConfigureUTUN(name string, local, peer netip.Addr) error
	AddRoute(ip netip.Addr, utun string) error
	DeleteRoute(ip netip.Addr) error
	FlushDNS() error
	LocalAddrs() ([]netip.Prefix, error)
}

type routeEntry struct {
	ip     netip.Addr
	owners map[string]struct{} // normalized qnames referencing this IP
}

// TunRouter implements selective TUN routing for macOS SpoofDPI: only IPv4
// addresses resolved for blacklisted domains are routed into utunN, while
// AAAA responses and HTTPS/SVCB IPv6 hints for matched domains are stripped.
type TunRouter struct {
	os          TunOS
	upstreamIPs func() []netip.Addr

	// routeMu serializes OS route/interface mutations (ConfigureUTUN, AddRoute,
	// DeleteRoute, FlushDNS) so they never run while mu is held.
	// Lock order: always acquire routeMu before mu; never acquire routeMu while holding mu.
	routeMu sync.Mutex

	mu         sync.Mutex
	active     bool
	configured bool
	utun       string
	readyErr   error
	gateway    netip.Addr
	tunLocal   netip.Addr
	tunPeer    netip.Addr
	localIPs   map[netip.Addr]struct{}
	domains    map[string]struct{}
	routes     map[netip.Addr]*list.Element
	order      *list.List // front = most recently used, back = oldest
}

var (
	_ Interceptor    = (*TunRouter)(nil)
	_ readyWaiter    = (*TunRouter)(nil)
	_ readyErrorer   = (*TunRouter)(nil)
	_ listRefresher  = (*TunRouter)(nil)
	_ statusReporter = (*TunRouter)(nil)
)

// NewTunRouter constructs a selective TUN Interceptor backed by osOps.
// upstreamIPs optionally returns Ghostline's active encrypted DNS server IPs,
// which are never routed into the TUN.
func NewTunRouter(osOps TunOS, upstreamIPs func() []netip.Addr) *TunRouter {
	return &TunRouter{
		os:          osOps,
		upstreamIPs: upstreamIPs,
		localIPs:    make(map[netip.Addr]struct{}),
		domains:     make(map[string]struct{}),
		routes:      make(map[netip.Addr]*list.Element),
		order:       list.New(),
	}
}

// DefaultRoute returns the current OS default IPv4 route.
func (r *TunRouter) DefaultRoute() (RouteInfo, error) {
	return r.os.DefaultRoute()
}

// SetUTUN records the utun interface name reported by SpoofDPI's stdout.
func (r *TunRouter) SetUTUN(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.utun = name
}

// ResetUTUN clears any pending or configured utun state.
func (r *TunRouter) ResetUTUN() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.utun = ""
	r.readyErr = nil
	r.configured = false
	r.active = false
	r.tunLocal = netip.Addr{}
	r.tunPeer = netip.Addr{}
}

// Prepare checks that no VPN owns the default route, ensures the spoofdpi
// executable is chmod 0755, loads the blacklist copied into dir, and resets
// TUN state for a fresh engine start.
func (r *TunRouter) Prepare(dir string) error {
	rt, err := r.os.DefaultRoute()
	if err != nil {
		return fmt.Errorf("%w: default route: %v", ErrRouteFailed, err)
	}
	if rt.IsVPN {
		return ErrVPNActive
	}
	if dir != "" {
		exe := filepath.Join(dir, "spoofdpi")
		if err := os.Chmod(exe, 0o755); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	var domains map[string]struct{}
	if dir != "" {
		b, err := os.ReadFile(filepath.Join(dir, blacklistName))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		domains = parseBlacklist(string(b))
	} else {
		domains = make(map[string]struct{})
	}

	addrs, err := r.os.LocalAddrs()
	if err != nil {
		slog.Warn("dpi: read local interface addresses failed", "err", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.utun = ""
	r.readyErr = nil
	r.configured = false
	r.active = false
	r.tunLocal = netip.Addr{}
	r.tunPeer = netip.Addr{}
	if rt.Gateway.IsValid() {
		r.gateway = rt.Gateway.Unmap()
	} else {
		r.gateway = netip.Addr{}
	}
	r.updateLocalIPsLocked(addrs)
	r.domains = domains
	r.order.Init()
	clear(r.routes)
	return nil
}

// ReadyTimeout returns the maximum time Manager should poll Ready().
func (r *TunRouter) ReadyTimeout() time.Duration { return tunReadyTimeout }

// ReadyErr returns any fatal configuration error encountered in Ready().
func (r *TunRouter) ReadyErr() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.readyErr
}

// Ready returns true once SpoofDPI has reported its utun interface and the
// router has assigned a non-colliding 198.18.x.1/198.18.x.2 point-to-point
// pair and flushed the OS DNS cache.
func (r *TunRouter) Ready(_ int) bool {
	r.mu.Lock()
	if r.configured && r.active {
		r.mu.Unlock()
		return true
	}
	if r.readyErr != nil || r.utun == "" {
		r.mu.Unlock()
		return false
	}
	r.mu.Unlock()

	r.routeMu.Lock()
	defer r.routeMu.Unlock()

	r.mu.Lock()
	if r.configured && r.active {
		r.mu.Unlock()
		return true
	}
	if r.readyErr != nil || r.utun == "" {
		r.mu.Unlock()
		return false
	}
	utun := r.utun
	r.mu.Unlock()

	addrs, err := r.os.LocalAddrs()
	if err != nil {
		slog.Warn("dpi: read local interface addresses failed", "err", err)
	}
	local, peer, err := pickTunPair(addrs)
	if err != nil {
		r.mu.Lock()
		if r.utun == utun {
			r.readyErr = fmt.Errorf("%w: %v", ErrRouteFailed, err)
		}
		r.mu.Unlock()
		return false
	}
	if err := r.os.ConfigureUTUN(utun, local, peer); err != nil {
		r.mu.Lock()
		if r.utun == utun {
			r.readyErr = fmt.Errorf("%w: configure %s: %v", ErrRouteFailed, utun, err)
		}
		r.mu.Unlock()
		return false
	}
	if err := r.os.FlushDNS(); err != nil {
		slog.Warn("dpi: flush DNS after TUN ready failed", "err", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.utun != utun {
		return false
	}
	r.tunLocal = local
	r.tunPeer = peer
	r.updateLocalIPsLocked(addrs)
	r.localIPs[local] = struct{}{}
	r.localIPs[peer] = struct{}{}
	r.configured = true
	r.active = true
	return true
}

// RefreshBlacklist reloads domains from path, removes routes that have no
// remaining matching owner, and flushes DNS when new domains were added.
func (r *TunRouter) RefreshBlacklist(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	newDomains := parseBlacklist(string(b))

	r.routeMu.Lock()
	defer r.routeMu.Unlock()

	r.mu.Lock()
	added := false
	for d := range newDomains {
		if _, existed := r.domains[d]; !existed {
			added = true
			break
		}
	}
	r.domains = newDomains

	if !r.active {
		r.mu.Unlock()
		return nil
	}

	var toDelete []netip.Addr
	for e := r.order.Front(); e != nil; {
		next := e.Next()
		entry := e.Value.(*routeEntry)
		for owner := range entry.owners {
			if !matchDomain(owner, newDomains) {
				delete(entry.owners, owner)
			}
		}
		if len(entry.owners) == 0 {
			r.order.Remove(e)
			delete(r.routes, entry.ip)
			toDelete = append(toDelete, entry.ip)
		}
		e = next
	}
	r.mu.Unlock()

	for _, ip := range toDelete {
		if err := r.os.DeleteRoute(ip); err != nil {
			slog.Warn("dpi: delete route after blacklist refresh failed", "ip", ip, "err", err)
		}
	}

	if added {
		if err := r.os.FlushDNS(); err != nil {
			slog.Warn("dpi: flush DNS after blacklist refresh failed", "err", err)
		}
	}
	return nil
}

// Cleanup deactivates routing, removes all tracked host routes (ignoring
// missing-route errors), and flushes the OS DNS cache. Safe to call twice.
func (r *TunRouter) Cleanup() error {
	r.routeMu.Lock()
	defer r.routeMu.Unlock()

	r.mu.Lock()
	r.active = false
	r.configured = false
	r.utun = ""
	r.readyErr = nil
	r.tunLocal = netip.Addr{}
	r.tunPeer = netip.Addr{}

	ips := make([]netip.Addr, 0, r.order.Len())
	for e := r.order.Front(); e != nil; e = e.Next() {
		ips = append(ips, e.Value.(*routeEntry).ip)
	}
	r.order.Init()
	clear(r.routes)
	r.mu.Unlock()

	for _, ip := range ips {
		if err := r.os.DeleteRoute(ip); err != nil {
			slog.Warn("dpi: cleanup delete route failed", "ip", ip, "err", err)
		}
	}

	if err := r.os.FlushDNS(); err != nil {
		slog.Warn("dpi: flush DNS during cleanup failed", "err", err)
	}
	return nil
}

// Status reports the active utun interface and number of installed routes.
func (r *TunRouter) Status() InterceptorStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.active {
		return InterceptorStatus{}
	}
	return InterceptorStatus{TUN: r.utun, Routes: len(r.routes)}
}

// Info describes the selective TUN interceptor for the UI.
func (r *TunRouter) Info() InterceptorInfo {
	return InterceptorInfo{
		Mechanism:       "Selective TUN (utun)",
		AVExclusions:    false,
		ScopeLocked:     true,
		HasAutoHostlist: false,
	}
}

// HandleDNS hooks engine DNS responses (compatible with engine.Config.OnResponse).
// When active and qname matches the blacklist, it strips AAAA answers and
// HTTPS/SVCB IPv6 hints, and installs host routes for allowed IPv4 addresses.
func (r *TunRouter) HandleDNS(qname string, msg *dns.Msg) {
	if msg == nil {
		return
	}
	norm := normalizeDomain(qname)
	if norm == "" {
		return
	}

	r.mu.Lock()
	if !r.active || r.utun == "" || !matchDomain(norm, r.domains) {
		r.mu.Unlock()
		return
	}
	r.mu.Unlock()

	// AAAA query: return empty NOERROR (preserving header/rcode/question)
	// because SpoofDPI TUN rejects IPv6.
	if len(msg.Question) > 0 && msg.Question[0].Qtype == dns.TypeAAAA {
		msg.Answer = nil
		return
	}

	var candidates []netip.Addr
	for _, rr := range msg.Answer {
		switch v := rr.(type) {
		case *dns.A:
			if addr, ok := netip.AddrFromSlice(v.A); ok {
				candidates = append(candidates, addr.Unmap())
			}
		case *dns.HTTPS:
			v.Value, candidates = processSVCBValues(v.Value, candidates)
		case *dns.SVCB:
			v.Value, candidates = processSVCBValues(v.Value, candidates)
		}
	}
	if len(candidates) == 0 {
		return
	}

	// Fast path: update already-routed IPs under r.mu without touching routeMu.
	r.mu.Lock()
	if !r.active || r.utun == "" || !matchDomain(norm, r.domains) {
		r.mu.Unlock()
		return
	}
	var missing []netip.Addr
	for _, ip := range candidates {
		if elem, ok := r.routes[ip]; ok {
			entry := elem.Value.(*routeEntry)
			entry.owners[norm] = struct{}{}
			r.order.MoveToFront(elem)
		} else {
			missing = append(missing, ip)
		}
	}
	r.mu.Unlock()
	if len(missing) == 0 {
		return
	}

	// Fetch upstream DNS IPs outside all locks to avoid lock inversion.
	var upstreams []netip.Addr
	if r.upstreamIPs != nil {
		upstreams = r.upstreamIPs()
	}

	r.routeMu.Lock()
	defer r.routeMu.Unlock()

	for _, ip := range missing {
		r.mu.Lock()
		if !r.active || r.utun == "" || !matchDomain(norm, r.domains) {
			r.mu.Unlock()
			return
		}
		if elem, ok := r.routes[ip]; ok {
			entry := elem.Value.(*routeEntry)
			entry.owners[norm] = struct{}{}
			r.order.MoveToFront(elem)
			r.mu.Unlock()
			continue
		}
		if r.isForbiddenIPLocked(ip, upstreams) {
			r.mu.Unlock()
			continue
		}
		utun := r.utun
		r.mu.Unlock()

		// Execute OS route mutation outside r.mu so non-blacklisted DNS
		// queries and status readers never stall behind /sbin/route.
		if err := r.os.AddRoute(ip, utun); err != nil {
			slog.Warn("dpi: add host route failed", "ip", ip, "utun", utun, "domain", norm, "err", err)
			continue
		}

		var evictIP netip.Addr
		var needEvict bool
		var rollback bool

		r.mu.Lock()
		if !r.active || r.utun != utun || !matchDomain(norm, r.domains) {
			rollback = true
		} else if elem, ok := r.routes[ip]; ok {
			entry := elem.Value.(*routeEntry)
			entry.owners[norm] = struct{}{}
			r.order.MoveToFront(elem)
		} else {
			if len(r.routes) >= maxTunRoutes {
				if oldest := r.order.Back(); oldest != nil {
					oldEntry := oldest.Value.(*routeEntry)
					r.order.Remove(oldest)
					delete(r.routes, oldEntry.ip)
					evictIP = oldEntry.ip
					needEvict = true
				}
			}
			elem := r.order.PushFront(&routeEntry{
				ip:     ip,
				owners: map[string]struct{}{norm: {}},
			})
			r.routes[ip] = elem
		}
		r.mu.Unlock()

		if rollback {
			if err := r.os.DeleteRoute(ip); err != nil {
				slog.Warn("dpi: rollback host route failed", "ip", ip, "err", err)
			}
			return
		}
		if needEvict {
			if err := r.os.DeleteRoute(evictIP); err != nil {
				slog.Warn("dpi: evict oldest route failed", "ip", evictIP, "err", err)
			}
		}
	}
}

func processSVCBValues(vals []dns.SVCBKeyValue, candidates []netip.Addr) ([]dns.SVCBKeyValue, []netip.Addr) {
	out := make([]dns.SVCBKeyValue, 0, len(vals))
	for _, kv := range vals {
		if kv.Key() == dns.SVCB_IPV6HINT {
			continue
		}
		if v4, ok := kv.(*dns.SVCBIPv4Hint); ok {
			for _, ip := range v4.Hint {
				if addr, ok := netip.AddrFromSlice(ip); ok {
					candidates = append(candidates, addr.Unmap())
				}
			}
		}
		out = append(out, kv)
	}
	return out, candidates
}

func (r *TunRouter) updateLocalIPsLocked(addrs []netip.Prefix) {
	clear(r.localIPs)
	for _, pfx := range addrs {
		if pfx.IsValid() {
			r.localIPs[pfx.Addr().Unmap()] = struct{}{}
		}
	}
}

func (r *TunRouter) isForbiddenIPLocked(ip netip.Addr, upstreams []netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.Is4() {
		return true
	}
	if ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified() ||
		thisNetPrefix.Contains(ip) ||
		cgnatPrefix.Contains(ip) ||
		reservedPrefix.Contains(ip) ||
		benchmarkPrefix.Contains(ip) {
		return true
	}
	if r.gateway.IsValid() && ip == r.gateway {
		return true
	}
	if _, isLocal := r.localIPs[ip]; isLocal {
		return true
	}
	for _, u := range upstreams {
		if u.IsValid() && ip == u.Unmap() {
			return true
		}
	}
	return false
}

func pickTunPair(localAddrs []netip.Prefix) (netip.Addr, netip.Addr, error) {
	for _, second := range []byte{18, 19} {
		for third := 0; third <= 254; third++ {
			netAddr := netip.AddrFrom4([4]byte{198, second, byte(third), 0})
			candPfx := netip.PrefixFrom(netAddr, 30)
			if overlapsAny(candPfx, localAddrs) {
				continue
			}
			local := netip.AddrFrom4([4]byte{198, second, byte(third), 1})
			peer := netip.AddrFrom4([4]byte{198, second, byte(third), 2})
			return local, peer, nil
		}
	}
	return netip.Addr{}, netip.Addr{}, errors.New("no unused 198.18.0.0/15 /30 subnet available")
}

func overlapsAny(cand netip.Prefix, addrs []netip.Prefix) bool {
	for _, pfx := range addrs {
		if !pfx.IsValid() || !pfx.Addr().Unmap().Is4() {
			continue
		}
		if cand.Overlaps(netip.PrefixFrom(pfx.Addr().Unmap(), pfx.Bits())) {
			return true
		}
	}
	return false
}

func normalizeDomain(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, ".")
	return strings.ToLower(s)
}

func parseBlacklist(text string) map[string]struct{} {
	domains := make(map[string]struct{})
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if d := normalizeDomain(line); d != "" {
			domains[d] = struct{}{}
		}
	}
	return domains
}

func matchDomain(qname string, domains map[string]struct{}) bool {
	if qname == "" || len(domains) == 0 {
		return false
	}
	for cur := qname; ; {
		if _, ok := domains[cur]; ok {
			return true
		}
		idx := strings.IndexByte(cur, '.')
		if idx < 0 {
			return false
		}
		cur = cur[idx+1:]
	}
}

func parseUTUNLine(line string) (string, bool) {
	clean := ansiCSIRe.ReplaceAllString(line, "")
	m := utunRe.FindStringSubmatch(clean)
	if len(m) < 2 {
		return "", false
	}
	return m[1], true
}

func isVPNInterface(iface string) bool {
	return strings.HasPrefix(iface, "utun") ||
		strings.HasPrefix(iface, "ppp") ||
		strings.HasPrefix(iface, "ipsec")
}

func parseDarwinDefaultRoute(out string) (RouteInfo, error) {
	var rt RouteInfo
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "interface":
			rt.Interface = v
		case "gateway":
			if addr, err := netip.ParseAddr(v); err == nil {
				rt.Gateway = addr.Unmap()
			}
		}
	}
	if rt.Interface == "" {
		return RouteInfo{}, errors.New("no default interface in route output")
	}
	rt.IsVPN = isVPNInterface(rt.Interface)
	return rt, nil
}
