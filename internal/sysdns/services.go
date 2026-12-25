package sysdns

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/hashcott/ghostline/internal/model"
	"github.com/hashcott/ghostline/internal/netwatch"
)

// service is a macOS network service.
type service struct {
	ID, Name     string
	Enabled, VPN bool
}

// servicesAPI is what the macOS backend needs from the system. DNS and
// SetDNS reach only the current location's services.
type servicesAPI interface {
	Services() ([]service, error) // the current location's, disabled ones included
	Locations() (current string, all []string, err error)
	DNS(name string) ([]string, error)          // empty: not set
	SetDNS(name string, servers []string) error // empty: back to not set
	// Saved reads the DNS macOS has saved for a service of any location.
	Saved(id string) (servers []string, exists bool, err error)
	Flush() error
	VPNOwnsDNS() bool
}

// servicesBackend points every macOS network service at Ghostline. Only the
// current network location's services can be read by name and written.
type servicesBackend struct {
	api   servicesAPI
	sleep func(time.Duration)
	watch netwatch.WatchFunc // nil for none
}

func newServices(api servicesAPI, sleep func(time.Duration), watch netwatch.WatchFunc) Backend {
	return &servicesBackend{api: api, sleep: sleep, watch: watch}
}

func (b *servicesBackend) Name() string { return "macos" }

// current is the current location and its services.
func (b *servicesBackend) current() (location string, all []string, svcs []service, err error) {
	if location, all, err = b.api.Locations(); err != nil {
		return "", nil, nil, err
	}
	if svcs, err = b.api.Services(); err == nil {
		err = b.stillIn(location)
	}
	return location, all, svcs, err
}

// stillIn fails once location is no longer the current one: the user can
// switch at any moment, and names then reach another location's services.
func (b *servicesBackend) stillIn(location string) error {
	cur, _, err := b.api.Locations()
	if err == nil && cur != location {
		err = errors.New("the network location changed")
	}
	return err
}

// find is the current service r records: by ID when both have one (it
// survives renaming the service or its location). Without an ID on either
// side, by name, within the same location, as two locations can each have a
// "Wi-Fi", or in any once r's location is gone (it may have been renamed).
func find(svcs []service, location string, all []string, r model.ServiceDNS) (service, bool) {
	i := slices.IndexFunc(svcs, func(s service) bool { return r.ID != "" && s.ID == r.ID })
	if i < 0 && (r.Location == location || !slices.Contains(all, r.Location)) {
		i = slices.IndexFunc(svcs, func(s service) bool {
			return (r.ID == "" || s.ID == "") && s.Name == r.Name
		})
	}
	if i < 0 {
		return service{}, false
	}
	return svcs[i], true
}

// pending reports whether r is still to be restored as far as can be told
// without reading it by name. With an ID, what macOS has saved for it
// decides; if that cannot be read, it is. Without one, it is while its
// location exists and is not the current one.
func (b *servicesBackend) pending(r model.ServiceDNS, location string, all []string) bool {
	if r.ID == "" {
		if !slices.Contains(all, r.Location) {
			slog.Warn("sysdns: network service not found; its DNS is left as it is", "service", r.Name, "location", r.Location)
			return false
		}
		return r.Location != location
	}
	servers, exists, err := b.api.Saved(r.ID)
	if err != nil {
		slog.Warn("sysdns: read saved DNS failed", "err", err, "service", r.Name, "location", r.Location)
		return true
	}
	return exists && loopbackOnly(servers)
}

// loopbackOnly reports whether a DNS list is Ghostline's: not empty and
// nothing but loopback.
func loopbackOnly(servers []string) bool {
	ours := loopbackServers(true)
	return len(servers) > 0 && !slices.ContainsFunc(servers, func(s string) bool { return !slices.Contains(ours, s) })
}

// record is s as it is now. Ghostline's own list is never an original
// setting: recording it would make a later restore keep DNS dead.
func (b *servicesBackend) record(s service, location string) (model.ServiceDNS, error) {
	servers, err := b.api.DNS(s.Name)
	if err != nil {
		return model.ServiceDNS{}, fmt.Errorf("sysdns: read DNS of %s: %w", s.Name, err)
	}
	if err := b.stillIn(location); err != nil {
		return model.ServiceDNS{}, fmt.Errorf("sysdns: read DNS of %s: %w", s.Name, err)
	}
	if len(servers) == 0 || loopbackOnly(servers) {
		servers = nil
	}
	return model.ServiceDNS{ID: s.ID, Name: s.Name, Location: location, Servers: servers}, nil
}

// Snapshot records the enabled services of the current location, VPNs
// excepted; there is no adapter choice on macOS.
func (b *servicesBackend) Snapshot(Selection) (Snapshot, error) {
	location, _, svcs, err := b.current()
	if err != nil {
		return Snapshot{}, err
	}
	out := Snapshot{Backend: b.Name()}
	for _, s := range svcs {
		if !s.Enabled || s.VPN {
			continue
		}
		r, err := b.record(s, location)
		if err != nil {
			return Snapshot{}, err
		}
		out.Services = append(out.Services, r)
	}
	if out.Empty() {
		return Snapshot{}, errors.New("no network services")
	}
	return out, nil
}

func (b *servicesBackend) Apply(s Snapshot, v6 bool) error {
	location, all, svcs, err := b.current()
	if err != nil {
		return err
	}
	var failed []string
	var errs []error
	for _, r := range s.Services {
		cur, ok := find(svcs, location, all, r)
		if !ok {
			continue
		}
		if err := b.write(cur.Name, location, loopbackServers(v6)); err != nil {
			failed, errs = append(failed, r.Name), append(errs, err)
		}
	}
	if failed != nil {
		return &ApplyError{Failed: failed, Err: errors.Join(errs...)}
	}
	return nil
}

// Reconcile records services that appeared since s was taken, including
// those of a location switched to; toApply holds only them.
func (b *servicesBackend) Reconcile(s Snapshot, _ Selection) (Snapshot, Snapshot, []Change, error) {
	location, all, svcs, err := b.current()
	if err != nil {
		return s, Snapshot{}, nil, err
	}
	next := s
	next.Services = slices.Clone(s.Services)
	toApply := Snapshot{Backend: s.Backend}
	var changes []Change
	for _, v := range svcs {
		known := slices.ContainsFunc(s.Services, func(r model.ServiceDNS) bool {
			m, ok := find(svcs, location, all, r)
			return ok && m == v
		})
		if known || !v.Enabled || v.VPN {
			continue
		}
		r, err := b.record(v, location)
		if err != nil {
			slog.Warn("sysdns: new service left alone until the next change", "err", err)
			continue
		}
		next.Services = append(next.Services, r)
		toApply.Services = append(toApply.Services, r)
		changes = append(changes, Change{Target: v.Name, Added: true})
	}
	return next, toApply, changes, nil
}

// StillOurs keeps the services still on loopback or whose DNS cannot be
// read, in any location. If the services cannot be listed, everything is
// kept.
func (b *servicesBackend) StillOurs(s Snapshot) Snapshot {
	location, all, svcs, err := b.current()
	if err != nil {
		slog.Warn("sysdns: list network services failed; restoring every snapshot", "err", err)
		return s
	}
	out := Snapshot{Backend: s.Backend}
	for _, r := range s.Services {
		if cur, ok := find(svcs, location, all, r); ok {
			servers, err := b.api.DNS(cur.Name)
			if err == nil && !loopbackOnly(servers) && b.stillIn(location) == nil {
				continue
			}
		} else if !b.pending(r, location, all) {
			continue
		}
		out.Services = append(out.Services, r)
	}
	return out
}

// Restore puts back the current services that still hold Ghostline's DNS, or
// whose DNS cannot be read. Any other that may still hold it is reported, so
// the caller keeps the snapshot.
func (b *servicesBackend) Restore(s Snapshot) []RestoreError {
	if len(s.Services) == 0 {
		return nil
	}
	var out []RestoreError
	location, all, svcs, err := b.current()
	if err != nil {
		for _, r := range s.Services {
			out = append(out, RestoreError{Target: r.Name, Err: err})
		}
		return out
	}
	for _, r := range s.Services {
		cur, ok := find(svcs, location, all, r)
		if !ok {
			if b.pending(r, location, all) {
				out = append(out, RestoreError{Target: r.Name + " (" + r.Location + ")",
					Err: errors.New("it may still be on Ghostline's DNS and is not among the current network location's services")})
			}
			continue
		}
		if err := b.restore(cur.Name, location, r.Servers); err != nil {
			out = append(out, RestoreError{Target: r.Name, Err: err})
		} else if r.ID != "" && b.pending(r, location, all) {
			// The location can change and change back around the write.
			out = append(out, RestoreError{Target: r.Name, Err: errors.New("it may still be on Ghostline's DNS")})
		}
	}
	b.flushAfterRestore()
	return out
}

// restore puts servers back on name, unless its DNS is no longer Ghostline's:
// set by the user, or already restored.
func (b *servicesBackend) restore(name, location string, servers []string) error {
	if cur, err := b.api.DNS(name); err == nil && !loopbackOnly(cur) {
		return b.stillIn(location) // what was read may be another location's
	}
	return b.set(name, location, servers)
}

// write sets name's DNS while location is the current one. A switch during
// the call is an error too: the write may have reached the other location.
func (b *servicesBackend) write(name, location string, servers []string) error {
	if err := b.stillIn(location); err != nil {
		return err
	}
	if err := b.api.SetDNS(name, servers); err != nil {
		return err
	}
	return b.stillIn(location)
}

// set tries write three times.
func (b *servicesBackend) set(name, location string, servers []string) error {
	var err error
	for i := 0; i < 3; i++ {
		if i > 0 {
			b.sleep(200 * time.Millisecond)
		}
		if err = b.write(name, location, servers); err == nil {
			return nil
		}
		slog.Warn("sysdns: restore attempt failed", "err", err, "service", name, "attempt", i+1, "servers", servers)
	}
	return err
}

func (b *servicesBackend) flushAfterRestore() {
	if err := b.api.Flush(); err != nil {
		slog.Warn("sysdns: flush DNS cache after restore failed", "err", err)
	}
}

// RestoreDefault sets every service of the current location that is on
// loopback back to not set, VPNs excepted: Ghostline never changes them.
// Other locations cannot be written from here, so theirs stay as they are.
func (b *servicesBackend) RestoreDefault() error {
	location, all, svcs, err := b.current()
	if err != nil {
		return err
	}
	if len(all) > 1 {
		slog.Warn("sysdns: services of other network locations may still be on loopback; only the current one was restored",
			"location", location)
	}
	var errs []error
	for _, s := range svcs {
		if s.VPN {
			continue
		}
		servers, err := b.api.DNS(s.Name)
		if err == nil {
			if loopbackOnly(servers) {
				err = b.set(s.Name, location, nil)
			} else {
				err = b.stillIn(location)
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("sysdns: restore %s: %w", s.Name, err))
		}
	}
	b.flushAfterRestore()
	return errors.Join(errs...)
}

func (b *servicesBackend) Flush() error { return b.api.Flush() }

func (b *servicesBackend) Watch(onChange func()) (func(), error) {
	if b.watch == nil {
		return func() {}, nil
	}
	return b.watch(onChange)
}

func (b *servicesBackend) Info() Info {
	return Info{Backend: b.Name(), Chain: "macOS", Interfaces: []string{}}
}

// VPNOwnsDNS reports whether a VPN decides the system's DNS.
func (b *servicesBackend) VPNOwnsDNS() bool { return b.api.VPNOwnsDNS() }
