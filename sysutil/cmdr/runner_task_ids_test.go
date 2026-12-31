package cmdr_test

import (
	"testing"

	"github.com/gookit/goutil/sysutil/cmdr"
	"github.com/gookit/goutil/x/assert"
)

func TestRunner_TaskIDs_order(t *testing.T) {
	want := []string{"task9", "task1", "task5", "task3", "task7", "task2"}

	r := cmdr.NewRunner()
	for _, id := range want {
		r.Add(&cmdr.Task{ID: id, Cmd: cmdr.NewCmd("echo")})
	}

	for i := 0; i < 20; i++ {
		assert.Eq(t, want, r.TaskIDs())
	}

	// a repeated ID is returned once
	r.Add(&cmdr.Task{ID: "task9", Cmd: cmdr.NewCmd("echo")})
	assert.Eq(t, append(want[1:len(want):len(want)], "task9"), r.TaskIDs())
}
