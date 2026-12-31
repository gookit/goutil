package secutil_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/goutil/x/encodes/secutil"
)

func TestPKCS5Padding_roundTrip(t *testing.T) {
	for _, src := range []string{"", "a", "abcdefg", "0123456789abcdef", "0123456789abcdefX"} {
		padded := secutil.PKCS5Padding([]byte(src), 8)
		assert.Eq(t, 0, len(padded)%8, src)
		assert.Gt(t, len(padded), len(src), src)

		out, err := secutil.PKCS5UnPadding(padded)
		assert.NoErr(t, err, src)
		assert.Eq(t, src, string(out))
	}

	// a full block of padding is added when the input is block aligned
	padded := secutil.PKCS7Padding([]byte("12345678"), 8)
	assert.Eq(t, []byte("12345678\x08\x08\x08\x08\x08\x08\x08\x08"), padded)
	out, err := secutil.PKCS7UnPadding(padded)
	assert.NoErr(t, err)
	assert.Eq(t, "12345678", string(out))
}

func TestPKCS5Padding_keepsCallerBuffer(t *testing.T) {
	const text = "header|body|footer"

	buf := []byte(text)
	padded := secutil.PKCS5Padding(buf[:6], 8)
	assert.Eq(t, "header\x02\x02", string(padded))
	assert.Eq(t, text, string(buf))

	padded = secutil.PKCS7Padding(buf[7:11], 8)
	assert.Eq(t, "body\x04\x04\x04\x04", string(padded))
	assert.Eq(t, text, string(buf))

	// the returned slice does not share memory with the input
	padded[0] = 'X'
	assert.Eq(t, text, string(buf))
}

func TestAesCrypt_encryptKeepsCallerBuffer(t *testing.T) {
	const text = "first record|second record"

	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "1234567812345678"
	})

	// encrypt the records of one buffer, one after the other
	buf := []byte(text)
	enc1, err := p.Encrypt(buf[:12])
	assert.NoErr(t, err)
	assert.Eq(t, text, string(buf))
	enc2, err := p.Encrypt(buf[13:])
	assert.NoErr(t, err)

	dec, err := p.Decrypt(enc1)
	assert.NoErr(t, err)
	assert.Eq(t, "first record", string(dec))
	dec, err = p.Decrypt(enc2)
	assert.NoErr(t, err)
	assert.Eq(t, "second record", string(dec))
}

func TestPKCS5UnPadding_invalid(t *testing.T) {
	tests := map[string][]byte{
		"nil":                nil,
		"empty":              {},
		"zero pad":           {'a', 'b', 0},
		"pad too long":       {'a', 4, 4},
		"inconsistent pad":   {1, 2, 3, 4, 5, 2, 3, 3},
		"inconsistent first": {'a', 'b', 1, 3, 3},
	}

	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			out, err := secutil.PKCS5UnPadding(data)
			assert.ErrIs(t, err, secutil.ErrUnPadding)
			assert.Nil(t, out)

			_, err = secutil.PKCS7UnPadding(data)
			assert.ErrIs(t, err, secutil.ErrUnPadding)
		})
	}
}

func TestAesCrypt_decryptEmpty(t *testing.T) {
	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "1234567812345678"
	})

	// must return an error, not panic
	_, err := p.DecryptString("")
	assert.ErrIs(t, err, secutil.ErrUnPadding)
}
