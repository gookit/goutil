package timex

import (
	"time"
)

// some time layout or time
const (
	DatetimeLayout = "2006-01-02 15:04:05"
	LayoutWithMs3  = "2006-01-02 15:04:05.000"
	LayoutWithMs6  = "2006-01-02 15:04:05.000000"
	DateOnlyLayout = "2006-01-02"
	TimeOnlyLayout = "15:04:05"

	// ZeroUnix zero unix timestamp
	ZeroUnix int64 = -62135596800
)

var (
	// DefaultLayout template for format time
	DefaultLayout = DatetimeLayout
	// ZeroTime zero time instance
	ZeroTime = time.Time{}
)

// SetLocalByName set local by tz name. eg: UTC, PRC
func SetLocalByName(tzName string) error {
	location, err := time.LoadLocation(tzName)
	if err != nil {
		return err
	}

	time.Local = location
	return nil
}

// NowAddDay add some day time from now
func NowAddDay(day int) time.Time {
	return AddDay(time.Now(), day)
}

// NowAddHour add some hour time from now
func NowAddHour(hour int) time.Time {
	return time.Now().Add(time.Duration(hour) * OneHour)
}

// NowAddMinutes add some minutes time from now
func NowAddMinutes(minutes int) time.Time {
	return time.Now().Add(time.Duration(minutes) * OneMin)
}

// NowAddSec add some seconds time from now. alias of NowAddSeconds()
func NowAddSec(seconds int) time.Time {
	return time.Now().Add(time.Duration(seconds) * time.Second)
}

// NowAddSeconds add some seconds time from now
func NowAddSeconds(seconds int) time.Time {
	return time.Now().Add(time.Duration(seconds) * time.Second)
}

// NowHourStart time
func NowHourStart() time.Time {
	return HourStart(time.Now())
}

// NowHourEnd time
func NowHourEnd() time.Time {
	return HourEnd(time.Now())
}

// AddDay add some day time for given time
func AddDay(t time.Time, day int) time.Time {
	if day == 0 {
		return t
	}
	next := t.AddDate(0, 0, day)
	y, m, d := t.Date()
	if next.Day() == d+day {
		return next
	}

	// In a midnight gap, AddDate can normalize a missing local time
	// onto the previous date. Compute the intended wall time without DST.
	h, min, sec := t.Clock()
	wall := time.Date(y, m, d+day, h, min, sec, t.Nanosecond(), time.UTC)
	if next.Day() != wall.Day() {
		// Reuse the pre-transition offset to move forward across the gap.
		_, offset := next.Zone()
		other := wall.Add(-time.Duration(offset) * time.Second).In(t.Location())
		if other.Day() == wall.Day() {
			return other
		}
	}
	return next
}

// AddHour add some hour time for given time
func AddHour(t time.Time, hour int) time.Time {
	return t.Add(time.Duration(hour) * OneHour)
}

// AddMinutes add some minutes time for given time
func AddMinutes(t time.Time, minutes int) time.Time {
	return t.Add(time.Duration(minutes) * OneMin)
}

// AddSeconds add some seconds time for given time
func AddSeconds(t time.Time, seconds int) time.Time {
	return t.Add(time.Duration(seconds) * time.Second)
}

// AddSec add some seconds time for given time. alias of AddSeconds()
func AddSec(t time.Time, seconds int) time.Time {
	return t.Add(time.Duration(seconds) * time.Second)
}

// hourOffset measures the wall clock time since the top of the local hour.
func hourOffset(t time.Time) time.Duration {
	_, min, sec := t.Clock()
	return time.Duration(min)*time.Minute + time.Duration(sec)*time.Second + time.Duration(t.Nanosecond())
}

// HourStart returns the first instant of the local hour containing t.
func HourStart(t time.Time) time.Time {
	// Work from t so a repeated hour keeps the correct UTC offset.
	start := t.Round(0).Add(-hourOffset(t))
	// A clock change can also start an hour partway through.
	if since, _ := t.ZoneBounds(); !since.IsZero() && start.Before(since) {
		return since
	}
	return start
}

// HourEnd returns the last instant of the local hour containing t.
func HourEnd(t time.Time) time.Time {
	end := t.Round(0).Add(time.Hour - hourOffset(t) - time.Nanosecond)
	if _, until := t.ZoneBounds(); !until.IsZero() && !end.Before(until) {
		return until.Add(-time.Nanosecond)
	}
	return end
}

// DayStart returns the first instant of the local day.
func DayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	// If midnight was skipped, time.Date may have chosen yesterday's offset
	// interval. Its upper bound is the first instant of the requested day.
	if start.Day() != d {
		if _, until := start.ZoneBounds(); !until.IsZero() {
			return until
		}
	}
	// Date can pick the second midnight. If the day had already begun,
	// use the offset before the rollback to find the first one.
	if prev := start.Add(-time.Nanosecond); prev.Day() == d {
		_, before := prev.Zone()
		_, after := start.Zone()
		return start.Add(time.Duration(after-before) * time.Second)
	}
	return start
}

// DayEnd returns the last instant of the local day.
func DayEnd(t time.Time) time.Time {
	y, m, d := t.Date()
	end := time.Date(y, m, d, 23, 59, 59, int(time.Second-time.Nanosecond), t.Location())
	// A clock change can skip the last hour or repeat it. If Date landed
	// on tomorrow or picked the first occurrence, count back from midnight.
	if end.Day() != d || end.Add(time.Nanosecond).Day() == d {
		return time.Date(y, m, d+1, 0, 0, 0, 0, t.Location()).Add(-time.Nanosecond)
	}
	return end
}

// TodayStart time
func TodayStart() time.Time {
	return DayStart(time.Now())
}

// TodayEnd time
func TodayEnd() time.Time {
	return DayEnd(time.Now())
}
