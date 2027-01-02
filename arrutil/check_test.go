package arrutil_test

import (
	"strconv"
	"testing"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/x/assert"
)

func TestSliceHas(t *testing.T) {
	ints := []int{2, 4, 5}
	assert.True(t, arrutil.SliceHas(ints, 2))
	assert.False(t, arrutil.SliceHas(ints, 3))

	int64s := []int64{2, 4, 5}
	assert.True(t, arrutil.SliceHas(int64s, 2))
	assert.False(t, arrutil.SliceHas(int64s, 3))

	strs := []string{"2", "4", "5"}
	assert.True(t, arrutil.SliceHas(strs, "2"))
	assert.False(t, arrutil.SliceHas(strs, "3"))
}

func TestIntsHas(t *testing.T) {
	ints := []int{2, 4, 5}
	assert.True(t, arrutil.IntsHas(ints, 2))
	assert.True(t, arrutil.IntsHas(ints, 5))
	assert.False(t, arrutil.IntsHas(ints, 3))

	uints := []uint{2, 4, 5}
	assert.True(t, arrutil.IntsHas(uints, 2))
	assert.False(t, arrutil.IntsHas(uints, 3))
}

func TestInt64sHas(t *testing.T) {
	ints := []int64{2, 4, 5}
	assert.True(t, arrutil.Int64sHas(ints, 2))
	assert.True(t, arrutil.Int64sHas(ints, 5))
	assert.False(t, arrutil.Int64sHas(ints, 3))
}

func TestStringsHas(t *testing.T) {
	ss := []string{"a", "b"}
	assert.True(t, arrutil.StringsHas(ss, "a"))
	assert.True(t, arrutil.StringsHas(ss, "b"))
	assert.True(t, arrutil.InStrings("b", ss))

	assert.False(t, arrutil.StringsHas(ss, "c"))
	assert.False(t, arrutil.InStrings("c", ss))
}

func TestInAndNotIn(t *testing.T) {
	is := assert.New(t)

	arr := []int{1, 2, 3}
	is.True(arrutil.In(2, arr))
	is.False(arrutil.NotIn(2, arr))

	arr1 := []rune{'a', 'b'}
	is.True(arrutil.In('b', arr1))
	is.False(arrutil.NotIn('b', arr1))

	arr2 := []string{"a", "b", "c"}
	is.True(arrutil.In("b", arr2))
	is.False(arrutil.NotIn("b", arr2))
}

func TestContainsAll(t *testing.T) {
	is := assert.New(t)

	arr := []int{1, 2, 3}
	is.True(arrutil.ContainsAll(arr, []int{2}))
	is.False(arrutil.ContainsAll(arr, []int{2, 45}))
	is.True(arrutil.IsParent(arr, []int{2}))

	arr2 := []string{"a", "b", "c"}
	is.True(arrutil.ContainsAll(arr2, []string{"b"}))
	is.False(arrutil.ContainsAll(arr2, []string{"b", "e"}))
	is.True(arrutil.IsParent(arr2, []string{"b"}))
}

func TestContains(t *testing.T) {
	is := assert.New(t)
	tests := map[any]any{
		1:    []int{1, 2, 3},
		2:    []int8{1, 2, 3},
		3:    []int16{1, 2, 3},
		4:    []int32{4, 2, 3},
		5:    []int64{5, 2, 3},
		6:    []uint{6, 2, 3},
		7:    []uint8{7, 2, 3},
		8:    []uint16{8, 2, 3},
		9:    []uint32{9, 2, 3},
		10:   []uint64{10, 3},
		11:   []string{"11", "3"},
		'a':  []int64{97},
		'b':  []rune{'a', 'b'},
		'c':  []byte{'a', 'b', 'c'}, // byte -> uint8
		"a":  []string{"a", "b", "c"},
		12:   [5]uint{12, 1, 2, 3, 4},
		'A':  [3]rune{'A', 'B', 'C'},
		'd':  [4]byte{'a', 'b', 'c', 'd'},
		"aa": [3]string{"aa", "bb", "cc"},
	}

	for val, list := range tests {
		is.True(arrutil.Contains(list, val))
		is.False(arrutil.NotContains(list, val))
	}

	is.False(arrutil.Contains(nil, []int{}))
	is.False(arrutil.Contains('a', []int{}))
	//
	is.False(arrutil.Contains([]int{2, 3}, []int{2}))
	is.False(arrutil.Contains([]int{2, 3}, "a"))
	is.False(arrutil.Contains([]string{"a", "b"}, 12))
	is.False(arrutil.Contains(nil, 12))
	is.False(arrutil.Contains(map[int]int{2: 3}, 12))

	// the fraction of a float must match too
	is.True(arrutil.Contains([]float64{1.2, 3}, 1.2))
	is.True(arrutil.Contains([]float64{1.2, 3}, 3))
	is.True(arrutil.Contains([]int{1, 2}, 2.0))
	is.True(arrutil.Contains([]any{nil, 2.0}, 2))
	is.True(arrutil.Contains([]float32{1.1}, 1.1))
	is.True(arrutil.Contains([]float64{1.1}, float32(1.1)))
	is.False(arrutil.Contains([]float64{1.2, 3}, 1.9))
	is.False(arrutil.Contains([]float64{1.2, 3}, 1))
	is.False(arrutil.Contains([]int{1, 2}, 1.5))

	tests1 := map[any]any{
		2:   []int{1, 3},
		"a": []string{"b", "c"},
		// strings are compared case-sensitively in every kind of list
		"go":   []string{"Go"},
		"php":  [2]string{"PHP", "Go"},
		"java": []any{"Java", 1},
	}

	for val, list := range tests1 {
		is.True(arrutil.NotContains(list, val))
		is.False(arrutil.Contains(list, val))
	}
}

func TestContainsMixedNumbers(t *testing.T) {
	is := assert.New(t)
	is.True(arrutil.Contains([]any{"pending", 42}, 42))
	is.True(arrutil.HasValue([2]any{42, "pending"}, 42))
	is.False(arrutil.NotContains([]string{"pending", "42"}, 42))
	is.False(arrutil.Contains([]any{"pending", 1.2}, 1.9))
	is.False(arrutil.Contains([]string{"pending"}, 0))
}

func TestIsSubListLarge(t *testing.T) {
	type ID int
	ids := make([]ID, 1024)
	for i := range ids {
		ids[i] = ID(i)
	}
	requested := make([]ID, 256)
	for i := range requested {
		requested[i] = ids[len(ids)-1-i]
	}
	requested[1] = requested[0]
	assert.True(t, arrutil.IsSubList(requested, ids))
	assert.True(t, arrutil.ContainsAll(ids, requested))
	requested[len(requested)-1] = -1
	assert.False(t, arrutil.IsParent(ids, requested))
	requested[0] = -1
	assert.False(t, arrutil.IsSubList(requested, ids))
	assert.True(t, arrutil.IsSubList([]ID{}, ids))
}

func BenchmarkContainsAll(b *testing.B) {
	ids := make([]int, 4096)
	for i := range ids {
		ids[i] = i
	}
	for _, n := range []int{4, 128, 512} {
		requested := make([]int, n)
		for i := range requested {
			requested[i] = i * 7919 % len(ids)
		}
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if !arrutil.ContainsAll(ids, requested) {
					b.Fatal("missing ID")
				}
			}
		})
	}
}
