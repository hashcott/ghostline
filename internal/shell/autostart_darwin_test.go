package shell

import (
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashcott/ghostline/internal/store"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestSyncAutostartDarwin(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "LaunchAgents")
	plistPath := filepath.Join(dir, "io.github.hashcott.ghostline.gui.plist")
	exe := "/Users/Harry's & Co <Apps>/Ghostline.app/Contents/MacOS/ghostline"

	require.NoError(t, syncAutostart(dir, exe, true))
	b, err := os.ReadFile(plistPath)
	require.NoError(t, err)
	got := string(b)

	// Must be valid XML.
	dec := xml.NewDecoder(bytes.NewReader(b))
	for {
		if _, err := dec.Token(); err != nil {
			require.ErrorIs(t, err, io.EOF)
			break
		}
	}
	require.Contains(t, got, "<key>Label</key>\n\t<string>io.github.hashcott.ghostline.gui</string>")
	require.Contains(t, got, "<string>/Users/Harry&#39;s &amp; Co &lt;Apps&gt;/Ghostline.app/Contents/MacOS/ghostline</string>")
	require.Contains(t, got, "<string>--autostart</string>")
	require.Contains(t, got, "<key>RunAtLoad</key>\n\t<true/>")

	// Unchanged file must not be rewritten.
	old := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(plistPath, old, old))
	require.NoError(t, syncAutostart(dir, exe, true))
	fi, err := os.Stat(plistPath)
	require.NoError(t, err)
	require.True(t, fi.ModTime().Equal(old), "unchanged plist must not be rewritten")

	// Settings with Version == 0 must leave the plist alone.
	home := t.TempDir()
	env := func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	}
	exeFn := func() (string, error) { return exe, nil }
	homePlist := filepath.Join(home, "Library", "LaunchAgents", "io.github.hashcott.ghostline.gui.plist")
	on := store.DefaultSettings()
	on.StartWithWindows = true
	require.NoError(t, applyAutostart(on, env, exeFn))
	_, err = os.Stat(homePlist)
	require.NoError(t, err)
	require.NoError(t, applyAutostart(store.Settings{}, env, exeFn))
	_, err = os.Stat(homePlist)
	require.NoError(t, err, "Version == 0 must leave plist alone")
	off := store.DefaultSettings()
	require.NoError(t, applyAutostart(off, env, exeFn))
	_, err = os.Stat(homePlist)
	require.True(t, os.IsNotExist(err))

	// Removing turns it off cleanly and is idempotent.
	require.NoError(t, syncAutostart(dir, exe, false))
	_, err = os.Stat(plistPath)
	require.True(t, os.IsNotExist(err))
	require.NoError(t, syncAutostart(dir, exe, false))
}

func TestWinOptsDarwin(t *testing.T) {
	opts := application.Options{
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	}
	applyPlatformOptions(&opts, nil)
	require.False(t, opts.Mac.ApplicationShouldTerminateAfterLastWindowClosed)
}
