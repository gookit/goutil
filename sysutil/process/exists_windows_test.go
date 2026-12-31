package process_test

import (
	"os/exec"
	"testing"

	"github.com/gookit/goutil/sysutil/process"
	"github.com/gookit/goutil/x/assert"
	"golang.org/x/sys/windows"
)

func TestExists_exitedProcess(t *testing.T) {
	cmd := exec.Command("cmd", "/c", "pause")
	stdin, err := cmd.StdinPipe()
	assert.NoErr(t, err)
	assert.NoErr(t, cmd.Start())
	pid := cmd.Process.Pid

	// an open handle keeps the process object after the exit
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	assert.NoErr(t, err)
	defer func() { _ = windows.CloseHandle(h) }()

	assert.True(t, process.Exists(pid))

	_ = stdin.Close()
	_ = cmd.Wait()
	assert.False(t, process.Exists(pid))
}
