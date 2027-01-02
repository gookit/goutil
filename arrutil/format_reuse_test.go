package arrutil_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/x/assert"
)

func TestArrFormatter_reuse(t *testing.T) {
	f := arrutil.NewFormatter([]int{1, 2})
	assert.Eq(t, "[1, 2]", f.Format())
	assert.Eq(t, "[1, 2]", f.String())

	var buf bytes.Buffer
	f.FormatTo(&buf)
	assert.Eq(t, "[1, 2]", buf.String())
}
