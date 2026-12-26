package platform

import (
	"testing"

	"github.com/hashcott/ghostline/internal/firewall"
	"github.com/hashcott/ghostline/internal/netid"
	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

// Wiring only, checked as values: New touches nothing, and the real DNS
// backend must never be called from a test.
func TestNew_DarwinLayout(t *testing.T) {
	d, err := New("/Library/Application Support/Ghostline/bin/ghostlined")
	require.NoError(t, err)
	require.Equal(t, "/Library/Application Support/Ghostline/data", d.Paths.DataDir)
	require.Equal(t, "/Library/Application Support/Ghostline/bin", d.Paths.BinDir)
	require.Equal(t, "/Library/Logs/Ghostline", d.Paths.LogDir)
	require.Equal(t, "/var/run/ghostline/state.lock", d.Lock.(*fileLock).path)
	require.Equal(t, "/var/run/ghostline/ctl.sock", d.Socket)
	require.True(t, d.NoCerts)
	require.True(t, d.LeakWatch)
	require.True(t, d.RetryRestore)
	require.NotNil(t, d.WatchResume)
	require.True(t, d.SysProxy.Info().Supported)
	require.NotNil(t, d.Firewall)
	_, fwUnsupported := d.Firewall.(firewall.Unsupported)
	require.False(t, fwUnsupported)
	require.NotNil(t, d.NetID)
	_, nidUnsupported := d.NetID.(netid.Unsupported)
	require.False(t, nidUnsupported)

	// SpoofDPI selective TUN wiring.
	require.Equal(t, store.EngineSpoofDPI, d.DefaultDPIEngine)
	require.True(t, d.DPIBlacklistOnly)
	require.True(t, d.StrictAutotuneTLS)
	require.True(t, d.EngineProber)
	require.NotNil(t, d.DPIDNSResponse)
	require.NotNil(t, d.DPIRouteCheck)
	require.NotNil(t, d.SetDPIUpstreamIPs)
	require.NotNil(t, d.KillDPIPID)

	engines := d.DPIEngines(nil)
	require.Len(t, engines, 1)
	require.Equal(t, store.EngineSpoofDPI, engines[0].Engine.ID())
	require.NotNil(t, engines[0].Assets)

	icInfo := d.DPIInterceptor.Info()
	require.Equal(t, "Selective TUN (utun)", icInfo.Mechanism)
	require.True(t, icInfo.ScopeLocked)
	require.False(t, icInfo.AVExclusions)
	require.False(t, icInfo.HasAutoHostlist)
}

func TestNewDev_DarwinLayout(t *testing.T) {
	d, err := NewDev(t.TempDir())
	require.NoError(t, err)
	require.True(t, d.SysProxy.Info().Supported)
	require.NotNil(t, d.Firewall)
	_, fwUnsupported := d.Firewall.(firewall.Unsupported)
	require.False(t, fwUnsupported)
	require.NotNil(t, d.NetID)
	_, nidUnsupported := d.NetID.(netid.Unsupported)
	require.False(t, nidUnsupported)
}
