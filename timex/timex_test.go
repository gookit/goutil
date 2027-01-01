package timex_test

import (
	"math"
	"testing"
	"time"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/jsonutil"
	"github.com/gookit/goutil/timex"
	"github.com/gookit/goutil/x/assert"
)

func TestWrap(t *testing.T) {
	tx := timex.Wrap(time.Now())
	assert.False(t, tx.IsZero())

	// Wrap empty
	tx = timex.Wrap(time.Time{})
	assert.True(t, tx.IsZero())
	assert.True(t, tx.IsEmpty())

	// FromTime
	tx = timex.FromTime(time.Now())
	assert.False(t, tx.IsZero())

	// Local
	tx = timex.Local()
	assert.False(t, tx.IsZero())
	assert.False(t, tx.T().IsZero())

	// FromUnix
	tx = timex.FromUnix(time.Now().Unix())
	assert.False(t, tx.IsZero())

	// LocalByName
	tx = timex.LocalByName("Asia/Shanghai")
	assert.False(t, tx.IsEmpty())
	assert.Equal(t, "Asia/Shanghai", tx.T().Location().String())
}

func TestFromDate(t *testing.T) {
	tx, err := timex.FromDate("2022-04-20 19:40:34")
	assert.NoErr(t, err)
	assert.Eq(t, "2022-04-20 19:40:34", tx.Datetime())

	tx, err = timex.FromDate("2022-04-20 19:40:34", "Y-m-d H:I:S")
	assert.NoErr(t, err)
	assert.Eq(t, "2022-04-20 19:40:34", tx.Datetime())
	assert.Eq(t, tx.Unix(), tx.Timestamp())

	_, err = timex.FromDate("invalid")
	assert.Err(t, err)
}

func TestTimeX_basic(t *testing.T) {
	tx := timex.Now()
	assert.NotEmpty(t, tx.String())
	assert.NotEmpty(t, tx.Datetime())
}

func TestTimeX_Format(t *testing.T) {
	tx := timex.Now()
	assert.Eq(t, tx.Datetime(), tx.DateFormat("Y-m-d H:I:S"))
}

func TestTimeX_Format_withoutLayout(t *testing.T) {
	var data struct {
		At timex.Time `json:"at"`
	}
	assert.NoErr(t, jsonutil.DecodeString(`{"at": "2024-01-02 03:04:05"}`, &data))
	assert.Eq(t, "2024-01-02 03:04:05", data.At.Datetime())
	assert.Eq(t, "2024-01-02 03:04:05", data.At.Format(""))

	// a custom layout is still used
	data.At.Layout = timex.DateOnlyLayout
	assert.Eq(t, "2024-01-02", data.At.Datetime())
}

func TestTimeX_SubUnix(t *testing.T) {
	tx := timex.Now()
	after1m := tx.AddMinutes(1)

	assert.Eq(t, timex.OneMinSec, after1m.SubUnix(tx.Time))
}

func TestTimeX_DateFormat(t *testing.T) {
	tx := timex.Now()
	assert.Eq(t, tx.Format(timex.DefaultLayout), tx.DateFormat("Y-m-d H:I:S"))
	assert.Eq(t, tx.Format(""), tx.DateFormat("Y-m-d H:I:S"))
	assert.Eq(t, tx.Format("2006/01/02 15:04"), tx.TplFormat("Y/m/d H:I"))

	date := tx.Format("06/01/02 15:04")
	dump.V(date)
	assert.Eq(t, date, tx.DateFormat("y/m/d H:I"))

	assert.Eq(t, "23:59:59", tx.DayEnd().DateFormat("H:I:S"))
	assert.Eq(t, "00:00:00", tx.DayStart().DateFormat("H:I:S"))
}

func TestTimeX_AddDay(t *testing.T) {
	tx := timex.New(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))

	yd := tx.Yesterday()
	yd1 := tx.AddDay(-1)
	assert.Eq(t, yd.Unix(), yd1.Unix())
	assert.Eq(t, yd.Unix(), tx.DayAgo(1).Unix())
	assert.Eq(t, yd.Unix(), tx.SubDay(1).Unix())

	assert.Eq(t, "1 day", tx.HowLongAgo(yd.Time))

	assert.True(t, tx.IsAfter(yd.Time))
	assert.True(t, tx.IsAfterUnix(yd.Time.Unix()))
	assert.True(t, yd.IsBefore(tx.Time))
	assert.True(t, yd.IsBeforeUnix(tx.T().Unix()))

	assert.Eq(t, tx.Unix()-yd.Unix(), int64(timex.OneDaySec))

	md := tx.Tomorrow()
	yd2 := tx.DayAfter(1)
	assert.Eq(t, md.Unix(), yd2.Unix())
}

func TestTimeX_AddSeconds(t *testing.T) {
	tx := timex.Now()

	h1 := tx.AddHour(1)
	assert.Eq(t, h1.Unix(), tx.AddString("1h").Unix())

	s1 := tx.AddSeconds(timex.OneHourSec)
	assert.Eq(t, h1.Unix(), s1.Unix())

	assert.Eq(t, timex.OneHour, h1.Diff(tx.Time))
	assert.Eq(t, timex.OneHourSec, h1.DiffSec(tx.Time))
	assert.Eq(t, timex.OneHourSec, h1.DiffUnix(tx.Unix()))

	t2 := s1.SubHour(1)
	assert.Eq(t, tx.Unix(), t2.Unix())
	assert.Eq(t, tx.Unix(), s1.SubMinutes(60).Unix())
}

func TestTimeX_LargeOffsets(t *testing.T) {
	// The offsets fit in a Duration but not in a 32-bit count of seconds.
	const hours = 600_000
	const span = hours * time.Hour
	tx := timex.New(time.Unix(0, 0))

	assert.Eq(t, span, tx.AddHour(hours).Diff(tx.Time))
	assert.Eq(t, -span, tx.SubHour(hours).Diff(tx.Time))
	assert.Eq(t, span, tx.AddMinutes(hours*60).Diff(tx.Time))
	assert.Eq(t, -span, tx.SubMinutes(hours*60).Diff(tx.Time))
	assert.Eq(t, -math.MinInt32*time.Second, tx.SubSeconds(math.MinInt32).Diff(tx.Time))
}

func TestTimeX_HourStart(t *testing.T) {
	tx := timex.Now()
	hs := tx.HourStart()
	he := tx.HourEnd()

	assert.Eq(t, "00:00", hs.DateFormat("I:S"))
	assert.Eq(t, "59:59", he.DateFormat("I:S"))
}

func TestTimeX_CustomHMS(t *testing.T) {
	tx := timex.Now()
	assert.Eq(t, "12:23:34", tx.CustomHMS(12, 23, 34).TplFormat("H:I:S"))

	// it is the start of the second, not the end
	y, m, d := tx.Date()
	want := time.Date(y, m, d, 9, 0, 0, 0, tx.Location())
	assert.True(t, want.Equal(tx.CustomHMS(9, 0, 0).T()))
}

// https://github.com/gookit/goutil/issues/60
func TestTimeX_UnmarshalJSON(t *testing.T) {
	type User struct {
		Time timex.Time `json:"time"`
	}

	req := &User{}
	err := jsonutil.DecodeString(`{
    "time": "2018-10-16 12:34:01"
}`, req)
	assert.NoErr(t, err)
	assert.Eq(t, "2018-10-16 12:34", req.Time.TplFormat("Y-m-d H:i"))

	// UnmarshalText
	tx := &timex.Time{}
	err = tx.UnmarshalText([]byte("2018-10-16 12:34:01"))
	assert.NoErr(t, err)
	assert.Eq(t, "2018-10-16 12:34", tx.TplFormat("Y-m-d H:i"))

	// error
	err = tx.UnmarshalText([]byte("invalid"))
	assert.Err(t, err)

	assert.Nil(t, tx.UnmarshalJSON([]byte("null")))
}

func TestCalendarDaysAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, start := range []time.Time{
		time.Date(2024, time.March, 9, 23, 30, 0, 0, loc),
		time.Date(2024, time.November, 3, 0, 30, 0, 0, loc),
	} {
		next := timex.AddDay(start, 1)
		tx := timex.New(start)
		assert.Eq(t, next, tx.Tomorrow().Time)
		assert.Eq(t, next, tx.DayAfter(1).Time)
		assert.Eq(t, start, timex.New(next).Yesterday().Time)
		assert.Eq(t, start, timex.New(next).DayAgo(1).Time)
	}
}

func TestCalendarDaysAcrossMidnightGap(t *testing.T) {
	for _, tc := range []struct {
		zone  string
		year  int
		month time.Month
		day   int
	}{
		{"America/Santiago", 2026, time.September, 6},
		{"Atlantic/Azores", 2027, time.March, 28},
	} {
		t.Run(tc.zone, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			// The clock jumps from midnight to 01:00 on the target date.
			before := time.Date(tc.year, tc.month, tc.day-1, 0, 30, 0, 123, loc)
			after := time.Date(tc.year, tc.month, tc.day+1, 0, 30, 0, 123, loc)
			want := time.Date(tc.year, tc.month, tc.day, 1, 30, 0, 123, loc)
			assert.Eq(t, want, timex.New(before).Tomorrow().Time)
			assert.Eq(t, want, timex.New(after).Yesterday().Time)

			start := time.Date(tc.year, tc.month, tc.day, 1, 0, 0, 0, loc)
			end := time.Date(tc.year, tc.month, tc.day+1, 0, 0, 0, 0, loc).Add(-time.Nanosecond)
			assert.Eq(t, start, timex.New(want).DayStart().Time)
			for keyword, base := range map[string]time.Time{
				"tomorrow":  before,
				"today":     want,
				"yesterday": after,
			} {
				t.Run(keyword, func(t *testing.T) {
					gotStart, gotEnd, err := timex.ParseRange(keyword, &timex.ParseRangeOpt{BaseTime: base})
					assert.NoErr(t, err)
					assert.Eq(t, start, gotStart)
					assert.Eq(t, end, gotEnd)
				})
			}
		})
	}
}
