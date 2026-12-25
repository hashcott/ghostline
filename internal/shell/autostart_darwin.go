package shell

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"

	"github.com/hashcott/ghostline/internal/store"
)

const launchAgentLabel = "io.github.hashcott.ghostline.gui"

func autostartEntry(exe string) ([]byte, error) {
	var esc bytes.Buffer
	if err := xml.EscapeText(&esc, []byte(exe)); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	buf.WriteString(`<plist version="1.0">` + "\n")
	buf.WriteString("<dict>\n")
	buf.WriteString("\t<key>Label</key>\n")
	buf.WriteString("\t<string>" + launchAgentLabel + "</string>\n")
	buf.WriteString("\t<key>ProgramArguments</key>\n")
	buf.WriteString("\t<array>\n")
	buf.WriteString("\t\t<string>")
	buf.Write(esc.Bytes())
	buf.WriteString("</string>\n")
	buf.WriteString("\t\t<string>--autostart</string>\n")
	buf.WriteString("\t</array>\n")
	buf.WriteString("\t<key>RunAtLoad</key>\n")
	buf.WriteString("\t<true/>\n")
	buf.WriteString("</dict>\n")
	buf.WriteString("</plist>\n")
	return buf.Bytes(), nil
}

// syncAutostart makes dir/io.github.hashcott.ghostline.gui.plist match
// "start with the system": written (only when its content differs) when on,
// removed when off.
func syncAutostart(dir, exe string, on bool) error {
	path := filepath.Join(dir, launchAgentLabel+".plist")
	if !on {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	want, err := autostartEntry(exe)
	if err != nil {
		return err
	}
	if got, err := os.ReadFile(path); err == nil && bytes.Equal(got, want) {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, want, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// applyAutostart syncs the LaunchAgent login item with s. Settings with no
// version did not come from the daemon (it was unreachable): they say
// nothing about the user's choice, so the plist is left as it is.
func applyAutostart(s store.Settings, getenv func(string) string, executable func() (string, error)) error {
	if s.Version == 0 {
		return nil
	}
	home := getenv("HOME")
	if home == "" {
		return errors.New("autostart: HOME is not set")
	}
	exe, err := executable()
	if err != nil {
		return err
	}
	return syncAutostart(filepath.Join(home, "Library", "LaunchAgents"), exe, s.StartWithWindows)
}
