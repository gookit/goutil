package cliutil_test

import (
	"io"
	"strings"
	"testing"

	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/x/assert"
)

func TestRead_PipedLines(t *testing.T) {
	oldIn, oldOut := cliutil.Input, cliutil.Output
	defer func() { cliutil.Input, cliutil.Output = oldIn, oldOut }()

	long := strings.Repeat("a", 5000)
	cliutil.Output = io.Discard
	cliutil.Input = strings.NewReader("tom\r\n18\n\n" + long + "\nlast")

	name, err := cliutil.ReadLine("name? ")
	assert.NoErr(t, err)
	assert.Eq(t, "tom", name)

	age, err := cliutil.ReadInt("age? ")
	assert.NoErr(t, err)
	assert.Eq(t, 18, age)

	ans, err := cliutil.ReadInput("empty? ")
	assert.NoErr(t, err)
	assert.Eq(t, "", ans)

	ans, err = cliutil.ReadLine("long? ")
	assert.NoErr(t, err)
	assert.Eq(t, long, ans)

	ans, err = cliutil.ReadInput("last? ")
	assert.NoErr(t, err)
	assert.Eq(t, "last", ans)

	// at the end
	ans, err = cliutil.ReadInput("more? ")
	assert.NoErr(t, err)
	assert.Eq(t, "", ans)
	_, err = cliutil.ReadLine("more? ")
	assert.Eq(t, io.EOF, err)
}
