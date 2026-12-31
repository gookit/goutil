//go:build !windows
// +build !windows

package process_test

import (
	"testing"

	"github.com/gookit/goutil/sysutil/process"
	"github.com/gookit/goutil/x/assert"
)

func TestExists_otherUserAndInvalidPid(t *testing.T) {
	// init/launchd is always running and belongs to root
	assert.True(t, process.Exists(1))

	assert.False(t, process.Exists(0))
	assert.False(t, process.Exists(-1))
}
