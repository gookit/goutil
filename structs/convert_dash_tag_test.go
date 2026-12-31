package structs_test

import (
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

// A bare `json:"-"` tag excludes the field and must not fall back to the struct
// field name. A tag of `json:"-,"` or `json:"-,omitempty"` names the field "-"
// (Go encoding/json only treats a tag of exactly "-" as the skip marker), so it
// is kept under the "-" key.
func TestStructToMap_dashTag(t *testing.T) {
	type user struct {
		Name   string `json:"name"`
		Secret string `json:"-"`
		Token  string `json:"-,omitempty"`
	}

	mp, err := structs.StructToMap(user{Name: "tom", Secret: "s3cret", Token: "tok"})
	assert.NoErr(t, err)
	assert.Eq(t, map[string]any{"name": "tom", "-": "tok"}, mp)
}
