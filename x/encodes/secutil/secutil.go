// Package secutil provide some security utils
package secutil

import (
	"bytes"
	"errors"
)

// ErrUnPadding error
var ErrUnPadding = errors.New("un-padding decrypted data fail")

// PKCS5Padding input data. The input is not changed, a new slice is returned.
func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)

	// don't append to the input: when it is a part of a bigger buffer, the
	// padding would overwrite the bytes that follow it.
	padded := make([]byte, 0, len(ciphertext)+padding)
	padded = append(padded, ciphertext...)
	return append(padded, padText...)
}

// PKCS5UnPadding input data.
//
// Returns ErrUnPadding if the data is empty or its padding is invalid:
// the pad length must be in 1..len(data) and every pad byte must equal it.
func PKCS5UnPadding(origData []byte) ([]byte, error) {
	length := len(origData)
	if length == 0 {
		return nil, ErrUnPadding
	}

	delLen := int(origData[length-1])
	if delLen == 0 || delLen > length {
		return nil, ErrUnPadding
	}

	for _, b := range origData[length-delLen:] {
		if int(b) != delLen {
			return nil, ErrUnPadding
		}
	}
	return origData[:length-delLen], nil
}

// PKCS7Padding input data
func PKCS7Padding(ciphertext []byte, blockSize int) []byte {
	return PKCS5Padding(ciphertext, blockSize)
}

// PKCS7UnPadding input data
func PKCS7UnPadding(origData []byte) ([]byte, error) {
	return PKCS5UnPadding(origData)
}
