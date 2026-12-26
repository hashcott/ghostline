package rpc

import "golang.org/x/sys/unix"

// DefaultGroups may control the daemon: administrators only. On macOS
// wheel holds only root.
var DefaultGroups = []string{"admin"}

// peerCred reads the peer's uid and pid with LOCAL_PEERCRED and LOCAL_PEERPID.
func peerCred(fd int) (Peer, error) {
	cred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return Peer{}, err
	}
	pid, err := unix.GetsockoptInt(fd, unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	if err != nil {
		return Peer{}, err
	}
	return Peer{UID: cred.Uid, PID: pid, Valid: true}, nil
}

// peerUID reads the peer's uid with LOCAL_PEERCRED.
func peerUID(fd int) (uint32, error) {
	p, err := peerCred(fd)
	return p.UID, err
}
