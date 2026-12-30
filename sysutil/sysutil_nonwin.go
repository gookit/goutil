//go:build !windows

package sysutil

import (
	"syscall"
)

// Kill a process by pid
func Kill(pid int, signal syscall.Signal) error {
	return syscall.Kill(pid, signal)
}

// ProcessExists check process exists by pid
func ProcessExists(pid int) bool {
	// pid <= 0 addresses process groups, not a process
	if pid <= 0 {
		return false
	}

	// EPERM: the process exists, but it belongs to another user
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
