package timex_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/timex"
	"github.com/gookit/goutil/x/assert"
)

func TestAddSeconds(t *testing.T) {
	nw := time.Now()

	nt := timex.AddSec(nw, 10)
	assert.True(t, nt.After(nw))
	nt = timex.AddSeconds(nw, 10)
	assert.True(t, nt.After(nw))

	// add hour
	nt = timex.AddHour(nw, 1)
	assert.True(t, nt.After(nw))

	// add day
	nt = timex.AddDay(nw, 1)
	assert.True(t, nt.After(nw))

	// add minutes
	nt = timex.AddMinutes(nw, 1)
	assert.True(t, nt.After(nw))
}

func TestNowAddSec(t *testing.T) {
	nw := time.Now()

	nt := timex.NowAddSec(10)
	assert.True(t, nt.After(nw))

	nt = timex.NowAddSeconds(10)
	assert.True(t, nt.After(nw))
}

func TestDayStartRepeatedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Amman")
	if err != nil {
		t.Fatal(err)
	}

	// On October 29, 2021, the clock went from 01:00 back to 00:00.
	first := time.Date(2021, time.October, 28, 21, 0, 0, 0, time.UTC).In(loc)
	for _, minutes := range []int{30, 90} {
		local := first.Add(time.Duration(minutes) * time.Minute)
		want := "2021-10-29T00:00:00+03:00"
		assert.Eq(t, want, timex.DayStart(local).Format(time.RFC3339))
		assert.Eq(t, want, timex.New(local).DayStart().Format(time.RFC3339))

		start, _, err := timex.ParseRange("today", &timex.ParseRangeOpt{BaseTime: local})
		assert.NoErr(t, err)
		assert.Eq(t, want, start.Format(time.RFC3339))
	}
}

func TestAddDayZeroRepeatedHour(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// Both instants read 01:30, on opposite sides of the fall rollback.
	for _, hour := range []int{5, 6} {
		local := time.Date(2024, time.November, 3, hour, 30, 0, 123, time.UTC).In(loc)
		assert.Eq(t, local, timex.AddDay(local, 0))
		assert.Eq(t, local, timex.New(local).SubDay(0).T())
	}
}

func TestDayEndAcrossDST(t *testing.T) {
	for _, tc := range []struct {
		name, zone, instant, end string
	}{
		{"repeated last hour", "America/Santiago", "2024-04-07T03:30:00Z",
			"2024-04-06T23:59:59.999999999-04:00"},
		{"skipped last hour", "Asia/Dhaka", "2009-06-19T12:00:00Z",
			"2009-06-19T22:59:59.999999999+06:00"},
		{"skipped midnight", "America/Santiago", "2024-09-07T16:00:00Z",
			"2024-09-07T23:59:59.999999999-04:00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			instant, err := time.Parse(time.RFC3339, tc.instant)
			if err != nil {
				t.Fatal(err)
			}
			local := instant.In(loc)
			assert.Eq(t, tc.end, timex.DayEnd(local).Format(time.RFC3339Nano))
			assert.Eq(t, tc.end, timex.New(local).DayEnd().Format(time.RFC3339Nano))

			_, end, err := timex.ParseRange("today", &timex.ParseRangeOpt{BaseTime: local})
			assert.NoErr(t, err)
			assert.Eq(t, tc.end, end.Format(time.RFC3339Nano))
		})
	}
}

func TestHourBoundsAcrossDST(t *testing.T) {
	for _, tc := range []struct {
		name, zone, instant, start, end string
	}{
		{"first 01:30", "America/New_York", "2024-11-03T05:30:15.123Z",
			"2024-11-03T01:00:00-04:00", "2024-11-03T01:59:59.999999999-04:00"},
		{"second 01:30", "America/New_York", "2024-11-03T06:30:15.123Z",
			"2024-11-03T01:00:00-05:00", "2024-11-03T01:59:59.999999999-05:00"},
		{"rollback after midnight", "America/St_Johns", "2009-11-01T02:30:30Z",
			"2009-11-01T00:00:00-02:30", "2009-11-01T00:00:59.999999999-02:30"},
		{"half-hour gap", "Australia/Lord_Howe", "2024-10-05T15:45:00Z",
			"2024-10-06T02:30:00+11:00", "2024-10-06T02:59:59.999999999+11:00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loc, err := time.LoadLocation(tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			instant, err := time.Parse(time.RFC3339Nano, tc.instant)
			if err != nil {
				t.Fatal(err)
			}
			local := instant.In(loc)
			tx := timex.New(local)
			assert.Eq(t, tc.start, timex.HourStart(local).Format(time.RFC3339Nano))
			assert.Eq(t, tc.end, timex.HourEnd(local).Format(time.RFC3339Nano))
			assert.Eq(t, tc.start, tx.HourStart().Format(time.RFC3339Nano))
			assert.Eq(t, tc.end, tx.HourEnd().Format(time.RFC3339Nano))
		})
	}
}
