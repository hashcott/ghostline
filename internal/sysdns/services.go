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
	Flush() error
	VPNOwnsDNS() bool
}

// servicesBackend points every macOS network service at Ghostline. A
// recorded service is matched only within its own network location: two
// locations can each have a "Wi-Fi".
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
	svcs, err = b.api.Services()
	return location, all, svcs, err
}

// find is the service r records, in r's location: by ID when both have one
// (it survives a rename), else by name.
func find(svcs []service, r model.ServiceDNS) (service, bool) {
	i := slices.IndexFunc(svcs, func(s service) bool {
		if r.ID != "" && s.ID != "" {
			return r.ID == s.ID
		}
		return r.Name == s.Name
	})
	if i < 0 {
		return service{}, false
	}
	return svcs[i], true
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
	location, _, svcs, err := b.current()
	if err != nil {
		return err
	}
	var failed []string
	var errs []error
	for _, r := range s.Services {
		cur, ok := find(svcs, r)
		if r.Location != location || !ok {
			continue
		}
		if err := b.api.SetDNS(cur.Name, loopbackServers(v6)); err != nil {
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
	location, _, svcs, err := b.current()
	if err != nil {
		return s, Snapshot{}, nil, err
	}
	next := s
	next.Services = slices.Clone(s.Services)
	toApply := Snapshot{Backend: s.Backend}
	var changes []Change
	for _, v := range svcs {
		known := slices.ContainsFunc(s.Services, func(r model.ServiceDNS) bool {
			_, ok := find([]service{v}, r)
			return ok && r.Location == location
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

// StillOurs keeps the services still on loopback, those whose DNS cannot be
// read and those of another location (which cannot be read from here). If
// the services cannot be listed, everything is kept.
func (b *servicesBackend) StillOurs(s Snapshot) Snapshot {
	location, _, svcs, err := b.current()
	if err != nil {
		slog.Warn("sysdns: list network services failed; restoring every snapshot", "err", err)
		return s
	}
	out := Snapshot{Backend: s.Backend}
	for _, r := range s.Services {
		if r.Location == location {
			cur, ok := find(svcs, r)
			if !ok {
				continue
			}
			if servers, err := b.api.DNS(cur.Name); err == nil && !loopbackOnly(servers) {
				continue
			}
		}
		out.Services = append(out.Services, r)
	}
	return out
}

// Restore puts back the services that still hold Ghostline's DNS, or whose
// DNS cannot be read. A service of another location that still exists is
// reported, so the caller keeps the snapshot; a deleted location or service
// is skipped.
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
		if r.Location != location {
			if slices.Contains(all, r.Location) {
				out = append(out, RestoreError{Target: r.Name + " (" + r.Location + ")",
					Err: errors.New("its network location is not the current one")})
			}
			continue
		}
		cur, ok := find(svcs, r)
		if !ok {
			continue
		}
		if servers, err := b.api.DNS(cur.Name); err == nil && !loopbackOnly(servers) {
			continue // set by the user, or already restored
		}
		if err := b.set(cur.Name, r.Servers); err != nil {
			out = append(out, RestoreError{Target: r.Name, Err: err})
		}
	}
	b.flushAfterRestore()
	return out
}

// set tries SetDNS three times.
func (b *servicesBackend) set(name string, servers []string) error {
	var err error
	for i := 0; i < 3; i++ {
		if i > 0 {
			b.sleep(200 * time.Millisecond)
		}
		if err = b.api.SetDNS(name, servers); err == nil {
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
// loopback back to not set.
func (b *servicesBackend) RestoreDefault() error {
	svcs, err := b.api.Services()
	if err != nil {
		return err
	}
	var errs []error
	for _, s := range svcs {
		servers, err := b.api.DNS(s.Name)
		if err == nil && loopbackOnly(servers) {
			err = b.set(s.Name, nil)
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
