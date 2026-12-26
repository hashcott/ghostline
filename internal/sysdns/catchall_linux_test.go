package sysdns

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWithCatchAll_KeepsOtherDomains(t *testing.T) {
	corp, root := linkDomain{"corp.example", true}, linkDomain{".", true}
	require.Equal(t, []linkDomain{corp}, withCatchAll([]linkDomain{root, corp}, false))
	require.Equal(t, []linkDomain{corp, root}, withCatchAll([]linkDomain{corp}, true))
	require.Equal(t, []linkDomain{corp, root}, withCatchAll([]linkDomain{root, corp}, true), "never twice")
	require.Equal(t, []linkDomain{}, withCatchAll([]linkDomain{root}, false))
}

// Before systemd 256 resolved is restarted, not reloaded. Connect and its
// rollback restart it twice, so a few quick tries hit systemd's start limit
// (5 in 10 s) and left the system without DNS.
func TestReloadUnit_ClearsStartLimitFirst(t *testing.T) {
	var got []string
	call := func(method string, args ...any) error {
		got = append(got, method)
		require.Equal(t, resolvedUnit, args[0])
		if method == "ResetFailedUnit" {
			return errors.New("not loaded") // the reload says what matters
		}
		return nil
	}
	require.NoError(t, reloadUnit(call, resolvedUnit))
	require.Equal(t, []string{"ResetFailedUnit", "ReloadOrRestartUnit"}, got)
}
