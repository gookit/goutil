package strutil

import "testing"

func TestCamelLiteralSeparator(t *testing.T) {
	for _, tc := range []struct {
		input, sep, want string
	}{
		{"one:::two", "::", "one:Two"},
		{"one::::two", "::", "oneTwo"},
		{"oneababtwo", "ab", "oneTwo"},
		{"one_two", "", "one_two"},
	} {
		if got := CamelCase(tc.input, tc.sep); got != tc.want {
			t.Errorf("CamelCase(%q, %q) = %q, want %q", tc.input, tc.sep, got, tc.want)
		}
	}
}
