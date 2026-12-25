package core

import (
	"errors"
	"testing"

	"github.com/hashcott/ghostline/internal/platform"
	"github.com/hashcott/ghostline/internal/watchdog"
	"github.com/stretchr/testify/require"
)

func TestCertDeps(t *testing.T) {
	dw, cw := &dnsWiring{}, &certWiring{}
	d, c := certDeps(platform.Deps{NoCerts: true}, dw, cw)
	// == nil, not require.Nil: that also passes for a nil pointer in an interface.
	require.True(t, d == nil)
	require.True(t, c == nil)
	d, c = certDeps(platform.Deps{}, dw, cw)
	require.Same(t, dw, d)
	require.Same(t, cw, c)
}

func TestRetryRestore(t *testing.T) {
	runs := 0
	restore := func() error {
		if runs++; runs < 3 {
			return errors.New("not yet")
		}
		return nil
	}
	retry := retryRestore(errors.New("not yet"), quietLog(), restore)
	for _, pending := range []bool{true, true, false, false} {
		require.Equal(t, pending, retry())
	}
	require.Equal(t, 3, runs)
}

func TestRestoredDNS(t *testing.T) {
	require.True(t, restoredDNS(watchdog.Restored))
	require.True(t, restoredDNS(watchdog.RestoredFromCorrupt))
	require.False(t, restoredDNS(watchdog.NothingToDo))
	require.False(t, restoredDNS(watchdog.OwnerAlive))
}
