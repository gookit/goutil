package textscan_test

import (
	"testing"

	"github.com/gookit/goutil/strutil/textscan"
	"github.com/gookit/goutil/x/assert"
)

func TestCommentsEndSpaces(t *testing.T) {
	for _, end := range []string{"*/", "*/ ", "*/\t ", " */"} {
		assert.True(t, textscan.CommentsDetectEnd("b "+end))

		ts := textscan.NewScanner("/* a\nb " + end + "\nk = v")
		ts.AddMatchers(&textscan.CommentsMatcher{}, &textscan.KeyValueMatcher{})

		var kinds []textscan.Kind
		assert.NoErr(t, ts.Each(func(tok textscan.Token) { kinds = append(kinds, tok.Kind()) }))
		assert.Eq(t, []textscan.Kind{textscan.TokComments, textscan.TokValue}, kinds)
	}
	assert.False(t, textscan.CommentsDetectEnd("a */ b"))
}
