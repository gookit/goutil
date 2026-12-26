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
		// a quote char must not hide a metacharacter outside the
		// quoted part: bare, each of these runs or expands in sh -c
		{`"a";id`, `'"a";id'`},
		{`'a';id`, `"'a';id"`},
		{`"a";id;"b"`, `'"a";id;"b"'`},
		{`"a"$HOME`, `'"a"$HOME'`},
		{`id;x="a"`, `'id;x="a"'`},
		// plain args stay bare
		{"plain", "plain"},
		{"--flag=value", "--flag=value"},
		{"/path/to/file.txt", "/path/to/file.txt"},
		// already-quoted args stay as they are
		{`"a"`, `"a"`},
		{`'a'`, `'a'`},
		{`--one="two three"`, `--one="two three"`},
	} {
		assert.Eq(t, tt.want, cmdline.Quote(tt.in))
	}
}
