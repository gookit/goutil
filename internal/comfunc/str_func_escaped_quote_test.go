package comfunc_test

import (
	"testing"

	"github.com/gookit/goutil/internal/comfunc"
	"github.com/gookit/goutil/testutil/assert"
)

// An escaped quote inside a quoted value must not end the value: the
// " #" after it is still inside the quotes, not an inline comment.
func TestParseEnvLines_escapedQuoteBeforeHash(t *testing.T) {
	for _, line := range []string{
		`KEY="a \" # x"`,
		`KEY="a \" # x" # comment`,
	} {
		mp, err := comfunc.ParseEnvLines(line, comfunc.ParseEnvLineOption{})
		assert.NoErr(t, err)
		assert.Eq(t, `a \" # x`, mp["KEY"], line)
	}

	mp, err := comfunc.ParseEnvLines(`KEY="a \"b\" # x" # comment`, comfunc.ParseEnvLineOption{})
	assert.NoErr(t, err)
	assert.Eq(t, `a \"b\" # x`, mp["KEY"])
}
