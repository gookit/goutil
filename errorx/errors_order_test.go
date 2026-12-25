package errorx_test

import (
	"errors"
	"testing"

	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/x/assert"
)

func TestErrorM_Error_stableOrder(t *testing.T) {
	em := errorx.ErrorM{
		"name":  errors.New("is required"),
		"age":   errors.New("must be positive"),
		"email": errors.New("is invalid"),
		"city":  errors.New("is unknown"),
		"zip":   errors.New("is too short"),
	}

	want := "age:must be positive\ncity:is unknown\nemail:is invalid\nname:is required\nzip:is too short\n"
	for i := 0; i < 50; i++ {
		assert.Eq(t, want, em.Error())
	}
}
