package cmdr_test

import (
	"testing"

	"github.com/gookit/goutil/sysutil/cmdr"
	"github.com/gookit/goutil/x/assert"
)

func TestRunner_ResetErrs(t *testing.T) {
	r := cmdr.NewRunner()
	r.CmdWithArgs("cmdr-test-command-not-exists")
	err := r.Run()
	assert.Err(t, err)

	r.Reset().CmdWithArgs("go", "version")
	assert.NoErr(t, r.Run())
	assert.Empty(t, r.Errs)

	// the error of the first run is not changed
	assert.StrContains(t, err.Error(), "cmdr-test-command-not-exists")
}
