package netwatch

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCombine_StopsStartedOnError(t *testing.T) {
	stopped := 0
	ok := func(func()) (func(), error) { return func() { stopped++ }, nil }
	bad := func(func()) (func(), error) { return nil, errors.New("no bus") }
	_, err := Combine(ok, ok, bad)(func() {})
	require.Error(t, err)
	require.Equal(t, 2, stopped)

	stopped = 0
	stop, err := Combine(ok, ok)(func() {})
	require.NoError(t, err)
	stop()
	require.Equal(t, 2, stopped)
}

func TestPoll_FiresOnlyOnChange(t *testing.T) {
	reads := []string{"a", "a", "error", "b"}
	var n atomic.Int32
	read := func() (string, error) {
		i := min(int(n.Add(1))-1, len(reads)-1) // then "b" forever
		if reads[i] == "error" {
			return "", errors.New("no answer")
		}
		return reads[i], nil
	}
	var calls atomic.Int32
	stop, err := Poll(time.Millisecond, read)(func() { calls.Add(1) })
	require.NoError(t, err)
	require.Eventually(t, func() bool { return n.Load() > 10 }, time.Second, time.Millisecond)
	stop()
	stop()
	require.EqualValues(t, 1, calls.Load())
}
