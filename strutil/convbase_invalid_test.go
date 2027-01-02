package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestBaseConvInvalidDigit(t *testing.T) {
	// A digit outside the source base must not silently wrap into a
	// huge value; the decimal path already panics on invalid input.
	assert.Panics(t, func() { strutil.BaseConv("2", 2, 10) })
	assert.Panics(t, func() { strutil.BaseConv("8", 8, 10) })
	assert.Panics(t, func() { strutil.BaseConv("1g", 16, 10) })
	assert.Panics(t, func() { strutil.BaseConv("-1", 16, 10) })
	assert.Panics(t, func() { strutil.BaseConv("", 16, 10) })
	assert.Panics(t, func() { strutil.BaseConvByTpl("2", "01", strutil.Base10Chars) })
}

func TestBaseConvOverflow(t *testing.T) {
	// Values that do not fit in uint64 must not silently wrap around;
	// the decimal path already panics via strconv.ParseUint.
	assert.Panics(t, func() { strutil.BaseConv("10000000000000000", 16, 10) }) // 2^64
	assert.Panics(t, func() { strutil.BaseConv("fffffffffffffffff", 16, 10) })
	// The largest uint64 value still converts exactly.
	assert.Eq(t, "18446744073709551615", strutil.BaseConv("ffffffffffffffff", 16, 10))
}

func TestBaseConvUppercaseDigits(t *testing.T) {
	// Letter digits are case-insensitive when the alphabet has no
	// distinct uppercase digit, matching strconv.ParseUint.
	assert.Eq(t, "255", strutil.BaseConv("FF", 16, 10))
	assert.Eq(t, "123", strutil.BaseConv("3R", 32, 10))
	// Base62 alphabets do distinguish case.
	assert.Eq(t, "123", strutil.BaseConv("1Z", 62, 10))
	assert.Eq(t, "97", strutil.BaseConv("1z", 62, 10))
}

func TestBaseConvMixedCaseAlphabet(t *testing.T) {
	// A letter that is missing in an alphabet with both cases is invalid,
	// it must not be read as the same letter in the other case.
	assert.Panics(t, func() { strutil.BaseConv("B", 37, 10) })
	assert.Panics(t, func() { strutil.BaseConv("1M", 48, 10) })
	assert.Panics(t, func() { strutil.BaseConv("Z", 61, 10) })
	// The digits of these bases still match exactly.
	assert.Eq(t, "47", strutil.BaseConv("L", 48, 10))
	assert.Eq(t, "21", strutil.BaseConv("l", 48, 10))

	// base58 leaves out "0", "O", "I" and "l".
	base58 := "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	for _, s := range []string{"0", "O", "I", "l"} {
		assert.Panics(t, func() { strutil.BaseConvByTpl(s, base58, strutil.Base10Chars) }, "input: %s", s)
	}
	assert.Eq(t, "19", strutil.BaseConvByTpl("L", base58, strutil.Base10Chars))

	// Case is still ignored when all letters of the alphabet are uppercase.
	assert.Eq(t, "255", strutil.BaseConvByTpl("ff", "0123456789ABCDEF", strutil.Base10Chars))
}
