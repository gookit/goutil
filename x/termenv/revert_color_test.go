package termenv_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/goutil/x/termenv"
)

func TestRevertColorSupport_noColor(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	termenv.ForceEnableColor()
	termenv.RevertColorSupport()
	assert.False(t, termenv.NoColor())

	t.Setenv("NO_COLOR", "1")
	termenv.ForceEnableColor()
	assert.False(t, termenv.NoColor())
	termenv.RevertColorSupport()
	assert.True(t, termenv.NoColor())

	// restore the flag for the other tests
	t.Setenv("NO_COLOR", "")
	termenv.RevertColorSupport()
}
