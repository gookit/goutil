package cflag_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gookit/goutil/cflag"
	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/x/assert"
)

func Example() {
	opts := struct {
		age  int
		name string
		str1 string
		bol  bool
	}{}

	c := cflag.New(func(c *cflag.CFlags) {
		c.Desc = "this is a demo command"
		c.Version = "0.5.1"
	})
	c.IntVar(&opts.age, "age", 0, "this is a int option;;a")
	c.StringVar(&opts.name, "name", "", "this is a string option and required;true")
	c.StringVar(&opts.str1, "str1", "def-val", "this is a string option with default value;;s")

	c.AddArg("arg1", "this is arg1", true, nil)
	c.AddArg("arg2", "this is arg2", true, nil)
	c.AddArg("arg3", "this is arg3 with default", false, "def-val")

	c.Func = func(c *cflag.CFlags) error {
		// do something ...

		cliutil.Infoln("hello, this is", c.Name())
		cliutil.Infoln("option.age =", opts.age)
		cliutil.Infoln("option.name =", opts.name)
		cliutil.Infoln("option.str1 =", opts.str1)
		cliutil.Infoln("arg1 =", c.Arg("arg1").String())
		cliutil.Infoln("arg2 =", c.Arg("arg2").String())
		cliutil.Infoln("arg3 =", c.Arg("arg3").String())

		return nil
	}

	// c.MustParse(os.Args[1:])
	c.MustParse(nil)
}

func TestSetDebug(t *testing.T) {
	cflag.SetDebug(true)
	assert.True(t, cflag.Debug)
	cflag.SetDebug(false)
}

var glOpts = struct {
	int  int
	str  string
	str1 string
	bol  bool
}{}

func TestNew(t *testing.T) {
	c := cflag.New(
		cflag.WithDesc("desc for the console command"),
		cflag.WithVersion("1.0.2"),
	)
	c.IntVar(&glOpts.int, "int", 0, "this is a int option;true;i")
	c.StringVar(&glOpts.str, "str", "", "this is a string option;;s")
	c.StringVar(&glOpts.str1, "str1", "def-val", "this is a string option with default;;s1")
	c.AddValidator("int", func(val any) error {
		iv := val.(int)
		if iv < 10 {
			return errorx.Raw("value should >= 10")
		}
		return nil
	})
	c.LongHelp = "this is a long help\nthis is a long help\nthis is a long help"
	c.Example = "this is some example for {{cmd}}\nthis is some example for {{cmd}}\nthis is some example for {{cmd}}"

	c.AddArg("ag1", "this is a int option", false, nil)
	c.AddArg("arg3", "this is arg2 with default", false, "def-val")

	// show help
	inArgs := []string{"--help"}
	err := c.Parse(inArgs)
	assert.NoErr(t, err)

	inArgs = []string{"--int", "23"}
	err = c.Parse(inArgs)
	assert.NoErr(t, err)
	assert.Eq(t, 23, glOpts.int)

	// use validate
	inArgs = []string{"--int", "3"}
	err = c.Parse(inArgs)
	assert.Err(t, err)
	assert.ErrMsg(t, err, "flag option 'int': value should >= 10")

	t.Run("help no args", func(t *testing.T) {
		c.HelpOnEmptyArgs = true
		c.MustParse([]string{})
	})

}

func TestCFlags_Parse(t *testing.T) {
	var cmdOpts = struct {
		int  int
		str  string
		str1 string
		bol  bool
	}{}

	c := cflag.New(func(c *cflag.CFlags) {
		c.Desc = "this is a demo command"
		c.Version = "0.5.1"
	})
	c.IntVar(&cmdOpts.int, "int", 0, "this is a int option;false;i")

	assert.PanicsMsg(t, func() {
		c.AddShortcuts("notExist", "d,e")
	}, "cflag: option 'notExist' is not registered")

	// assert.PanicsMsg(t, func() {
	// 	c.AddShortcuts("int", "i,n")
	// }, "cflag: option 'notExist' is not registered")

	// QuickRun
	osArgs := os.Args
	os.Args = []string{"./myapp", "ag1", "ag2"}
	c.QuickRun()
	assert.Eq(t, "[ag1 ag2]", fmt.Sprint(c.RemainArgs()))
	os.Args = osArgs
}

func TestCFlags_Parse_bindArgs(t *testing.T) {

	t.Run("one arg", func(t *testing.T) {
		var str string
		c := newTestFlag()
		c.StringVar(&str, "name", "", "this is a str option;false;n")
		c.AddArg("keyword", "keywords for search repositories")
		err := c.Parse([]string{"-n", "inhere", "keyword1", "more01"})
		assert.NoErr(t, err)
		assert.Eq(t, str, "inhere")
		assert.Eq(t, c.Arg("keyword").String(), "keyword1")
		assert.Eq(t, c.RemainArgs(), []string{"more01"})

		// repeat parse
		err = c.Parse([]string{"-n", "inhere2"})
		assert.NoErr(t, err)
		assert.Eq(t, str, "inhere2")
		assert.Empty(t, c.Arg("keyword").String())
		assert.Empty(t, c.RemainArgs())
	})

	t.Run("more args", func(t *testing.T) {
		c := newTestFlag()
		c.AddArg("keyword", "keywords for search repositories")
		c.AddArg("arg2", "arg 2")
		err := c.Parse([]string{"keyword1", "more01"})
		assert.NoErr(t, err)
		assert.Eq(t, c.Arg("keyword").String(), "keyword1")
		assert.Eq(t, c.Arg("arg2").String(), "more01")
		assert.Empty(t, c.RemainArgs())
	})

	t.Run("more args2", func(t *testing.T) {
		c := newTestFlag()
		c.AddArg("keyword", "keywords for search repositories")
		c.AddArg("arg2", "arg 2")
		err := c.Parse([]string{"keyword1", "more01", "more02"})
		assert.NoErr(t, err)
		assert.Eq(t, c.Arg("keyword").String(), "keyword1")
		assert.Eq(t, c.Arg("arg2").String(), "more01")
		assert.Eq(t, c.RemainArgs(), []string{"more02"})
	})

	t.Run("with array args", func(t *testing.T) {
		var str string
		c := newTestFlag()
		c.StringVar(&str, "name", "", "this is a str option;false;n")
		c.AddArg("keyword", "keywords for search repositories")
		c.AddArg("extras", "extra search conditions, allow multiple", false, nil, true)
		err := c.Parse([]string{"-n", "inhere", "keyword1", "more01", "more02"})
		assert.NoErr(t, err)
		assert.Eq(t, str, "inhere")
		assert.Eq(t, c.Arg("keyword").String(), "keyword1")
		assert.Eq(t, c.Arg("extras").Strings(), []string{"more01", "more02"})
		assert.Empty(t, c.RemainArgs())
	})

	t.Run("options after args", func(t *testing.T) {
		var str string
		var age int
		c := newTestFlag()
		c.StringVar(&str, "name", "", "this is a str option;false;n")
		c.IntVar(&age, "age", 0, "this is an int option;false;a")
		c.AddArg("keyword", "keywords for search repositories")

		err := c.Parse([]string{"keyword1", "--name", "inhere", "more01", "-a", "23"})
		assert.NoErr(t, err)
		assert.Eq(t, "inhere", str)
		assert.Eq(t, 23, age)
		assert.Eq(t, "keyword1", c.Arg("keyword").String())
		assert.Eq(t, []string{"more01"}, c.RemainArgs())
	})

	t.Run("stop parse mark keeps later options as args", func(t *testing.T) {
		var str string
		c := newTestFlag()
		c.StringVar(&str, "name", "", "this is a str option;false;n")
		c.AddArg("keyword", "keywords for search repositories")

		err := c.Parse([]string{"keyword1", "--", "--name", "inhere"})
		assert.NoErr(t, err)
		assert.Eq(t, "", str)
		assert.Eq(t, "keyword1", c.Arg("keyword").String())
		assert.Eq(t, []string{"--name", "inhere"}, c.RemainArgs())
	})

	t.Run("bool and equals options after args", func(t *testing.T) {
		var str string
		var bol bool
		c := newTestFlag()
		c.StringVar(&str, "name", "", "this is a str option;false;n")
		c.BoolVar(&bol, "bool", false, "this is a bool option;false;b")
		c.AddArg("keyword", "keywords for search repositories")

		err := c.Parse([]string{"keyword1", "--bool", "more01", "--name=inhere"})
		assert.NoErr(t, err)
		assert.True(t, bol)
		assert.Eq(t, "inhere", str)
		assert.Eq(t, "keyword1", c.Arg("keyword").String())
		assert.Eq(t, []string{"more01"}, c.RemainArgs())
	})

	t.Run("negative number option value and args", func(t *testing.T) {
		var num int
		c := newTestFlag()
		c.IntVar(&num, "num", 0, "this is an int option;false;n")
		c.AddArg("first", "first number")
		c.AddArg("second", "second number")

		err := c.Parse([]string{"-5", "--num", "-10", "-6"})
		assert.NoErr(t, err)
		assert.Eq(t, -10, num)
		assert.Eq(t, "-5", c.Arg("first").String())
		assert.Eq(t, "-6", c.Arg("second").String())
	})

}

func TestCFlags_Parse_argValidator(t *testing.T) {
	isInt := func(val string) error {
		if _, err := strconv.Atoi(val); err != nil {
			return errors.New("must be an integer")
		}
		return nil
	}

	c := newTestFlag()
	c.AddArg("num", "a number")
	c.AddArg("others", "more numbers", false, nil, true)
	c.Arg("num").Validator = isInt
	c.Arg("others").Validator = isInt

	assert.NoErr(t, c.Parse([]string{"1", "2", "3"}))
	assert.Eq(t, 1, c.Arg("num").Int())
	assert.Eq(t, []string{"2", "3"}, c.Arg("others").Strings())

	assert.ErrMsg(t, c.Parse([]string{"one"}), "argument 'num'(#0): must be an integer")
	assert.ErrMsg(t, c.Parse([]string{"1", "2", "three"}), "argument 'others'(#2): must be an integer")

	// not called for an argument without input
	assert.NoErr(t, c.Parse([]string{}))
	assert.True(t, c.Arg("num").IsEmpty())
}

func newTestFlag() *cflag.CFlags {
	return cflag.New(func(c *cflag.CFlags) {
		c.Desc = "this is a demo command"
		c.Version = "0.5.1"
	})
}

func TestCFlags_wrappedUsageDefinition(t *testing.T) {
	var opts = struct {
		readOnly bool
		name     string
	}{}

	c := cflag.New(cflag.WithDesc("wrapped definitions"))
	buf := new(bytes.Buffer)
	c.SetOutput(buf)
	// a ';' in the desc text is kept; the definition is inside {[...]}
	c.BoolVar(&opts.readOnly, "read-only", false, "disable mutating tools; MCP tools are limited{[;ro]}")
	c.StringVar(&opts.name, "name", "", "user name; full form{[true;n]}")

	assert.NoErr(t, c.Parse([]string{"--ro", "-n", "tom"}))
	assert.True(t, opts.readOnly)
	assert.Eq(t, "tom", opts.name)

	// name is required
	var name string
	c2 := cflag.New()
	c2.StringVar(&name, "name", "", "user name; full form{[true;n]}")
	assert.ErrMsg(t, c2.Parse([]string{}), "flag option 'name' is required")

	buf.Reset()
	c.ShowHelp()
	help := buf.String()
	assert.StrContains(t, help, "--read-only, --ro")
	assert.StrContains(t, help, "Disable mutating tools; MCP tools are limited")
	assert.StrContains(t, help, "User name; full form")
	assert.NotContains(t, help, "{[")
}

func TestCFlags_requiredOption_types(t *testing.T) {
	var intVal int
	var strVal string
	var boolVal bool
	var duration time.Duration
	var ints cflag.Ints
	var strs cflag.Strings
	var kv cflag.KVString

	const usage = "desc;true"
	tests := []struct {
		name string
		bind func(c *cflag.CFlags)
		arg  string
	}{
		{"int", func(c *cflag.CFlags) { c.IntVar(&intVal, "opt", 0, usage) }, "--opt=0"},
		{"string", func(c *cflag.CFlags) { c.StringVar(&strVal, "opt", "", usage) }, "--opt=a"},
		{"bool", func(c *cflag.CFlags) { c.BoolVar(&boolVal, "opt", false, usage) }, "--opt=false"},
		{"duration", func(c *cflag.CFlags) { c.DurationVar(&duration, "opt", 0, usage) }, "--opt=0s"},
		{"ints", func(c *cflag.CFlags) { c.Var(&ints, "opt", usage) }, "--opt=1"},
		{"strings", func(c *cflag.CFlags) { c.Var(&strs, "opt", usage) }, "--opt=a"},
		{"key-value", func(c *cflag.CFlags) { c.Var(&kv, "opt", usage) }, "--opt=a=b"},
		{"func", func(c *cflag.CFlags) { c.Var(cflag.SafeFuncVar(func(string) {}), "opt", usage) }, "--opt=a"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := cflag.New()
			tt.bind(c)
			assert.ErrMsg(t, c.Parse([]string{}), "flag option 'opt' is required")

			c = cflag.New()
			tt.bind(c)
			assert.NoErr(t, c.Parse([]string{tt.arg}))
		})
	}

	t.Run("default value", func(t *testing.T) {
		c := cflag.New()
		c.IntVar(&intVal, "opt", 3, usage)
		assert.NoErr(t, c.Parse([]string{}))
		assert.Eq(t, 3, intVal)
	})

	t.Run("empty string", func(t *testing.T) {
		c := cflag.New()
		c.StringVar(&strVal, "opt", "", usage)
		assert.ErrMsg(t, c.Parse([]string{"--opt="}), "flag option 'opt' is required")
	})
}
