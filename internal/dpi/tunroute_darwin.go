//go:build darwin

package dpi

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"strings"
)

// NewDarwinTunInterceptor wires a real macOS TunRouter and DarwinRunner
// together so SpoofDPI's reported utunN feeds directly into the router.
func NewDarwinTunInterceptor(upstreamIPs func() []netip.Addr) (*TunRouter, Runner) {
	tr := NewTunRouter(darwinTunOS{}, upstreamIPs)
	runner := NewDarwinRunner(tr.SetUTUN)
	return tr, runner
}

type darwinTunOS struct{}

func (darwinTunOS) DefaultRoute() (RouteInfo, error) {
	out, err := exec.Command("/sbin/route", "-n", "get", "default").CombinedOutput()
	if err != nil {
		return RouteInfo{}, fmt.Errorf("route get default: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return parseDarwinDefaultRoute(string(out))
}

func (darwinTunOS) ConfigureUTUN(name string, local, peer netip.Addr) error {
	out, err := exec.Command(
		"/sbin/ifconfig", name,
		"inet", local.String(), peer.String(),
		"netmask", "255.255.255.252",
		"up",
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("ifconfig %s: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (darwinTunOS) AddRoute(ip netip.Addr, utun string) error {
	out, err := exec.Command("/sbin/route", "-n", "add", "-host", ip.String(), "-interface", utun).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "File exists") {
			return nil
		}
		return fmt.Errorf("route add %s -> %s: %w: %s", ip, utun, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (darwinTunOS) DeleteRoute(ip netip.Addr) error {
	out, err := exec.Command("/sbin/route", "-n", "delete", "-host", ip.String()).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "not in table") {
			return nil
		}
		return fmt.Errorf("route delete %s: %w: %s", ip, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (darwinTunOS) FlushDNS() error {
	var errs []error
	if out, err := exec.Command("/usr/bin/dscacheutil", "-flushcache").CombinedOutput(); err != nil {
		errs = append(errs, fmt.Errorf("dscacheutil: %w: %s", err, strings.TrimSpace(string(out))))
	}
	if out, err := exec.Command("/usr/bin/killall", "-HUP", "mDNSResponder").CombinedOutput(); err != nil {
		if !strings.Contains(string(out), "No matching processes") {
			errs = append(errs, fmt.Errorf("killall mDNSResponder: %w: %s", err, strings.TrimSpace(string(out))))
		}
	}
	return errors.Join(errs...)
}

func (darwinTunOS) LocalAddrs() ([]netip.Prefix, error) {
	ifAddrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	out := make([]netip.Prefix, 0, len(ifAddrs))
	for _, a := range ifAddrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		addr, ok := netip.AddrFromSlice(ipNet.IP)
		if !ok {
			continue
		}
		addr = addr.Unmap()
		ones, bits := ipNet.Mask.Size()
		if bits == 0 {
			continue
		}
		if addr.Is4() && bits == 128 {
			ones -= 96
		}
		if ones < 0 {
			continue
		}
		out = append(out, netip.PrefixFrom(addr, ones))
	}
	return out, nil
}
