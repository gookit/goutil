package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

// The map string helpers ranged the map to build the output, so the same map
// gave a different string on almost every call. They print the keys in sorted
// order now, the way fmt prints a map.
func TestToStringKeyOrder(t *testing.T) {
	mp := map[string]any{"d": 4, "b": 2, "a": 1, "c": 3}
	for i := 1; i <= 100; i++ {
		assert.Eq(t, "{a:1, b:2, c:3, d:4}", maputil.ToString(mp), "run %d", i)
		assert.Eq(t, "{a:1, b:2, c:3, d:4}", maputil.ToString2(mp), "run %d", i)
	}
}

func TestFormatIndentKeyOrder(t *testing.T) {
	mp := map[string]any{"d": 4, "b": 2, "a": 1, "c": 3}
	for i := 1; i <= 100; i++ {
		assert.Eq(t, "{\n  a:1,\n  b:2,\n  c:3,\n  d:4\n}", maputil.FormatIndent(mp, "  "), "run %d", i)
	}
}

func TestStrMapToTextKeyOrder(t *testing.T) {
	mp := map[string]string{"d": "4", "b": "2", "a": "1", "c": "3"}
	for i := 1; i <= 100; i++ {
		assert.Eq(t, "a=1\nb=2\nc=3\nd=4", maputil.StrMapToText(mp), "run %d", i)
	}
}
