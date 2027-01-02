package secutil_test

import (
	"testing"

	"github.com/gookit/goutil/byteutil"
	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/goutil/x/encodes/secutil"
)

func TestNewCrypt(t *testing.T) {
	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "1234567812345678"
	})

	srcStr := "hi123456"
	encStr, err := p.EncryptString(srcStr)
	assert.NoErr(t, err)
	assert.NotEmpty(t, encStr)
	// "07QaVXqF5Q8Ko9OtE6U9cg==" len=24
	dump.P(encStr)

	decStr, err := p.DecryptString(encStr)
	assert.NoErr(t, err)
	assert.Eq(t, srcStr, decStr)

	srcStr = "a long long long long long ooo ooo ooo ooo ...... string"
	encStr, err = p.EncryptString(srcStr)
	assert.NoErr(t, err)
	assert.NotEmpty(t, encStr)
	// string("fBVcqKLpwMl7J+nk2ncROHwGKlCUk0h8mL+KZr1mxA9qvIfv73Ed3+s/VPCtBJHZchsoA76Pl/MLSCEYpRfnHA=="), #len=88
	dump.P(encStr)

	decStr, err = p.DecryptString(encStr)
	assert.NoErr(t, err)
	assert.Eq(t, srcStr, decStr)
}

func TestNewCrypt_hexEnc(t *testing.T) {
	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "1234567812345678"
		c.Encoder = byteutil.HexEncoder
	})

	srcStr := "hi123456"
	encStr, err := p.EncryptString(srcStr)
	assert.NoErr(t, err)
	assert.NotEmpty(t, encStr)
	// "d3b41a557a85e50f0aa3d3ad13a53d72" len=32
	dump.P(encStr)

	decStr, err := p.DecryptString(encStr)
	assert.NoErr(t, err)
	assert.Eq(t, srcStr, decStr)

	srcStr = "a long long long long long ooo ooo ooo ooo ...... string"
	encStr, err = p.EncryptString(srcStr)
	assert.NoErr(t, err)
	assert.NotEmpty(t, encStr)
	// string("7c155ca8a2e9c0c97b27e9e4da7711387c062a509493487c98bf8a66bd66c40f6abc87efef711ddfeb3f54f0ad0491d9721b2803be8f97f30b482118a517e71c"), #len=128
	dump.P(encStr)

	decStr, err = p.DecryptString(encStr)
	assert.NoErr(t, err)
	assert.Eq(t, srcStr, decStr)
}

func TestAesCrypt_malformedCiphertextReturnsError(t *testing.T) {
	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "1234567812345678"
		c.Encoder = nil
	})

	// truncated / corrupt ciphertext: not a whole number of AES blocks
	_, err := p.Decrypt([]byte("short"))
	assert.Err(t, err)

	_, err = p.Decrypt(nil)
	assert.Err(t, err)
}

func TestAesCrypt_invalidIVReturnsError(t *testing.T) {
	p := secutil.NewAesCrypt()
	p.Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "too-short"
	})

	_, err := p.EncryptString("hi123456")
	assert.Err(t, err)

	_, err = p.DecryptString("07QaVXqF5Q8Ko9OtE6U9cg==")
	assert.Err(t, err)
}

func TestAesCrypt_configAfterUse(t *testing.T) {
	base := secutil.CryptConfig{
		Key:     "abcd12345678abcd",
		IV:      "1234567812345678",
		Method:  secutil.CryptAes256CBC,
		Encoder: byteutil.HexEncoder,
	}

	tests := []struct {
		name   string
		change func(c *secutil.CryptConfig)
	}{
		{"key", func(c *secutil.CryptConfig) { c.Key = "another-key-5678" }},
		{"iv", func(c *secutil.CryptConfig) { c.IV = "8765432187654321" }},
		{"method", func(c *secutil.CryptConfig) { c.Method = secutil.CryptAes128CBC }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := secutil.NewAesCrypt().Config(func(c *secutil.CryptConfig) { *c = base })
			before, err := p.EncryptString("hi123456")
			assert.NoErr(t, err)

			// the changed config must be used, as in a new instance with that config
			p.Config(tt.change)
			got, err := p.EncryptString("hi123456")
			assert.NoErr(t, err)

			fresh := secutil.NewAesCrypt().Config(func(c *secutil.CryptConfig) {
				*c = base
				tt.change(c)
			})
			want, err := fresh.EncryptString("hi123456")
			assert.NoErr(t, err)
			assert.Eq(t, want, got)
			assert.NotEq(t, before, got)

			dec, err := p.DecryptString(want)
			assert.NoErr(t, err)
			assert.Eq(t, "hi123456", dec)
		})
	}
}

func TestAesCrypt_configFixesInvalidIV(t *testing.T) {
	p := secutil.NewAesCrypt().Config(func(c *secutil.CryptConfig) {
		c.Key = "abcd12345678abcd"
		c.IV = "short"
	})
	_, err := p.EncryptString("hi123456")
	assert.Err(t, err)

	p.Config(func(c *secutil.CryptConfig) { c.IV = "1234567812345678" })
	enc, err := p.EncryptString("hi123456")
	assert.NoErr(t, err)

	dec, err := p.DecryptString(enc)
	assert.NoErr(t, err)
	assert.Eq(t, "hi123456", dec)
}
