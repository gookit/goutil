package cliutil_test

import (
	"testing"

	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/x/assert"
)

func TestNewTableBuilder_ownDefaultStyle(t *testing.T) {
	cols, rows := []string{"name"}, [][]any{{"tom"}}
	want := cliutil.FormatTable(cols, rows)

	tb := cliutil.NewTableBuilder()
	tb.BorderLeft = "#"
	tb.HeaderColor = "red"
	assert.NotEq(t, want, tb.Format(cols, rows))

	// other tables still use the default style
	assert.Eq(t, want, cliutil.FormatTable(cols, rows))
}
