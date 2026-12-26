package shell

import (
	"testing"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
)

type countingTray struct {
	fakeTray
	gets  int
	saved []store.Settings
	s     store.Settings
}

func (c *countingTray) GetSettings() store.Settings { c.gets++; return c.s }
func (c *countingTray) SaveSettings(n store.Settings) error {
	c.saved = append(c.saved, n)
	c.s = n
	return nil
}

// C1: the tray reads settings on the GTK main thread and from event
// handlers; on Linux that must never be a call to the daemon.
func TestSettingsCache_ReadsWithoutCalling(t *testing.T) {
	b := &countingTray{s: store.DefaultSettings()}
	c := newSettingsCache(b)
	require.Equal(t, 1, b.gets, "loaded once")
	require.Equal(t, "vi", c.GetSettings().Language)
	require.Equal(t, "vi", c.GetSettings().Language)
	require.Equal(t, 1, b.gets)

	n := store.DefaultSettings()
	n.Language = "en"
	require.NoError(t, c.SaveSettings(n))
	require.Equal(t, "en", c.GetSettings().Language)
	require.Len(t, b.saved, 1)

	n.Language = "vi"
	c.set(n) // a "settings" event
	require.Equal(t, "vi", c.GetSettings().Language)
	require.Equal(t, 1, b.gets)
}

// The daemon saves the mode without a "settings" event: a window opened
// again from the tray would get the other interface's size.
func TestSettingsCache_FollowsTheMode(t *testing.T) {
	b := &countingTray{s: store.Settings{Version: 5, Mode: store.ModeSimple}}
	c := newSettingsCache(b)
	c.setMode(store.ModeFull)
	require.Equal(t, store.ModeFull, c.GetSettings().Mode)
	require.Empty(t, b.saved, "the daemon has saved it already")
}

// Other settings change without an event too (autotune's strategy): saving
// the window size must not put old ones back.
func TestSettingsCache_SaveFullWindowKeepsNewerSettings(t *testing.T) {
	b := &countingTray{s: store.Settings{Version: 5, Mode: store.ModeFull}}
	b.s.DPI.Zapret2.Strategy = "custom"
	c := newSettingsCache(b)
	b.s.Mode, b.s.DPI.Zapret2.Strategy = store.ModeSimple, "z-split"
	require.NoError(t, c.saveFullWindow(1345, 660))
	want := b.s
	want.FullWindow = store.WindowSize{Width: 1345, Height: 660}
	require.Equal(t, []store.Settings{want}, b.saved)
	require.Equal(t, want, c.GetSettings())
}

// A daemon that cannot be reached answers with empty settings.
func TestSettingsCache_IgnoresEmptySettings(t *testing.T) {
	b := &countingTray{s: store.Settings{Version: 5, Mode: store.ModeFull}}
	c := newSettingsCache(b)
	b.s = store.Settings{}
	require.Error(t, c.saveFullWindow(1345, 660))
	require.Empty(t, b.saved)
	require.Equal(t, store.ModeFull, c.GetSettings().Mode)
}
