package cflag_test

import (
	"testing"

	"github.com/gookit/goutil/cflag"
	"github.com/gookit/goutil/x/assert"
)

func TestBooleans_Parse(t *testing.T) {
	var bs cflag.Booleans
	c := cflag.New()
	c.Var(&bs, "verbose", "verbose level;;v")

	assert.NoErr(t, c.Parse([]string{"-v", "--verbose", "-v=false", "arg0"}))
	assert.Eq(t, []bool{true, true, false}, bs.Bools())
	assert.Eq(t, []string{"arg0"}, c.RemainArgs())
}
