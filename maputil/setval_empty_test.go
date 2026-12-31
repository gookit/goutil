package maputil_test

import (
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestSetByPath_indexOnEmptyMap(t *testing.T) {
	// the result is the same as on a map that already has a key
	for _, path := range []string{"list[0]", "list[1]", "list[0].name", "list[0].sub.name"} {
		want := map[string]any{"z": 1}
		assert.NoErr(t, maputil.SetByPath(&want, path, "v"), path)
		delete(want, "z")
		assert.ContainsKey(t, want, "list", path)

		mp := map[string]any{}
		assert.NoErr(t, maputil.SetByPath(&mp, path, "v"), path)
		assert.Eq(t, want, mp, path)

		var nilMp map[string]any
		assert.NoErr(t, maputil.SetByPath(&nilMp, path, "v"), path)
		assert.Eq(t, want, nilMp, path)

		d := maputil.Data{}
		assert.NoErr(t, d.SetByPath(path, "v"), path)
		assert.Eq(t, want, map[string]any(d), path)
	}
}
