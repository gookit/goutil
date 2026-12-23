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
