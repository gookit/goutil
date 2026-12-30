//go:build !windows

package sysutil_test

import (
	"os/exec"
	"testing"

	"github.com/gookit/goutil/sysutil"
	"github.com/gookit/goutil/x/assert"
)

func TestProcessExists_otherUserAndInvalid(t *testing.T) {
	// init process: always exists, not owned by the current user (unless it is root)
	assert.True(t, sysutil.ProcessExists(1))

	// not a process id
	assert.False(t, sysutil.ProcessExists(0))
	assert.False(t, sysutil.ProcessExists(-1))

	// an exited process
	cmd := exec.Command("sh", "-c", "exit 0")
	assert.NoErr(t, cmd.Run())
	assert.False(t, sysutil.ProcessExists(cmd.Process.Pid))
}
