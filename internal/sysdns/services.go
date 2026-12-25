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
// current network location's services can be read by name and written. It
// manages those with an ID, which macOS gives every service it has saved:
// names repeat across locations and can be taken over.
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

// find is the current service r records, by ID: it survives renaming the
// service or its location.
func find(svcs []service, r model.ServiceDNS) (service, bool) {
	i := slices.IndexFunc(svcs, func(s service) bool { return r.ID != "" && s.ID == r.ID })
	if i < 0 {
		return service{}, false
	}
	return svcs[i], true
}

// pending is why r, by what macOS has saved for it, is still to be restored;
// nil if it is not. It is if that cannot be told: unreadable, or r has no ID
// (only an edited state.json).
func (b *servicesBackend) pending(r model.ServiceDNS) error {
	if r.ID == "" {
		return errors.New("it was recorded without an ID")
	}
	servers, exists, err := b.api.Saved(r.ID)
	if err != nil {
		return fmt.Errorf("it may still be on Ghostline's DNS: %w", err)
	}
	if exists && loopbackOnly(servers) {
		return errors.New("it is still on Ghostline's DNS")
	}
	return nil
}

// loopbackOnly reports whether a DNS list is Ghostline's: not empty and
// nothing but loopback.
func loopbackOnly(servers []string) bool {
	ours := loopbackServers(true)
	return len(servers) > 0 && !slices.ContainsFunc(servers, func(s string) bool { return !slices.Contains(ours, s) })
}

// managed reports whether Snapshot and Reconcile take s on.
func managed(s service) bool {
	if !s.Enabled || s.VPN {
		return false
	}
	if s.ID == "" {
		slog.Warn("sysdns: network service without an ID left alone", "service", s.Name)
		return false
	}
	return true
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

// Snapshot records the enabled services of the current location that have an
// ID, VPNs excepted; there is no adapter choice on macOS.
func (b *servicesBackend) Snapshot(Selection) (Snapshot, error) {
	location, _, svcs, err := b.current()
	if err != nil {
		return Snapshot{}, err
	}
	out := Snapshot{Backend: b.Name()}
	for _, s := range svcs {
		if !managed(s) {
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
	location, _, svcs, err := b.current()
	if err != nil {
		return s, Snapshot{}, nil, err
	}
	next := s
	next.Services = slices.Clone(s.Services)
	toApply := Snapshot{Backend: s.Backend}
	var changes []Change
	for _, v := range svcs {
		known := slices.ContainsFunc(s.Services, func(r model.ServiceDNS) bool { return r.ID == v.ID && v.ID != "" })
		if known || !managed(v) {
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
// kept, and Restore says why.
func (b *servicesBackend) StillOurs(s Snapshot) Snapshot {
	location, _, svcs, err := b.current()
	if err != nil {
		return s
	}
	out := Snapshot{Backend: s.Backend}
	for _, r := range s.Services {
		if cur, ok := find(svcs, r); ok {
			servers, err := b.api.DNS(cur.Name)
			if err == nil && !loopbackOnly(servers) && b.stillIn(location) == nil {
				continue
			}
		} else if b.pending(r) == nil {
			continue
		}
		out.Services = append(out.Services, r)
	}
	return out
}

// Restore puts back the current services that still hold Ghostline's DNS, or
// whose DNS cannot be read. Any other that may still hold it is reported, so
// the caller keeps the snapshot. A failure is only returned, not logged: a
// startup restore is repeated until it succeeds.
func (b *servicesBackend) Restore(s Snapshot) []RestoreError {
	if len(s.Services) == 0 {
		return nil
	}
	var out []RestoreError
	location, _, svcs, err := b.current()
	if err != nil {
		for _, r := range s.Services {
			out = append(out, RestoreError{Target: r.Name, Err: err})
		}
		return out
	}
	wrote := false
	for _, r := range s.Services {
		cur, ok := find(svcs, r)
		if !ok {
			if err := b.pending(r); err != nil {
				out = append(out, RestoreError{Target: r.Name + " (" + r.Location + ")",
					Err: fmt.Errorf("not among the current network location's services: %w", err)})
			}
			continue
		}
		w, err := b.restore(cur.Name, location, r.Servers)
		wrote = wrote || w
		if err == nil {
			// The location can change and change back around the write.
			err = b.pending(r)
		}
		if err != nil {
			out = append(out, RestoreError{Target: r.Name, Err: err})
		}
	}
	if wrote {
		b.flushAfterRestore()
	}
	return out
}

// restore puts servers back on name, unless its DNS is no longer Ghostline's:
// set by the user, or already restored. wrote is whether it tried.
func (b *servicesBackend) restore(name, location string, servers []string) (wrote bool, err error) {
	if cur, err := b.api.DNS(name); err == nil && !loopbackOnly(cur) {
		return false, b.stillIn(location) // what was read may be another location's
	}
	return true, b.set(name, location, servers)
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
	var failed error
	for i := 0; i < 3; i++ {
		if i > 0 {
			b.sleep(200 * time.Millisecond)
		}
		err := b.write(name, location, servers)
		if err == nil {
			if failed != nil {
				slog.Warn("sysdns: restored after a failed attempt", "err", failed, "service", name, "attempt", i+1)
			}
			return nil
		}
		failed = err
	}
	return failed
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
	wrote := false
	var errs []error
	for _, s := range svcs {
		if s.VPN {
			continue
		}
		servers, err := b.api.DNS(s.Name)
		if err == nil {
			if loopbackOnly(servers) {
				wrote = true
				err = b.set(s.Name, location, nil)
			} else {
				err = b.stillIn(location)
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("sysdns: restore %s: %w", s.Name, err))
		}
	}
	if wrote {
		b.flushAfterRestore()
	}
	if errs == nil && len(all) > 1 {
		slog.Warn("sysdns: services of other network locations may still be on loopback; only the current one was restored",
			"location", location)
	}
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
