package mathutil_test

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/x/assert"
)

func TestToInt(t *testing.T) {
	is := assert.New(t)

	tests := []any{
		2,
		int8(2), int16(2), int32(2), int64(2),
		uint(2), uint8(2), uint16(2), uint32(2), uint64(2),
		float32(2.2), 2.3,
		"2",
		time.Duration(2),
		json.Number("2"),
	}
	errTests := []any{
		"2a",
		[]int{1},
	}

	negTests := []any{
		-2,
		int8(-2), int16(-2), int32(-2), int64(-2),
		float32(-2.2), -2.3,
		time.Duration(-2),
		json.Number("-2"),
	}

	overTests := []any{
		// case for overflow: above the int range on this platform
		uint64(math.MaxInt) + 1,
		json.Number("9223372036854775808"),
	}

	underTests := []any{
		// case for underflow: below the int range on this platform
		json.Number("-9223372036854775809"),
	}

	// To int
	t.Run("To int", func(t *testing.T) {
		intVal, err := mathutil.Int("2")
		is.Nil(err)
		is.Eq(2, intVal)

		intVal, err = mathutil.ToInt("-2")
		is.Nil(err)
		is.Eq(-2, intVal)

		_, err = mathutil.ToInt(nil)
		is.NoErr(err)

		intVal, err = mathutil.IntOrErr("-2")
		is.Nil(err)
		is.Eq(-2, intVal)

		is.Eq(0, mathutil.SafeInt(nil))
		is.Eq(2, mathutil.SafeInt("2.3"))
		is.Eq(-2, mathutil.MustInt("-2"))
		is.Eq(-2, mathutil.IntOrPanic("-2"))
		is.Eq(2, mathutil.IntOrDefault("invalid", 2))

		for _, in := range tests {
			is.Eq(2, mathutil.MustInt(in))
			is.Eq(2, mathutil.QuietInt(in))
		}
		for _, in := range errTests {
			is.Eq(0, mathutil.SafeInt(in))
		}
		for _, in := range overTests {
			intVal, err = mathutil.ToInt(in)
			is.Err(err, "input: %v", in)
			is.Eq(0, intVal)
		}

		for _, in := range underTests {
			intVal, err = mathutil.ToInt(in)
			is.Err(err, "input: %v", in)
			is.Eq(0, intVal)
		}

		// the MinInt boundary itself still converts
		intVal, err = mathutil.ToInt(int64(math.MinInt))
		is.Nil(err)
		is.Eq(math.MinInt, intVal)

		is.Panics(func() {
			mathutil.MustInt([]int{23})
		})
		is.Panics(func() {
			mathutil.IntOrPanic([]int{23})
		})
	})

	// To uint
	t.Run("To uint", func(t *testing.T) {
		uintVal, err := mathutil.Uint("2")
		is.Nil(err)
		is.Eq(uint(2), uintVal)

		uintVal, err = mathutil.UintOrErr("2")
		is.Nil(err)
		is.Eq(uint(2), uintVal)

		_, err = mathutil.ToUint(nil)
		is.NoErr(err)
		_, err = mathutil.ToUint("-2")
		is.Err(err)

		is.Eq(uint(0), mathutil.QuietUint("-2"))
		for _, in := range tests {
			is.Eq(uint(2), mathutil.SafeUint(in))
		}
		for _, in := range errTests {
			is.Eq(uint(0), mathutil.QuietUint(in))
		}

		is.Eq(uint(0), mathutil.QuietUint(nil))
		is.Eq(uint(2), mathutil.MustUint("2"))
		is.Eq(uint(2), mathutil.UintOrDefault("2", 2))
		is.Eq(uint(2), mathutil.UintOrDefault("invalid", 2))
		is.Panics(func() {
			mathutil.MustUint([]int{23})
		})

		// case for negative input
		for _, in := range negTests {
			_, err = mathutil.ToUint(in)
			is.Err(err, "input: %v", in)
			is.Eq(uint(7), mathutil.UintOr(in, 7))
		}
	})

	// To uint64
	t.Run("To uint64", func(t *testing.T) {
		uintVal, err := mathutil.Uint64("2")
		is.Nil(err)
		is.Eq(uint64(2), uintVal)

		uintVal, err = mathutil.Uint64OrErr("2")
		is.Nil(err)
		is.Eq(uint64(2), uintVal)

		_, err = mathutil.ToUint64(nil)
		is.NoErr(err)
		_, err = mathutil.ToUint64("-2")
		is.Err(err)

		is.Eq(uint64(0), mathutil.QuietUint64("-2"))
		for _, in := range tests {
			is.Eq(uint64(2), mathutil.SafeUint64(in))
		}
		for _, in := range errTests {
			is.Eq(uint64(0), mathutil.QuietUint64(in))
		}

		is.Eq(uint64(0), mathutil.QuietUint64(nil))
		is.Eq(uint64(2), mathutil.MustUint64("2"))
		is.Eq(uint64(2), mathutil.Uint64Or("2", 2))
		is.Eq(uint64(2), mathutil.Uint64OrDefault("invalid", 2))
		is.Panics(func() {
			mathutil.MustUint64([]int{23})
		})

		// case for negative input
		for _, in := range negTests {
			_, err = mathutil.ToUint64(in)
			is.Err(err, "input: %v", in)
			is.Eq(uint64(7), mathutil.Uint64Or(in, 7))
		}
	})

	// To int64
	t.Run("To int64", func(t *testing.T) {
		i64Val, err := mathutil.ToInt64("2")
		is.Nil(err)
		is.Eq(int64(2), i64Val)

		i64Val, err = mathutil.Int64("-2")
		is.Nil(err)
		is.Eq(int64(-2), i64Val)

		i64Val, err = mathutil.Int64OrErr("-2")
		is.Nil(err)
		is.Eq(int64(-2), i64Val)

		_, err = mathutil.ToInt64(nil)
		is.NoErr(err)

		for _, in := range tests {
			is.Eq(int64(2), mathutil.MustInt64(in))
		}
		for _, in := range errTests {
			is.Eq(int64(0), mathutil.QuietInt64(in))
			is.Eq(int64(0), mathutil.SafeInt64(in))
		}

		is.Eq(int64(2), mathutil.SafeInt64("2.3"))
		is.Eq(int64(0), mathutil.QuietInt64(nil))
		is.Eq(int64(2), mathutil.Int64OrDefault("invalid", 2))
		is.Panics(func() {
			mathutil.MustInt64([]int{23})
		})

		// case for overflow
		for _, in := range []any{uint(math.MaxInt64 + 1), uint64(math.MaxInt64 + 1), uint64(math.MaxUint64)} {
			i64Val, err = mathutil.ToInt64(in)
			is.Err(err, "input: %v", in)
			is.Eq(int64(0), i64Val)
			is.Eq(int64(7), mathutil.Int64Or(in, 7))
		}
		i64Val, err = mathutil.ToInt64(uint64(math.MaxInt64))
		is.Nil(err)
		is.Eq(int64(math.MaxInt64), i64Val)
	})
}

func TestToIntXWith(t *testing.T) {
	t.Run("ToIntWith", func(t *testing.T) {
		_, err := mathutil.ToIntWith("2", mathutil.WithStrictMode[int])
		assert.Err(t, err)
		_, err = mathutil.ToIntWith([]string{"2b"}, mathutil.WithStrictMode[int])
		assert.Err(t, err)
	})

	t.Run("ToInt64With", func(t *testing.T) {
		_, err := mathutil.ToInt64With("2", mathutil.WithStrictMode[int64])
		assert.Err(t, err)
		_, err = mathutil.ToInt64With([]string{"2b"}, mathutil.WithStrictMode[int64])
		assert.Err(t, err)
	})
}

func TestToUintXWith(t *testing.T) {
	t.Run("ToUintWith", func(t *testing.T) {
		_, err := mathutil.ToUintWith("2", mathutil.WithStrictMode[uint])
		assert.Err(t, err)
		_, err = mathutil.ToUintWith([]string{"2b"}, mathutil.WithStrictMode[uint])
		assert.Err(t, err)
	})

	t.Run("ToUint64With", func(t *testing.T) {
		_, err := mathutil.ToUint64With("2", mathutil.WithStrictMode[uint64])
		assert.Err(t, err)
		_, err = mathutil.ToUint64With([]string{"2b"}, mathutil.WithStrictMode[uint64])
		assert.Err(t, err)
	})
}

func TestTryStrIntX(t *testing.T) {
	tests := []struct {
		in  string
		out int64
		err bool
	}{
		{in: "2", out: 2},
		{in: "", out: 0},
		{in: "2.3", out: 2},
		{in: "2a", err: true},
		{in: "2.3a", err: true},
		{in: "2.3.4", err: true},
		{in: "2.3.4.5", err: true},
	}

	t.Run("Int", func(t *testing.T) {
		for _, tt := range tests {
			v, err := mathutil.TryStrInt(tt.in)
			if tt.err {
				assert.Err(t, err)
			} else {
				assert.NoErr(t, err)
				assert.Eq(t, int(tt.out), v)
			}
		}
	})

	t.Run("Int64", func(t *testing.T) {
		for _, tt := range tests {
			v, err := mathutil.TryStrInt64(tt.in)
			if tt.err {
				assert.Err(t, err)
			} else {
				assert.NoErr(t, err)
				assert.Eq(t, tt.out, v)
			}
		}
	})

	// TryStrUint64
	t.Run("Uint64", func(t *testing.T) {
		for _, tt := range tests {
			v, err := mathutil.TryStrUint64(tt.in)
			if tt.err {
				assert.Err(t, err)
			} else {
				assert.NoErr(t, err)
				assert.Eq(t, uint64(tt.out), v)
			}
		}
	})
}

func TestTryStrIntOverflow(t *testing.T) {
	huge := strings.Repeat("9", 400) // too big for a float64 too

	t.Run("Int", func(t *testing.T) {
		for _, s := range []string{
			"9223372036854775808", // math.MaxInt64 + 1
			"-99999999999999999999",
			"99999999999999999999",
			"99999999999999999999.5",
			huge,
			"-" + huge,
		} {
			iVal, err := mathutil.TryStrInt(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, 0, iVal)

			_, err = mathutil.ToInt(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, 7, mathutil.IntOr(s, 7))
		}

		for _, want := range []int{math.MaxInt, math.MinInt} {
			iVal, err := mathutil.TryStrInt(strconv.Itoa(want))
			assert.NoErr(t, err)
			assert.Eq(t, want, iVal)
		}
	})

	t.Run("Int64", func(t *testing.T) {
		for _, s := range []string{
			"9223372036854775808", // math.MaxInt64 + 1
			"-99999999999999999999",
			"99999999999999999999",
			"99999999999999999999.5",
			huge,
			"-" + huge,
		} {
			i64Val, err := mathutil.TryStrInt64(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, int64(0), i64Val)

			_, err = mathutil.ToInt64(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, int64(7), mathutil.Int64Or(s, 7))
		}

		for _, want := range []int64{math.MaxInt64, math.MinInt64} {
			i64Val, err := mathutil.TryStrInt64(strconv.FormatInt(want, 10))
			assert.NoErr(t, err)
			assert.Eq(t, want, i64Val)
		}
	})

	t.Run("Uint64", func(t *testing.T) {
		for _, s := range []string{
			"18446744073709551616", // math.MaxUint64 + 1
			"99999999999999999999",
			"99999999999999999999.5",
			huge,
		} {
			u64Val, err := mathutil.TryStrUint64(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, uint64(0), u64Val)

			_, err = mathutil.ToUint(s)
			assert.Err(t, err, "input: %s", s)
			assert.Eq(t, uint64(7), mathutil.Uint64Or(s, 7))
		}

		u64Val, err := mathutil.TryStrUint64("18446744073709551615")
		assert.NoErr(t, err)
		assert.Eq(t, uint64(math.MaxUint64), u64Val)
	})
}

func TestToIntFloatOverflow(t *testing.T) {
	is := assert.New(t)

	// values that do not fit are reported instead of wrapping
	for _, in := range []any{
		math.Pow(2, 63), // the first float64 above math.MaxInt64
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
		float32(1e20),
		float32(-1e20),
	} {
		iVal, err := mathutil.ToInt(in)
		is.Err(err, "input: %v", in)
		is.Eq(0, iVal)
	}

	// values inside the int range still convert, dropping the fraction
	iVal, err := mathutil.ToInt(2.9)
	is.NoErr(err)
	is.Eq(2, iVal)

	iVal, err = mathutil.ToInt(float32(-2.9))
	is.NoErr(err)
	is.Eq(-2, iVal)

	if strconv.IntSize == 64 {
		// the int32 ceiling is not the int range: floats above it convert
		iVal, err = mathutil.ToInt(float64(math.MaxInt32) + 1)
		is.NoErr(err)
		is.Eq(int64(math.MaxInt32+1), int64(iVal))
	}
}

// encoding/json decodes every number to float64, so large ids and millisecond
// timestamps reach ToInt as floats.
func TestToIntJSONNumber(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("the timestamp below does not fit in a 32-bit int")
	}

	is := assert.New(t)

	var m map[string]any
	is.NoErr(json.Unmarshal([]byte(`{"ts": 1765371000000}`), &m))

	is.Eq(1765371000000, maputil.Data(m).Int("ts"))

	iVal, err := mathutil.ToInt(m["ts"])
	is.NoErr(err)
	is.Eq(int64(1765371000000), int64(iVal))
}

func TestToInt64FloatOverflow(t *testing.T) {
	is := assert.New(t)

	// values that do not fit are reported instead of wrapping
	for _, in := range []any{
		math.Pow(2, 63), // the first float64 above math.MaxInt64
		math.Pow(-2, 63) - 2048,
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
		float32(1e20),
	} {
		i64Val, err := mathutil.ToInt64(in)
		is.Err(err, "input: %v", in)
		is.Eq(int64(0), i64Val)
	}

	// the largest float64 below 2^63, and math.MinInt64 itself, still fit
	i64Val, err := mathutil.ToInt64(math.Pow(2, 63) - 1024)
	is.NoErr(err)
	is.Eq(int64(9223372036854774784), i64Val)

	i64Val, err = mathutil.ToInt64(math.Pow(-2, 63))
	is.NoErr(err)
	is.Eq(int64(math.MinInt64), i64Val)
}

func TestToUintFloatOverflow(t *testing.T) {
	is := assert.New(t)

	// values that do not fit are reported instead of wrapping, as in ToInt
	for _, in := range []any{
		math.Pow(2, 64), // the first float64 above math.MaxUint64
		math.NaN(),
		math.Inf(1),
		float32(1e20),
	} {
		u64Val, err := mathutil.ToUint64(in)
		is.Err(err, "input: %v", in)
		is.Eq(uint64(0), u64Val)

		uVal, err := mathutil.ToUint(in)
		is.Err(err, "input: %v", in)
		is.Eq(uint(0), uVal)
	}

	// values inside the range still convert, dropping the fraction
	u64Val, err := mathutil.ToUint64(2.9)
	is.NoErr(err)
	is.Eq(uint64(2), u64Val)

	// the largest float64 below 2^64 still fits in a uint64
	u64Val, err = mathutil.ToUint64(math.Pow(2, 64) - 2048)
	is.NoErr(err)
	is.Eq(uint64(18446744073709549568), u64Val)
}

// The same value must convert the same way whatever type carries it: string
// and float inputs already convert across the full int range, so integer
// inputs above MaxInt32 must too on 64-bit platforms.
func TestToIntAboveInt32Consistency(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Skip("3000000000 does not fit in a 32-bit int")
	}
	is := assert.New(t)
	for _, in := range []any{
		int64(3000000000), uint(3000000000), uint32(3000000000),
		uint64(3000000000), time.Duration(3000000000),
		json.Number("3000000000"), "3000000000", float64(3000000000),
		int64(-3000000000), time.Duration(-3000000000),
		json.Number("-3000000000"), "-3000000000", float64(-3000000000),
	} {
		want := 3000000000
		if s, ok := in.(string); ok && s[0] == '-' {
			want = -want
		}
		if f, ok := in.(float64); ok && f < 0 {
			want = -want
		}
		if i, ok := in.(int64); ok && i < 0 {
			want = -want
		}
		if d, ok := in.(time.Duration); ok && d < 0 {
			want = -want
		}
		if n, ok := in.(json.Number); ok && len(n) > 0 && n[0] == '-' {
			want = -want
		}
		got, err := mathutil.ToInt(in)
		is.NoErr(err, "input: %v (%T)", in, in)
		is.Eq(want, got, "input: %v (%T)", in, in)
	}
}
