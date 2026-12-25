package rpc

import "golang.org/x/sys/unix"

// DefaultGroups may control the daemon: the usual admin groups of Ubuntu
// (sudo, admin), Fedora, Arch and SteamOS (wheel), and the group the
// packages create for everyone else (ghostline).
var DefaultGroups = []string{"wheel", "sudo", "admin", "ghostline"}

// peerUID reads the peer's uid with SO_PEERCRED.
func peerUID(fd int) (uint32, error) {
	cred, err := unix.GetsockoptUcred(fd, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return 0, err
	}
	return cred.Uid, nil
}
