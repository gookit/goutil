package reflects_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/gookit/goutil/reflects"
	"github.com/gookit/goutil/x/assert"
)

type namedLevel string

func TestSetValue_namedType(t *testing.T) {
	var dur time.Duration
	assert.NoErr(t, reflects.SetValue(reflect.ValueOf(&dur).Elem(), int64(5)))
	assert.Eq(t, time.Duration(5), dur)

	var lv namedLevel
	assert.NoErr(t, reflects.SetValue(reflect.ValueOf(&lv).Elem(), "warn"))
	assert.Eq(t, namedLevel("warn"), lv)

	assert.Err(t, reflects.SetValue(reflect.ValueOf(&dur).Elem(), "abc"))
	assert.Eq(t, time.Duration(5), dur)
}

func TestConvSlice_namedType(t *testing.T) {
	rv, err := reflects.ConvSlice(reflect.ValueOf([]string{"a", "b"}), reflect.TypeOf(namedLevel("")))
	assert.NoErr(t, err)
	assert.Eq(t, []namedLevel{"a", "b"}, rv.Interface())
}
