package netwatch

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRouteMessage(t *testing.T) {
	msg := func(typ byte) []byte { return []byte{4, 0, 5, typ} }
	for _, typ := range []byte{0xc, 0xd, 0xe} { // new address, deleted address, interface
		require.True(t, routeTriggers(msg(typ)), typ)
	}
	require.False(t, routeTriggers(msg(0x7))) // RTM_MISS: any lookup can cause it
	require.False(t, routeTriggers(msg(0x1)))
	require.False(t, routeTriggers([]byte{3, 0, 5}))
}

func TestWatch_StopsQuickly(t *testing.T) {
	stop, err := Watch(func() {})
	require.NoError(t, err)
	done := make(chan struct{})
	go func() { stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stop did not return")
	}
}
