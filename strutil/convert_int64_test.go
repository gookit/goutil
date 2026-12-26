package strutil_test

import (
	"math"
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestToInt64_trimSpace(t *testing.T) {
	// ToInt already accepts surrounding spaces
	iVal, err := strutil.ToInt(" 12 ")
	assert.NoErr(t, err)
	assert.Eq(t, 12, iVal)

	i64, err := strutil.ToInt64(" 12 ")
	assert.NoErr(t, err)
	assert.Eq(t, int64(12), i64)

	i64, err = strutil.Int64OrErr("\t-12\n")
	assert.NoErr(t, err)
	assert.Eq(t, int64(-12), i64)

	assert.Eq(t, int64(12), strutil.SafeInt64(" 12 "))
	assert.Eq(t, int64(12), strutil.Int64Or(" 12 ", 5))
	assert.Eq(t, int64(12), strutil.MustInt64(" 12 "))

	_, err = strutil.ToInt64("1 2")
	assert.Err(t, err)
}

func TestToUint_trimSpace(t *testing.T) {
	u64, err := strutil.ToUint(" 12 ")
	assert.NoErr(t, err)
	assert.Eq(t, uint64(12), u64)

	u64, err = strutil.UintOrErr(" 12\n")
	assert.NoErr(t, err)
	assert.Eq(t, uint64(12), u64)

	assert.Eq(t, uint64(12), strutil.SafeUint(" 12 "))
	assert.Eq(t, uint64(12), strutil.UintOr(" 12 ", 5))
	assert.Eq(t, uint64(12), strutil.MustUint(" 12 "))

	_, err = strutil.ToUint(" -1 ")
	assert.Err(t, err)
}

// the results are 64 bits wide on every platform, including 32-bit ones.
func TestToInt64_fullRange(t *testing.T) {
	i64, err := strutil.ToInt64("9223372036854775807")
	assert.NoErr(t, err)
	assert.Eq(t, int64(math.MaxInt64), i64)

	i64, err = strutil.Int64OrErr("-9223372036854775808")
	assert.NoErr(t, err)
	assert.Eq(t, int64(math.MinInt64), i64)
	assert.Eq(t, int64(math.MaxInt64), strutil.MustInt64("9223372036854775807"))

	u64, err := strutil.ToUint("18446744073709551615")
	assert.NoErr(t, err)
	assert.Eq(t, uint64(math.MaxUint64), u64)
	assert.Eq(t, uint64(math.MaxUint64), strutil.MustUint("18446744073709551615"))
}
