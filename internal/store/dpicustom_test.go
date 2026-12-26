package store_test

import (
	"testing"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

// Older versions could save the custom strategy with no args. The engine
// refuses that at every start, so loading picks the default strategy.
func TestMigrateSettings_EmptyCustomStrategy(t *testing.T) {
	def := store.DefaultSettings().DPI
	s, err := store.MigrateSettings([]byte(`{"version":5,"dpi":{"enabled":true,"engine":"zapret2",
		"zapret2":{"strategy":"custom","customArgs":" ","autoHostlist":true},
		"spoofdpi":{"strategy":"custom","customArgs":""}}}`))
	require.NoError(t, err)
	require.True(t, s.DPI.Enabled)
	require.Equal(t, store.Zapret2Settings{Strategy: def.Zapret2.Strategy, AutoHostlist: true}, s.DPI.Zapret2)
	require.Equal(t, def.SpoofDPI, s.DPI.SpoofDPI)
}

func TestMigrateSettings_KeepsCustomStrategyWithArgs(t *testing.T) {
	s, err := store.MigrateSettings([]byte(`{"version":5,"dpi":{"engine":"zapret2",
		"zapret2":{"strategy":"custom","customArgs":"--lua-desync=multisplit:pos=2"}}}`))
	require.NoError(t, err)
	require.Equal(t, "custom", s.DPI.Zapret2.Strategy)
	require.Equal(t, "--lua-desync=multisplit:pos=2", s.DPI.Zapret2.CustomArgs)
}
