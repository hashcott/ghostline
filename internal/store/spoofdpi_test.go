package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

func TestMigrateSettings_PreservesSpoofDPI(t *testing.T) {
	raw := []byte(`{
		"version": 5,
		"dpi": {
			"enabled": true,
			"engine": "spoofdpi",
			"scope": "all",
			"spoofdpi": {
				"strategy": "s-fake",
				"customArgs": "--desync-tls-disorder"
			}
		}
	}`)
	s, err := store.MigrateSettings(raw)
	require.NoError(t, err)
	require.Equal(t, 5, s.Version)
	require.Equal(t, store.EngineSpoofDPI, s.DPI.Engine)
	require.Equal(t, store.SpoofDPISettings{
		Strategy:   "s-fake",
		CustomArgs: "--desync-tls-disorder",
	}, s.DPI.SpoofDPI)

	// Round-trip through SaveSettings / LoadSettings keeps Version 5 and SpoofDPI settings.
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, store.SaveSettings(path, s))
	loaded, recovered, err := store.LoadSettings(path)
	require.NoError(t, err)
	require.False(t, recovered)
	require.Equal(t, 5, loaded.Version)
	require.Equal(t, store.EngineSpoofDPI, loaded.DPI.Engine)
	require.Equal(t, s.DPI.SpoofDPI, loaded.DPI.SpoofDPI)

	// Windows/Linux backups with zapret2 or goodbyedpi remain unchanged.
	for _, eng := range []string{store.EngineZapret2, store.EngineGoodbyeDPI} {
		b := []byte(`{"version":5,"dpi":{"engine":"` + eng + `","preset":"medium","zapret2":{"strategy":"z-fake"}}}`)
		got, err := store.MigrateSettings(b)
		require.NoError(t, err)
		require.Equal(t, 5, got.Version)
		require.Equal(t, eng, got.DPI.Engine)
		require.Equal(t, "medium", got.DPI.Preset)
		require.Equal(t, "z-fake", got.DPI.Zapret2.Strategy)
	}

	// Unknown engines still normalize to zapret2.
	unknown, err := store.MigrateSettings([]byte(`{"version":5,"dpi":{"engine":"unknown-engine"}}`))
	require.NoError(t, err)
	require.Equal(t, store.EngineZapret2, unknown.DPI.Engine)
	require.Equal(t, 5, unknown.Version)

	// Ensure DefaultSettings Version stays 5.
	require.Equal(t, 5, store.DefaultSettings().Version)
	_ = os.ErrNotExist
}
