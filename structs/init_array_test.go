package structs_test

import (
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

func TestInitDefaults_ArrayTooLong(t *testing.T) {
	type tooLong struct {
		Nums [2]int `default:"1,2,3"`
	}
	v := &tooLong{}
	assert.Err(t, structs.InitDefaults(v))
	assert.Eq(t, [2]int{}, v.Nums)

	type shorter struct {
		Nums [3]int `default:"1,2"`
	}
	v1 := &shorter{}
	assert.NoErr(t, structs.InitDefaults(v1))
	assert.Eq(t, [3]int{1, 2, 0}, v1.Nums)
}
