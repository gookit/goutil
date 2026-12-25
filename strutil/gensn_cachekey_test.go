package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

// dateLen=1,base=16 and dateLen=11,base=6 must not share cached options.
func TestDateSNv3_optionsNotShared(t *testing.T) {
	_ = strutil.DateSNv3("", 1, 16)

	sn := strutil.DateSNv3("", 11, 6)
	assert.Gt(t, len(sn), 11)
	for i, c := range sn {
		if i < 11 {
			assert.True(t, c >= '0' && c <= '9', "date part should be digits, got %q", sn)
		} else {
			assert.True(t, c >= '0' && c <= '5', "ext part should be in base 6, got %q", sn)
		}
	}
}
