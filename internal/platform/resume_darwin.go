package platform

import "time"

// watchResume calls onResume after the machine wakes from sleep, seen by
// comparing the two clocks every 5 s.
func watchResume(onResume func()) (func(), error) {
	done := make(chan struct{})
	t := time.NewTicker(5 * time.Second)
	go func() {
		defer t.Stop()
		last := time.Now()
		for {
			select {
			case <-done:
				return
			case <-t.C:
			}
			now := time.Now()
			// Round(0) drops the monotonic reading, leaving the wall clock.
			if slept(now.Round(0).Sub(last.Round(0)), now.Sub(last), 10*time.Second) {
				onResume()
			}
			last = now
		}
	}()
	return func() { close(done) }, nil
}
