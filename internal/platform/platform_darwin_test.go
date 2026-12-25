package platform

import (
	"testing"

	"github.com/hashcott/ghostline/internal/firewall"
	"github.com/hashcott/ghostline/internal/netid"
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
