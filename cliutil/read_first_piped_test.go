package cliutil_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/x/assert"
)

func TestReadFirst_keepNextLines(t *testing.T) {
	oldIn, oldOut := cliutil.Input, cliutil.Output
	defer func() { cliutil.Input, cliutil.Output = oldIn, oldOut }()

	cliutil.Output = new(bytes.Buffer)
	cliutil.Input = strings.NewReader("yes\ny\n\nno\n你好\ntom\nq")

	assert.True(t, cliutil.Confirm("one?"))
	assert.True(t, cliutil.Confirm("two?"))
	assert.True(t, cliutil.Confirm("empty line, use default?", true))

	ans, err := cliutil.ReadFirst("")
	assert.NoErr(t, err)
	assert.Eq(t, "n", ans)

	r, err := cliutil.ReadFirstRune("")
	assert.NoErr(t, err)
	assert.Eq(t, '你', r)

	name, err := cliutil.ReadLine("")
	assert.NoErr(t, err)
	assert.Eq(t, "tom", name)

	// no line end on the last line
	b, err := cliutil.ReadFirstByte("")
	assert.NoErr(t, err)
	assert.Eq(t, byte('q'), b)

	_, err = cliutil.ReadFirstByte("")
	assert.Eq(t, io.EOF, err)
	_, err = cliutil.ReadFirstRune("")
	assert.Eq(t, io.EOF, err)
}
