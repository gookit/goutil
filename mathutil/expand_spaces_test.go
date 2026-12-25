package mathutil_test

import (
	"testing"

	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/x/assert"
)

func TestExpand_spaces(t *testing.T) {
	t.Run("spaces around items", func(t *testing.T) {
		got, err := mathutil.Expand("1, 3-5 , 7")
		assert.NoErr(t, err)
		assert.Eq(t, []int{1, 3, 4, 5, 7}, got)
	})

	t.Run("blank items are skipped like in Range", func(t *testing.T) {
		got, err := mathutil.Expand("1, ,3")
		assert.NoErr(t, err)
		assert.Eq(t, []int{1, 3}, got)
	})

	t.Run("spaces around the range separator", func(t *testing.T) {
		got, err := mathutil.Expand("1,3 - 5")
		assert.NoErr(t, err)
		assert.Eq(t, []int{1, 3, 4, 5}, got)

		var vals []int
		err = mathutil.Range("1, 3 - 5", func(val int) { vals = append(vals, val) })
		assert.NoErr(t, err)
		assert.Eq(t, []int{1, 3, 4, 5}, vals)
	})

	t.Run("invalid values still fail", func(t *testing.T) {
		_, err := mathutil.Expand("1, a")
		assert.Err(t, err)
		_, err = mathutil.Expand("1 2-3")
		assert.Err(t, err)
	})
}
