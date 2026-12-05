package timex_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/timex"
)

func TestStandardDurationSyntax(t *testing.T) {
	parsers := map[string]func(string) (time.Duration, error){
		"strutil.ToDuration":  strutil.ToDuration,
		"timex.ToDuration":    timex.ToDuration,
		"timex.ToDur":         timex.ToDur,
		"timex.ParseDuration": timex.ParseDuration,
	}
	base := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	for _, input := range []string{
		"+1s", ".5s", "-.5s", "+.5s", "1h.5m", "+1h30m",
		"0", "+0", "-0", "1s", "-1.5h", "1.s", "1us", "1µs", "1μs",
		"2562047h47m16.854775807s", "-2562047h47m16.854775808s",
	} {
		t.Run(input, func(t *testing.T) {
			want, err := time.ParseDuration(input)
			if err != nil {
				t.Fatal(err)
			}
			for name, parse := range parsers {
				got, err := parse(input)
				if err != nil || got != want {
					t.Errorf("%s(%q) = %v, %v; want %v", name, input, got, err, want)
				}
			}
			if !timex.IsDuration(input) {
				t.Errorf("IsDuration(%q) = false", input)
			}
			got, err := timex.TryToTime(input, base)
			if err != nil || !got.Equal(base.Add(want)) {
				t.Errorf("TryToTime(%q) = %v, %v; want %v", input, got, err, base.Add(want))
			}
		})
	}
}
