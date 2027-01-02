package arrutil

import (
	"reflect"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/mathutil"
)

// NOTE: SliceHas, IntsHas, Int64sHas, StringsHas and In live in slices_go121.go
// and slices_legacy.go, they use the slices package on go1.21+.

// InStrings check elem in the ss. alias of StringsHas()
func InStrings[T ~string](elem T, ss []T) bool {
	return StringsHas(ss, elem)
}

// NotIn check the given value whether not in the list
func NotIn[T comdef.ScalarType](value T, list []T) bool {
	return !In(value, list)
}

// ContainsAll check given values is sub-list of sample list.
func ContainsAll[T comdef.ScalarType](list, values []T) bool {
	return IsSubList(values, list)
}

// IsSubList check given values is sub-list of sample list.
func IsSubList[T comdef.ScalarType](values, list []T) bool {
	// For large inputs, track the remaining distinct values instead of
	// rescanning the whole list for each one. Keep short checks allocation-free.
	if len(values) >= 128 && len(list) >= 512 && len(values) <= len(list) {
		// A missing first value can still short-circuit without building a map.
		if !In(values[0], list) {
			return false
		}
		values = values[1:]
		remaining := make(map[T]struct{}, len(values))
		for _, value := range values {
			remaining[value] = struct{}{}
		}
		for _, elem := range list {
			delete(remaining, elem)
			if len(remaining) == 0 {
				return true
			}
		}
		return false
	}

	for _, value := range values {
		if !In(value, list) {
			return false
		}
	}
	return true
}

// IsParent check given values is parent-list of samples.
func IsParent[T comdef.ScalarType](values, list []T) bool {
	return IsSubList(list, values)
}

// HasValue check array(strings, intXs, uintXs) should be contained the given value(int(X),string).
func HasValue(arr, val any) bool { return Contains(arr, val) }

// Contains check slice/array(strings, intXs, uintXs) should be contained the given value(int(X),string).
//
// TIP: Difference the In(), Contains() will try to convert value type,
// and Contains() support array type.
func Contains(arr, val any) bool {
	if val == nil || arr == nil {
		return false
	}

	// if is string value
	if strVal, ok := val.(string); ok {
		if ss, ok := arr.([]string); ok {
			return StringsHas(ss, strVal)
		}

		rv := reflect.ValueOf(arr)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			for i := 0; i < rv.Len(); i++ {
				if v, ok := rv.Index(i).Interface().(string); ok && v == strVal {
					return true
				}
			}
		}

		return false
	}

	// as int value
	intVal, err := mathutil.Int64(val)
	if err != nil {
		return false
	}

	rv := reflect.ValueOf(arr)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return false
	}

	// A non-numeric element must not hide a match elsewhere in the list.
	for i := 0; i < rv.Len(); i++ {
		elem := rv.Index(i).Interface()
		i64, err := mathutil.Int64(elem)
		if err == nil && i64 == intVal && isSameFloat(elem, val) {
			return true
		}
	}
	return false
}

// isSameFloat compares two values with the same integer part. If one of them is a float,
// the part after the decimal point must be equal too.
func isSameFloat(a, b any) bool {
	ak, bk := reflect.ValueOf(a).Kind(), reflect.ValueOf(b).Kind()
	if ak != reflect.Float32 && ak != reflect.Float64 && bk != reflect.Float32 && bk != reflect.Float64 {
		return true
	}

	af, aErr := mathutil.Float(a)
	bf, bErr := mathutil.Float(b)
	if aErr != nil || bErr != nil {
		return false
	}

	// float32(1.1) is not exactly 1.1
	if ak == reflect.Float32 || bk == reflect.Float32 {
		return float32(af) == float32(bf)
	}
	return af == bf
}

// NotContains check array(strings, ints, uints) should be not contains the given value.
func NotContains(arr, val any) bool {
	return !Contains(arr, val)
}
