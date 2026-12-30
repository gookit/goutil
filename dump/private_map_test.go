package dump_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
)

func TestDump_PrivateMapKeys(t *testing.T) {
	type point struct{ x, y int }
	type data struct {
		ints   map[int]string
		bools  map[bool]string
		points map[point]string
		strs   map[string]string
	}

	buf := new(bytes.Buffer)
	dump.NewWithOptions(dump.WithoutPosition(), dump.WithoutColor(), dump.WithoutOutput(buf)).Print(data{
		ints:   map[int]string{7: "a"},
		bools:  map[bool]string{true: "b"},
		points: map[point]string{{1, 2}: "c"},
		strs:   map[string]string{"key": "d"},
	})

	out := buf.String()
	assert.NotContains(t, out, " Value>")
	assert.StrContains(t, out, `7: string("a")`)
	assert.StrContains(t, out, `true: string("b")`)
	assert.StrContains(t, out, `{x:1, y:2}: string("c")`)
	assert.StrContains(t, out, `key: string("d")`)
}
