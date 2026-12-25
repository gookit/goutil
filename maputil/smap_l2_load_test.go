package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestL2StrMap_Load_nilInnerMap(t *testing.T) {
	m := maputil.L2StrMap{"section": nil}
	m.Load(map[string]map[string]string{"section": {"key": "value"}})
	assert.Eq(t, "value", m.Get("section.key"))
}

func TestL2StrMap_Load_keepsSourceIntact(t *testing.T) {
	first := map[string]map[string]string{"section": {"a": "1"}}
	second := map[string]map[string]string{"section": {"b": "2"}}

	m := maputil.L2StrMap{}
	m.Load(first)
	m.Load(second)

	assert.Eq(t, "1", m.Get("section.a"))
	assert.Eq(t, "2", m.Get("section.b"))
	// loading more data must not write into the maps loaded before
	assert.Eq(t, map[string]string{"a": "1"}, first["section"])
	assert.Eq(t, map[string]string{"b": "2"}, second["section"])
}
