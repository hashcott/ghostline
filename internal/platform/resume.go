package platform

import "time"

// slept reports that the machine slept between two ticks: the wall clock
// moved more than limit further than the monotonic one, which stops during
// sleep on macOS. A clock set forward by hand counts too.
func slept(wall, mono, limit time.Duration) bool { return wall-mono > limit }
