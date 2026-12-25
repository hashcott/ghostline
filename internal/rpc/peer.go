package rpc

import "slices"

// allowed decides a peer: root, a uid in extra, or a member of any of
// allowedGroups.
func allowed(uid uint32, groupNames, allowedGroups []string, extra []int) bool {
	if uid == 0 || slices.Contains(extra, int(uid)) {
		return true
	}
	for _, g := range groupNames {
		if slices.Contains(allowedGroups, g) {
			return true
		}
	}
	return false
}
