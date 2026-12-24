package strutil

import "testing"

func TestBaseConvLargeDecimal(t *testing.T) {
	if got := BaseConv("4294967296", 10, 16); got != "100000000" {
		t.Fatalf("got %q, want 100000000", got)
	}
}
