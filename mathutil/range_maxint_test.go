package mathutil_test

import (
	"strconv"
	"testing"

	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/x/assert"
)

// An inclusive range that ends at MaxInt must stop at the endpoint: incrementing
// past it wraps to MinInt and the loop went on (it only ended when the counter
// wrapped all the way around again).
func TestRange_maxIntEndpoint(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	itoa := strconv.Itoa

	var got []int
	err := mathutil.Range(itoa(maxInt)+"-"+itoa(maxInt), func(v int) {
		got = append(got, v)
		if len(got) > 1 {
			t.Fatalf("range kept going after the endpoint: %v", got)
		}
	})
	assert.NoErr(t, err)
	assert.Eq(t, []int{maxInt}, got)

	// two values at the top of the int range
	got = nil
	assert.NoErr(t, mathutil.Range(itoa(maxInt-1)+"-"+itoa(maxInt), func(v int) {
		got = append(got, v)
	}))
	assert.Eq(t, []int{maxInt - 1, maxInt}, got)

	vals, err := mathutil.Expand(itoa(maxInt-1) + "-" + itoa(maxInt))
	assert.NoErr(t, err)
	assert.Eq(t, []int{maxInt - 1, maxInt}, vals)

	vals, err = mathutil.Expand(itoa(maxInt) + "-" + itoa(maxInt))
	assert.NoErr(t, err)
	assert.Eq(t, []int{maxInt}, vals)

	// ordinary and singleton ranges are unchanged
	vals, err = mathutil.Expand("1-3")
	assert.NoErr(t, err)
	assert.Eq(t, []int{1, 2, 3}, vals)
	vals, err = mathutil.Expand("3-3")
	assert.NoErr(t, err)
	assert.Eq(t, []int{3}, vals)
}
