package strutil_test

import (
	"testing"
	"unicode"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestRuneWidth(t *testing.T) {
	assert.Eq(t, 3, len("你"))
	assert.Eq(t, 1, len("\n"))
	assert.Eq(t, 2, strutil.RuneWidth('你'))
	assert.Eq(t, 1, strutil.RuneWidth('a'))
	assert.Eq(t, 0, strutil.RuneWidth('\n'))

	// fullwidth punctuation and Hangul are wide
	assert.Eq(t, 2, strutil.RuneWidth('，'))
	assert.Eq(t, 2, strutil.RuneWidth('한'))
	// combining marks and format characters take no column
	assert.Eq(t, 0, strutil.RuneWidth('\u0301'))
	assert.Eq(t, 0, strutil.RuneWidth('\u200d'))
	// ambiguous runes render as one column in common terminals
	assert.Eq(t, 1, strutil.RuneWidth('é'))
	assert.Eq(t, 1, strutil.RuneWidth('Ж'))
	assert.Eq(t, 1, strutil.RuneWidth('─'))
	// neutral runes (e.g. Arabic) take one column
	assert.Eq(t, 1, strutil.RuneWidth('ع'))
	assert.Eq(t, 0, strutil.RuneWidth('\t'))
	// "é" written as e + combining acute, then a wide rune
	assert.Eq(t, 3, strutil.TextWidth("e\u0301你"))
}

func TestRuneWidth_ascii(t *testing.T) {
	for r := rune(0); r <= 0x9f; r++ {
		want := 1
		if unicode.IsControl(r) {
			want = 0
		}
		assert.Eq(t, want, strutil.RuneWidth(r), "rune %U", r)
	}
}

func BenchmarkUtf8Width(b *testing.B) {
	for name, s := range map[string]string{
		"ascii": "github.com/gookit/goutil 2026-12-27 OK",
		"mixed": "hello 你好, world 世界",
		"cjk":   "你好世界你好世界",
	} {
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				strutil.Utf8Width(s)
			}
		})
	}
}

func TestUtf8Len(t *testing.T) {
	str := "Hello, 世界"

	assert.Eq(t, 7, len("Hello, "))
	assert.Eq(t, 13, len(str))
	assert.Eq(t, 9, strutil.RuneCount(str))
	assert.Eq(t, 9, strutil.Utf8len(str))
	assert.Eq(t, 9, strutil.Utf8Len(str))
	assert.Eq(t, 11, strutil.TextWidth(str))
	assert.Eq(t, 11, strutil.Utf8Width(str))
	assert.True(t, strutil.IsValidUtf8(str))
}

func TestUtf8Width(t *testing.T) {
	assert.Eq(t, 0, strutil.TextWidth(""))

	// case from bun.js
	// assert.Eq(t, 2, strutil.TextWidth("🇺🇸"))     // Now: 2 (was: 1) - flag emoji
	// assert.Eq(t, 2, strutil.TextWidth("👋🏽"))     // Now: 2 (was: 4) - emoji + skin tone
	// assert.Eq(t, 2, strutil.TextWidth("👨‍👩‍👧"))  // Now: 2 (was: 8) - ZWJ family sequence
	// assert.Eq(t, 0, strutil.TextWidth("\u2060")) // Now: 0 (was: 1) - word joiner
}

func TestUtf8Truncate(t *testing.T) {
	s := "hello 你好, world 世界"
	assert.Eq(t, "hello 你好", strutil.Truncate(s, 10, ""))
	assert.Eq(t, "hello ...", strutil.TextTruncate(s, 10, "..."))
	assert.Eq(t, "hello 你好", strutil.TextTruncate("hello 你好", 20, "..."))
}

func TestUtf8TruncateWideTail(t *testing.T) {
	assert.Eq(t, "..", strutil.Utf8Truncate("abcdef", 2, "..."))
	assert.Eq(t, "", strutil.Utf8Truncate("abc", 0, "..."))
	assert.Eq(t, "世", strutil.Utf8Truncate("abcdef", 3, "世界"))
	assert.Eq(t, "", strutil.Utf8Truncate("abc", 1, "कि"))
	assert.Eq(t, "ab", strutil.Utf8Truncate("ab", 2, "..."))
}

func TestUtf8Split(t *testing.T) {
	s := "hello 你好, world 世界"
	assert.Eq(t, []string{"hello ", "你好, ", "world ", "世界"}, strutil.TextSplit(s, 6))
	assert.Eq(t, []string{"hello 你好"}, strutil.TextSplit("hello 你好", 10))
}

func TestWidthWrap(t *testing.T) {
	s := "hello 你好, world 世界"
	assert.Eq(t, "hello \n你好, \nworld \n世界", strutil.TextWrap(s, 6))
	s = "hello, world"
	assert.Eq(t, "hel\nlo,\n wo\nrld", strutil.TextWrap(s, 3))
}

func TestWidthWrapWideRunes(t *testing.T) {
	for _, tt := range []struct {
		name, input, want string
	}{
		{"wide first rune", "你好", "你\n好"},
		{"after newline", "a\n界b", "a\n界\nb"},
		{"combining marks", "你\u0301好\u0301", "你\u0301\n好\u0301"},
		{"variation selector", "a界\ufe0fb", "a\n界\ufe0f\nb"},
		{"explicit blank line", "界\n\n界", "界\n\n界"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.want, strutil.WidthWrap(tt.input, 1))
			assert.Eq(t, tt.want, strutil.TextWrap(tt.input, 1))
		})
	}
}

func TestWordWrap(t *testing.T) {
	s := "hello 你好, world 世界"
	assert.Eq(t, "hello\n你好,\nworld\n世界", strutil.WordWrap(s, 6))
	s = "hello, world"
	assert.Eq(t, "hello,\nworld", strutil.WordWrap(s, 3))
}

func TestWordWrap_preservesWordSeparators(t *testing.T) {
	tests := []struct {
		name  string
		input string
		width int
		want  string
	}{
		{"unwrapped words", "hello world", 80, "hello world"},
		{"exact width", "alpha beta", 10, "alpha beta"},
		{"separator exceeds width", "alpha beta", 9, "alpha\nbeta"},
		{"multiple lines", "one two three", 6, "one\ntwo\nthree"},
		{"wide runes", "你好 world", 10, "你好 world"},
		{"combining rune", "a\u0301 b", 3, "a\u0301 b"},
		{"zero width combining token", "\u0301 a", 1, "\u0301\na"},
		{"zero width format token", "\u200b a", 1, "\u200b\na"},
		{"zero width control token", "\t a", 1, "\t\na"},
		{"existing newline without extra blank line", "\n a", 1, "\na"},
		{"multiple spaces", "one  two", 20, "one  two"},
		{"surrounding spaces", " one two ", 20, " one two "},
		{"only spaces", "  ", 5, "  "},
		{"existing newline without wrap", "one\ntwo three", 80, "one\ntwo three"},
		{"reset width after newline", "abcd\ne f", 4, "abcd\ne f"},
		{"wrap before newline", "ab cd\ne", 5, "ab cd\ne"},
		{"consecutive newlines", "ab cd\n\ne f", 3, "ab\ncd\n\ne f"},
		{"newline before space", "abc\n def", 3, "abc\ndef"},
		{"wide words on separate lines", "你 好\r\n世 界", 5, "你 好\r\n世 界"},
		{"single word", "hello", 80, "hello"},
		{"long words", "hello, world", 3, "hello,\nworld"},
		{"existing wide wrap", "hello 你好, world 世界", 6, "hello\n你好,\nworld\n世界"},
		{"empty", "", 5, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.want, strutil.WordWrap(tt.input, tt.width))
		})
	}
}

// A spacing mark takes a column of its own but is drawn with the base before
// it: the vowel signs of "किताब" and "हिन्दी", the sara am of "ทำงาน". Cutting
// between them leaves the mark alone at the start of the next piece.
func TestTextCutsKeepSpacingMarksWithBase(t *testing.T) {
	// किताब: क ि त ा ब, "कि" and "ता" are one cluster each
	hindi := "\u0915\u093f\u0924\u093e\u092c"
	// ทำงาน: ท ำ ง า น, only "ทำ" is a cluster of two runes
	thai := "\u0e17\u0e33\u0e07\u0e32\u0e19"

	assert.Eq(t, "", strutil.Truncate(hindi, 1, ""))
	assert.Eq(t, "\u0915\u093f", strutil.Truncate(hindi, 2, ""))
	assert.Eq(t, "\u0915\u093f", strutil.Truncate(hindi, 3, ""))
	assert.Eq(t, "\u0e17\u0e33", strutil.Truncate(thai, 2, ""))
	assert.Eq(t, "\u0e17\u0e33\u0e07", strutil.Truncate(thai, 3, ""))

	assert.Eq(t, []string{"\u0915\u093f", "\u0924\u093e", "\u092c"}, strutil.Utf8Split(hindi, 1))
	assert.Eq(t, []string{"\u0915\u093f", "\u0924\u093e\u092c"}, strutil.Utf8Split(hindi, 3))
	assert.Eq(t, []string{"\u0e17\u0e33", "\u0e07", "\u0e32", "\u0e19"}, strutil.Utf8Split(thai, 1))

	assert.Eq(t, "\u0915\u093f\n\u0924\u093e\n\u092c", strutil.WidthWrap(hindi, 1))
	assert.Eq(t, "\u0915\u093f\n\u0924\u093e\u092c", strutil.WidthWrap(hindi, 3))
	assert.Eq(t, "\u0e17\u0e33\n\u0e07\n\u0e32\n\u0e19", strutil.WidthWrap(thai, 1))
}

func TestTextCutsKeepEmojiModifiersWithBase(t *testing.T) {
	for modifier := rune(0x1F3FB); modifier <= 0x1F3FF; modifier++ {
		hand := "👍" + string(modifier)
		text := hand + "!"
		assert.Eq(t, "", strutil.Truncate(text, 2, ""))
		assert.Eq(t, []string{hand, "!"}, strutil.Utf8Split(text, 2))
		assert.Eq(t, hand+"\n!", strutil.WidthWrap(text, 2))
	}
}
