//go:build darwin

package process

import (
	"golang.org/x/sys/unix"
)

// Exists check process running by given pid
func Exists(pid int) bool {
	// pid <= 0 addresses process groups, not a process
	if pid <= 0 {
		return false
	}

	// OS X does not have a proc filesystem.
	// Use kill -0 pid to judge if the process exists.
	// EPERM: the process exists, but it belongs to another user
	err := unix.Kill(pid, 0)
	return err == nil || err == unix.EPERM
}
