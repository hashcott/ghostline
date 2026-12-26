package shell

import (
	"errors"
	"sync"

	"github.com/hashcott/ghostline/internal/store"
)

// settingsCache is a trayBackend whose GetSettings never calls the
// daemon: the tray reads settings on the GTK main thread and from event
// handlers. It loads once, follows "settings" events (set), the mode
// (setMode) and its own saves. The daemon does not announce every change, so
// it is not a base for saving: see saveFullWindow.
type settingsCache struct {
	trayBackend
	mu sync.Mutex
	s  store.Settings
}

func newSettingsCache(b trayBackend) *settingsCache {
	return &settingsCache{trayBackend: b, s: b.GetSettings()}
}

func (c *settingsCache) GetSettings() store.Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.s
}

func (c *settingsCache) SaveSettings(n store.Settings) error {
	if err := c.trayBackend.SaveSettings(n); err != nil {
		return err
	}
	c.set(n)
	return nil
}

// set records settings the daemon announced.
func (c *settingsCache) set(n store.Settings) {
	c.mu.Lock()
	c.s = n
	c.mu.Unlock()
}

// setMode records the mode the daemon has just saved; it sends no event.
func (c *settingsCache) setMode(mode string) {
	c.mu.Lock()
	c.s.Mode = mode
	c.mu.Unlock()
}

// refresh loads the daemon's settings. An unreachable daemon answers with
// empty ones, which are dropped. It waits for the daemon: not for the main
// thread.
func (c *settingsCache) refresh() (store.Settings, error) {
	s := c.trayBackend.GetSettings()
	if s.Version == 0 {
		return s, errors.New("settings: the service did not answer")
	}
	c.set(s)
	return s, nil
}

// saveFullWindow saves the full interface's size on top of the daemon's
// current settings. It waits for the daemon: not for the main thread.
func (c *settingsCache) saveFullWindow(w, h int) error {
	s, err := c.refresh()
	if err != nil {
		return err
	}
	s.FullWindow.Width, s.FullWindow.Height = w, h
	return c.SaveSettings(s)
}
