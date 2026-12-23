package byteutil_test

import (
	"testing"

	"github.com/gookit/goutil/byteutil"
	"github.com/gookit/goutil/x/assert"
)

func TestB64Encoder(t *testing.T) {
	src := []byte("abc1234566")
	dst := byteutil.B64Encoder.Encode(src)
	assert.NotEmpty(t, dst)

	decSrc, err := byteutil.B64Encoder.Decode(dst)
	assert.NoError(t, err)
	assert.Eq(t, src, decSrc)
}

func TestHexEncoder(t *testing.T) {
	src := []byte("abc1234566")
	dst := byteutil.HexEncoder.Encode(src)
	assert.NotEmpty(t, dst)

	decSrc, err := byteutil.HexEncoder.Decode(dst)
	assert.NoError(t, err)
	assert.Eq(t, src, decSrc)
}

func TestHexEncoderDecodeDoesNotMutateInput(t *testing.T) {
	enc := []byte("616263") // "abc"
	dec, err := byteutil.HexEncoder.Decode(enc)
	assert.NoError(t, err)
	assert.Eq(t, []byte("abc"), dec)
	// the caller's buffer must be left untouched, like B64Encoder.Decode
	assert.Eq(t, []byte("616263"), enc)
	// decoding the same buffer again must give the same result
	dec2, err := byteutil.HexEncoder.Decode(enc)
	assert.NoError(t, err)
	assert.Eq(t, []byte("abc"), dec2)
}

func TestHexEncoderDecodeErrorDoesNotMutateInput(t *testing.T) {
	enc := []byte("6162zz")
	dec, err := byteutil.HexEncoder.Decode(enc)
	assert.Err(t, err)
	assert.Eq(t, []byte("6162zz"), enc)
	_ = dec
}
