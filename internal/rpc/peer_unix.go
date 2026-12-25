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
		uc, ok := c.(*net.UnixConn)
		if !ok {
			return errors.New(CodeNotAuthorized + ": not a Unix socket")
		}
		raw, err := uc.SyscallConn()
		if err != nil {
			return fmt.Errorf("%s: %w", CodeNotAuthorized, err)
		}
		var uid uint32
		var uidErr error
		if err := raw.Control(func(fd uintptr) {
			uid, uidErr = peerUID(int(fd))
		}); err != nil || uidErr != nil {
			return fmt.Errorf("%s: %w", CodeNotAuthorized, errors.Join(err, uidErr))
		}
		if allowed(uid, groupNames(uid), groups, extraUIDs) {
			return nil
		}
		return fmt.Errorf("%s: uid %d is not in %v", CodeNotAuthorized, uid, groups)
	}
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
