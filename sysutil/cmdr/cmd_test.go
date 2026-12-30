package cmdr_test

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/gookit/goutil/sysutil/cmdr"
	"github.com/gookit/goutil/x/assert"
)

func TestFirstLine(t *testing.T) {
	output := "hi \r\nthere\n\r\nlast\r\n"
	assert.Eq(t, "hi ", cmdr.FirstLine(output))
	assert.Eq(t, []string{"hi ", "there", "", "last"}, cmdr.OutputLines(output))
	assert.Eq(t, "hi\r", cmdr.FirstLine("hi\r"))
	assert.Eq(t, []string{"hi\r"}, cmdr.OutputLines("hi\r"))
}

func TestNewCmd(t *testing.T) {
	c := cmdr.NewCmd("ls").
		WithArg("-l").
		WithArgs([]string{"-h"}).
		AddArg("-a").
		AddArgf("%s", "./")

	assert.Eq(t, "ls", c.BinName())
	assert.Eq(t, "ls", c.IDString())
	assert.StrContains(t, "ls", c.BinOrPath())
	assert.NotContains(t, c.OnlyArgs(), "ls")

	c.OnBefore(func(c *cmdr.Cmd) {
		assert.Eq(t, "ls -l -h -a ./", c.Cmdline())
	})

	// SafeOutput
	out := c.SafeOutput()
	fmt.Println(out)
	assert.NotEmpty(t, out)
	assert.NotEmpty(t, cmdr.OutputLines(out))
	assert.NotEmpty(t, cmdr.FirstLine(out))

	c.ResetArgs()
	assert.Len(t, c.Args, 1)
	assert.Empty(t, c.OnlyArgs())
}

func TestCmdRun(t *testing.T) {
	t.Run("AllOutput", func(t *testing.T) {
		c := cmdr.NewCmd("echo", "OK")
		assert.Eq(t, "OK", c.Args[1])
		output, err := c.AllOutput()
		assert.NoErr(t, err)
		assert.Eq(t, "OK\n", output)
	})
}

func TestCmd_Copy(t *testing.T) {
	c := cmdr.NewCmd("echo", "one").AppendEnv(map[string]string{"CMDR_BASE": "1"}).SetVar("name", "one")
	envLn := len(c.Env)

	c2 := c.Copy("two").WithWorkDir("testdata").SetVar("name", "two")
	c3 := c.Copy()
	c2.AppendEnv(map[string]string{"CMDR_COPY": "two"})
	c3.AppendEnv(map[string]string{"CMDR_COPY": "three"})

	assert.Eq(t, []string{"echo", "two"}, c2.Args)
	assert.Eq(t, []string{"echo"}, c3.Args)
	assert.Eq(t, "CMDR_COPY=two", c2.Env[envLn])
	assert.Eq(t, "CMDR_COPY=three", c3.Env[envLn])

	// the source command is not changed
	assert.Eq(t, []string{"echo", "one"}, c.Args)
	assert.Eq(t, "", c.Dir)
	assert.Len(t, c.Env, envLn)
	assert.Eq(t, "one", c.Vars["name"])

	// each one can be run
	for want, cmd := range map[string]*cmdr.Cmd{"one\n": c.Copy("one"), "two\n": c.Copy("two")} {
		out, err := cmd.Output()
		assert.NoErr(t, err)
		assert.Eq(t, want, out)
	}
	out, err := c.Output()
	assert.NoErr(t, err)
	assert.Eq(t, "one\n", out)
}

func TestCmd_Copy_withContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// the copy is stopped by the context of the source command
	start := time.Now()
	assert.Err(t, cmdr.CmdWithCtx(ctx, "sleep", "1").Copy("10").Run())
	assert.True(t, time.Since(start) < 5*time.Second)
}

func TestCmd_WithBin(t *testing.T) {
	goBin, err := exec.LookPath("go")
	assert.NoErr(t, err)

	t.Run("name", func(t *testing.T) {
		c := cmdr.NewCmd("git", "version").WithBin("go")
		assert.Eq(t, "go", c.BinName())
		assert.Eq(t, goBin, c.Path)
	})

	t.Run("path", func(t *testing.T) {
		c := cmdr.NewCmd("git", "version").WithBin(goBin)
		assert.Eq(t, goBin, c.BinName())
		assert.Eq(t, goBin, c.Path)

		out, err := c.Output()
		assert.NoErr(t, err)
		assert.StrContains(t, out, "go version")
	})

	t.Run("replace a not found bin", func(t *testing.T) {
		for _, name := range []string{"go", goBin} {
			out, err := cmdr.NewCmd("cmdr-not-exist", "version").WithBin(name).Output()
			assert.NoErr(t, err)
			assert.StrContains(t, out, "go version")
		}
	})
}
