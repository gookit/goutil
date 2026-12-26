package strutil_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/testutil/assert"
)

// the text of these layouts can have different lengths
func TestToTimeIn_varLenLayouts(t *testing.T) {
	cest := time.FixedZone("CEST", 2*3600)

	tests := []struct {
		layout string
		in     string
	}{
		{time.Kitchen, "3:04PM"},
		{time.Kitchen, "10:04PM"},
		{time.RFC850, "Monday, 03-Feb-25 15:39:45 CEST"},
		{time.RFC850, "Tuesday, 04-Feb-25 15:39:45 CEST"},
		{time.RFC850, "Wednesday, 05-Feb-25 15:39:45 UTC"},
		{time.RFC822, "03 Feb 25 15:39 CEST"},
		{time.RFC1123, "Mon, 03 Feb 2025 15:39:45 CEST"},
		{time.UnixDate, "Mon Feb  3 15:39:45 CEST 2025"},
		{"2006-01-02 15:04:05Z07:00", "2025-02-03 15:39:45+02:00"},
		{"2006-01-02 15:04:05Z07:00", "2025-02-03 15:39:45.12+02:00"},
		{"2006/01/02 15:04:05Z07:00", "2025/02/03 15:39:45+02:00"},
		{"2006-01-02 15:04:05", "2025-02-03 15:39:45.12"},
		{"2006-01-02 15:04:05", "2025-02-03 15:39:45.12345678"},
	}
	for _, tt := range tests {
		want, err := time.ParseInLocation(tt.layout, tt.in, cest)
		assert.NoErr(t, err)

		got, err := strutil.ToTimeIn(tt.in, cest)
		assert.NoErr(t, err, tt.in)
		assert.True(t, want.Equal(got), tt.in)
	}

	_, err := strutil.ToTimeIn("13:04PM", cest)
	assert.ErrIs(t, err, strutil.ErrInvalidParam)
	_, err = strutil.ToTimeIn("2025-02-30 15:39:45+02:00", cest)
	assert.Err(t, err)
}
