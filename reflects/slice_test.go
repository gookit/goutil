package reflects_test

import (
	"reflect"
	"testing"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/reflects"
	"github.com/gookit/goutil/x/assert"
)

func TestMakeSliceByElem(t *testing.T) {
	slv := reflects.MakeSliceByElem(reflect.TypeOf("str"), 0, 2)
	slv = reflect.Append(slv, reflect.ValueOf("a"))
	slv = reflect.Append(slv, reflect.ValueOf("b"))

	sl := slv.Interface().([]string)
	dump.P(sl)
	assert.Len(t, sl, 2)
	assert.Eq(t, "a", sl[0])
}

func TestFlatSlice(t *testing.T) {
	// depth 0: elements are kept as is
	rv := reflects.FlatSlice(reflect.ValueOf([]int{1, 2}), 0)
	assert.Eq(t, []any{1, 2}, rv.Interface())

	// depth 1: one level of sub-slices is flattened, mixed elem types allowed
	sl := []any{[]int{1, 2}, []any{3, "a"}, []string{}}
	rv = reflects.FlatSlice(reflect.ValueOf(sl), 1)
	assert.Eq(t, []any{1, 2, 3, "a"}, rv.Interface())

	// depth 2
	sl2 := [][]any{{[]int{1}, []int{2, 3}}, {[]string{"x"}}}
	rv = reflects.FlatSlice(reflect.ValueOf(sl2), 2)
	assert.Eq(t, []any{1, 2, 3, "x"}, rv.Interface())

	// empty input
	rv = reflects.FlatSlice(reflect.ValueOf([]any{}), 1)
	assert.Eq(t, 0, rv.Len())

	// an element that is not a slice cannot be flattened
	assert.Panics(t, func() {
		reflects.FlatSlice(reflect.ValueOf([]any{[]int{1}, 2}), 1)
	})
}
