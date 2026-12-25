package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestNumVersion_trailingDot(t *testing.T) {
	// a dot that ends a sentence is not part of the version
	assert.Eq(t, "1.2.3", strutil.NumVersion("upgraded to 1.2.3."))
	assert.Eq(t, "2.39.2", strutil.NumVersion("git version 2.39.2. Done"))
	assert.Eq(t, "1.8.0_442", strutil.NumVersion("corretto-1.8.0_442."))

	// unchanged
	assert.Eq(t, "1.22.3", strutil.NumVersion("go-1.22.3"))
	assert.Eq(t, "20.16.0", strutil.NumVersion("node-v20.16.0-win-x64"))
	assert.Eq(t, "17", strutil.NumVersion("jdk-17"))
	assert.Eq(t, "", strutil.NumVersion("no version"))
}
