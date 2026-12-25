//go:build linux || darwin

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hashcott/ghostline/internal/app"
	"github.com/stretchr/testify/require"
)

// fakeDaemon answers GetSnapshot with snap; fail makes one method fail.
type fakeDaemon struct {
	snap  app.Snapshot
	fail  string
	calls []string
}

func (d *fakeDaemon) Call(_ context.Context, method string, result any, _ ...any) error {
	d.calls = append(d.calls, method)
	if method == d.fail {
		return errors.New("RESTORE_FAILED: no")
	}
	if result == nil {
		return nil
	}
	b, err := json.Marshal(d.snap)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, result)
}

var (
	disconnected = app.Snapshot{Status: app.StatusDisconnected}
	// A Disconnect that could not restore DNS.
	stuck = app.Snapshot{Status: app.StatusProtected, Warnings: []app.AppError{
		{Code: "RESTORE_FAILED", Params: map[string]any{"adapter": "Wi-Fi (Home)"}},
		{Code: "RESTORE_FAILED", Params: map[string]any{"adapter": ""}}, // the startup restore names none
		{Code: "SETTINGS_RESET"},
		{Code: "SYSPROXY_EXISTING", Params: map[string]any{"server": "s", "pac": "p", "a": 1}},
	}, Reasons: []string{"dnsleak", "upstreams"}}
	failed = app.Snapshot{Status: app.StatusError, Error: &app.AppError{Code: "VPN_OWNS_DNS"}}
)

const stuckLines = `status: protected
warning: RESTORE_FAILED (adapter: Wi-Fi (Home))
warning: RESTORE_FAILED
warning: SETTINGS_RESET
warning: SYSPROXY_EXISTING (a: 1, pac: p, server: s)
reason: dnsleak
reason: upstreams
`

// details is what sets macOS apart; Linux prints and exits as it always has.
func TestCommand(t *testing.T) {
	for _, c := range []struct {
		name, command string
		details       bool
		daemon        fakeDaemon
		code          int
		out, errOut   string
		calls         []string
	}{
		{"macOS status", "status", true, fakeDaemon{snap: stuck}, 0, stuckLines, "", []string{"GetSnapshot"}},
		{"Linux status", "status", false, fakeDaemon{snap: stuck}, 0, "status: protected\n", "", []string{"GetSnapshot"}},
		{"macOS status, nothing wrong", "status", true, fakeDaemon{snap: disconnected}, 0, "status: disconnected\n", "", []string{"GetSnapshot"}},
		{"macOS status, error", "status", true, fakeDaemon{snap: failed}, 0, "status: error\nerror: VPN_OWNS_DNS\n", "", []string{"GetSnapshot"}},
		{"Linux status, error", "status", false, fakeDaemon{snap: failed}, 0, "status: error\nerror: VPN_OWNS_DNS\n", "", []string{"GetSnapshot"}},
		{"status fails", "status", true, fakeDaemon{fail: "GetSnapshot"}, 1, "", "ghostlined: RESTORE_FAILED: no\n", []string{"GetSnapshot"}},

		{"macOS disconnect", "disconnect", true, fakeDaemon{snap: disconnected}, 0, "", "", []string{"Disconnect", "GetSnapshot"}},
		{"macOS disconnect, DNS not restored", "disconnect", true, fakeDaemon{snap: stuck}, 1, "", stuckLines, []string{"Disconnect", "GetSnapshot"}},
		{"macOS disconnect, state unknown", "disconnect", true, fakeDaemon{fail: "GetSnapshot"}, 1, "", "ghostlined: RESTORE_FAILED: no\n", []string{"Disconnect", "GetSnapshot"}},
		{"macOS disconnect fails", "disconnect", true, fakeDaemon{fail: "Disconnect"}, 1, "", "ghostlined: RESTORE_FAILED: no\n", []string{"Disconnect"}},
		{"Linux disconnect, DNS not restored", "disconnect", false, fakeDaemon{snap: stuck}, 0, "", "", []string{"Disconnect"}},

		{"connect", "connect", true, fakeDaemon{}, 0, "", "", []string{"Connect"}},
		{"connect fails", "connect", true, fakeDaemon{fail: "Connect"}, 1, "", "ghostlined: RESTORE_FAILED: no\n", []string{"Connect"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			require.Equal(t, c.code, command(context.Background(), &c.daemon, c.command, c.details, &out, &errOut))
			require.Equal(t, c.out, out.String())
			require.Equal(t, c.errOut, errOut.String())
			require.Equal(t, c.calls, c.daemon.calls)
		})
	}
}
