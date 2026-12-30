package cflag_test

import (
	"testing"

	"github.com/gookit/goutil/cflag"
	"github.com/gookit/goutil/x/assert"
)

func TestCFlags_ParseAgain_resetArgs(t *testing.T) {
	c := cflag.New()
	c.AddArg("first", "")
	c.AddArg("second", "")
	c.AddArg("third", "", false, "def")

	assert.NoErr(t, c.Parse([]string{"a", "b", "c"}))
	assert.Eq(t, "b", c.Arg("second").String())
	assert.Eq(t, "c", c.Arg("third").String())

	assert.NoErr(t, c.Parse([]string{}))
	assert.Eq(t, "", c.Arg("first").String())
	assert.Eq(t, "", c.Arg("second").String())
	assert.Eq(t, "def", c.Arg("third").String())
}
