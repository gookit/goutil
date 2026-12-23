package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func makMapForSetByPath() map[string]any {
	return map[string]any{
		"key0": "v0",
		"key2": 34,
		"key3": map[string]any{
			"k301": "v301",
			"k303": []string{"v303-0", "v303-1"},
			"k304": map[string]any{
				"k3041": "v3041",
				"k3042": []string{"k3042-0", "k3042-1"},
			},
			"k305": []any{
				map[string]string{
					"k3051": "v3051",
				},
			},
		},
		"key4": map[string]string{
			"k401": "v401",
		},
		"key6": []any{
			map[string]string{
				"k3051": "v3051",
			},
		},
		"key7": nil,
	}
}

func TestSetByKeys_basic(t *testing.T) {
	mp := make(map[string]any)
	err := maputil.SetByKeys(&mp, []string{}, "val")
	assert.NoErr(t, err)

	mp["key"] = "val1"
	err = maputil.SetByKeys(&mp, []string{"key1", "k01"}, "val01")
	assert.NoErr(t, err)

	assert.Eq(t, "val01", maputil.QuietGet(mp, "key1.k01"))
}

func TestSetByKeys_emptyMap(t *testing.T) {
	mp := make(map[string]any)
	err := maputil.SetByKeys(&mp, []string{"k3"}, "val")
	assert.NoErr(t, err)
	assert.Eq(t, "val", maputil.QuietGet(mp, "k3"))

	mp = make(map[string]any)
	err = maputil.SetByKeys(&mp, []string{"k5", "b"}, "v2")
	// dump.P(mp)
	assert.NoErr(t, err)
	assert.Eq(t, "v2", maputil.QuietGet(mp, "k5.b"))
}

func TestSetByKeys_map_add_key(t *testing.T) {
	mp := makMapForSetByPath()
	val := "add-new-key"

	// top level
	keys1 := []string{"key501"} // ok
	err1 := maputil.SetByKeys(&mp, keys1, val)
	assert.NoErr(t, err1)
	assert.ContainsKey(t, mp, "key501")
	assert.Eq(t, val, maputil.QuietGet(mp, "key501"))

	// two level
	keys2 := []string{"key3", "k30201"} // ok
	err2 := maputil.SetByKeys(&mp, keys2, val)
	assert.NoErr(t, err2)
	assert.Eq(t, val, maputil.QuietGet(mp, "key3.k30201"))

	// more deep
	keys3 := []string{"key3", "k304", "k3043"} // ok
	err3 := maputil.SetByKeys(&mp, keys3, val)
	assert.NoErr(t, err3)
	assert.Eq(t, val, maputil.QuietGet(mp, "key3.k304.k3043"))

	// set to map[string]string
	keys4 := []string{"key4", "k402"} // ok
	err4 := maputil.SetByKeys(&mp, keys4, val)
	assert.NoErr(t, err4)
	assert.Eq(t, val, maputil.DeepGet(mp, "key4.k402"))
	dump.Println(mp)
}

func TestSetByKeys_map_up_val(t *testing.T) {
	mp := makMapForSetByPath()
	val := "set-new-val"

	keys1 := []string{"key0"} // ok
	err1 := maputil.SetByKeys(&mp, keys1, val)
	assert.NoErr(t, err1)
	assert.Eq(t, val, maputil.QuietGet(mp, "key0"))

	keys2 := []string{"key3", "k301"} // ok
	err2 := maputil.SetByKeys(&mp, keys2, val)
	assert.NoErr(t, err2)
	assert.Eq(t, val, maputil.QuietGet(mp, "key3.k301"))

	keys4 := []string{"key4", "k401"} // ok
	err4 := maputil.SetByKeys(&mp, keys4, val)
	assert.NoErr(t, err4)
	assert.Eq(t, val, maputil.DeepGet(mp, "key4.k401"))
	dump.Println(mp)
}

func TestSetByKeys_slice_upAdd_method1(t *testing.T) {
	mp := makMapForSetByPath()

	nVal := "set-new-value"
	keys3 := []string{"key3", "k303", "1"} // ok
	err3 := maputil.SetByKeys(&mp, keys3, nVal)
	assert.NoErr(t, err3)
	assert.Eq(t, nVal, maputil.QuietGet(mp, "key3.k303.1"))

	nVal2 := "add-new-item"
	keys4 := []string{"key3", "k303", "2"} // ok
	err4 := maputil.SetByKeys(&mp, keys4, nVal2)
	assert.NoErr(t, err4)
	assert.Eq(t, nVal2, maputil.QuietGet(mp, "key3.k303.2"))
	dump.Println(mp)
}

func TestSetByKeys_slice_upAdd_method2(t *testing.T) {
	mp := makMapForSetByPath()
	nVal := "new-value"

	keys2 := []string{"key3", "k303[1]"} // ok
	err2 := maputil.SetByKeys(&mp, keys2, nVal)
	assert.NoErr(t, err2)
	assert.Eq(t, nVal, maputil.QuietGet(mp, "key3.k303.1"))

	nVal2 := "add-new-item"
	keys3 := []string{"key3", "k303[2]"} // ok
	err3 := maputil.SetByKeys(&mp, keys3, nVal2)
	assert.NoErr(t, err3)
	assert.Eq(t, nVal2, maputil.QuietGet(mp, "key3.k303.2"))

	dump.Println(mp)
}

func TestSetByPath(t *testing.T) {
	mp := map[string]any{
		"key0": "v0",
		"key1": "v1",
		"key2": 34,
	}

	err := maputil.SetByPath(&mp, "key0", "v00")
	assert.NoErr(t, err)
	assert.ContainsKey(t, mp, "key0")
	assert.Eq(t, "v00", mp["key0"])

	err = maputil.SetByPath(&mp, "key3", map[string]any{
		"k301": "v301",
		"k302": 234,
		"k303": []string{"v303-1", "v303-2"},
		"k304": nil,
	})

	// dump.P(mp)
	assert.NoErr(t, err)
	assert.ContainsKeys(t, mp, []string{"key3"})
	assert.ContainsKeys(t, mp["key3"], []string{"k301", "k302", "k303", "k304"})

	err = maputil.SetByPath(&mp, "key4", map[string]string{
		"k401": "v401",
	})
	assert.NoErr(t, err)
	assert.ContainsKey(t, mp, "key3")

	val, ok := maputil.GetByPath("key4.k401", mp)
	assert.True(t, ok)
	assert.Eq(t, "v401", val)

	err = maputil.SetByPath(&mp, "key4.k402", "v402")
	assert.NoErr(t, err)

	dump.P(mp)
}

func TestSetByPath_negativeSliceIndex(t *testing.T) {
	t.Run("index key", func(t *testing.T) {
		mp := map[string]any{"list": []any{"a", "b"}}

		err := maputil.SetByPath(&mp, "list.-1", "x")
		assert.ErrMsgContains(t, err, "must not be negative")
		// the data must not be changed
		assert.Eq(t, []any{"a", "b"}, mp["list"])
	})

	t.Run("bracket key", func(t *testing.T) {
		mp := map[string]any{"app": map[string]any{"list": []string{"a", "b"}}}

		err := maputil.SetByPath(&mp, "app.list[-1]", "x")
		assert.ErrMsgContains(t, err, "must not be negative")
		assert.Eq(t, []string{"a", "b"}, mp["app"].(map[string]any)["list"])
	})

	t.Run("make by path", func(t *testing.T) {
		// a negative index can not panic, the key is kept as a literal key
		mp := maputil.MakeByPath("tags[-1]", "v")
		assert.NotEmpty(t, mp)
	})
}

func TestSetByPath_sliceIndex(t *testing.T) {
	mp := map[string]any{"list": []any{"a"}}

	// the index at the end grows the slice
	assert.NoErr(t, maputil.SetByPath(&mp, "list.2", "c"))
	assert.Eq(t, []any{"a", nil, "c"}, mp["list"])

	// bracket syntax on a nested path
	mp2 := map[string]any{"app": map[string]any{"list": []any{"a", "b"}}}
	assert.NoErr(t, maputil.SetByPath(&mp2, "app.list[1]", "B"))
	assert.Eq(t, []any{"a", "B"}, mp2["app"].(map[string]any)["list"])

	// make a new slice value by bracket syntax
	assert.ContainsKey(t, maputil.MakeByPath("tags[1]", "v"), "tags")
}

func TestSetByPath_topSliceIndex(t *testing.T) {
	// the top key contains the index
	mp := map[string]any{"list": []any{"a"}}
	assert.NoErr(t, maputil.SetByPath(&mp, "list[1]", "b"))
	assert.Eq(t, []any{"a", "b"}, mp["list"])

	// append at the end
	assert.NoErr(t, maputil.SetByPath(&mp, "list[2]", "c"))
	assert.Eq(t, []any{"a", "b", "c"}, mp["list"])

	// create the slice when the top key does not exist
	mp2 := map[string]any{"other": 1}
	assert.NoErr(t, maputil.SetByPath(&mp2, "list[1]", "b"))
	assert.Eq(t, []string{"", "b"}, mp2["list"])

	// a deep path through the top slice key
	mp3 := map[string]any{"list": []map[string]any{{"name": "a"}}}
	assert.NoErr(t, maputil.SetByPath(&mp3, "list[0].name", "A"))
	assert.Eq(t, "A", mp3["list"].([]map[string]any)[0]["name"])

	// a negative index is rejected
	assert.Err(t, maputil.SetByPath(&mp, "list[-1]", "x"))
	assert.Eq(t, []any{"a", "b", "c"}, mp["list"])
}

func TestSetByPath_sliceTypeMismatch(t *testing.T) {
	// the value type must match the slice elem type, it can not panic
	mp := map[string]any{"list": []string{"a"}}
	assert.ErrMsgContains(t, maputil.SetByPath(&mp, "list[1]", 5), "cannot set int value to a string slice elem")
	assert.Eq(t, []string{"a"}, mp["list"])

	mp2 := map[string]any{"list": []string{"a"}}
	assert.ErrMsgContains(t, maputil.SetByPath(&mp2, "list.1", 5), "cannot set int value to a string slice elem")

	mp3 := map[string]any{"app": map[string]any{"list": []string{"a", "b"}}}
	assert.ErrMsgContains(t, maputil.SetByPath(&mp3, "app.list[1]", 5), "cannot set int value to a string slice elem")

	// a nil value can be set to a nil-able elem type
	mp4 := map[string]any{"list": []any{"a"}}
	assert.NoErr(t, maputil.SetByPath(&mp4, "list[0]", nil))
	assert.Eq(t, []any{nil}, mp4["list"])

	mp5 := map[string]any{"list": []string{"a"}}
	assert.ErrMsgContains(t, maputil.SetByPath(&mp5, "list[0]", nil), "cannot set a nil value to a string slice elem")
}

func TestSetByPath_mapInSliceElem(t *testing.T) {
	// []any of maps, as decoded from JSON or YAML
	newMp := func() map[string]any {
		return map[string]any{
			"list": []any{map[string]any{"k": 1}},
			"app":  map[string]any{"items": []any{1, map[string]any{"c": "x"}}},
		}
	}

	for _, path := range []string{"list.0.k", "list[0].k"} {
		mp := newMp()
		assert.NoErr(t, maputil.SetByPath(&mp, path, 5))
		assert.Eq(t, []any{map[string]any{"k": 5}}, mp["list"])
	}
	for _, path := range []string{"app.items.1.c", "app.items[1].c"} {
		mp := newMp()
		assert.NoErr(t, maputil.SetByPath(&mp, path, "y"))
		assert.Eq(t, []any{1, map[string]any{"c": "y"}}, mp["app"].(map[string]any)["items"])
	}

	// a deeper path adds the sub map
	mp := newMp()
	assert.NoErr(t, maputil.SetByPath(&mp, "list.0.sub.k", 2))
	assert.Eq(t, []any{map[string]any{"k": 1, "sub": map[string]any{"k": 2}}}, mp["list"])

	// a new elem gets a new map
	mp = newMp()
	assert.NoErr(t, maputil.SetByPath(&mp, "list.1.k", 2))
	assert.Eq(t, []any{map[string]any{"k": 1}, map[string]any{"k": 2}}, mp["list"])
	mp = newMp()
	assert.NoErr(t, maputil.SetByPath(&mp, "list[1].k", 2))
	assert.Eq(t, []any{map[string]any{"k": 1}, map[string]any{"k": 2}}, mp["list"])

	// a typed slice of maps: the index is not used as a key of the elem map
	mp = map[string]any{"list": []map[string]any{{"k": 1}}}
	assert.NoErr(t, maputil.SetByPath(&mp, "list.0.k", 5))
	assert.Eq(t, []map[string]any{{"k": 5}}, mp["list"])

	// the elem is not a map
	mp = newMp()
	assert.ErrMsgContains(t, maputil.SetByPath(&mp, "app.items.0.c", "y"), "slice elem#0 type is int")
	assert.ErrMsgContains(t, maputil.SetByPath(&mp, "app.items[0].c", "y"), "slice elem#0 type is int")
	assert.Eq(t, []any{1, map[string]any{"c": "x"}}, mp["app"].(map[string]any)["items"])
}

func TestSetByPath_typedMapKey(t *testing.T) {
	type name string

	// a map with a named string key type
	mp := map[string]any{"top": map[name]any{"k": 1, "sub": map[name]any{"k": 1}}}
	assert.NoErr(t, maputil.SetByPath(&mp, "top.k", 2))
	assert.NoErr(t, maputil.SetByPath(&mp, "top.sub.k", 3))
	assert.NoErr(t, maputil.SetByPath(&mp, "top.list[0]", "a"))
	assert.Eq(t, map[string]any{"top": map[name]any{
		"k":    2,
		"sub":  map[name]any{"k": 3},
		"list": []string{"a"},
	}}, mp)

	// a key that cannot be a string is an error, not a panic
	mp = map[string]any{"top": map[int]any{1: "a"}}
	for _, path := range []string{"top.1", "top.1.sub", "top.1[0]"} {
		assert.ErrMsgContains(t, maputil.SetByPath(&mp, path, "b"), "to a map[int]interface {}", path)
	}
	assert.Eq(t, map[string]any{"top": map[int]any{1: "a"}}, mp)
}
