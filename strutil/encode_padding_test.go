package strutil_test

import (
	"encoding/base32"
	"encoding/base64"
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

// input from a standard encoder carries "=" padding.
func TestBaseDecode_paddedInput(t *testing.T) {
	for _, src := range []string{"a", "ab", "abc", "abcd", "12abc", "hello world"} {
		b64 := base64.StdEncoding.EncodeToString([]byte(src))
		assert.Eq(t, src, strutil.B64Decode(b64), "input: %s", b64)
		assert.Eq(t, []byte(src), strutil.B64DecodeBytes([]byte(b64)), "input: %s", b64)

		b32 := base32.StdEncoding.EncodeToString([]byte(src))
		assert.Eq(t, src, strutil.B32Decode(b32), "input: %s", b32)

		// output of the package encoders has no padding and still decodes
		assert.Eq(t, src, strutil.B64Decode(strutil.B64Encode(src)))
		assert.Eq(t, src, strutil.B32Decode(strutil.B32Encode(src)))
	}

	assert.Eq(t, "", strutil.B64Decode(""))
	assert.Eq(t, "", strutil.B64Decode("=="))
}
