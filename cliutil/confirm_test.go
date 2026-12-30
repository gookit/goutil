package cliutil_test

import (
	"io"
	"strings"
	"testing"

	"github.com/gookit/goutil/cliutil"
	"github.com/gookit/goutil/x/assert"
)

func TestConfirm_DefaultOnEnter(t *testing.T) {
	oldIn, oldOut := cliutil.Input, cliutil.Output
	defer func() { cliutil.Input, cliutil.Output = oldIn, oldOut }()
	cliutil.Output = io.Discard

	for _, tt := range []struct {
		input     string
		def, want bool
	}{
		{"\n", true, true},
		{"\r\n", true, true},
		{"\n", false, false},
		{"y\n", false, true},
		{"n\n", true, false},
	} {
		cliutil.Input = strings.NewReader(tt.input)
		assert.Eq(t, tt.want, cliutil.Confirm("continue?", tt.def))
	}
}
