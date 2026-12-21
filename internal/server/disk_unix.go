//go:build linux || darwin

package server

import "syscall"

// diskFree is the space left where dir is, for a user that is not root.
func diskFree(dir string) (uint64, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, false
	}
	return st.Bavail * uint64(st.Bsize), true // #nosec G115 -- a block's size is never negative
}
