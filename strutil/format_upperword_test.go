package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestUpperWord_apostrophe(t *testing.T) {
	tests := []struct{ give, want string }{
		{"it's a test", "It's A Test"},
		{"don't stop", "Don't Stop"},
		{"the dog’s bone", "The Dog’s Bone"},
		{"we'll see", "We'll See"},
		// an apostrophe that opens or closes a quote still starts a new word
		{"'hello' world", "'Hello' World"},
		{"say 'hi'", "Say 'Hi'"},
		{"rock 'n' roll", "Rock 'N' Roll"},
		{"dogs' bones", "Dogs' Bones"},
	}
	for _, tt := range tests {
		assert.Eq(t, tt.want, strutil.UpperWord(tt.give))
	}
}
