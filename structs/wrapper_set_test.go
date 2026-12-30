package structs_test

import (
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

func TestWrapper_Set_typeMismatch(t *testing.T) {
	type user struct {
		Name string
		Age  *int
		Any  any
	}
	age := 3
	u := &user{Name: "tom", Age: &age, Any: 1}
	w := structs.NewWriter(u)

	assert.Err(t, w.Set("Name", 12))
	assert.Err(t, w.Set("Name", nil))
	assert.Eq(t, "tom", u.Name)

	assert.NoErr(t, w.Set("Name", "john"))
	assert.Eq(t, "john", u.Name)
	assert.NoErr(t, w.Set("Any", "abc"))
	assert.Eq(t, "abc", u.Any)

	assert.NoErr(t, w.Set("Age", nil))
	assert.True(t, u.Age == nil)
}
