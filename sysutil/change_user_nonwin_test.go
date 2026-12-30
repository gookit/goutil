//go:build !windows

package sysutil

import (
	"fmt"
	"syscall"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestChangeUserUIDGid_order(t *testing.T) {
	defer func() { setuid, setgid = syscall.Setuid, syscall.Setgid }()

	// like the kernel: only root can change the ids
	var calls []string
	isRoot := true
	setuid = func(uid int) error {
		calls = append(calls, fmt.Sprint("uid:", uid))
		if !isRoot {
			return syscall.EPERM
		}
		isRoot = false
		return nil
	}
	setgid = func(gid int) error {
		calls = append(calls, fmt.Sprint("gid:", gid))
		if !isRoot {
			return syscall.EPERM
		}
		return nil
	}

	assert.NoErr(t, ChangeUserUIDGid(1000, 1001))
	assert.Eq(t, []string{"gid:1001", "uid:1000"}, calls)

	// keep the user on failure to change the group
	calls = nil
	assert.Err(t, ChangeUserUIDGid(1002, 1002))
	assert.Eq(t, []string{"gid:1002"}, calls)

	calls, isRoot = nil, true
	assert.NoErr(t, ChangeUserUIDGid(1000, 0))
	assert.Eq(t, []string{"uid:1000"}, calls)
}
