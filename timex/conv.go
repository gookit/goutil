package timex

import (
	"fmt"
	"strings"
	"time"

	"github.com/gookit/goutil/internal/comfunc"
	"github.com/gookit/goutil/strutil"
)

// Elapsed calc elapsed time from start time to end time.
func Elapsed(start, end time.Time) string {
	dur := end.Sub(start)

	// pick the unit by the size of the duration, so that a negative one
	// (end before start) gets the same unit as its positive counterpart.
	size := dur.Abs()

	switch {
	case size >= time.Hour:
		return fmt.Sprintf("%.2fhrs", dur.Hours())
	case size >= time.Minute:
		return fmt.Sprintf("%.2fmins", dur.Minutes())
	case size >= time.Second:
		return fmt.Sprintf("%.3fs", dur.Seconds())
	case size >= time.Millisecond:
		return fmt.Sprintf("%.2fms", float64(dur.Nanoseconds())/1e6)
	default:
		return fmt.Sprintf("%.2fµs", float64(dur.Nanoseconds())/1e3)
	}
}

// ElapsedNow calc elapsed time from start time to now.
func ElapsedNow(start time.Time) string {
	return Elapsed(start, time.Now())
}

// FormatDuration Formatting time consumption is clock format. 格式化时间消耗为时钟格式
//
// eg: 90 * time.Second => "01:30"
func FormatDuration(d time.Duration) string {
	seconds := int64(d / time.Second)
	if seconds < 0 {
		seconds = 0
	}
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	secs := seconds % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
	}
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

//
// -------- parse time diff to string --------
//

// TimeMessage struct for HowLongAgo2(), FromNowWith()
type TimeMessage struct {
	// Message string or format string
	Message string
	// Seconds time range.
	// first elem is max boundary value, second elem is divisor(unit).
	Seconds []int
}

// TimeMessages time message list.
//
// NOTE: last item.Seconds[0] is min boundary value.
var TimeMessages = []TimeMessage{
	{"< 1 sec ago", []int{0}},
	{"1 sec ago", []int{1}},
	{"%d secs ago", []int{45, 1}},
	{"1 min ago", []int{89}},
	{"%d mins ago", []int{44 * 60, 60}},       // 89s - 44min
	{"1 hour ago", []int{90*60 - 1}},          // 45min - 89min
	{"%d hours ago", []int{21 * 3600, 3600}},  // 90min - 21hr
	{"1 day ago", []int{36*3600 - 1}},         // 22 - 35 hours
	{"%d days ago", []int{30 * 86400, 86400}}, // 36hr - 30 day
	// {"1 week ago", []int{10 * 86400}},          // 7 - 10 days
	// {"%d weeks ago", []int{30 * 86400, 604800}},  // 10 - 30 days
	{"1 month ago", []int{45 * 86400}},                      // 31 - 45 days
	{"%d months ago", []int{319 * 86400, 2592000}},          // 44 - 319 days
	{"1 year ago", []int{547*86400 + 43199}},                // 320 - 547.5 days
	{"%d years ago", []int{547*86400 + 43199, 365 * 86400}}, // >= 547.5 days, unit is year
}

// FromNow format time from now, returns like: 1 hour ago, 2 days ago
//
// refer: https://gist.github.com/davidrleonard/259fe449b1ec13bf7d87cde567ca0fde
func FromNow(t time.Time) string {
	return FromNowWith(t, TimeMessages)
}

// FromNowWith format time from now with custom TimeMessage list
func FromNowWith(u time.Time, tms []TimeMessage) string {
	return HowLongAgo2(int64(time.Since(u).Seconds()), tms)
}

// HowLongAgo format diff time seconds to string. alias of HowLongAgo2()
func HowLongAgo(diffSec int64) string {
	return HowLongAgo2(diffSec, TimeMessages)
}

// HowLongAgo2 format diff time seconds with custom TimeMessage list
func HowLongAgo2(diffSec int64, tms []TimeMessage) string {
	length := len(tms)
	if length == 0 {
		return ""
	}

	var msg string
	var secs []int
	for i, item := range tms {
		msg, secs = item.Message, item.Seconds

		// match success: is last elem or diffSec <= secs[0]
		if i+1 == length || len(secs) == 0 || diffSec <= int64(secs[0]) {
			break
		}
	}

	if len(secs) == 0 {
		return ""
	}
	if len(secs) == 1 {
		return msg
	}
	// round to the nearest unit, so the first value after "1 hour ago" is "2 hours ago"
	// Divide before rounding so adding half a unit cannot overflow.
	unit := int64(secs[1])
	if unit <= 0 {
		return ""
	}
	count := diffSec / unit
	if diffSec%unit >= unit-unit/2 {
		count++
	}
	return fmt.Sprintf(msg, count)
}

//
// -------- parse string to time --------
//

// ToTime parse a datetime string. alias of strutil.ToTime()
func ToTime(s string, layouts ...string) (time.Time, error) { return strutil.ToTime(s, layouts...) }

// ToDur parse a duration string. alias of ToDuration()
func ToDur(s string) (time.Duration, error) { return ToDuration(s) }

// ParseDuration parse a duration string. alias of ToDuration()
func ParseDuration(s string) (time.Duration, error) { return comfunc.ToDuration(s) }

// ToDuration parses a duration string. such as "300ms", "-1.5h" or "2h45m".
// Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".
//
// it like time.ParseDuration, but supports more unit string. eg: "1d", "2w"
func ToDuration(s string) (time.Duration, error) { return comfunc.ToDuration(s) }

// TryToTime parse a date string or duration string to time.Time.
//
// if s is empty, return zero time.
// if s is "now" or a duration string, it is relative to the bt(base time).
// if bt is zero time, will use time.Now() as base time.
func TryToTime(s string, bt time.Time) (time.Time, error) {
	if s == "" {
		return ZeroTime, nil
	}

	if s == "now" {
		// TIP: honor the given base time, like the "0" and duration strings below.
		if !bt.IsZero() {
			return bt, nil
		}
		return time.Now(), nil
	}

	// if s is a duration string, add it to bt(base time)
	if IsDuration(s) {
		dur, err := ToDuration(s)
		if err != nil {
			return ZeroTime, err
		}
		if bt.IsZero() {
			bt = time.Now()
		}
		return bt.Add(dur), nil
	}

	// as a date string, parse it to time.Time
	return ToTime(s)
}

//
// -------- parse string to time range --------
//

// ParseRangeOpt is the option for ParseRange
type ParseRangeOpt struct {
	// BaseTime is the base time for relative time string.
	// if is zero, use time.Now() as base time.
	BaseTime time.Time
	// OneAsEnd is the option for one time range.
	//  - False: "-1h" => "-1h,0"; "1h" => "+1h, feature"
	//  - True:  "-1h" => "zero,-1h"; "1h" => "zero,1h"
	OneAsEnd bool
	// AutoSort is the option for sort the time range.
	AutoSort bool
	// SepChar is the separator char for time range string. default is '~'
	SepChar byte
	// BeforeFn transforms the entire expression once before trimming and parsing.
	BeforeFn func(string) string
	// KeywordFn is the function for parse keyword time string.
	KeywordFn func(string) (time.Time, time.Time, error)
}

func ensureOpt(opt *ParseRangeOpt) *ParseRangeOpt {
	// use a copy, the caller may use the options again for a later call.
	cp := ParseRangeOpt{}
	if opt != nil {
		cp = *opt
	}

	if cp.BaseTime.IsZero() {
		cp.BaseTime = time.Now()
	}
	if cp.SepChar == 0 {
		cp.SepChar = '~'
	}
	return &cp
}

// ParseRange parse time range expression string to time.Time range.
//
//   - "0" and "now" will use opt.BaseTime.
//
// Expression format:
//
//	"-5h~-1h"       	=> 5 hours ago to 1 hour ago
//	"1h~5h"         	=> 1 hour after to 5 hours after
//	"-1h~1h"        	=> 1 hour ago to 1 hour after
//	"-1h"            	=> 1 hour ago to feature. eq "-1h~"
//	"-1h~0"          	=> 1 hour ago to now.
//	"< -1h" OR "~-1h"   => 1 hour ago.
//	"> 1h" OR "1h"     	=> 1 hour after to feature
//	// keyword: now, today, yesterday, tomorrow
//	"today"          => today start to today end
//	"yesterday"      => yesterday start to yesterday end
//	"tomorrow"       => tomorrow start to tomorrow end
//
// Usage:
//
//	start, end, err := ParseRange("-1h~1h", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(start, end)
func ParseRange(expr string, opt *ParseRangeOpt) (start, end time.Time, err error) {
	opt = ensureOpt(opt)
	if opt.BeforeFn != nil {
		expr = opt.BeforeFn(expr)
	}
	expr = strings.TrimSpace(expr)
	if expr == "" {
		err = fmt.Errorf("invalid time range expr %q", expr)
		return
	}

	// parse time range. eg: "5h~1h"
	if strings.IndexByte(expr, opt.SepChar) > -1 {
		s1, s2 := strutil.TrimCut(expr, string(opt.SepChar))
		if s1 == "" && s2 == "" {
			err = fmt.Errorf("invalid time range expr: %s", expr)
			return
		}

		if s1 != "" {
			start, err = TryToTime(s1, opt.BaseTime)
			if err != nil {
				return
			}
		}

		if s2 != "" {
			end, err = TryToTime(s2, opt.BaseTime)
			// auto sort range time
			if opt.AutoSort && err == nil {
				if !start.IsZero() && start.After(end) {
					start, end = end, start
				}
			}
		}

		return
	}

	// single time. eg: "5h", "1h", "-1h"
	if IsDuration(expr) {
		tt, err1 := TryToTime(expr, opt.BaseTime)
		if err1 != nil {
			err = err1
			return
		}

		if opt.OneAsEnd {
			end = tt
		} else {
			start = tt
		}
		return
	}

	// with compare operator. eg: "<1h", ">1h"
	if expr[0] == '<' || expr[0] == '>' {
		operand := strings.Trim(expr[1:], " =")
		if operand == "" {
			err = fmt.Errorf("invalid time range expr: %s", expr)
			return
		}
		tt, err1 := TryToTime(operand, opt.BaseTime)
		if err1 != nil {
			err = err1
			return
		}

		if expr[0] == '<' {
			end = tt
		} else {
			start = tt
		}
		return
	}

	// parse keyword time string
	switch expr {
	case "0", "now":
		if opt.OneAsEnd {
			end = opt.BaseTime
		} else {
			start = opt.BaseTime
		}
	case "today":
		start = DayStart(opt.BaseTime)
		end = DayEnd(opt.BaseTime)
	case "yesterday":
		yd := AddDay(opt.BaseTime, -1)
		start = DayStart(yd)
		end = DayEnd(yd)
	case "tomorrow":
		td := AddDay(opt.BaseTime, 1)
		start = DayStart(td)
		end = DayEnd(td)
	default:
		// single datetime. eg: "2019-01-01"
		tt, err1 := TryToTime(expr, opt.BaseTime)
		if err1 != nil {
			if opt.KeywordFn == nil {
				err = fmt.Errorf("invalid keyword time string: %s", expr)
				return
			}

			start, end, err = opt.KeywordFn(expr)
			return
		}

		if opt.OneAsEnd {
			end = tt
		} else {
			start = tt
		}
	}

	return
}
