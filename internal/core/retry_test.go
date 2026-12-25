package core

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/model"
	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/procs"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/sysdns"
	"github.com/stretchr/testify/require"
)

// stuckDNS fails its first restores, one error each, then works.
type stuckDNS struct {
	sysdns.UnsupportedBackend
	mu       sync.Mutex
	errs     []string
	restores int
	busy     bool
	overlap  bool
	watchErr error
	onChange func()
	after    func() // runs after a restore that worked
}

func (d *stuckDNS) StillOurs(s sysdns.Snapshot) sysdns.Snapshot { return s }

func (d *stuckDNS) Restore(sysdns.Snapshot) []sysdns.RestoreError {
	d.mu.Lock()
	d.overlap = d.overlap || d.busy
	d.busy = true
	d.restores++
	var fail string
	if len(d.errs) > 0 {
		fail, d.errs = d.errs[0], d.errs[1:]
	}
	d.mu.Unlock()
	time.Sleep(time.Millisecond) // room for a second one to overlap
	d.mu.Lock()
	d.busy = false
	d.mu.Unlock()
	if fail != "" {
		return []sysdns.RestoreError{{Target: "Wi-Fi", Err: errors.New(fail)}}
	}
	if d.after != nil {
		d.after()
	}
	return nil
}

func (d *stuckDNS) Watch(f func()) (func(), error) {
	d.onChange = f
	return func() {}, d.watchErr
}

func (d *stuckDNS) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.restores
}

// countLock counts how often the state is locked: each recovery does once.
type countLock struct {
	memLock
	n int
}

func (l *countLock) Lock() error { err := l.memLock.Lock(); l.n++; return err }

func (l *countLock) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.n
}

// adminProcs lets Connect past its first check. live is whether the process
// in state.json is this one's.
type adminProcs struct {
	procs.Unsupported
	live bool
}

func (*adminProcs) IsAdmin() bool                  { return true }
func (p *adminProcs) Alive(uint32, time.Time) bool { return p.live }

type orphan struct {
	*Core
	dns   *stuckDNS
	lock  *countLock
	procs *adminProcs
	log   *bytes.Buffer // read it only once the loops have stopped
}

// newOrphan is a Core that starts after a kill -9, with DNS on loopback. The
// first of errs is the startup restore's.
func newOrphan(t *testing.T, retry bool, dns *stuckDNS) *orphan {
	t.Helper()
	o := &orphan{dns: dns, lock: &countLock{}, procs: &adminProcs{}, log: &bytes.Buffer{}}
	p := testDeps(t)
	p.DNS, p.Lock, p.Procs, p.RetryRestore = dns, o.lock, o.procs, retry
	writeOrphan(t, p)
	c, err := New(Options{Platform: p, Log: slog.New(slog.NewTextHandler(o.log, nil)), Emitter: nopEmitter{}})
	require.NoError(t, err)
	c.retryEvery = time.Millisecond
	o.Core = c
	return o
}

func writeOrphan(t *testing.T, p platform.Deps) {
	t.Helper()
	st := store.CleanState()
	st.Phase, st.PID = store.PhaseDNSSet, 999999999
	st.DNS = sysdns.Snapshot{Backend: "macos", Services: []model.ServiceDNS{{ID: "1", Name: "Wi-Fi"}}}
	require.NoError(t, os.MkdirAll(p.Paths.DataDir, 0o755))
	require.NoError(t, store.WriteJSONAtomic(p.Paths.State, st))
}

// start runs the loops until the returned function has stopped them.
func (o *orphan) start(t *testing.T) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	wait := o.Start(ctx)
	var once sync.Once
	stop = func() { once.Do(func() { cancel(); wait() }) }
	t.Cleanup(stop)
	return stop
}

func (o *orphan) warned() bool {
	for _, w := range o.Orch.Snapshot().Warnings {
		if w.Code == app.CodeRestoreFailed {
			return true
		}
	}
	return false
}

func (o *orphan) phase(t *testing.T) store.Phase {
	t.Helper()
	st, err := store.NewStateStore(o.paths.State, &memLock{}).Load()
	require.NoError(t, err)
	return st.Phase
}

// Nothing needs to change on the network for a failed startup restore to be
// tried again, not even where the watch could not start.
func TestStart_RetriesFailedRestoreUntilItSucceeds(t *testing.T) {
	for name, watchErr := range map[string]error{"watching": nil, "no watch": errors.New("no route socket")} {
		t.Run(name, func(t *testing.T) {
			o := newOrphan(t, true, &stuckDNS{watchErr: watchErr, errs: []string{"scutil a", "scutil a", "scutil b", "scutil b", "scutil a"}})
			require.True(t, o.warned())
			stop := o.start(t)
			require.Eventually(t, func() bool { return !o.warned() }, 5*time.Second, time.Millisecond)
			require.Equal(t, store.PhaseClean, o.phase(t))

			locks := o.lock.count()
			time.Sleep(50 * time.Millisecond)
			require.Equal(t, locks, o.lock.count(), "it stops asking")
			require.Equal(t, 6, o.dns.count())
			stop()
			// The first at startup, then only what is new.
			require.Equal(t, 2, strings.Count(o.log.String(), "scutil a"), o.log)
			require.Equal(t, 1, strings.Count(o.log.String(), "scutil b"), o.log)
			require.Contains(t, o.log.String(), "warning cleared")
		})
	}
}

func TestStart_NetworkChangeRetriesFailedRestore(t *testing.T) {
	o := newOrphan(t, true, &stuckDNS{errs: []string{"scutil a", "scutil a"}})
	o.retryEvery = time.Hour
	o.start(t)
	o.dns.onChange()
	require.True(t, o.warned())
	o.dns.onChange()
	require.False(t, o.warned())
	require.Equal(t, store.PhaseClean, o.phase(t))
	o.dns.onChange()
	require.Equal(t, 3, o.dns.count())
}

func TestStart_RetriesNeverOverlap(t *testing.T) {
	o := newOrphan(t, true, &stuckDNS{errs: slices.Repeat([]string{"no"}, 30)})
	o.start(t)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				o.dns.onChange()
			}
		}()
	}
	wg.Wait()
	require.Eventually(t, func() bool { return !o.warned() }, 5*time.Second, time.Millisecond)
	require.False(t, o.dns.overlap)
	require.Equal(t, 31, o.dns.count())
}

// Once Connect has recorded its own session, a retry leaves DNS alone.
func TestStart_RetryLeavesALiveSessionAlone(t *testing.T) {
	o := newOrphan(t, true, &stuckDNS{errs: []string{"scutil a"}})
	o.procs.live = true
	stop := o.start(t)
	time.Sleep(50 * time.Millisecond)
	stop()
	require.Equal(t, 1, o.dns.count(), "only the startup restore")
	require.Equal(t, store.PhaseDNSSet, o.phase(t))
}

func TestStart_NothingToRetry(t *testing.T) {
	ok := newOrphan(t, true, &stuckDNS{})
	require.Nil(t, ok.retryRestore, "the startup restore worked")

	// Windows and Linux: other layers retry.
	o := newOrphan(t, false, &stuckDNS{errs: []string{"scutil a"}})
	require.Nil(t, o.retryRestore)
	stop := o.start(t)
	o.dns.onChange()
	time.Sleep(20 * time.Millisecond)
	stop()
	require.Equal(t, 1, o.dns.count())
	require.True(t, o.warned())
}

// Connect restores before anything else; the warning of the failed startup
// restore is then no longer true. Windows and Linux keep it as before.
func TestConnect_RestoreClearsTheWarning(t *testing.T) {
	for _, retry := range []bool{true, false} {
		dns := &stuckDNS{errs: []string{"scutil a", "scutil a"}}
		o := newOrphan(t, retry, dns)
		require.Error(t, o.Orch.Connect(context.Background()))
		require.Equal(t, app.CodeRestoreFailed, o.Orch.Snapshot().Error.Code)
		require.True(t, o.warned(), "still not restored")

		ctx, cancel := context.WithCancel(context.Background())
		dns.after = cancel // no scan for servers in a test
		require.Error(t, o.Orch.Connect(ctx))
		require.Equal(t, 3, dns.count())
		require.Equal(t, !retry, o.warned())
	}
}
