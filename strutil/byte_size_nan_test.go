package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

// strconv.ParseFloat accepts "NaN", and NaN slips past both the
// negative check and the overflow check in ToByteSize, so inputs
// like "NaNK" used to convert to a huge byte count with no error.
func TestToByteSizeNaN(t *testing.T) {
	for _, input := range []string{"NaNK", "nanM", "NaNKB", "NaNG"} {
		_, err := strutil.ToByteSize(input)
		assert.Err(t, err)
	}
	assert.Eq(t, uint64(0), strutil.SafeByteSize("NaNK"))

	// normal values are unaffected
	got, err := strutil.ToByteSize("1.5K")
	assert.NoErr(t, err)
	assert.Eq(t, uint64(1536), got)
}
