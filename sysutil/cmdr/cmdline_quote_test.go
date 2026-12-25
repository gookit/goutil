package cmdr_test

import (
	"testing"

	"github.com/gookit/goutil/sysutil/cmdr"
	"github.com/gookit/goutil/x/assert"
)

// Cmdline used its own quoting, which left a tab inside an arg bare
// (splitting it in two) and wrapped an arg holding both quote chars
// in single quotes as-is. It now quotes like cmdline.Quote does.
func TestCmd_Cmdline_quoting(t *testing.T) {
	c := cmdr.NewCmd("bin", "a\tb", `a"b'c`, "x y")
	assert.Eq(t, "bin \"a\tb\" 'a\"b'\\''c' \"x y\"", c.Cmdline())
}
