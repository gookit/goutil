package cflag_test

import (
	"testing"

	"github.com/gookit/goutil/cflag"
	"github.com/gookit/goutil/x/assert"
)

func TestFlagArg_check(t *testing.T) {
	c := cflag.NewWith("test", "0.2.1", "test desc")

	assert.PanicsErrMsg(t, func() {
		c.AddArg("", "", false, nil)
	}, "cflag: arg#0 name cannot be empty")

	assert.PanicsErrMsg(t, func() {
		c.AddArg("test", "", true, "def")
	}, "cflag: cannot set default value for 'required' arg: test")

	assert.PanicsMsg(t, func() {
		c.Arg("not-exist")
	}, "cflag: get not binding arg 'not-exist'")

	c.AddArg("test", "", true, nil)
	c.AddArg("test2", "arg2 desc", true, nil)

	arg := c.Arg("test")
	assert.Eq(t, 0, arg.Index)
	assert.Eq(t, "no description", arg.Desc)
	assert.Len(t, c.RemainArgs(), 0)

	arg = c.Arg("test2")
	assert.Eq(t, "arg2 desc", arg.Desc)
	assert.Eq(t, 1, arg.Index)
}

func TestFlagArg_bindWithoutValue(t *testing.T) {
	c := cflag.NewWith("test", "0.2.1", "test desc")
	c.BindArg(cflag.NewArg("src", "source file", true))
	c.BindArg(&cflag.FlagArg{Name: "dst", Desc: "target file"})

	assert.NoErr(t, c.Parse([]string{"a.txt", "b.txt"}))
	assert.Eq(t, "a.txt", c.Arg("src").String())
	assert.Eq(t, "b.txt", c.Arg("dst").String())

	// an optional arg without input has no value
	assert.NoErr(t, c.Parse([]string{"a.txt"}))
	assert.Eq(t, "a.txt", c.Arg("src").String())
	assert.True(t, c.Arg("dst").IsEmpty())
}

func TestFlagArg_HelpDesc(t *testing.T) {
	arg := cflag.NewArg("test", "desc for arg", false)
	assert.Eq(t, "Desc for arg", arg.HelpDesc())

	arg.Required = true
	assert.Eq(t, "<red>*</>Desc for arg", arg.HelpDesc())
}
