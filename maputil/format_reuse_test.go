package maputil_test

import (
	"bytes"
	"testing"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/x/assert"
)

func TestMapFormatter_reuse(t *testing.T) {
	f := maputil.NewFormatter(map[string]int{"a": 1})
	assert.Eq(t, "{a:1}", f.Format())
	assert.Eq(t, "{a:1}", f.String())

	var buf bytes.Buffer
	f.FormatTo(&buf)
	assert.Eq(t, "{a:1}", buf.String())
}
