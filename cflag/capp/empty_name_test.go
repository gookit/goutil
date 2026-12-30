package capp_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/cflag/capp"
	"github.com/gookit/goutil/x/assert"
)

func TestApp_RunWithArgs_EmptyCommandName(t *testing.T) {
	app := capp.NewApp()
	app.SetOutput(new(bytes.Buffer))
	app.Bool("verbose", false, "show more messages")
	app.Add(capp.NewCmd("demo", "demo command"))

	err := app.RunWithArgs([]string{"--verbose", ""})
	assert.ErrMsg(t, err, `input not exists command ""`)
}
