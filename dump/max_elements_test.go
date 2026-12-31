package dump_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
)

func TestDumper_MaxElementsNum(t *testing.T) {
	buf := new(bytes.Buffer)
	d := dump.NewDumper(buf, 2)
	d.WithoutColor()
	d.MaxElementsNum = 2

	d.Print([]int{7, 7, 7})
	assert.Eq(t, 2, strings.Count(buf.String(), "int(7)"))
	assert.StrContains(t, buf.String(), "OVER MAX")

	// not over the limit
	buf.Reset()
	d.Print([]int{7, 7})
	assert.Eq(t, 2, strings.Count(buf.String(), "int(7)"))
	assert.StrNotContains(t, buf.String(), "OVER MAX")
}
