package textutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil/textutil"
	"github.com/gookit/goutil/x/assert"
)

func TestVarReplacer_emptyVars(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		vp := textutil.NewVarReplacer("").WithParseDefault()
		assert.Eq(t, "x", vp.Render("{{a|x}}", nil))
		assert.Eq(t, "x", vp.RenderSimple("{{a|x}}", nil))
	})
	t.Run("env", func(t *testing.T) {
		t.Setenv("GOUTIL_VR_TEST", "env")
		vp := textutil.NewVarReplacer("").WithParseEnv()
		assert.Eq(t, "env", vp.Render("{{GOUTIL_VR_TEST}}", map[string]any{"q": 1}))
		assert.Eq(t, "env", vp.Render("{{GOUTIL_VR_TEST}}", nil))
	})
	t.Run("not found", func(t *testing.T) {
		vp := textutil.NewVarReplacer("").OnNotFound(func(string) (string, bool) { return "fb", true })
		assert.Eq(t, "fb", vp.Render("{{b}}", map[string]any{"q": 1}))
		assert.Eq(t, "fb", vp.Render("{{b}}", nil))
	})
}
