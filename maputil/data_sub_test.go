package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestData_Sub_mapTypes(t *testing.T) {
	d := maputil.Data{
		"data":   maputil.Data{"x": 1},
		"smap":   maputil.SMap{"x": "1"},
		"intMap": map[string]int{"x": 1},
		"anyKey": map[any]any{"x": 1},
	}

	for key := range d {
		assert.Eq(t, 1, d.Sub(key).Int("x"), key)
		assert.Len(t, d.AnyMap(key), 1, key)
		assert.Eq(t, map[string]string{"x": "1"}, d.StringMap(key), key)
	}

	// a Data value is not copied
	d.Sub("data").Set("y", 2)
	assert.Eq(t, 2, d.Get("data.y"))

	d["str"], d["nil"] = "text", nil
	for _, key := range []string{"str", "nil", "not-exist"} {
		assert.True(t, d.Sub(key) == nil, key)
		assert.True(t, d.AnyMap(key) == nil, key)
		assert.True(t, d.StringMap(key) == nil, key)
	}
}
