package rpc

import "golang.org/x/sys/unix"

// DefaultGroups may control the daemon: administrators only. On macOS
// wheel holds only root.
var DefaultGroups = []string{"admin"}

// peerUID reads the peer's uid with LOCAL_PEERCRED.
func peerUID(fd int) (uint32, error) {
	cred, err := unix.GetsockoptXucred(fd, unix.SOL_LOCAL, unix.LOCAL_PEERCRED)
	if err != nil {
		return 0, err
	}
	return cred.Uid, nil
}
