package netwatch

import (
	"errors"

	"golang.org/x/sys/unix"
)

// Watch reports interface and address changes from the kernel's route
// socket, debounced by Delay.
func Watch(onChange func()) (func(), error) {
	fd, err := unix.Socket(unix.AF_ROUTE, unix.SOCK_RAW, unix.AF_UNSPEC)
	if err != nil {
		return nil, err
	}
	unix.CloseOnExec(fd)
	return watchFD(fd, onChange, func(fd int, buf []byte) bool {
		// Not Recvfrom: it fails on the address family of a route socket.
		n, err := unix.Read(fd, buf)
		if err != nil {
			return errors.Is(err, unix.ENOBUFS) // messages were dropped
		}
		return routeTriggers(buf[:n])
	})
}

// routeTriggers reports whether a routing message is a new or gone address
// or an interface change. The others include what any lookup causes.
func routeTriggers(msg []byte) bool {
	if len(msg) < 4 { // length (2 bytes), version, type
		return false
	}
	switch msg[3] {
	case unix.RTM_NEWADDR, unix.RTM_DELADDR, unix.RTM_IFINFO:
		return true
	}
	return false
}
