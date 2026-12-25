package strutil

import (
	"strconv"
	"testing"
)

func TestBaseConvRuneAlphabet(t *testing.T) {
	for i, want := range []string{"零", "一", "一零", "一一"} {
		if got := BaseConvIntByTpl(uint64(i), "零一"); got != want {
			t.Errorf("encoded %d as %q, want %q", i, got, want)
		}
		if got := BaseConvByTpl(want, "零一", Base10Chars); got != strconv.Itoa(i) {
			t.Errorf("decoded %q as %q", want, got)
		}
	}
}
