package strutil_test

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestUtf8PaddingDefaultSpace(t *testing.T) {
	t.Run("left", func(t *testing.T) {
		assert.Eq(t, "  你", strutil.Utf8Padding("你", "", 4, strutil.PosLeft))
	})
	t.Run("right", func(t *testing.T) {
		assert.Eq(t, "你  ", strutil.Utf8Padding("你", "", 4, strutil.PosRight))
	})
}

func TestPadding(t *testing.T) {
	tests := []struct {
		want, give, pad string
		len             int
		pos             strutil.PosFlag
	}{
		{"ab000", "ab", "0", 5, strutil.PosRight},
		{"000ab", "ab", "0", 5, strutil.PosLeft},
		{"ab012", "ab012", "0", 4, strutil.PosLeft},
		{"ab   ", "ab", "", 5, strutil.PosRight},
		{"   ab", "ab", "", 5, strutil.PosLeft},
	}

	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.Padding(tt.give, tt.pad, tt.len, tt.pos))

		if tt.pos == strutil.PosRight {
			assert.Eq(t, tt.want, strutil.PadRight(tt.give, tt.pad, tt.len))
		} else {
			assert.Eq(t, tt.want, strutil.PadLeft(tt.give, tt.pad, tt.len))
		}
	}

	s := "hi,你好"
	assert.Eq(t, "hi,你好0", strutil.Padding(s, "0", 10, strutil.PosRight))
	assert.Eq(t, "hi,你好 ", strutil.Padding(s, " ", 10, strutil.PosRight))
	assert.Eq(t, "hi,你好000", strutil.Utf8Padding(s, "0", 10, strutil.PosRight))
}

func TestResize(t *testing.T) {
	tests := []struct {
		want, give string
		len        int
		align      strutil.PosFlag
	}{
		{"ab   ", "ab", 5, strutil.PosLeft},
		{"   ab", "ab", 5, strutil.PosRight},
		{"ab012", "ab012", 5, strutil.PosLeft},
		{"ab", "ab", 2, strutil.PosLeft},
	}

	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.Resize(tt.give, tt.len, tt.align))
	}

	want := "       title        "
	assert.Eq(t, want, strutil.Resize("title", 20, strutil.PosMiddle))

	s := "hi,你好"
	fmt.Println(len(s), strutil.Utf8Width(s))
	assert.Eq(t, "hi,你好 ", strutil.Align(s, 10, strutil.PosLeft))
	assert.Eq(t, "hi,你好 ", strutil.Resize(s, 10, strutil.PosLeft))

	// utf8
	assert.Eq(t, "hi,你好   ", strutil.Utf8Align(s, 10, strutil.PosAuto))
	assert.Eq(t, "hi,你好   ", strutil.Utf8Resize(s, 10, comdef.PosAuto))

	// long string
	s1 := "hi,你好 some 内容太长"
	assert.Eq(t, s1, strutil.Align(s1, 13, strutil.PosLeft))
	assert.Eq(t, "hi,你好 some ", strutil.Resize(s1, 15, strutil.PosLeft))

	assert.Eq(t, s1, strutil.Utf8Align(s1, 13, strutil.PosLeft))
	assert.Eq(t, "hi,你好 some 内", strutil.Utf8Resize(s1, 15, comdef.Left))
}

func TestRepeat(t *testing.T) {
	assert.Eq(t, "aaa", strutil.Repeat("a", 3))
	assert.Eq(t, "DD", strutil.Repeat("D", 2))
	assert.Eq(t, "D", strutil.Repeat("D", 1))
	assert.Eq(t, "", strutil.Repeat("A", 0))
	assert.Eq(t, "", strutil.Repeat("D", -3))
}

func TestRepeatRune(t *testing.T) {
	tests := []struct {
		want  []rune
		give  rune
		times int
	}{
		{[]rune("bbb"), 'b', 3},
		{[]rune("..."), '.', 3},
		{[]rune("  "), ' ', 2},
	}

	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.RepeatRune(tt.give, tt.times))
	}
}

func TestRepeatBytes(t *testing.T) {
	assert.Eq(t, []byte("aaa"), strutil.RepeatBytes('a', 3))
	assert.Eq(t, []byte{}, strutil.RepeatBytes('a', 0))
	assert.Eq(t, []byte{}, strutil.RepeatBytes(' ', 0))
	assert.Eq(t, []byte{}, strutil.RepeatBytes(' ', -2))
	assert.Eq(t, []byte{' '}, strutil.RepeatBytes(' ', 1))
	assert.Len(t, strutil.RepeatBytes(' ', 20), 20)
}

func TestPadChars(t *testing.T) {
	tests := []struct {
		wt  []byte
		ls  []byte
		pad byte
		pln int
	}{
		{
			[]byte("aaaabc"), []byte("abc"), 'a', 6,
		},
		{
			[]byte("abc"), []byte("abcd"), 'a', 3,
		},
	}
	for _, item := range tests {
		assert.Eq(t, item.wt, strutil.PadChars(item.ls, item.pad, item.pln, strutil.PosLeft))
		assert.Eq(t, item.wt, strutil.PadBytes(item.ls, item.pad, item.pln, strutil.PosLeft))
		assert.Eq(t, item.wt, strutil.PadBytesLeft(item.ls, item.pad, item.pln))
	}

	tests2 := []struct {
		wt  []byte
		ls  []byte
		pad byte
		pln int
	}{
		{
			[]byte("abcaaa"), []byte("abc"), 'a', 6,
		},
		{
			[]byte("abc"), []byte("abcd"), 'a', 3,
		},
	}
	for _, item := range tests2 {
		assert.Eq(t, item.wt, strutil.PadChars(item.ls, item.pad, item.pln, strutil.PosRight))
		assert.Eq(t, item.wt, strutil.PadBytes(item.ls, item.pad, item.pln, strutil.PosRight))
		assert.Eq(t, item.wt, strutil.PadBytesRight(item.ls, item.pad, item.pln))
	}
}

func TestPadRunes(t *testing.T) {
	assert.Eq(t, []rune("hi123aaa"), strutil.PadRunesRight([]rune("hi123"), 'a', 8))
	assert.Eq(t, []rune("aaahi123"), strutil.PadRunesLeft([]rune("hi123"), 'a', 8))
	assert.Eq(t, []rune("hi123aaa"), strutil.PadRunes([]rune("hi123"), 'a', 8, strutil.PosRight))
}

// runtime error: make slice: cap out of range #76
// https://github.com/gookit/goutil/issues/76
func TestIssues_76(t *testing.T) {
	// TODO
}

func TestCenteredAlignmentWidth(t *testing.T) {
	tests := []struct {
		name      string
		align     func(string, int) string
		input     string
		width     int
		even, odd string
	}{
		{"Align", func(s string, n int) string { return strutil.Align(s, n, comdef.Center) }, "go", 4, " go ", " go  "},
		{"Resize", func(s string, n int) string { return strutil.Resize(s, n, comdef.Center) }, "go", 4, " go ", " go  "},
		{"Utf8Align", func(s string, n int) string { return strutil.Utf8Align(s, n, comdef.Center) }, "你好", 6, " 你好 ", " 你好  "},
		{"Utf8Resize", func(s string, n int) string { return strutil.Utf8Resize(s, n, comdef.Center) }, "你好", 6, " 你好 ", " 你好  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.even, tt.align(tt.input, tt.width))
			assert.Eq(t, tt.odd, tt.align(tt.input, tt.width+1))
			assert.Eq(t, "", tt.align("", 0))
			assert.Eq(t, "  ", tt.align("", 2))
		})
	}
}

func TestPadCharsNegativeLength(t *testing.T) {
	// a negative target length has no content to keep: it behaves like length 0
	// and must not panic in make([]T, length).
	assert.Eq(t, []byte{}, strutil.PadChars([]byte("abc"), 'a', -1, strutil.PosLeft))
	assert.Eq(t, []byte{}, strutil.PadBytes([]byte("abc"), 'a', -1, strutil.PosLeft))
	assert.Eq(t, []byte{}, strutil.PadBytesRight([]byte("abc"), 'a', -1))
	assert.Eq(t, []rune{}, strutil.PadRunes([]rune("abc"), 'a', -1, strutil.PosLeft))
	assert.Eq(t, []rune{}, strutil.PadRunesRight([]rune("abc"), 'a', -1))
}

func TestResizeNegativeLength(t *testing.T) {
	// a negative target length leaves no room for content, so the result is
	// empty instead of panicking on s[:wantLen].
	assert.Eq(t, "", strutil.Resize("abc", -1, comdef.Left))
	assert.Eq(t, "", strutil.Resize("abc", -1, comdef.Center))
	assert.Eq(t, "", strutil.Utf8Resize("中文", -1, comdef.Left))
}

func TestPaddingMultiCharPad(t *testing.T) {
	cases := []struct {
		want, s, pad string
		length       int
		pos          strutil.PosFlag
	}{
		{"abxyxyx", "ab", "xy", 7, strutil.PosRight},
		{"xyxyxab", "ab", "xy", 7, strutil.PosLeft},
		{"abxyxy", "ab", "xy", 6, strutil.PosRight},
		{"abcxy", "abc", "xy", 5, strutil.PosRight},
		{"abé", "ab", "éx", 4, strutil.PosRight},
	}
	for _, c := range cases {
		assert.Eq(t, c.want, strutil.Padding(c.s, c.pad, c.length, c.pos))
	}

	assert.Eq(t, "ab日本", strutil.Utf8Padding("ab", "日本", 6, strutil.PosRight))
	assert.Eq(t, "日本ab", strutil.Utf8Padding("ab", "日本", 6, strutil.PosLeft))
	// A wide pad character that does not fit in the remaining columns is left out.
	assert.Eq(t, "ab日", strutil.Utf8Padding("ab", "日本", 5, strutil.PosRight))
	assert.Eq(t, "你好--", strutil.Utf8Padding("你好", "-", 6, strutil.PosRight))
}
