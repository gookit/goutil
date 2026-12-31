package cmdr_test

import (
	"testing"

	"github.com/gookit/goutil/sysutil/cmdr"
	"github.com/gookit/goutil/x/assert"
)

func TestRunner_AddCmdline_parseEnv(t *testing.T) {
	t.Setenv("TEST_CMDR_NAME", "tom")

	const line = `echo "hi ${TEST_CMDR_NAME}" ${TEST_CMDR_NONE|def}`
	r := cmdr.NewRunner()
	r.AddCmdline(line)

	var args []string
	r.BeforeRun = func(_ *cmdr.Runner, task *cmdr.Task) bool {
		args = task.Cmd.Args
		return false // only check the args
	}
	assert.NoErr(t, r.Run())
	assert.Eq(t, []string{"echo", "hi tom", "def"}, args)
	assert.Eq(t, cmdr.NewCmdline(line).Args, args)
}
