package comdef_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/x/assert"
)

func TestBaseFormatter_SetOutput_replacesWriter(t *testing.T) {
	var first, second bytes.Buffer
	f := &comdef.BaseFormatter{}

	f.SetOutput(&first)
	_, _ = f.BsWriter().WriteString("one")
	f.SetOutput(&second)
	_, _ = f.BsWriter().WriteString("two")

	assert.Eq(t, "one", first.String())
	assert.Eq(t, "two", second.String())

	f.Reset()
	_, _ = f.BsWriter().WriteString("three")
	assert.Eq(t, "two", second.String())
}
