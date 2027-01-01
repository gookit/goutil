package timex

import "testing"

func TestHowLongAgoEmptyMessages(t *testing.T) {
	for _, messages := range [][]TimeMessage{nil, {}} {
		if got := HowLongAgo2(60, messages); got != "" {
			t.Errorf("HowLongAgo2(60, %v) = %q, want empty string", messages, got)
		}
	}
}

func TestHowLongAgoInvalidSeconds(t *testing.T) {
	cases := []struct {
		name     string
		diffSec  int64
		messages []TimeMessage
	}{
		{
			name:     "nil seconds on single item",
			diffSec:  60,
			messages: []TimeMessage{{Message: "now"}},
		},
		{
			name:     "empty seconds before next item",
			diffSec:  60,
			messages: []TimeMessage{{Message: "a", Seconds: []int{}}, {Message: "b", Seconds: []int{10}}},
		},
		{
			name:     "zero divisor",
			diffSec:  30,
			messages: []TimeMessage{{Message: "%d secs ago", Seconds: []int{60, 0}}},
		},
		{
			name:     "negative divisor",
			diffSec:  30,
			messages: []TimeMessage{{Message: "%d secs ago", Seconds: []int{60, -10}}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HowLongAgo2(tc.diffSec, tc.messages); got != "" {
				t.Errorf("HowLongAgo2(%d, %v) = %q, want empty string", tc.diffSec, tc.messages, got)
			}
		})
	}
}
