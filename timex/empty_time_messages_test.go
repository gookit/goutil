package timex

import "testing"

func TestHowLongAgoEmptyMessages(t *testing.T) {
	for _, messages := range [][]TimeMessage{nil, {}} {
		if got := HowLongAgo2(60, messages); got != "" {
			t.Errorf("HowLongAgo2(60, %v) = %q, want empty string", messages, got)
		}
	}
}
