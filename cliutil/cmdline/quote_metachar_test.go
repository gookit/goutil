package cmdline_test

import (
	"testing"

	"github.com/gookit/goutil/cliutil/cmdline"
	"github.com/gookit/goutil/x/assert"
)

// An arg holding a shell metacharacter must be quoted even when it has
// no space or quote char, otherwise a shell expands or splits it.
func TestQuoteShellMetachars(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"$HOME", `'$HOME'`},
		{"a;b", `'a;b'`},
		{"a|b", `'a|b'`},
		{"a&b", `'a&b'`},
		{"a>b", `'a>b'`},
		{"*.go", `'*.go'`},
		{"a\nb", "'a\nb'"},
		{`a\b`, `'a\b'`},
		{"`id`", "'`id`'"},
		// plain args stay bare
		{"plain", "plain"},
		{"--flag=value", "--flag=value"},
		{"/path/to/file.txt", "/path/to/file.txt"},
	} {
		assert.Eq(t, tt.want, cmdline.Quote(tt.in))
	}
}
