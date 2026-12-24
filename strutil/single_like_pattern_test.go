package strutil

import "testing"

func TestLikeMatchShortPatterns(t *testing.T) {
	for _, tc := range []struct {
		pattern, value string
		want           bool
	}{
		{"x", "x", true},
		{"x", "y", false},
		{"", "", true},
		{"", "x", false},
		{"%", "", true},
		{"%", "xyz", true},
		{"%%", "xyz", true},
	} {
		if got := LikeMatch(tc.pattern, tc.value); got != tc.want {
			t.Errorf("LikeMatch(%q, %q) = %t, want %t", tc.pattern, tc.value, got, tc.want)
		}
	}
}
