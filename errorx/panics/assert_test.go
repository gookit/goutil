package panics_test

import (
	"testing"

	"github.com/gookit/goutil/errorx/panics"
	"github.com/gookit/goutil/x/assert"
)

func TestIsTrue(t *testing.T) {
	assert.Panics(t, func() {
		panics.IsTrue(false)
	})
}

func TestIsNil(t *testing.T) {
	var ptr *int
	var mp map[string]int
	var sl []int
	var err error

	for name, v := range map[string]any{
		"nil":         nil,
		"nil pointer": ptr,
		"nil map":     mp,
		"nil slice":   sl,
		"nil error":   err,
	} {
		t.Run(name, func(t *testing.T) {
			assert.NotPanics(t, func() { panics.IsNil(v) })
			assert.Panics(t, func() { panics.NotNil(v) })
		})
	}

	for name, v := range map[string]any{
		"pointer": new(int),
		"map":     map[string]int{},
		"int":     0,
		"string":  "",
	} {
		t.Run(name, func(t *testing.T) {
			assert.Panics(t, func() { panics.IsNil(v) })
			assert.NotPanics(t, func() { panics.NotNil(v) })
		})
	}
}
