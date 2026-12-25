package platform

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSlept(t *testing.T) {
	s := time.Second
	require.True(t, slept(60*s, 5*s, 10*s))
	require.False(t, slept(5*s, 5*s, 10*s))
	require.False(t, slept(12*s, 5*s, 10*s))
	require.False(t, slept(-3600*s, 5*s, 10*s), "the clock was set back")
}
