package cmdline_test

import (
	"testing"

	"github.com/gookit/goutil/cliutil/cmdline"
	"github.com/gookit/goutil/x/assert"
)

// An arg holding both quote chars was wrapped in single quotes as-is,
// eg: a"b'c became 'a"b'c', which a shell reads back as a"bc: the
// embedded single quote ends the quoted part instead of surviving.
func TestQuote_bothQuoteChars(t *testing.T) {
	assert.Eq(t, `'a"b'\''c'`, cmdline.Quote(`a"b'c`))
	assert.Eq(t, `'a b'\''c"d'`, cmdline.Quote(`a b'c"d`))
}

// Double quotes do not stop $ and backtick expansion in a shell, so an
// arg that needs quoting and holds either one must use single quotes.
func TestQuote_dollarAndBacktick(t *testing.T) {
	assert.Eq(t, `'a'\''$HOME'`, cmdline.Quote(`a'$HOME`))
	assert.Eq(t, `'a $HOME'`, cmdline.Quote(`a $HOME`))
	assert.Eq(t, "'a `id`'", cmdline.Quote("a `id`"))
}

// The quoted form must also survive ParseLine, so a line built by
// LineBuild parses back to the args it was built from.
func TestQuote_parseRoundTrip(t *testing.T) {
	for _, arg := range []string{`a"b'c`, `a b'c"d`, `a'$HOME`, `a $HOME`, "a `id`", `a' b"c`, `a'b c"d`, `a b'c d"e`, "the users' $HOME dir", `a b' "c`} {
		line := cmdline.LineBuild("bin", []string{arg})
		assert.Eq(t, []string{"bin", arg}, cmdline.ParseLine(line))
	}
}
