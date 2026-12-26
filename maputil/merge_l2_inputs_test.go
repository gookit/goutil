package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestMergeL2StrMap_keepsInputsIntact(t *testing.T) {
	first := map[string]map[string]string{"section": {"a": "1", "c": "old"}}
	second := map[string]map[string]string{"section": {"b": "2", "c": "new"}}

	got := maputil.MergeL2StrMap(first, second)
	assert.Eq(t, map[string]string{"a": "1", "b": "2", "c": "new"}, got["section"])

	// the inputs are not written to
	assert.Eq(t, map[string]string{"a": "1", "c": "old"}, first["section"])
	assert.Eq(t, map[string]string{"b": "2", "c": "new"}, second["section"])

	// and the result does not share its inner maps with them
	got["section"]["d"] = "4"
	assert.Len(t, first["section"], 2)
	assert.Len(t, second["section"], 2)
}
