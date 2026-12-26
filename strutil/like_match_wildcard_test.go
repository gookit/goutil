package strutil

import "testing"

func TestLikeMatchInternalWildcard(t *testing.T) {
	for _, tc := range []struct {
		pattern, value string
		want           bool
	}{
		{"a%c", "abc", true},
		{"a%c", "ac", true},
		{"a%c", "ab", false},
		{"a%c", "xabc", false},
		{"%a%b%", "xaxbx", true},
		{"%a%b%", "xbxax", false},
		{"a%a", "aa", true},
		{"a%a", "a", false},
		{"%ab%ab", "ababab", true},
		{"%ab%ab", "ab", false},
		{"a%%c", "abc", true},
	} {
		if got := LikeMatch(tc.pattern, tc.value); got != tc.want {
			t.Errorf("LikeMatch(%q, %q) = %t, want %t", tc.pattern, tc.value, got, tc.want)
		}
	}
}
