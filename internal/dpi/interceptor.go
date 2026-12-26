package dpi

import "time"

// Interceptor sets up, checks and removes the packet capture an engine
// runs behind: the WinDivert driver on Windows, an nftables queue on Linux,
// or a selective TUN router on macOS.
type Interceptor interface {
	// Prepare runs before the engine starts, once its files and lists are
	// in dir.
	Prepare(dir string) error
	// Ready reports whether the engine (pid) is capturing packets.
	Ready(pid int) bool
	// Cleanup runs after the engine stops and during recovery; nothing to
	// remove is not an error.
	Cleanup() error
	Info() InterceptorInfo
}

// InterceptorInfo describes the capture for the UI.
type InterceptorInfo struct {
	Mechanism       string `json:"mechanism"`
	AVExclusions    bool   `json:"avExclusions"`    // antivirus exclusions matter (Windows)
	ScopeLocked     bool   `json:"scopeLocked"`     // traffic scope is always blacklist (macOS selective TUN)
	HasAutoHostlist bool   `json:"hasAutoHostlist"` // auto-hostlist is supported
}

// InterceptorStatus reports live capture state for the UI (e.g. active TUN
// interface name and number of installed host routes).
type InterceptorStatus struct {
	TUN    string `json:"tun"`
	Routes int    `json:"routes"`
}

// Optional interfaces checked by Manager via type assertion.

type readyWaiter interface {
	ReadyTimeout() time.Duration
}

type readyErrorer interface {
	ReadyErr() error
}

type listRefresher interface {
	RefreshBlacklist(path string) error
}

type statusReporter interface {
	Status() InterceptorStatus
}

// NoInterceptor is the Interceptor for an OS without packet capture yet.
type NoInterceptor struct{}

func (NoInterceptor) Prepare(string) error  { return nil }
func (NoInterceptor) Ready(int) bool        { return true }
func (NoInterceptor) Cleanup() error        { return nil }
func (NoInterceptor) Info() InterceptorInfo { return InterceptorInfo{} }
