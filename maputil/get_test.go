package maputil_test

import (
	"reflect"
	"testing"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/jsonutil"
	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestGetByPath(t *testing.T) {
	mp := map[string]any{
		"key0": "val0",
		"key1": map[string]string{"sk0": "sv0"},
		"key2": []string{"sv1", "sv2"},
		"key3": map[string]any{"sk1": "sv1"},
		"key4": []int{1, 2},
		"key5": []any{1, "2", true},
		"mlMp": []map[string]any{
			{
				"code":  "001",
				"names": []string{"John", "abc"},
			},
			{
				"code":  "002",
				"names": []string{"Tom", "def"},
			},
		},
	}

	tests := []struct {
		path string
		want any
		ok   bool
	}{
		{"key0", "val0", true},
		{"key1.sk0", "sv0", true},
		{"key3.sk1", "sv1", true},
		// not exists
		{"not-exits", nil, false},
		{"key2.not-exits", nil, false},
		{"not-exits.subkey", nil, false},
		// slices behaviour
		{"key2", mp["key2"], true},
		{"key2.0", "sv1", true},
		{"key2.1", "sv2", true},
		{"key4.0", 1, true},
		{"key4.1", 2, true},
		{"key5.0", 1, true},
		{"key5.1", "2", true},
		{"key5.2", true, true},
		// out of bound
		{"key4.3", nil, false},
		// deep sub map
		{"mlMp.*.code", []any{"001", "002"}, true},
		{"mlMp.*.names", []any{
			[]string{"John", "abc"},
			[]string{"Tom", "def"},
		}, true},
		{"mlMp.*.names.1", []any{"abc", "def"}, true},
	}

	for _, tt := range tests {
		v, ok := maputil.GetByPath(tt.path, mp)
		assert.Eq(t, tt.ok, ok, tt.path)
		assert.Eq(t, tt.want, v, tt.path)
	}

	v, ok := maputil.GetByPath("mlMp.*.names.1", mp)
	assert.True(t, ok)
	assert.Eq(t, []any{"abc", "def"}, v)

	v, ok = maputil.GetByPath("", mp)
	assert.True(t, ok)
	assert.NotEmpty(t, v)
}

var mlMp = map[string]any{
	"names": []string{"John", "Jane", "abc"},
	"coding": []map[string]any{
		{
			"details": map[string]any{
				"em": map[string]any{
					"code":              "001-1",
					"encounter_uid":     "1-1",
					"billing_provider":  "Test provider 01-1",
					"resident_provider": "Test Resident Provider-1",
				},
			},
		},
		{
			"details": map[string]any{
				"em": map[string]any{
					"code":              "001",
					"encounter_uid":     "1",
					"billing_provider":  "Test provider 01",
					"resident_provider": "Test Resident Provider",
				},
				"cpt": []map[string]any{
					{
						"code":             "001",
						"encounter_uid":    "2",
						"work_item_uid":    "3",
						"billing_provider": "Test provider 001",
						// "resident_provider": "Test Resident Provider",
					},
					{
						"code":          "OBS01",
						"encounter_uid": "3",
						"work_item_uid": "4",
						// "billing_provider":  "Test provider OBS01",
						"resident_provider": "Test Resident Provider",
					},
					{
						"code":             "SU002",
						"encounter_uid":    "5",
						"work_item_uid":    "6",
						"billing_provider": "Test provider SU002",
						// "resident_provider": "Test Resident Provider",
					},
				},
			},
		},
	},
}

func TestGetByPath_deepPath(t *testing.T) {
	t.Run("direct multi level key", func(t *testing.T) {
		val, ok := maputil.GetByPath("coding.0.details.em.code", mlMp)
		assert.True(t, ok)
		assert.NotEmpty(t, val)
	})

	t.Run("dot star 2-level", func(t *testing.T) {
		val, ok := maputil.GetByPath("coding.*.details", mlMp)
		assert.True(t, ok)
		assert.NotEmpty(t, val)
		// dump.P(ok, val)
	})

	t.Run("dot star 3-level", func(t *testing.T) {
		val, ok := maputil.GetByPath("coding.*.details.em", mlMp)
		dump.P(ok, val)
		assert.True(t, ok)
	})

	t.Run("last is dot star", func(t *testing.T) {
		val, ok := maputil.GetByPath("coding.*.details.em.*", mlMp)
		dump.P(ok, val)
		assert.True(t, ok)
	})

	val, ok := maputil.GetByPath("coding.*.details.em.code", mlMp)
	dump.P(ok, val)
	assert.True(t, ok)
	assert.IsType(t, []any{}, val)

	val, ok = maputil.GetByPath("coding.*.details.cpt.*.encounter_uid", mlMp)
	dump.P(ok, val)
	assert.True(t, ok)
	assert.Len(t, val, 1)
	assert.IsType(t, []any{}, val)

	t.Run("missing a field", func(t *testing.T) {
		val, ok = maputil.GetByPath("coding.*.details.cpt.*.billing_provider", mlMp)
		dump.P(ok, val)
		assert.True(t, ok)
		assert.IsType(t, []any{}, val)
	})

	val, ok = maputil.GetByPath("coding.*.details.cpt.*.resident_provider", mlMp)
	// dump.P(ok, val)
	assert.True(t, ok)
	assert.IsKind(t, reflect.Slice, val)

	val, ok = maputil.GetByPath("coding.*.details.cpt.*.not-exists", mlMp)
	assert.Nil(t, val)
	assert.False(t, ok)
}

func TestGetFromAny_negativeSliceIndex(t *testing.T) {
	tests := []struct {
		name string
		data any
	}{
		{"map slice", []map[string]any{{"id": 1}}},
		{"string slice", []string{"one"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, ok := maputil.GetFromAny("-1", tt.data)
			assert.Nil(t, val)
			assert.False(t, ok)
		})
	}
}

func TestGetFromAny_sliceSubValue(t *testing.T) {
	val, ok := maputil.GetByPath("coding.*.details.cpt", mlMp)
	assert.True(t, ok)
	assert.IsKind(t, reflect.Slice, val)
	dump.P(val)

	// get sub value in slice
	for _, sl := range val.([]any) {
		val, ok = maputil.GetFromAny("*.code", sl)
		assert.True(t, ok)
		dump.P(val)
	}

	val, ok = maputil.GetFromAny("", map[string]any{"a": "b"})
	assert.True(t, ok)
	assert.NotEmpty(t, val)

	val, ok = maputil.GetFromAny("a", nil)
	assert.False(t, ok)
	assert.Nil(t, val)
}

func TestGetByPath_bracketIndex(t *testing.T) {
	mp := map[string]any{
		"top": map[string]any{
			"arr":    []string{"a0", "a1", "a2"},
			"matrix": []any{[]any{"m00", "m01"}, []any{"m10", "m11"}},
			"items": []map[string]any{
				{"name": "n0"},
				{"name": "n1"},
			},
			// keys that really contain brackets must keep working
			"child[x]": "literal",
			"a[0]":     "literal-idx",
			"a":        []string{"not-used"},
		},
		"tags": []any{"t0", "t1"},
	}

	tests := []struct {
		path string
		want any
		ok   bool
	}{
		// top-level and nested index
		{"tags[0]", "t0", true},
		{"tags[1]", "t1", true},
		{"top.arr[1]", "a1", true},
		{"top.matrix[0][1]", "m01", true},
		{"top.matrix[1][0]", "m10", true},
		{"top.items[1].name", "n1", true},
		// the dot-index style is unchanged
		{"top.arr.1", "a1", true},
		{"top.items.1.name", "n1", true},
		// out of range and invalid indexes
		{"top.arr[3]", nil, false},
		{"top.arr[-1]", nil, false},
		{"top.arr[]", nil, false},
		// keys that literally contain brackets
		{"top.child[x]", "literal", true},
		{"top.a[0]", "literal-idx", true}, // the literal key wins over the index walk
	}

	for _, tt := range tests {
		v, ok := maputil.GetByPath(tt.path, mp)
		assert.Eq(t, tt.ok, ok, tt.path)
		assert.Eq(t, tt.want, v, tt.path)
	}

	// the same through the other get entries
	assert.Eq(t, "a1", maputil.DeepGet(mp, "top.arr[1]"))
	assert.Eq(t, "t1", maputil.QuietGet(mp, "tags[1]"))

	v, ok := maputil.GetByPathKeys(mp, []string{"top", "arr[1]"})
	assert.True(t, ok)
	assert.Eq(t, "a1", v)

	v, ok = maputil.GetFromAny("top.arr[0]", mp)
	assert.True(t, ok)
	assert.Eq(t, "a0", v)

	// a slice-rooted data: the index must follow a key name
	v, ok = maputil.GetFromAny("1.name", []map[string]any{{"name": "n0"}, {"name": "n1"}})
	assert.True(t, ok)
	assert.Eq(t, "n1", v)
}

// TestGetByPath_typedMap: a typed map the type switch does not cover, eg. map[string]int,
// resolves by its string key, so a value stored by Set() can be read by path.
func TestGetByPath_typedMap(t *testing.T) {
	type strKey string

	mp := map[string]any{
		"ints":  map[string]int{"a": 1, "b": 2},
		"bools": map[string]bool{"on": true},
		"named": map[strKey]string{"k": "v"},
		"deep":  map[string]any{"m": map[string]int{"x": 7}},
	}

	tests := []struct {
		path string
		want any
		ok   bool
	}{
		{"ints.a", 1, true},
		{"ints.b", 2, true},
		{"ints.none", nil, false},
		{"bools.on", true, true},
		{"named.k", "v", true},
		{"deep.m.x", 7, true},
	}
	for _, tt := range tests {
		v, ok := maputil.GetByPath(tt.path, mp)
		assert.Eq(t, tt.ok, ok, tt.path)
		assert.Eq(t, tt.want, v, tt.path)
	}

	v, ok := maputil.GetByPathKeys(mp, []string{"deep", "m", "x"})
	assert.True(t, ok)
	assert.Eq(t, 7, v)
}

var testMp01 = map[string]any{
	"key0": "v0",
	"key1": "v1",
	"key2": 34,
}

func TestKeysNonString(t *testing.T) {
	keys := maputil.Keys(map[int]string{42: "a", -3: "b"})
	assert.Contains(t, keys, "42")
	assert.Contains(t, keys, "-3")

	mixed := map[any]int{"one": 1, 2: 2}
	keys = maputil.Keys(&mixed)
	assert.Contains(t, keys, "one")
	assert.Contains(t, keys, "2")

	got := make(map[string]any)
	maputil.EachAnyMap(mixed, func(key string, val any) { got[key] = val })
	assert.Eq(t, map[string]any{"one": 1, "2": 2}, got)
}

func TestKeys(t *testing.T) {
	ln := len(testMp01)
	ret := maputil.Keys(testMp01)
	assert.Len(t, ret, ln)
	assert.Contains(t, ret, "key0")
	assert.Contains(t, ret, "key1")
	assert.Contains(t, ret, "key2")

	ret = maputil.Keys(&testMp01)
	assert.Len(t, ret, ln)
	assert.Contains(t, ret, "key0")
	assert.Contains(t, ret, "key1")

	ret = maputil.Keys(struct {
		a string
	}{"v"})
	assert.Len(t, ret, 0)

	t.Run("typed map", func(t *testing.T) {
		ret := maputil.TypedKeys(testMp01)
		assert.Len(t, ret, ln)
		assert.Contains(t, ret, "key0")
	})

	t.Run("first key", func(t *testing.T) {
		key := maputil.FirstKey(map[string]string{"key0": "v0"})
		assert.Eq(t, key, "key0")
		key = maputil.FirstKey(map[string]any{})
		assert.Empty(t, key)
	})
}

func TestValues(t *testing.T) {
	ln := len(testMp01)
	ret := maputil.Values(testMp01)

	assert.Len(t, ret, ln)
	assert.Contains(t, ret, "v0")
	assert.Contains(t, ret, "v1")
	assert.Contains(t, ret, 34)

	ret = maputil.Values(struct {
		a string
	}{"v"})
	assert.Len(t, ret, 0)

	t.Run("typed map", func(t *testing.T) {
		ret := maputil.TypedValues(testMp01)
		assert.Len(t, ret, ln)
		assert.Contains(t, ret, "v0")
		assert.Contains(t, ret, 34)
	})
}

func TestEachAnyMap(t *testing.T) {
	mp := map[string]any{
		"key0": "v0",
		"key1": "v1",
		"key2": 34,
	}

	maputil.EachAnyMap(mp, func(k string, v any) {
		assert.NotEmpty(t, k)
		assert.NotEmpty(t, v)
	})

	assert.Panics(t, func() {
		maputil.EachAnyMap(1, nil)
	})
}

func TestGetByPathKeys(t *testing.T) {
	val, ok := maputil.GetByPathKeys(map[string]any{}, nil)
	assert.True(t, ok)
	assert.Empty(t, val)

	t.Run("sub string-map", func(t *testing.T) {
		mp := map[string]any{
			"top": map[string]string{"key": "value"},
		}

		val, ok := maputil.GetByPathKeys(mp, []string{"top", "key"})
		assert.True(t, ok)
		assert.Eq(t, "value", val)
	})
	t.Run("sub any-map", func(t *testing.T) {
		mp := map[string]any{
			"top": map[any]any{"key": "value"},
		}

		val, ok := maputil.GetByPathKeys(mp, []string{"top", "key"})
		assert.True(t, ok)
		assert.Eq(t, "value", val)
	})

	t.Run("sub []map[string]any", func(t *testing.T) {
		mp := map[string]any{
			"top": []map[string]any{
				{"key": "value"},
				{"key": "value1"},
			},
		}

		val, ok := maputil.GetByPathKeys(mp, []string{"top", "1"})
		assert.True(t, ok)
		assert.NotEmpty(t, val)
		assert.IsKind(t, reflect.Map, val)
		val, ok = maputil.GetByPathKeys(mp, []string{"top", "10"})
		assert.False(t, ok)
		assert.Nil(t, val)
		val, ok = maputil.GetByPathKeys(mp, []string{"top", "invalid"})
		assert.False(t, ok)
		assert.Nil(t, val)

		val, ok = maputil.GetByPathKeys(mp, []string{"top", "*"})
		assert.True(t, ok)
		assert.IsKind(t, reflect.Slice, val)
		assert.NotEmpty(t, val)
		val, ok = maputil.GetByPathKeys(mp, []string{"top", "*", "key"})
		assert.True(t, ok)
		assert.IsKind(t, reflect.Slice, val)
		assert.Len(t, val, 2)
	})
}

func TestGetByPathWildcardNullRecords(t *testing.T) {
	var mp map[string]any
	// Belote needs four players. One is missing and one is anonymous.
	err := jsonutil.DecodeString(`{"players":[{"name":"Dad"},null,{},{"name":"Joro"}]}`, &mp)
	assert.NoErr(t, err)

	names, ok := maputil.GetByPath("players.*.name", mp)
	assert.True(t, ok)
	assert.Eq(t, []any{"Dad", "Joro"}, names)

	_, ok = maputil.GetFromAny("*.name", []any{nil, nil})
	assert.False(t, ok)
}

// https://github.com/gookit/goutil/issues/109
func TestIssues_109(t *testing.T) {
	mp := make(map[string]any)
	err := jsonutil.DecodeString(`{
  "success": true,
  "result": {
    "total": 2,
    "records": [
      {
        "id": "59fab0fa-8f0a-4065-8863-1dae40166015"
      },
      {
        "id": "7c1bd7f9-2ef4-44c8-9756-2e85156ca58f"
      }
    ]
  }
}`, &mp)
	assert.NoErr(t, err)
	dump.P(mp)

	ids, ok := maputil.GetByPath("result.records.*.id", mp)
	dump.P(ids, arrutil.AnyToStrings(ids))
	assert.True(t, ok)
	assert.Len(t, ids, 2)
}

func TestEachTypedMap_HappyPath(t *testing.T) {
	mp := map[string]int{
		"key1": 1,
		"key2": 2,
		"key3": 3,
	}

	var keys []string
	var values []int

	maputil.EachTypedMap(mp, func(key string, val int) {
		keys = append(keys, key)
		values = append(values, val)
	})

	assert.ContainsElems(t, keys, []string{"key1", "key2", "key3"})
	assert.ContainsElems(t, values, []int{1, 2, 3})
}

func TestEachTypedMap_NonStringKeys(t *testing.T) {
	mp := map[int]int{
		1: 1,
		2: 2,
		3: 3,
	}

	var keys []int
	var values []int

	maputil.EachTypedMap(mp, func(key int, val int) {
		keys = append(keys, key)
		values = append(values, val)
	})

	assert.ContainsElems(t, keys, []int{1, 2, 3})
	assert.ContainsElems(t, values, []int{1, 2, 3})
}
