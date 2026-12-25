package platform

import (
	"os"
	"path/filepath"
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
)

// Default directories of the macOS daemon.
const (
	daemonDataDir = "/Library/Application Support/Ghostline/data"
	daemonLogDir  = "/Library/Logs/Ghostline"
	daemonRunDir  = "/var/run/ghostline"
)

// New wires the macOS daemon. DNS, system proxy, firewall, network identity
// and processes are real; certificates and the DPI engine are not offered yet.
func New(exe string) (Deps, error) {
	return newDarwin(exe, daemonDataDir, daemonLogDir, daemonRunDir)
}

// NewDev lays the daemon out under dir, for development and tests that
// run without root.
func NewDev(dir string) (Deps, error) {
	return newDarwin("", filepath.Join(dir, "data"), filepath.Join(dir, "log"), filepath.Join(dir, "run"))
}

// ClientSocket is the socket the GUI connects to: $GHOSTLINE_SOCKET for
// development, otherwise the daemon's.
func ClientSocket() string {
	if s := os.Getenv("GHOSTLINE_SOCKET"); s != "" {
		return s
	}
	return filepath.Join(daemonRunDir, "ctl.sock")
}

func newDarwin(exe, dataDir, logDir, runDir string) (Deps, error) {
	paths := store.PathsIn(dataDir, logDir)
	paths.BinDir = filepath.Join(filepath.Dir(dataDir), "bin") // outside data/ (0700)
	secretKey := secrets.NewFileKey(filepath.Join(dataDir, "secret.key"))
	return Deps{
		Name:   "darwin",
		Paths:  paths,
		Lock:   newFileLock(filepath.Join(runDir, "state.lock")),
		Socket: filepath.Join(runDir, "ctl.sock"),

		DNS:      sysdns.NewMacOS(),
		SysProxy: sysproxy.NewMacOS(),
		Certs:    certstore.Unsupported{},
		Firewall: firewall.NewMacOS(exe, paths.DataDir),

		DPIRunner:      dpi.UnsupportedRunner{},
		DPIInterceptor: dpi.NoInterceptor{},
		DPIEngines:     func(func() strategies.List) []dpi.Installed { return nil },

		// launchd runs the daemon and restarts it, so Connect's safety step
		// has nothing to start.
		Startup: startup.ServiceManaged{},
		StartWatchdog: func(uint32, time.Time) (func() error, error) {
			return func() error { return nil }, nil
		},

		UserSecrets:    secretKey,
		MachineSecrets: secretKey,

		NetID:         netid.NewMacOS(),
		Procs:         procs.NewDarwin(),
		AttachConsole: func() {},
		UsesDaemon:    true,

		WatchResume:  watchResume,
		NoCerts:      true,
		LeakWatch:    true,
		RetryRestore: true,
	}, nil
}
