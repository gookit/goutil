package textscan_test

import (
	"testing"

	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func TestKeyValueMatcher_blockValueOnOneLine(t *testing.T) {
	for text, want := range map[string]string{
		`k = """abc"""`:       "abc",
		`k = '''a "b" c'''  `: `a "b" c`,
		`k = """ a  """`:      " a  ",
		`k = """"""`:          "",
	} {
		ts := textscan.NewScanner(text + "\nnext = 1")
		ts.AddMatchers(&textscan.KeyValueMatcher{})

		assert.True(t, ts.Scan(), text)
		assert.Eq(t, want, ts.Token().Value(), text)

		// the next line is not part of the value
		assert.True(t, ts.Scan(), text)
		assert.Eq(t, "1", ts.Token().Value(), text)
		assert.False(t, ts.Scan())
		assert.NoErr(t, ts.Err())
	}
}
