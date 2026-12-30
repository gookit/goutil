package textscan_test

import (
	"testing"

	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func TestCommentToken_MergeLines(t *testing.T) {
	for _, tt := range []struct{ text, want string }{
		{"# one\nk = v", "# one"},
		{"# one\n# two\n# three\nk = v", "# one\n# two\n# three"},
		{"# one\n/* two\nthree */\n# four\nk = v", "# one\n/* two\nthree */\n# four"},
		{"# one\n# two\nk = v # inline", "# one\n# two\n# inline"},
	} {
		ts := textscan.NewScanner(tt.text)
		ts.AddMatchers(&textscan.CommentsMatcher{}, &textscan.KeyValueMatcher{
			InlineComment: true,
			MergeComments: true,
		})

		var got string
		assert.NoErr(t, ts.Each(func(tok textscan.Token) {
			if vt, ok := tok.(*textscan.ValueToken); ok {
				assert.Eq(t, "v", vt.Value())
				got = vt.Comment()
			}
		}))
		assert.Eq(t, tt.want, got)
	}
}
