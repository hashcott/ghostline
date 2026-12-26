package shell

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// fakeWM has a monitor for the window from tick mapped on, and loses the
// first lost moves.
type fakeWM struct {
	mapped, lost      int
	tick, moves, x, y int
}

func (f *fakeWM) settle() {
	settle(
		func() (int, int, bool) { return 1668, 1764, f.tick >= f.mapped },
		func(x, y int) {
			f.moves++
			if f.moves > f.lost {
				f.x, f.y = x, y
			}
		},
		func() (int, int) { return f.x, f.y },
		func(time.Duration) { f.tick++ },
	)
}

func TestSettle_WaitsForTheMonitor(t *testing.T) {
	f := &fakeWM{mapped: 7, x: 50, y: 1242}
	f.settle()
	require.Equal(t, []int{1668, 1764}, []int{f.x, f.y})
	require.Equal(t, 1, f.moves)
}

func TestSettle_RepeatsALostMove(t *testing.T) {
	f := &fakeWM{lost: 2}
	f.settle()
	require.Equal(t, []int{1668, 1764}, []int{f.x, f.y})
	require.Equal(t, 3, f.moves)
}

func TestSettle_GivesUp(t *testing.T) {
	refused := &fakeWM{lost: 1000}
	refused.settle()
	require.Equal(t, settleMoves, refused.moves, "must not fight the window manager")
	never := &fakeWM{mapped: 1 << 30}
	never.settle()
	require.Zero(t, never.moves)
	require.Equal(t, settleWaits, never.tick)
}
