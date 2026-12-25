//go:build linux || darwin

package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/hashcott/ghostline/internal/sysinstall"
	"github.com/stretchr/testify/require"
)

type fakeService struct{ err error }

func (f fakeService) Install() error { return f.err }

func (f fakeService) Uninstall(_ bool, removeAll func() error) error {
	return errors.Join(removeAll(), f.err)
}

// Only an install that left no daemon running restores: a running one
// still owns DNS. An uninstall runs its own callback, never that restore.
func TestSystemInstall(t *testing.T) {
	notRunning := fmt.Errorf("%w: bootstrap refused", sysinstall.ErrNotRunning)
	broken := errors.New("disk full")
	for _, c := range []struct {
		name, command string
		err, restore  error
		code          int
		restores      int
		removes       int
		hint          string
		out           string
	}{
		{name: "success", command: "install-system", hint: "HINT"},
		{name: "not running", command: "install-system", err: notRunning, code: 1, restores: 1, hint: "HINT",
			out: "ghostlined: sysinstall: the service is not running: bootstrap refused\nghostlined: DNS was restored\n"},
		{name: "restore fails too", command: "install-system", err: notRunning, restore: errors.New("no DNS"), code: 1, restores: 1, hint: "HINT",
			out: "ghostlined: sysinstall: the service is not running: bootstrap refused\nno DNS\nHINT\n"},
		{name: "other error", command: "install-system", err: broken, code: 1, hint: "HINT", out: "ghostlined: disk full\nHINT\n"},
		{name: "uninstall fails", command: "uninstall-system", err: notRunning, code: 1, removes: 1, hint: "HINT",
			out: "ghostlined: sysinstall: the service is not running: bootstrap refused\nHINT\n"},
		{name: "uninstalled", command: "uninstall-system", removes: 1, hint: "HINT"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			restores, removes := 0, 0
			code := systemInstall(Args{Command: c.command}, fakeService{c.err},
				func() error { restores++; return c.restore },
				func() error { removes++; return nil },
				c.hint, &out)
			require.Equal(t, c.code, code)
			require.Equal(t, c.restores, restores)
			require.Equal(t, c.removes, removes)
			require.Equal(t, c.out, out.String())
		})
	}
}
