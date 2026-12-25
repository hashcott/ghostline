package app

import (
	"context"
	"time"
)

// The leak watch (Deps.LeakWatch) repeats Connect's leak check while
// connected: on macOS a VPN can take DNS over without changing the services'
// settings, so nothing else would tell.
const (
	reasonDNSLeak = "dnsleak"
	leakTimeout   = 5 * time.Second
	leakFailures  = 2               // in a row, before saying anything
	leakRecheck   = 3 * time.Second // second check after a network change
	leakLookAgain = time.Second     // second check of a Connect
)

// leakState is guarded by opMu.
type leakState struct {
	fails    int
	lastFail time.Time // when the last failure was counted
	code     string    // the warning shown, "" while there is none
}

// vpnOwnsDNS reports whether the backend says a VPN decides the DNS.
func (o *Orchestrator) vpnOwnsDNS() bool {
	d, ok := o.d.DNS.(DNSOwner)
	return ok && d.VPNOwnsDNS()
}

func (o *Orchestrator) currentSession() uint64 {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.session
}

// checkLeak runs one leak check and records it; it reports whether a failure
// was recorded. The lookup runs without opMu (it can take leakTimeout). A
// check that Disconnect cancelled, that outlived its session or that failed
// with no network records nothing.
func (o *Orchestrator) checkLeak(ctx context.Context) bool {
	if !o.d.LeakWatch {
		return false
	}
	ctx, cancel := o.background(ctx)
	defer cancel()
	session := o.currentSession()
	if !o.connected() {
		return false
	}
	started := o.d.Now()
	lctx, lcancel := context.WithTimeout(ctx, leakTimeout)
	defer lcancel()
	ips, saw, err := o.verifyLookup(lctx)
	ok := verifyHit(ips, err) && saw
	code := CodeVerifyLeak
	if !ok {
		// Without a network macOS has no resolver: not a leak.
		if o.d.Online != nil && !o.d.Online() {
			return false
		}
		if o.vpnOwnsDNS() {
			code = CodeVPNOwnsDNS
		}
	}

	o.opMu.Lock()
	defer o.opMu.Unlock()
	if ctx.Err() != nil || session != o.currentSession() || !o.connected() {
		return false
	}
	if ok {
		o.clearLeak()
		return false
	}
	// Overlapping checks see one outage: it counts once.
	if started.Before(o.leak.lastFail) {
		return true
	}
	o.leak.lastFail = o.d.Now()
	o.leak.fails++
	if o.leak.fails >= leakFailures && o.leak.code != code {
		if o.leak.code != "" {
			o.ClearWarning(o.leak.code)
		}
		o.leak.code = code
		o.addReason(reasonDNSLeak)
		o.AddWarning(AppError{Code: code})
		o.log("system", code)
	}
	return true
}

// clearLeak forgets the failures and takes back the warning. Callers hold
// opMu.
func (o *Orchestrator) clearLeak() {
	if o.leak.code != "" {
		o.ClearWarning(o.leak.code)
		o.clearReason(reasonDNSLeak)
	}
	o.leak = leakState{}
}

// checkLeakAfterChange checks after a network change, and once more after
// leakRecheck if that failed. ctx comes from o.background.
func (o *Orchestrator) checkLeakAfterChange(ctx context.Context) {
	if !o.checkLeak(ctx) {
		return
	}
	if o.wait(ctx, leakRecheck) == nil {
		o.checkLeak(ctx)
	}
}

// wait returns nil after d, or ctx's error as soon as ctx ends.
func (o *Orchestrator) wait(ctx context.Context, d time.Duration) error {
	due := make(chan struct{})
	stop := o.d.AfterFunc(d, func() { close(due) })
	defer stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-due:
		return nil
	}
}
