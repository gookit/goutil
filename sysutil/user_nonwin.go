//go:build !windows

package sysutil

import (
	"os"
	"syscall"

	"github.com/gookit/goutil/strutil"
)

// can be replaced on testing
var (
	setuid = syscall.Setuid
	setgid = syscall.Setgid
)

// IsAdmin Determine whether the current user is an administrator(root)
func IsAdmin() bool {
	return os.Getuid() == 0
}

// ChangeUserByName change work user by new username.
func ChangeUserByName(newUname string) error {
	u := MustFindUser(newUname)
	// syscall.Setlogin(newUname)
	return ChangeUserUIDGid(strutil.MustInt(u.Uid), strutil.MustInt(u.Gid))
}

// ChangeUserUidGid change work user by new username uid,gid
//
// Deprecated: use ChangeUserUIDGid instead
func ChangeUserUidGid(newUID int, newGid int) error {
	return ChangeUserUIDGid(newUID, newGid)
}

// ChangeUserUIDGid change work user by new username uid,gid
func ChangeUserUIDGid(newUID int, newGid int) (err error) {
	if newUID > 0 {
		// update group id first, it is not allowed anymore after switched to a normal user.
		if newGid > 0 {
			err = setgid(newGid)
		}

		if err == nil {
			err = setuid(newUID)
		}
	}
	return
}
