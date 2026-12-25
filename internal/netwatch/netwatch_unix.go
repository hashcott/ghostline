//go:build linux || darwin

package netwatch

import (
	"sync"
	"sync/atomic"

	"golang.org/x/sys/unix"
)

// watchFD calls onChange, debounced by Delay, each time read says what it
// read from fd is a change. It owns fd, also when it fails.
func watchFD(fd int, onChange func(), read func(fd int, buf []byte) bool) (func(), error) {
	// A receive timeout lets the reader notice stop without closing the fd
	// under it.
	tv := unix.Timeval{Usec: 250_000}
	if err := unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &tv); err != nil {
		unix.Close(fd)
		return nil, err
	}
	trigger, stopDebounce := Debounce(Delay, onChange)
	var done atomic.Bool
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 64<<10)
		for !done.Load() {
			if read(fd, buf) {
				trigger()
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			done.Store(true)
			wg.Wait()
			stopDebounce()
			unix.Close(fd)
		})
	}, nil
}
