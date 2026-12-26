package shell

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// windowScale is the scale of the window's monitor: Wails on GTK4 sizes
// windows in logical pixels but positions them in device (X11) pixels.
func windowScale(w *application.WebviewWindow) float64 {
	s, err := w.GetScreen()
	if err != nil {
		return 1
	}
	return screenScale(s)
}

func screenScale(s *application.Screen) float64 {
	if s == nil || s.ScaleFactor <= 0 {
		return 1
	}
	return float64(s.ScaleFactor)
}

// centre puts a window just shown in the middle of its monitor. Wails
// centres it from the monitor's logical geometry but moves it in device
// pixels, so with display scaling it lands up and left of centre, partly
// off-screen when the monitor does not start at 0,0. It returns at once: the
// window has no monitor until the window manager maps it, which needs the
// main loop. Wayland does not let a window move itself; there this does
// nothing.
func centre(w *application.WebviewWindow) {
	go settle(func() (x, y int, ok bool) {
		s, err := w.GetScreen()
		if err != nil || s == nil {
			return 0, 0, false
		}
		ww, wh := w.Size()
		x, y = centredOn(s.PhysicalBounds, screenScale(s), ww, wh)
		return x, y, true
	}, w.SetPosition, w.Position, time.Sleep)
}

const (
	settleStep  = 20 * time.Millisecond
	settleWaits = 100 // for a monitor: 2 s
	settleMoves = 5   // then the window manager wants it elsewhere
)

// settle waits until target knows where the window goes, then moves it there
// until it stays: a move made while the window is being mapped can be lost.
func settle(target func() (x, y int, ok bool), move func(x, y int), at func() (x, y int), sleep func(time.Duration)) {
	moves := 0
	for range settleWaits {
		if x, y, ok := target(); ok {
			if ax, ay := at(); ax == x && ay == y || moves == settleMoves {
				return
			}
			move(x, y)
			moves++
		}
		sleep(settleStep)
	}
}
