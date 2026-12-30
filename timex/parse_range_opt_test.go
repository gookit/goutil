package timex_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/timex"
	"github.com/gookit/goutil/x/assert"
)

func TestParseRange_KeepOptions(t *testing.T) {
	opt := &timex.ParseRangeOpt{AutoSort: true}

	first, _, err := timex.ParseRange("now", opt)
	assert.NoErr(t, err)
	assert.True(t, opt.BaseTime.IsZero())
	assert.Eq(t, byte(0), opt.SepChar)

	time.Sleep(20 * time.Millisecond)
	second, _, err := timex.ParseRange("now", opt)
	assert.NoErr(t, err)
	assert.True(t, second.After(first))
}
