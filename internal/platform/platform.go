// Package platform is the one place that picks each OS's implementations.
// Every other package depends on interfaces; New (one per OS file) wires
// them, so supporting another OS means one more platform_<os>.go.
package platform

import (
	"net/netip"
	"time"

	"github.com/hashcott/ghostline/internal/certstore"
	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/zapret2/strategies"
	"github.com/hashcott/ghostline/internal/firewall"
	"github.com/hashcott/ghostline/internal/netid"
	"github.com/hashcott/ghostline/internal/procs"
	"github.com/hashcott/ghostline/internal/secrets"
	"github.com/hashcott/ghostline/internal/startup"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/hashcott/ghostline/internal/sysdns"
	"github.com/hashcott/ghostline/internal/sysproxy"
	"github.com/miekg/dns"
)

// Deps is everything OS-specific Ghostline uses.
type Deps struct {
	// Name is the OS ("windows", "linux", "darwin"), so shared code never asks
	// runtime.GOOS.
	Name string

	Paths store.Paths
	Lock  store.Locker // serialises state.json across processes
	// Socket is the daemon's control socket ("" where there is no daemon).
	Socket string

	DNS      sysdns.Backend // also watches the network
	SysProxy sysproxy.Backend
	Certs    certstore.Store
	Firewall firewall.Manager

	DPIRunner      dpi.Runner
	DPIInterceptor dpi.Interceptor
	// DPIEngines lists the engines this OS can run, with their files.
	DPIEngines func(list func() strategies.List) []dpi.Installed

	// WatchResume reports the machine waking from sleep; nil where the GUI
	// sees it itself (Windows: WM_POWERBROADCAST).
	WatchResume func(onResume func()) (stop func(), err error)
	// WatchSessions reports a user logging in (Linux: logind), so work that
	// waited for their desktop session can run; nil where there is none.
	WatchSessions func(onNew func()) (stop func(), err error)

	Startup       startup.Manager
	StartWatchdog func(pid uint32, start time.Time) (stop func() error, err error)

	UserSecrets    secrets.Protector               // upstream proxy passwords
	MachineSecrets secrets.Protector               // the LAN CA key
	SecureDir      func(dir string) error          // nil: no ACL step on this OS
	OwnedByAdmins  func(path string) (bool, error) // nil: no ownership check on this OS

	NetID         netid.Source
	Procs         procs.Inspector
	AttachConsole func() // lets a GUI binary print to the terminal that started it

	// UsesDaemon is true where a root daemon runs Ghostline and the GUI is
	// its client (Linux from L2 on).
	UsesDaemon bool

	// NoCerts is true where Ghostline has no certificate store (macOS): the
	// DNS server for the LAN and Fake SNI stay off whatever the settings say.
	NoCerts bool
	// LeakWatch repeats Connect's leak check while connected (macOS, where a
	// VPN can take DNS over without changing the services' settings).
	LeakWatch bool
	// RetryRestore repeats a startup restore that failed, every 15 s and on
	// every network change (macOS, where another location's DNS can only be
	// restored once the user switches back to it).
	RetryRestore bool

	// DefaultDPIEngine is the default DPI engine for this OS ("" means zapret2).
	DefaultDPIEngine string
	// DPIBlacklistOnly forces selective blacklist scope without mutating
	// s.DPI.Scope (macOS selective TUN).
	DPIBlacklistOnly bool
	// StrictAutotuneTLS requires every probed site to pass DNS, TCP and TLS
	// during autotune (macOS).
	StrictAutotuneTLS bool
	// EngineProber resolves probe sites through the loopback DNS engine
	// (IPv4 only) instead of the OS resolver (macOS).
	EngineProber bool
	// DPIDNSResponse hooks loopback DNS answers (macOS selective TUN).
	DPIDNSResponse func(qname string, msg *dns.Msg)
	// DPIRouteCheck queries the OS default IPv4 route for DPI lifecycle checks.
	DPIRouteCheck func() (iface, gw string, isVPN bool, err error)
	// SetDPIUpstreamIPs wires the active DNS upstream IP lookup into the DPI
	// interceptor once the orchestrator is constructed.
	SetDPIUpstreamIPs func(fn func() []netip.Addr)
	// KillDPIPID kills an orphaned DPI engine PID recorded in state.json
	// during recovery after verifying its executable path (macOS).
	KillDPIPID func(pid int, engine string) error
}
