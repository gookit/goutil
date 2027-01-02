package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestUtf8Resize_wideRuneAtLimit(t *testing.T) {
	assert.Eq(t, "中文 ", strutil.Utf8Resize("中文字", 5, comdef.Left))
	assert.Eq(t, " 中文", strutil.Utf8Resize("中文字", 5, comdef.Right))
	assert.Eq(t, "中文 ", strutil.Utf8Resize("中文字", 5, comdef.Center))
	assert.Eq(t, " ", strutil.Utf8Resize("中", 1, comdef.Left))
}
