package strutil

import "testing"

func TestZeroColumnPadding(t *testing.T) {
	for _, pad := range []string{"\u0301", "\u200d"} {
		if got := Utf8Padding("ab", pad, 4, PosRight); got != "ab  " {
			t.Errorf("padding with %q gave %q", pad, got)
		}
	}
}
