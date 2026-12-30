package structs_test

import (
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

func TestStructToMap_ExportPrivateValue(t *testing.T) {
	type extra struct{ city string }
	type user struct {
		Name string
		age  int
		ext  extra
	}
	u := user{Name: "tom", age: 3, ext: extra{city: "cd"}}
	want := map[string]any{"Name": "tom", "age": 3, "ext": map[string]any{"city": "cd"}}

	assert.Eq(t, want, structs.ToMap(&u, structs.ExportPrivate))
	assert.Eq(t, want, structs.ToMap(u, structs.ExportPrivate))
	assert.Eq(t, map[string]any{"Name": "tom"}, structs.ToMap(u))
}
