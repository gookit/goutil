package timex_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gookit/goutil/testutil"
	"github.com/gookit/goutil/timex"
	"github.com/gookit/goutil/x/assert"
)

func TestElapsedNow(t *testing.T) {
	// The exact formatting is checked with a fixed end time: ElapsedNow takes time.Now()
	// itself, and the few microseconds between that call and the start time turn
	// "204.00ms" into "204.01ms" on a slow CI runner.
	now := time.Now()
	cases := []struct {
		elapsed time.Duration
		want    string
	}{
		{204 * time.Minute, "3.40hrs"},
		{184 * time.Second, "3.07mins"},
		{1204 * time.Millisecond, "1.204s"},
		{204 * time.Millisecond, "204.00ms"},
	}
	for _, c := range cases {
		assert.Eq(t, c.want, timex.Elapsed(now.Add(-c.elapsed), now))
	}

	// sub-microsecond values: only the unit is stable
	assert.StrContains(t, timex.Elapsed(now.Add(-2304*time.Nanosecond), now), "2.")

	// ElapsedNow still measures from the given start time to now
	assert.StrContains(t, timex.ElapsedNow(now.Add(-2*time.Hour)), "hrs")
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		input    time.Duration
		expected string
	}{
		{30 * time.Second, "00:30"},
		{90 * time.Second, "01:30"},
		{3661 * time.Second, "01:01:01"},
		{7200 * time.Second, "02:00:00"},
		{200*24*time.Hour - time.Nanosecond, "4799:59:59"},
		{200 * 24 * time.Hour, "4800:00:00"},
		{3_000_000_000 * time.Second, "833333:20:00"},
		{-1 * time.Second, "00:00"},
	}

	for _, tt := range tests {
		result := timex.FormatDuration(tt.input)
		assert.Eq(t, tt.expected, result, "%v", tt.input)
	}
}

func TestFromNow(t *testing.T) {
	lastIdx := len(timex.TimeMessages) - 1
	for i, tm := range timex.TimeMessages {
		sec := tm.Seconds[0]
		if i == lastIdx {
			sec *= 3
		} else if i > 2 {
			sec = sec - i*i
		}

		nt := time.Now().Add(-time.Duration(sec) * time.Second)
		s := timex.FromNow(nt)
		fmt.Println(s, "- from:", tm)
		assert.StrContains(t, s, strings.Replace(tm.Message, "%d", "", -1))
	}
}

func TestHowLongAgo(t *testing.T) {
	assert.Eq(t, "< 1 sec ago", timex.HowLongAgo(-23))

	tests := []struct {
		sec  int64
		want string
	}{
		{0, "< 1 sec ago"},
		{1, "1 sec ago"},
		{2, "2 secs ago"},
		{45, "45 secs ago"},
		{46, "1 min ago"},
		{89, "1 min ago"},
		{90, "2 mins ago"},
		{119, "2 mins ago"},
		{44 * 60, "44 mins ago"},
		{44*60 + 1, "1 hour ago"},
		{89*60 + 59, "1 hour ago"},
		{90 * 60, "2 hours ago"},
		{21 * 3600, "21 hours ago"},
		{21*3600 + 1, "1 day ago"},
		{35*3600 + 1, "1 day ago"},
		{36 * 3600, "2 days ago"},
		{30 * 86400, "30 days ago"},
		{30*86400 + 1, "1 month ago"},
		{45 * 86400, "1 month ago"},
		{45*86400 + 1, "2 months ago"},
		{319 * 86400, "11 months ago"},
		{320 * 86400, "1 year ago"},
		{547 * 86400, "1 year ago"},
		{548 * 86400, "2 years ago"},
		{1000 * 86400, "3 years ago"},
		{547*86400 + 1, "1 year ago"},
		{547*86400 + 43200, "2 years ago"},
		{10 * 365 * 86400, "10 years ago"},
		{35 * 365 * 86400, "35 years ago"},
		{100 * 365 * 86400, "100 years ago"},
		{1<<63 - 1, "292471208678 years ago"},
	}
	for _, tt := range tests {
		assert.Eq(t, tt.want, timex.HowLongAgo(tt.sec))
	}

	// a plural message never comes with the number 1. eg: "1 mins ago"
	for sec := int64(0); sec < 3*360*86400; sec += 7 {
		s := timex.HowLongAgo(sec)
		assert.False(t, strings.HasPrefix(s, "1 ") && strings.HasSuffix(s, "s ago"), "%d seconds: %s", sec, s)
	}
}

func TestTryToTime(t *testing.T) {
	tn := timex.Now()
	nowDt := tn.Datetime()

	// duration string
	durTests := []struct {
		in  string
		out string
		ok  bool
	}{
		{"now", nowDt, true},
		{"0", nowDt, true},
		{"3s", tn.AddSeconds(3).Datetime(), true},
		{"3m", tn.AddMinutes(3).Datetime(), true},
	}

	for _, item := range durTests {
		tt, err := timex.TryToTime(item.in, tn.T())
		if item.ok {
			assert.NoErr(t, err)
		} else {
			assert.Err(t, err)
		}
		assert.Eq(t, item.out, timex.Format(tt), "in=%s", item.in)
	}

	// NOTE: "now" and "0" should use the given base time, no wall-clock reads.
	fixed := time.Date(2020, 1, 2, 3, 4, 5, 0, time.Local)
	for _, in := range []string{"now", "0"} {
		tt, err := timex.TryToTime(in, fixed)
		assert.NoErr(t, err)
		assert.Eq(t, "2020-01-02 03:04:05", timex.Format(tt), "in=%s", in)
	}

	bt := timex.ZeroTime
	assert.True(t, bt.IsZero())
	assert.Neq(t, 0, bt.Unix())

	noErrTests := []struct {
		in  string
		out string
	}{
		// date string
		{"2020-01-02 15:04:05", "2020-01-02 15:04:05"},
		{"2020-01-02", "2020-01-02 00:00:00"},
		{"2020-01-02 15:04", "2020-01-02 15:04:00"},
		{"2020-01-02 15", "2020-01-02 15:00:00"},
		{"2020-01-02 15:04:05.123", "2020-01-02 15:04:05"},
		{"2020-01-02 15:04:05.123456", "2020-01-02 15:04:05"},
		{"2020-01-02 15:04:05.123456789", "2020-01-02 15:04:05"},
		{"2020-01-02T15:04:05.123456789+08:00", "2020-01-02 15:04:05"},
	}

	for _, item := range noErrTests {
		tt, err := timex.TryToTime(item.in, bt)
		assert.NoErr(t, err)
		assert.Eq(t, item.out, timex.Format(tt))
	}
}

func TestTryToTimeZeroBase(t *testing.T) {
	for _, item := range []struct {
		input string
		delta time.Duration
	}{
		{"now", 0},
		{"0", 0},
		{"1h", time.Hour},
		{"-1h", -time.Hour},
		{"1day", 24 * time.Hour},
	} {
		t.Run(item.input, func(t *testing.T) {
			before := time.Now().Add(item.delta)
			got, err := timex.TryToTime(item.input, time.Time{})
			after := time.Now().Add(item.delta)
			assert.NoErr(t, err)
			assert.True(t, !got.Before(before) && !got.After(after),
				"got %s; want between %s and %s", got, before, after)
		})
	}
}

func TestParseRange(t *testing.T) {
	testutil.SetTimeLocalUTC()
	defer testutil.RestoreTimeLocal()

	tests := []struct {
		input string
		start int64
		end   int64
		ok    bool
	}{
		// date string
		{"2020-01-02 15:04:05", 1577977445, timex.ZeroUnix, true},
		{"2020-01-02 15:04:05~2020-01-03 15:04:05", 1577977445, 1578063845, true},
		{"2020-01-02 15:04:06~", 1577977446, timex.ZeroUnix, true},
		{"~2020-01-02 15:04:07", timex.ZeroUnix, 1577977447, true},
		// duration string
		{"-5s", 1672671840, timex.ZeroUnix, true},
		{"> 5s", 1672671850, timex.ZeroUnix, true},
		{">= 5s", 1672671850, timex.ZeroUnix, true},
		{"-5s~5s", 1672671840, 1672671850, true},
		{"~5s", timex.ZeroUnix, 1672671850, true},
		{"< 5s", timex.ZeroUnix, 1672671850, true},
		{"1h", 1672675445, timex.ZeroUnix, true},
		{"1hour", 1672675445, timex.ZeroUnix, true},
		// invalid
		{"~", timex.ZeroUnix, timex.ZeroUnix, false},
		{"<", timex.ZeroUnix, timex.ZeroUnix, false},
		{">", timex.ZeroUnix, timex.ZeroUnix, false},
		{"<= ", timex.ZeroUnix, timex.ZeroUnix, false},
		{">=", timex.ZeroUnix, timex.ZeroUnix, false},
		{" ", timex.ZeroUnix, timex.ZeroUnix, false},
		{"invalid", timex.ZeroUnix, timex.ZeroUnix, false},
		{"2invalid", timex.ZeroUnix, timex.ZeroUnix, false},
		{"<= 2invalid", timex.ZeroUnix, timex.ZeroUnix, false},
	}

	bt, err := timex.FromDate("2023-01-02 15:04:05")
	assert.NoError(t, err)
	opt := &timex.ParseRangeOpt{
		BaseTime: bt.T(),
	}

	for _, item := range tests {
		start, end, err := timex.ParseRange(item.input, opt)
		assert.Eq(t, item.ok, err == nil, "err for %q", item.input)
		assert.Eq(t, item.start, start.Unix(), "start for %q", item.input)
		assert.Eq(t, item.end, end.Unix(), "end for %q", item.input)
	}

	t.Run("keyword now", func(t *testing.T) {
		start, end, err := timex.ParseRange("now", nil)
		assert.NoError(t, err)
		// NOTE: the parse uses its own time.Now() as base time. allow a 1s wall-clock tick
		// between the parse and the check here, to avoid a boundary flake.
		assert.Lte(t, timex.Now().Unix()-start.Unix(), int64(1))
		assert.Gte(t, timex.Now().Unix()-start.Unix(), int64(0))
		assert.Eq(t, timex.ZeroUnix, end.Unix())

		start, end, err = timex.ParseRange("~now", nil)
		assert.NoError(t, err)
		assert.Eq(t, timex.ZeroUnix, start.Unix())
		assert.Lte(t, timex.Now().Unix()-end.Unix(), int64(1))
		assert.Gte(t, timex.Now().Unix()-end.Unix(), int64(0))
	})

	t.Run("keyword now with base time", func(t *testing.T) {
		start, end, err := timex.ParseRange("now", opt)
		assert.NoError(t, err)
		assert.Eq(t, bt.Unix(), start.Unix())
		assert.Eq(t, timex.ZeroUnix, end.Unix())

		start, end, err = timex.ParseRange("now", &timex.ParseRangeOpt{BaseTime: bt.T(), OneAsEnd: true})
		assert.NoError(t, err)
		assert.Eq(t, timex.ZeroUnix, start.Unix())
		assert.Eq(t, bt.Unix(), end.Unix())
	})

	t.Run("keyword today", func(t *testing.T) {
		now := timex.Now()
		start, end, err := timex.ParseRange("today", nil)
		assert.NoError(t, err)
		assert.Eq(t, now.DayStart().Unix(), start.Unix())
		assert.Eq(t, now.DayEnd().Unix(), end.Unix())

		start, end, err = timex.ParseRange("~today", nil)
		assert.Error(t, err)
		assert.Eq(t, timex.ZeroUnix, start.Unix())
		assert.Eq(t, timex.ZeroUnix, end.Unix())
	})

	t.Run("keyword yesterday", func(t *testing.T) {
		yd := timex.Now().DayAgo(1)
		start, end, err := timex.ParseRange("yesterday", nil)
		assert.NoError(t, err)
		assert.Eq(t, yd.DayStart().Unix(), start.Unix())
		assert.Eq(t, yd.DayEnd().Unix(), end.Unix())

		start, end, err = timex.ParseRange("~yesterday", nil)
		assert.Error(t, err)
		assert.Eq(t, timex.ZeroUnix, start.Unix())
		assert.Eq(t, timex.ZeroUnix, end.Unix())
	})

	t.Run("keyword tomorrow", func(t *testing.T) {
		td := timex.Now().DayAfter(1)
		start, end, err := timex.ParseRange("tomorrow", nil)
		assert.NoError(t, err)
		assert.Eq(t, td.DayStart().Unix(), start.Unix())
		assert.Eq(t, td.DayEnd().Unix(), end.Unix())

		start, end, err = timex.ParseRange("~tomorrow", nil)
		assert.Error(t, err)
		assert.Eq(t, timex.ZeroUnix, start.Unix())
		assert.Eq(t, timex.ZeroUnix, end.Unix())
	})

	t.Run("before parsing", func(t *testing.T) {
		base := bt.T()
		var inputs []string
		opt := &timex.ParseRangeOpt{
			BaseTime: base,
			BeforeFn: func(expr string) string {
				inputs = append(inputs, expr)
				return strings.ReplaceAll(expr, " to ", "~")
			},
		}

		start, end, err := timex.ParseRange(" -1h to 2h ", opt)
		assert.NoError(t, err)
		assert.Eq(t, []string{" -1h to 2h "}, inputs)
		assert.Eq(t, base.Add(-time.Hour), start)
		assert.Eq(t, base.Add(2*time.Hour), end)
	})

	t.Run("empty expression after preprocessing", func(t *testing.T) {
		opt := &timex.ParseRangeOpt{BeforeFn: func(string) string { return " " }}
		_, _, err := timex.ParseRange("1h", opt)
		assert.Error(t, err)
	})

	t.Run("auto sort", func(t *testing.T) {
		opt := &timex.ParseRangeOpt{
			AutoSort: true,
		}
		start, end, err := timex.ParseRange("2020-01-02 15:04:05~2020-01-01 15:04:05", opt)
		assert.NoError(t, err)
		assert.Gt(t, end.Unix(), start.Unix())
	})
}

func TestElapsed_unitBoundaries(t *testing.T) {
	start := time.Date(2024, 3, 6, 13, 4, 5, 0, time.UTC)
	cases := []struct {
		elapsed time.Duration
		want    string
	}{
		// exactly one unit is shown in that unit, not as 60 or 1000 of the smaller one
		{time.Hour, "1.00hrs"},
		{time.Minute, "1.00mins"},
		{time.Second, "1.000s"},
		{time.Millisecond, "1.00ms"},
		// just below a unit stays in the smaller one
		{time.Hour - time.Second, "59.98mins"},
		{time.Second - time.Millisecond, "999.00ms"},
		{999 * time.Microsecond, "999.00µs"},
		{0, "0.00µs"},
		// end before start: same unit, with a minus sign
		{time.Duration(-1 << 63), "-2562047.79hrs"},
		{-2 * time.Hour, "-2.00hrs"},
		{-90 * time.Second, "-1.50mins"},
		{-1500 * time.Millisecond, "-1.500s"},
		{-5 * time.Millisecond, "-5.00ms"},
	}
	for _, c := range cases {
		assert.Eq(t, c.want, timex.Elapsed(start, start.Add(c.elapsed)), "elapsed: %s", c.elapsed)
	}
}
