//go:build linux || darwin

package rpc

import (
	"errors"
	"fmt"
	"net"
	"os/user"
	"strconv"
)

// AllowGroups authorises a Unix-socket peer by its credentials:
// root, a uid in extraUIDs, or a member of groups.
func AllowGroups(groups []string, extraUIDs ...int) func(net.Conn) error {
	return func(c net.Conn) error {
		p, err := readPeer(c)
		if err != nil {
			return fmt.Errorf("%s: %w", CodeNotAuthorized, err)
		}
		if allowed(p.UID, groupNames(p.UID), groups, extraUIDs) {
			return nil
		}
		return fmt.Errorf("%s: uid %d is not in %v", CodeNotAuthorized, p.UID, groups)
	}
}

// connPeer reads the kernel-verified peer credentials of a Unix socket.
func connPeer(c net.Conn) (Peer, bool) {
	p, err := readPeer(c)
	if err != nil || !p.Valid {
		return Peer{}, false
	}
	return p, true
}

func readPeer(c net.Conn) (Peer, error) {
	uc, ok := c.(*net.UnixConn)
	if !ok {
		return Peer{}, errors.New("not a Unix socket")
	}
	raw, err := uc.SyscallConn()
	if err != nil {
		return Peer{}, err
	}
	var p Peer
	var credErr error
	if err := raw.Control(func(fd uintptr) {
		p, credErr = peerCred(int(fd))
	}); err != nil || credErr != nil {
		return Peer{}, errors.Join(err, credErr)
	}
	return p, nil
}

// groupNames lists the names of uid's groups; unknown users have none.
func groupNames(uid uint32) []string {
	u, err := user.LookupId(strconv.FormatUint(uint64(uid), 10))
	if err != nil {
		return nil
	}
	ids, err := u.GroupIds()
	if err != nil {
		return nil
	}
	var names []string
	for _, id := range ids {
		if g, err := user.LookupGroupId(id); err == nil {
			names = append(names, g.Name)
		}
	}
	return names
}
