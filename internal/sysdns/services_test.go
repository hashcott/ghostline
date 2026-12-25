package sysdns

import (
	"bytes"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/model"
	"github.com/stretchr/testify/require"
)

// fakeServices is macOS: network locations, each with its services and
// their DNS lists. Every SetDNS attempt is logged in writes.
type fakeServices struct {
	current  string
	services map[string][]service           // by location
	dns      map[string]map[string][]string // location, then service name
	failSet  []string                       // names SetDNS fails on
	failRead []string                       // names DNS fails on
	listErr  error                          // Services fails
	locErr   error                          // Locations fails
	savedErr error                          // Saved fails
	writes   []string
	flushes  int
	sleeps   []time.Duration
	vpn      bool
	// Run once inside the call, before it does anything: the user acting
	// in the middle of an operation.
	onServices, onDNS, onSet func()
	afterSet                 func() // the same, after a successful write
}

func once(hook *func()) {
	if h := *hook; h != nil {
		*hook = nil
		h()
	}
}

// newFakeServices has one location, "Home": Wi-Fi with two servers,
// Ethernet not set, a VPN and a disabled service.
func newFakeServices() *fakeServices {
	return &fakeServices{
		current: "Home",
		services: map[string][]service{"Home": {
			{ID: "1", Name: "Wi-Fi", Enabled: true},
			{ID: "2", Name: "Ethernet", Enabled: true},
			{ID: "3", Name: "Corp VPN", Enabled: true, VPN: true},
			{ID: "4", Name: "Old"},
		}},
		dns: map[string]map[string][]string{"Home": {
			"Wi-Fi":    {"2606:4700:4700::1111", "1.1.1.1"},
			"Corp VPN": {"10.0.0.1"},
			"Old":      {"9.9.9.9"},
		}},
	}
}

// addOffice adds a second location with its own "Wi-Fi".
func (f *fakeServices) addOffice() {
	f.services["Office"] = []service{{ID: "9", Name: "Wi-Fi", Enabled: true}}
	f.dns["Office"] = map[string][]string{"Wi-Fi": {"127.0.0.1"}}
}

func (f *fakeServices) Services() ([]service, error) {
	once(&f.onServices)
	return slices.Clone(f.services[f.current]), f.listErr
}

func (f *fakeServices) Locations() (string, []string, error) {
	var all []string
	for l := range f.services {
		all = append(all, l)
	}
	return f.current, all, f.locErr
}

func (f *fakeServices) DNS(name string) ([]string, error) {
	once(&f.onDNS)
	if slices.Contains(f.failRead, name) {
		return nil, errors.New("read failed")
	}
	return slices.Clone(f.dns[f.current][name]), nil
}

func (f *fakeServices) SetDNS(name string, servers []string) error {
	once(&f.onSet)
	f.writes = append(f.writes, name+"="+strings.Join(servers, ","))
	if slices.Contains(f.failSet, name) {
		return errors.New("set failed")
	}
	f.dns[f.current][name] = slices.Clone(servers)
	once(&f.afterSet)
	return nil
}

func (f *fakeServices) Saved(id string) ([]string, bool, error) {
	for location, svcs := range f.services {
		for _, s := range svcs {
			if s.ID == id {
				return slices.Clone(f.dns[location][s.Name]), true, f.savedErr
			}
		}
	}
	return nil, false, f.savedErr
}

// rename renames a location, which stays the current one if it was.
func (f *fakeServices) rename(from, to string) {
	f.services[to], f.dns[to] = f.services[from], f.dns[from]
	delete(f.services, from)
	delete(f.dns, from)
	if f.current == from {
		f.current = to
	}
}

func (f *fakeServices) Flush() error     { f.flushes++; return nil }
func (f *fakeServices) VPNOwnsDNS() bool { return f.vpn }

func newTestServices(f *fakeServices) Backend {
	return newServices(f, func(d time.Duration) { f.sleeps = append(f.sleeps, d) }, nil)
}

// connect snapshots and applies, then forgets the writes.
func connect(t *testing.T, f *fakeServices) (Backend, Snapshot) {
	t.Helper()
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	require.NoError(t, b.Apply(s, true))
	f.writes = nil
	return b, s
}

func targets(errs []RestoreError) []string {
	var out []string
	for _, e := range errs {
		out = append(out, e.Target)
	}
	return out
}

func TestServices_RoundTripKeepsOrderAndNotSet(t *testing.T) {
	f := newFakeServices()
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{Mode: "manual", IDs: []string{"3"}})
	require.NoError(t, err)
	require.Equal(t, Snapshot{Backend: "macos", Services: []model.ServiceDNS{
		{ID: "1", Name: "Wi-Fi", Location: "Home", Servers: []string{"2606:4700:4700::1111", "1.1.1.1"}},
		{ID: "2", Name: "Ethernet", Location: "Home"},
	}}, s)
	require.Empty(t, f.writes)

	require.NoError(t, b.Apply(s, true))
	require.Equal(t, []string{"Wi-Fi=127.0.0.1,::1", "Ethernet=127.0.0.1,::1"}, f.writes)

	f.writes = nil
	require.NoError(t, b.Apply(s, false))
	require.Equal(t, []string{"Wi-Fi=127.0.0.1", "Ethernet=127.0.0.1"}, f.writes)

	f.writes = nil
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"Wi-Fi=2606:4700:4700::1111,1.1.1.1", "Ethernet="}, f.writes)
	require.Equal(t, 1, f.flushes)
}

func TestServices_SnapshotNeverRecordsLoopback(t *testing.T) {
	f := newFakeServices()
	f.dns["Home"]["Wi-Fi"] = []string{"127.0.0.1"}
	f.dns["Home"]["Ethernet"] = []string{"::1", "127.0.0.1"}
	s, err := newTestServices(f).Snapshot(Selection{})
	require.NoError(t, err)
	require.Len(t, s.Services, 2)
	require.Empty(t, s.Services[0].Servers)
	require.Empty(t, s.Services[1].Servers)
}

func TestServices_SnapshotWithoutServicesFails(t *testing.T) {
	f := newFakeServices()
	f.services["Home"] = f.services["Home"][2:] // only the VPN and the disabled one
	_, err := newTestServices(f).Snapshot(Selection{})
	require.Error(t, err)

	f = newFakeServices()
	f.failRead = []string{"Ethernet"} // nothing to restore it to
	_, err = newTestServices(f).Snapshot(Selection{})
	require.Error(t, err)
}

func TestServices_ReconcileRecordsOnlyNew(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.services["Home"] = append(f.services["Home"], service{ID: "5", Name: "USB LAN", Enabled: true})
	f.dns["Home"]["USB LAN"] = []string{"8.8.4.4"}

	next, toApply, changes, err := b.Reconcile(s, Selection{})
	require.NoError(t, err)
	added := model.ServiceDNS{ID: "5", Name: "USB LAN", Location: "Home", Servers: []string{"8.8.4.4"}}
	require.Equal(t, append(slices.Clone(s.Services), added), next.Services)
	require.Equal(t, Snapshot{Backend: "macos", Services: []model.ServiceDNS{added}}, toApply)
	require.Equal(t, []Change{{Target: "USB LAN", Added: true}}, changes)
	require.Len(t, s.Services, 2, "s is not changed")
	require.Empty(t, f.writes)

	// Another location's "Wi-Fi" is new, though its name is recorded.
	f.addOffice()
	f.current = "Office"
	_, toApply, _, err = b.Reconcile(next, Selection{})
	require.NoError(t, err)
	require.Equal(t, []model.ServiceDNS{{ID: "9", Name: "Wi-Fi", Location: "Office"}}, toApply.Services)

	f.listErr = errors.New("no list")
	got, toApply, changes, err := b.Reconcile(s, Selection{})
	require.Error(t, err)
	require.Equal(t, s, got)
	require.True(t, toApply.Empty())
	require.Empty(t, changes)
	require.Empty(t, f.writes)
}

func TestServices_ApplyNamesFailures(t *testing.T) {
	f := newFakeServices()
	f.failSet = []string{"Ethernet"}
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	var ae *ApplyError
	require.ErrorAs(t, b.Apply(s, true), &ae)
	require.Equal(t, []string{"Ethernet"}, ae.Failed)
	require.Equal(t, []string{"127.0.0.1", "::1"}, f.dns["Home"]["Wi-Fi"])
}

func TestServices_ApplySkipsAnotherLocation(t *testing.T) {
	f := newFakeServices()
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	f.addOffice()
	f.current = "Office"
	require.NoError(t, b.Apply(s, true))
	require.Empty(t, f.writes)
}

func TestServices_RestoreByIDAfterRename(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.services["Home"][0].Name = "Home"
	f.dns["Home"]["Home"] = f.dns["Home"]["Wi-Fi"]
	delete(f.dns["Home"], "Wi-Fi")
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"Home=2606:4700:4700::1111,1.1.1.1", "Ethernet="}, f.writes)
}

func TestServices_RestoresDisabledService(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.services["Home"][0].Enabled = false
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"2606:4700:4700::1111", "1.1.1.1"}, f.dns["Home"]["Wi-Fi"])
}

func TestServices_RestoreKeepsUserChange(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.dns["Home"]["Wi-Fi"] = []string{"8.8.8.8"}
	f.dns["Home"]["Ethernet"] = nil
	require.Empty(t, b.Restore(s))
	require.Empty(t, f.writes)
}

func TestServices_RestoreWritesWhenUnreadable(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.failRead = []string{"Wi-Fi"}
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"Wi-Fi=2606:4700:4700::1111,1.1.1.1", "Ethernet="}, f.writes)
}

func TestServices_RestoreTriesThreeTimes(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.failSet = []string{"Wi-Fi"}
	require.Equal(t, []string{"Wi-Fi"}, targets(b.Restore(s)))
	wifi := "Wi-Fi=2606:4700:4700::1111,1.1.1.1"
	require.Equal(t, []string{wifi, wifi, wifi, "Ethernet="}, f.writes)
	require.Equal(t, []time.Duration{200 * time.Millisecond, 200 * time.Millisecond}, f.sleeps)
	require.Equal(t, 1, f.flushes)
}

func TestServices_RestoreWithoutListReportsAll(t *testing.T) {
	for _, fail := range []func(*fakeServices){
		func(f *fakeServices) { f.listErr = errors.New("no list") },
		func(f *fakeServices) { f.locErr = errors.New("no locations") },
	} {
		f := newFakeServices()
		b, s := connect(t, f)
		fail(f)
		require.Equal(t, []string{"Wi-Fi", "Ethernet"}, targets(b.Restore(s)))
		require.Empty(t, f.writes)
		require.Equal(t, s, b.StillOurs(s))
	}
}

func TestServices_RestoreNamesAnotherLocation(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	s.Services = s.Services[:1]
	f.addOffice()
	f.current = "Office"
	require.Equal(t, []string{"Wi-Fi (Home)"}, targets(b.Restore(s)))
	require.Empty(t, f.writes, "Office's Wi-Fi is another service")

	delete(f.services, "Home")
	require.Empty(t, b.Restore(s), "location deleted")
	require.Empty(t, f.writes)

	f = newFakeServices()
	b, s = connect(t, f)
	f.services["Home"] = f.services["Home"][1:]
	require.Empty(t, b.Restore(s), "service deleted")
	require.Equal(t, []string{"Ethernet="}, f.writes)
}

// bothLocations connects in Home, then switches to Office, where
// reconciling records and applies Office's own "Wi-Fi".
func bothLocations(t *testing.T) (*fakeServices, Backend, Snapshot) {
	t.Helper()
	f := newFakeServices()
	f.addOffice()
	f.dns["Office"]["Wi-Fi"] = []string{"4.4.4.4"}
	b, s := connect(t, f)
	f.current = "Office"
	next, toApply, _, err := b.Reconcile(s, Selection{})
	require.NoError(t, err)
	require.NoError(t, b.Apply(toApply, false))
	f.writes = nil
	return f, b, next
}

// A retry skips what is already restored and keeps naming what is not.
func TestServices_RestoreRetried(t *testing.T) {
	f, b, s := bothLocations(t)
	home := []string{"Wi-Fi (Home)", "Ethernet (Home)"}
	require.Equal(t, home, targets(b.Restore(s)))
	require.Equal(t, []string{"Wi-Fi=4.4.4.4"}, f.writes)

	f.writes = nil
	require.Equal(t, home, targets(b.Restore(b.StillOurs(s))))
	require.Empty(t, f.writes)
}

func TestServices_RestoreEndsAfterEachLocation(t *testing.T) {
	f, b, s := bothLocations(t)
	require.Equal(t, []string{"Wi-Fi (Home)", "Ethernet (Home)"}, targets(b.Restore(s)))
	require.Equal(t, []string{"Wi-Fi=4.4.4.4"}, f.writes)

	f.writes, f.current = nil, "Home"
	require.Empty(t, b.Restore(b.StillOurs(s)))
	require.Equal(t, []string{"Wi-Fi=2606:4700:4700::1111,1.1.1.1", "Ethernet="}, f.writes)
}

// What Saved cannot read is still to restore.
func TestServices_RestoreKeepsUnreadableSaved(t *testing.T) {
	f, b, s := bothLocations(t)
	b.Restore(s)
	f.current, f.savedErr, f.writes = "Home", errors.New("no preferences"), nil
	require.Equal(t, []string{"Wi-Fi", "Ethernet", "Wi-Fi (Office)"}, targets(b.Restore(s)))
	require.Len(t, b.StillOurs(s).Services, 1, "Home's are restored, Office's is unknown")
}

func TestServices_RenamedLocationIsRestored(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	f.rename("Home", "House")

	next, toApply, changes, err := b.Reconcile(s, Selection{})
	require.NoError(t, err)
	require.Equal(t, s.Services, next.Services, "the same services")
	require.True(t, toApply.Empty())
	require.Empty(t, changes)
	require.NoError(t, b.Apply(s, false))
	require.Equal(t, []string{"Wi-Fi=127.0.0.1", "Ethernet=127.0.0.1"}, f.writes)
	require.Equal(t, s, b.StillOurs(s))

	f.writes = nil
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"Wi-Fi=2606:4700:4700::1111,1.1.1.1", "Ethernet="}, f.writes)
}

// macOS gives every service an ID, so one without is never managed.
func TestServices_ServiceWithoutIDIsLeftAlone(t *testing.T) {
	f := newFakeServices()
	f.services["Home"][1].ID = "" // Ethernet
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	require.Len(t, s.Services, 1)
	require.Equal(t, "Wi-Fi", s.Services[0].Name)
	require.NoError(t, b.Apply(s, false))

	next, toApply, changes, err := b.Reconcile(s, Selection{})
	require.NoError(t, err)
	require.Equal(t, s.Services, next.Services)
	require.True(t, toApply.Empty())
	require.Empty(t, changes)
	require.Equal(t, []string{"Wi-Fi=127.0.0.1"}, f.writes)

	f.services["Home"][0].ID = "" // none left with an ID
	_, err = b.Snapshot(Selection{})
	require.Error(t, err)
}

// Only an edited state.json has a record without an ID: it is reported and
// kept, and written nowhere.
func TestServices_RecordWithoutIDIsReported(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	s.Services = s.Services[:1]
	s.Services[0].ID = ""
	require.NoError(t, b.Apply(s, false))
	require.Equal(t, []string{"Wi-Fi (Home)"}, targets(b.Restore(s)))
	require.Equal(t, s, b.StillOurs(s))
	require.Empty(t, f.writes)
}

func TestServices_NameOfRenamedServiceTakenByOneWithoutID(t *testing.T) {
	f := newFakeServices()
	b, s := connect(t, f)
	s.Services = s.Services[:1]
	f.services["Home"] = []service{{Name: "Wi-Fi", Enabled: true}, {ID: "1", Name: "Main", Enabled: true}}
	f.dns["Home"]["Main"] = f.dns["Home"]["Wi-Fi"]
	f.dns["Home"]["Wi-Fi"] = []string{"127.0.0.1"}

	_, _, changes, err := b.Reconcile(s, Selection{})
	require.NoError(t, err)
	require.Empty(t, changes)
	require.Empty(t, b.Restore(s))
	require.Equal(t, []string{"Main=2606:4700:4700::1111,1.1.1.1"}, f.writes)
}

func TestServices_SameNameInDeletedLocation(t *testing.T) {
	for deleted, want := range map[string]string{
		"Home":   "Wi-Fi=4.4.4.4",
		"Office": "Wi-Fi=2606:4700:4700::1111,1.1.1.1",
	} {
		f, b, s := bothLocations(t)
		s.Services = []model.ServiceDNS{s.Services[0], s.Services[2]} // the two "Wi-Fi"
		delete(f.services, deleted)
		if deleted == "Office" {
			f.current = "Home"
		}
		require.Empty(t, b.Restore(b.StillOurs(s)), deleted)
		require.Equal(t, []string{want}, f.writes, deleted)
	}
}

// switchOffice adds an Office whose services have the names of Home's.
func switchOffice(f *fakeServices) func() {
	f.services["Office"] = []service{{ID: "9", Name: "Wi-Fi", Enabled: true}, {ID: "10", Name: "Ethernet", Enabled: true}}
	f.dns["Office"] = map[string][]string{"Wi-Fi": {"4.4.4.4"}}
	return func() { f.current = "Office" }
}

func TestServices_ApplyStopsWhenLocationSwitches(t *testing.T) {
	f := newFakeServices()
	b := newTestServices(f)
	s, err := b.Snapshot(Selection{})
	require.NoError(t, err)
	move := switchOffice(f)
	f.onSet = func() { f.onSet = move } // before the second write
	var ae *ApplyError
	require.ErrorAs(t, b.Apply(s, false), &ae)
	require.Equal(t, []string{"Ethernet"}, ae.Failed)

	// Switched during the first write: it failed too, and nothing more is
	// written.
	f.current, f.writes = "Home", nil
	f.onSet = move
	require.ErrorAs(t, b.Apply(s, false), &ae)
	require.Equal(t, []string{"Wi-Fi=127.0.0.1"}, f.writes)
	require.Equal(t, []string{"Wi-Fi", "Ethernet"}, ae.Failed)
}

func TestServices_RestoreReportsLocationSwitch(t *testing.T) {
	// While reading the first service: Office's list is not Home's.
	f := newFakeServices()
	b, s := connect(t, f)
	f.onDNS = switchOffice(f)
	require.Equal(t, []string{"Wi-Fi", "Ethernet"}, targets(b.Restore(s)))
	require.Empty(t, f.writes)

	// While listing.
	f.current = "Home"
	f.onServices = switchOffice(f)
	require.Equal(t, []string{"Wi-Fi", "Ethernet"}, targets(b.Restore(s)))
	require.Empty(t, f.writes)

	// After the read and the check: the write lands in Office.
	f = newFakeServices()
	b, s = connect(t, f)
	f.onSet = switchOffice(f)
	require.Equal(t, []string{"Wi-Fi", "Ethernet"}, targets(b.Restore(s)))
	require.Len(t, f.writes, 1)
	require.Equal(t, []string{"127.0.0.1", "::1"}, f.dns["Home"]["Wi-Fi"])

	// There and back around the write: only what macOS has saved for the
	// service shows that it was missed.
	f = newFakeServices()
	b, s = connect(t, f)
	f.onSet = switchOffice(f)
	f.afterSet = func() { f.current = "Home" }
	require.Equal(t, []string{"Wi-Fi"}, targets(b.Restore(s)))
	require.Equal(t, []string{"127.0.0.1", "::1"}, f.dns["Home"]["Wi-Fi"])
	require.Empty(t, f.dns["Home"]["Ethernet"])
}

func TestServices_LocationSwitchIsNotRecordedOrTrusted(t *testing.T) {
	f := newFakeServices()
	f.onDNS = switchOffice(f)
	_, err := newTestServices(f).Snapshot(Selection{})
	require.Error(t, err, "that was Office's DNS")

	f = newFakeServices()
	b, s := connect(t, f)
	f.onDNS = switchOffice(f)
	require.Equal(t, s, b.StillOurs(s))

	f = newFakeServices()
	b, _ = connect(t, f)
	f.onDNS = switchOffice(f)
	require.Error(t, b.RestoreDefault())
	require.Empty(t, f.writes)
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var log bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &log
}

// A failed startup restore is repeated every 15 s: what fails is in the error
// for the caller to log once, and the DNS cache is flushed only after a write.
func TestServices_FailedRestoreIsQuiet(t *testing.T) {
	log := captureLog(t)
	f, b, s := bothLocations(t)
	b.Restore(s) // Office's; Home's are left
	f.flushes = 0
	require.Len(t, b.Restore(b.StillOurs(s)), 2)
	require.Zero(t, f.flushes, "nothing was written")

	f.savedErr = errors.New("no preferences")
	errs := b.Restore(b.StillOurs(s))
	require.ErrorContains(t, errs[0], "no preferences")

	f.current, f.savedErr, f.failSet = "Home", nil, []string{"Wi-Fi"}
	errs = b.Restore(b.StillOurs(s))
	require.Len(t, errs, 1)
	require.ErrorContains(t, errs[0], "set failed")
	require.Equal(t, 1, f.flushes)

	f.listErr = errors.New("no list")
	require.ErrorContains(t, b.Restore(b.StillOurs(s))[0], "no list")
	require.ErrorContains(t, b.RestoreDefault(), "no list")
	f.listErr, f.dns["Home"]["Wi-Fi"] = nil, []string{"127.0.0.1"}
	require.ErrorContains(t, b.RestoreDefault(), "set failed")
	require.Empty(t, log.String())
}

// An attempt that failed before one that did not is worth a line.
func TestServices_RestoreLogsRecoveredAttempt(t *testing.T) {
	log := captureLog(t)
	f := newFakeServices()
	b, s := connect(t, f)
	f.failSet = []string{"Wi-Fi"}
	f.onSet = func() { f.onSet = func() { f.failSet = nil } } // the second attempt works
	require.Empty(t, b.Restore(s))
	require.Equal(t, 1, strings.Count(log.String(), "set failed"))
}

func TestServices_RestoreDefaultSkipsVPNAndWarnsOfOtherLocations(t *testing.T) {
	log := captureLog(t)
	f := newFakeServices()
	f.failRead = []string{"Corp VPN"}
	require.NoError(t, newTestServices(f).RestoreDefault())
	require.Empty(t, log.String())

	f.failRead, f.dns["Home"]["Corp VPN"] = nil, []string{"127.0.0.1"}
	f.addOffice()
	require.NoError(t, newTestServices(f).RestoreDefault())
	require.Empty(t, f.writes)
	require.Contains(t, log.String(), "other network locations")
}

func TestServices_StillOurs(t *testing.T) {
	f := newFakeServices()
	f.addOffice()
	f.services["Home"] = append(f.services["Home"],
		service{ID: "5", Name: "USB LAN", Enabled: true}, service{ID: "6", Name: "Dock", Enabled: true})
	b, s := connect(t, f)
	s.Services = append(s.Services, model.ServiceDNS{ID: "9", Name: "Wi-Fi", Location: "Office"})
	f.dns["Home"]["Ethernet"] = []string{"8.8.8.8"} // the user's
	f.failRead = []string{"USB LAN"}
	f.services["Home"] = f.services["Home"][:5] // Dock deleted
	// Another location's service that is no longer on loopback.
	f.services["Office"] = append(f.services["Office"], service{ID: "10", Name: "LAN", Enabled: true})
	s.Services = append(s.Services, model.ServiceDNS{ID: "10", Name: "LAN", Location: "Office"})

	got := b.StillOurs(s)
	require.Equal(t, "macos", got.Backend)
	require.Equal(t, []model.ServiceDNS{s.Services[0], s.Services[2], s.Services[4]}, got.Services)
	require.Empty(t, f.writes)
}

func TestServices_RestoreDefaultClearsEveryLoopbackService(t *testing.T) {
	f := newFakeServices()
	f.dns["Home"]["Wi-Fi"] = []string{"127.0.0.1", "::1"}
	f.dns["Home"]["Old"] = []string{"127.0.0.1"}
	b := newTestServices(f)
	require.NoError(t, b.RestoreDefault())
	require.Equal(t, []string{"Wi-Fi=", "Old="}, f.writes)
	require.Equal(t, 1, f.flushes)

	// What cannot be read or set is an error, so recovery tries again.
	f.failRead = []string{"Wi-Fi"}
	require.ErrorContains(t, b.RestoreDefault(), "Wi-Fi")
	f.failRead, f.failSet = nil, []string{"Old"}
	f.dns["Home"]["Old"] = []string{"127.0.0.1"}
	require.ErrorContains(t, b.RestoreDefault(), "Old")
	f.listErr = errors.New("no list")
	require.Error(t, b.RestoreDefault())
}

func TestServices_Describes(t *testing.T) {
	f := newFakeServices()
	f.vpn = true
	b := newTestServices(f)
	require.Equal(t, "macos", b.Name())
	require.Equal(t, Info{Backend: "macos", Chain: "macOS", Interfaces: []string{}}, b.Info())
	require.True(t, b.(interface{ VPNOwnsDNS() bool }).VPNOwnsDNS())
	require.NoError(t, b.Flush())
	require.Equal(t, 1, f.flushes)
	stop, err := b.Watch(func() {})
	require.NoError(t, err)
	stop()
}
