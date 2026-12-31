package checkfn

import (
	"fmt"
	"reflect"
)

// StringerText returns v.String().
//
// It returns ok=false if v is a nil pointer and its method can't be called on nil,
// eg: (*time.Time)(nil). fmt.Sprint() also does not panic on such a value.
func StringerText(v fmt.Stringer) (s string, ok bool) {
	if isNilPtr(v) {
		defer func() { ok = recover() == nil }()
	}
	return v.String(), true
}

// ErrorText returns v.Error(). For nil pointers see StringerText.
func ErrorText(v error) (s string, ok bool) {
	if isNilPtr(v) {
		defer func() { ok = recover() == nil }()
	}
	return v.Error(), true
}

func isNilPtr(v any) bool {
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}
