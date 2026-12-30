package textscan_test

import (
	"testing"

	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func TestValueToken_LineContinuation(t *testing.T) {
	for text, want := range map[string]string{
		"k = a\\\nb":                 "a\nb",
		"k = a\\\nb\\\nc":            "a\nb\nc",
		"k = a\\\nb\\\nc\\\nd":       "a\nb\nc\nd",
		"k = \"\"\"a\n b\\\nc\"\"\"": "a\n b\\\nc", // not a mark in a block value
	} {
		ts := textscan.NewScanner(text)
		ts.AddMatchers(&textscan.KeyValueMatcher{})

		assert.True(t, ts.Scan())
		assert.Eq(t, want, ts.Token().Value())
		assert.False(t, ts.Scan())
		assert.NoErr(t, ts.Err())
	}
}
