package strutil

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// RuneIsWord char: a-zA-Z
func RuneIsWord(c rune) bool {
	return RuneIsLower(c) || RuneIsUpper(c)
}

// RuneIsLower char
func RuneIsLower(c rune) bool {
	return 'a' <= c && c <= 'z'
}

// RuneIsUpper char
func RuneIsUpper(c rune) bool {
	return 'A' <= c && c <= 'Z'
}

// RunePos alias of the strings.IndexRune
func RunePos(s string, ru rune) int { return strings.IndexRune(s, ru) }

// IsSpaceRune returns true if the given rune is a space, otherwise false.
func IsSpaceRune(r rune) bool {
	return r <= 256 && IsSpace(byte(r)) || unicode.IsSpace(r)
}

// Utf8Len count rune of the string.
//
// Examples:
//
//	str := "hi,你好"
//
//	len(str) // 9
//	strutil.RunesWidth(str) // 7 一个中文字占两个字符
//	RuneCount(str) = Utf8Len(s) // 5 按字算
func Utf8Len(s string) int { return utf8.RuneCountInString(s) }

// Utf8len count rune of the string.
func Utf8len(s string) int { return utf8.RuneCountInString(s) }

// RuneCount of the string.
//
// Examples:
//
//	str := "hi,你好"
//
//	len(str) // 9
//	strutil.RunesWidth(str) // 7 一个中文字占两个字符
//	RuneCount(str) = utf8.RuneCountInString(s) // 5 按字算
func RuneCount(s string) int { return len([]rune(s)) }

// RuneWidth of the rune: the number of terminal columns it occupies.
//
//   - East Asian Wide and Fullwidth runes take 2 columns.
//   - Control characters, combining marks (Mn, Me) and format characters (Cf,
//     e.g. zero width joiner) take 0 columns.
//   - Everything else takes 1 column, including East Asian Ambiguous runes
//     (é, Greek, Cyrillic, box drawing ─), as modern terminals render them.
//
// Example:
//
//	RuneWidth('你') // 2
//	RuneWidth('a') // 1
//	RuneWidth('\n') // 0
func RuneWidth(r rune) int {
	// fast path: printable ASCII needs no table lookup
	if r >= ' ' && r <= '~' {
		return 1
	}

	if unicode.IsControl(r) || unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	switch width.LookupRune(r).Kind() {
	case width.EastAsianFullwidth, width.EastAsianWide:
		return 2
	}
	return 1
}

// isSpacingMark reports whether r is drawn as part of the cluster before it
// although it takes a column of its own: the spacing combining marks (the
// Devanagari vowel signs, for one) and the Thai and Lao sara am. A line must
// not end between such a mark and its base.
func isSpacingMark(r rune) bool {
	return r == 0x0E33 || r == 0x0EB3 || unicode.Is(unicode.Mc, r)
}

// clusterStart returns the index of the base that rs[i] is drawn on, which is
// i itself unless rs[i] is a spacing mark or a zero-width mark.
func clusterStart(rs []rune, i int) int {
	for i > 0 && (isSpacingMark(rs[i]) || RuneWidth(rs[i]) == 0 && !unicode.IsControl(rs[i])) {
		i--
	}
	return i
}

// clusterWidth returns the width of the base rs[0] together with the spacing
// and zero-width marks that follow it.
func clusterWidth(rs []rune) int {
	w := RuneWidth(rs[0])
	for _, r := range rs[1:] {
		if !isSpacingMark(r) && (RuneWidth(r) != 0 || unicode.IsControl(r)) {
			break
		}
		w += RuneWidth(r)
	}
	return w
}

// TextWidth utf8 string width. alias of RunesWidth()
func TextWidth(s string) int { return Utf8Width(s) }

// Utf8Width utf8 string width. alias of RunesWidth
func Utf8Width(s string) int { return RunesWidth([]rune(s)) }

// RunesWidth utf8 runes string width.
//
// Examples:
//
//	str := "hi,你好"
//
//	len(str) // 9
//	strutil.RunesWidth(str) // 7 一个中文字占两个字符
//	len([]rune(str)) = utf8.RuneCountInString(s) // 5 按字算
func RunesWidth(rs []rune) (w int) {
	if len(rs) == 0 {
		return
	}

	for _, runeVal := range rs {
		w += RuneWidth(runeVal)
	}
	return w
}

// Truncate alias of the Utf8Truncate()
func Truncate(s string, w int, tail string) string { return Utf8Truncate(s, w, tail) }

// TextTruncate alias of the Utf8Truncate()
func TextTruncate(s string, w int, tail string) string { return Utf8Truncate(s, w, tail) }

// Utf8Truncate a string with given width.
func Utf8Truncate(s string, w int, tail string) string { return utf8Truncate(s, Utf8Width(s), w, tail) }

// utf8Truncate a string with given width.
func utf8Truncate(s string, sw, w int, tail string) string {
	if sw <= w {
		return s
	}

	if tailWidth := TextWidth(tail); tailWidth > w {
		// Cut the tail itself using the same rune and cluster boundaries.
		s, tail = tail, ""
	} else {
		w -= tailWidth
	}

	i := 0
	r := []rune(s)

	tmpW := 0
	for ; i < len(r); i++ {
		cw := RuneWidth(r[i])
		if tmpW+cw > w {
			break
		}
		tmpW += cw
	}
	// The rune that did not fit may be a mark: the base goes with it.
	if i < len(r) {
		i = clusterStart(r, i)
	}
	return string(r[0:i]) + tail
}

// Chunk split string to chunks by size.
// func Chunk[T ~string](s T, size int) []T {
// }

// TextSplit alias of the Utf8Split()
func TextSplit(s string, w int) []string { return Utf8Split(s, w) }

// Utf8Split split a string by width.
//
// A width below 1 cannot be split, so the whole string is returned as one item.
func Utf8Split(s string, w int) []string {
	sw := Utf8Width(s)
	if w < 1 || sw <= w {
		return []string{s}
	}

	tmpW := 0
	var tmpS strings.Builder

	ss := make([]string, 0, sw/w+1)
	rs := []rune(s)
	for i, r := range rs {
		rw := RuneWidth(r)
		// A base moves to the next chunk with the spacing marks after it.
		if rw > 0 && !isSpacingMark(r) && tmpW+clusterWidth(rs[i:]) > w && tmpS.Len() > 0 {
			ss = append(ss, tmpS.String())
			tmpW = 0
			tmpS.Reset()
		}
		// Keep zero-width runes with the preceding base even at a full width.
		tmpW += rw
		tmpS.WriteRune(r)
	}

	if tmpS.Len() > 0 {
		ss = append(ss, tmpS.String())
	}
	return ss
}

// TextWrap a string by "\n". alias of the WidthWrap()
func TextWrap(s string, w int) string { return WidthWrap(s, w) }

// WidthWrap a string by "\n"
//
// Example:
//
//		s := "hello 你好, world 世界"
//	 s1 := strutil.TextWrap(s, 6) // "hello \n你好, \nworld \n世界"
func WidthWrap(s string, w int) string {
	tmpW := 0
	var out strings.Builder
	out.Grow(len(s))

	rs := []rune(s)
	for i, r := range rs {
		cw := RuneWidth(r)
		if r == '\n' {
			out.WriteRune(r)
			tmpW = 0
			continue
		}

		// A wide rune can occupy a line on its own. Don't add an empty
		// line before it or split off its zero-width marks.
		// The spacing marks after a base are kept on its line: the base goes
		// to the next one when they do not all fit.
		need := cw
		if cw > 0 && !isSpacingMark(r) {
			need = clusterWidth(rs[i:])
		}
		if !isSpacingMark(r) && tmpW+need > w && (w < 1 || (tmpW > 0 && cw > 0)) {
			out.WriteByte('\n')
			tmpW = 0
		}

		out.WriteRune(r)
		tmpW += cw
	}
	return out.String()
}

// WordWrap text string and limit width.
// Each existing newline starts a new line with its own width budget.
// Spaces between words are retained within a line and count toward its width.
// A separating space becomes a newline when the next word does not fit;
// words longer than w are kept whole.
func WordWrap(s string, w int) string {
	var out strings.Builder
	out.Grow(len(s))

	for {
		line, rest, more := strings.Cut(s, "\n")
		wrapLine(&out, line, w)
		if !more {
			return out.String()
		}
		out.WriteByte('\n')
		s = rest
	}
}

func wrapLine(out *strings.Builder, line string, w int) {
	if !strings.Contains(line, " ") {
		out.WriteString(line)
		return
	}

	tmpW := 0
	separator := ""
	for {
		word, rest, more := strings.Cut(line, " ")
		cw := TextWidth(word)
		if tmpW+len(separator)+cw > w {
			if tmpW != 0 || (out.Len() > 0 && !strings.HasSuffix(out.String(), "\n")) {
				out.WriteByte('\n')
			}
			tmpW = 0
			separator = ""
		}

		out.WriteString(separator)
		out.WriteString(word)
		tmpW += len(separator) + cw
		if !more {
			return
		}
		separator = " "
		line = rest
	}
}

// Runes data slice
type Runes []rune

// Padding a rune to want length and with position
func (rs Runes) Padding(pad rune, length int, pos PosFlag) []rune {
	return PadChars(rs, pad, length, pos)
}

// PadLeft a rune to want length
func (rs Runes) PadLeft(pad rune, length int) []rune {
	return rs.Padding(pad, length, PosLeft)
}

// PadRight a rune to want length
func (rs Runes) PadRight(pad rune, length int) []rune {
	return rs.Padding(pad, length, PosRight)
}
