package comfunc

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// A duration number, in the forms time.ParseDuration accepts: "1", "1.5", "1." or ".5".
const durNum = `(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)`

var (
	// check is duration string. TIP: extend unit d,w.  eg: "1d", "2w"
	//
	// time.ParseDuration() is max support hour "h".
	durStrReg = regexp.MustCompile(`(?i)^[+-]?(` + durNum + `(?:ns|us|µs|μs|ms|s|m|h|d|w))+$`)

	// check long duration string. 验证整体格式是否符合
	//
	// eg: "1hour", "2hours", "3minutes", "4mins", "5days", "1weeks", "1month"
	//
	// Only the units parseLongUnit knows are listed, so a string IsDuration
	// accepts is one ToDuration can parse: "1hxyz" is not a duration.
	durStrRegL = regexp.MustCompile(`(?i)^[+-]?(` + durNum +
		`(?:ns|us|µs|μs|ms|months?|weeks?|days?|hours?|minutes?|mins?|seconds?|secs?|s|m|h|d|w))+$`)
	// use for parse duration string. see ToDuration()
	//
	// NOTE: 解析时，不能加最后的 `+` 会导致只匹配了最后一组 时间单位
	durStrRegL2 = regexp.MustCompile(`(` + durNum +
		`)(ns|us|µs|μs|ms|months?|weeks?|days?|hours?|minutes?|mins?|seconds?|secs?|s|m|h|d|w)`)
)

// IsDuration check the string is a duration string.
func IsDuration(s string) bool {
	if _, err := time.ParseDuration(s); err == nil {
		return true
	}
	if durStrReg.MatchString(s) {
		return true
	}
	return durStrRegL.MatchString(s)
}

// ToDuration parses a duration string. such as "300ms", "-1.5h" or "2h45m".
// Valid time units are "ns", "us" (or "µs"), "ms", "s", "m", "h".
//
// Diff of time.ParseDuration:
//   - support extends unit d, w at the end of string. such as "1d", "2w".
//   - support extends unit: month, week, day
//   - support long string unit at the end. such as "1hour", "2hours", "3minutes", "4mins", "5days", "1weeks".
//
// If the string is not a valid duration string, it will return an error.
func ToDuration(s string) (time.Duration, error) {
	if dur, err := time.ParseDuration(s); err == nil {
		return dur, nil
	}
	ln := len(s)
	if ln == 0 {
		return 0, fmt.Errorf("empty duration string")
	}

	s = strings.ToLower(s)

	// check duration string is valid
	if !durStrRegL.MatchString(s) {
		return 0, fmt.Errorf("invalid duration string: %s", s)
	}

	// if ln < 4 AND end != d|w, directly call time.ParseDuration()
	if ln < 4 && s[ln-1] != 'd' && s[ln-1] != 'w' {
		return time.ParseDuration(s)
	}

	// time.ParseDuration() is not support long unit.
	ssList := durStrRegL2.FindAllStringSubmatch(s, -1)
	// fmt.Println(ssList)
	bts := make([]byte, 0, ln)
	if s[0] == '-' {
		bts = append(bts, '-')
	}

	// only one element. eg: "1day"
	if len(ssList) == 1 {
		bts = parseLongUnit(ssList[0], bts)
	} else {
		// more than one element. eg: "1day2hour3min"
		for _, ss := range ssList {
			if len(ss) == 3 {
				bts = parseLongUnit(ss, bts)
			}
		}
	}

	return time.ParseDuration(string(bts))
}

// convert to short unit
func parseLongUnit(ss []string, bts []byte) []byte {
	// eg: "3sec" -> ss=[3sec, -3, sec]
	num, unit := ss[1], ss[2]
	switch unit {
	case "month", "months":
		// time lib max unit is hour, so need convert by 24 * 30*n
		bts = appendNumToBytes(bts, num, 24*30)
		bts = append(bts, 'h')
	case "w", "week", "weeks":
		// time lib max unit is hour, so need convert by 24 * 7*n
		bts = appendNumToBytes(bts, num, 24*7)
		bts = append(bts, 'h')
	case "d", "day", "days":
		// time lib max unit is hour, so need convert by 24*n
		bts = appendNumToBytes(bts, num, 24)
		bts = append(bts, 'h')
	case "hour", "hours":
		bts = append(bts, num...)
		bts = append(bts, 'h')
	case "min", "mins", "minute", "minutes":
		bts = append(bts, num...)
		bts = append(bts, 'm')
	case "sec", "secs", "second", "seconds":
		bts = append(bts, num...)
		bts = append(bts, 's')
	default:
		first := ss[0]

		// '-' has been added on ToDuration()
		if first[0] == '-' {
			bts = append(bts, first[1:]...)
		} else {
			bts = append(bts, first...)
		}
	}

	return bts
}

func appendNumToBytes(bts []byte, num string, multiple int) []byte {
	// num is a decimal like "12" or "1.25" (matched by durStrRegL2).
	// Multiply it digit by digit: this is exact (a float64 is not: 1.2*24 = 28.799999999999997),
	// it cannot wrap around like an int, and it takes linear time for a long num.
	// A too big value is left to time.ParseDuration(), it returns an error.
	start := len(bts)
	carry := 0
	for i := len(num) - 1; i >= 0; i-- {
		if num[i] == '.' {
			bts = append(bts, '.')
			continue
		}
		v := int(num[i]-'0')*multiple + carry
		bts = append(bts, byte('0'+v%10))
		carry = v / 10
	}
	for ; carry > 0; carry /= 10 {
		bts = append(bts, byte('0'+carry%10))
	}

	// the digits were added from the last one, so reverse them
	for i, j := start, len(bts)-1; i < j; i, j = i+1, j-1 {
		bts[i], bts[j] = bts[j], bts[i]
	}
	return bts
}
