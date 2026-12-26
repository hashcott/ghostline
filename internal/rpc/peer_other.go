//go:build !linux && !darwin

package rpc

import (
	"errors"
	"net"
)

// DefaultGroups is empty: there is no daemon on this OS.
var DefaultGroups []string

// AllowGroups rejects every peer: the daemon runs only on Linux and macOS.
func AllowGroups([]string, ...int) func(net.Conn) error {
	return func(net.Conn) error { return errors.New(CodeNotAuthorized + ": no daemon on this OS") }
}

// connPeer returns no peer credentials on non-Unix platforms.
func connPeer(net.Conn) (Peer, bool) {
	return Peer{}, false
}
