package core

import (
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/hashcott/ghostline/internal/dpi"
	"github.com/hashcott/ghostline/internal/dpi/spoofdpi"
	"github.com/hashcott/ghostline/internal/dpi/zapret2"
	"github.com/hashcott/ghostline/internal/dpi/zapret2/strategies"
	"github.com/stretchr/testify/require"
)

func TestDPIInfo_FromEngines(t *testing.T) {
	z := zapret2.New(func() strategies.List { return strategies.List{} })
	got := dpiInfo([]dpi.Engine{z}, dpi.InterceptorInfo{Mechanism: "m", AVExclusions: true, HasAutoHostlist: true})
	require.Equal(t, app.DPIInfo{Engines: []app.DPIEngineInfo{{ID: "zapret2", Exe: z.Exe()}}, Mechanism: "m", AVExclusions: true, HasAutoHostlist: true}, got)
}

func TestDPIInfo_SpoofDPIIncludesGroupsAndScopeLocked(t *testing.T) {
	s := spoofdpi.New()
	got := dpiInfo([]dpi.Engine{s}, dpi.InterceptorInfo{
		Mechanism:       "Selective TUN (utun)",
		AVExclusions:    false,
		ScopeLocked:     true,
		HasAutoHostlist: false,
	})
	require.Equal(t, []app.DPIEngineInfo{{ID: "spoofdpi", Exe: "spoofdpi"}}, got.Engines)
	require.Equal(t, "Selective TUN (utun)", got.Mechanism)
	require.False(t, got.AVExclusions)
	require.True(t, got.ScopeLocked)
	require.False(t, got.HasAutoHostlist)
	require.Len(t, got.Groups, 4)
	require.Equal(t, "steam", got.Groups[0].ID)
}
