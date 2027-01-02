package strutil

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"github.com/gookit/goutil/x/basefn"
)

//
// -------------------- convert base --------------------
//

const (
	Base10Chars = "0123456789"
	Base16Chars = "0123456789abcdef"
	Base32Chars = "0123456789abcdefghjkmnpqrstvwxyz"
	Base36Chars = "0123456789abcdefghijklmnopqrstuvwxyz"
	Base48Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKL"
	Base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	Base64Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ+/"
)

// Base10Conv convert base10 string to new base string.
func Base10Conv(src string, to int) string { return BaseConv(src, 10, to) }

// BaseConv convert base string by from and to base.
//
// Note: from and to base must be in [2, 64]. Letter case is ignored in src when from <= 36.
//
// Usage:
//
//	BaseConv("123", 10, 16) // Output: "7b"
//	BaseConv("7b", 16, 10) // Output: "123"
func BaseConv(src string, from, to int) string {
	if from > 64 || from < 2 {
		from = 10
	}
	if to > 64 || to < 2 {
		to = 16
	}
	return BaseConvByTpl(src, Base64Chars[:from], Base64Chars[:to])
}

// BaseConvInt convert base int to new base string.
//
// Usage:
//
//	BaseConv(123, 16) // Output: "7b"
func BaseConvInt(src uint64, toBase int) string {
	if toBase > 64 || toBase < 2 {
		toBase = 16
	}

	// bigInt 支持 2-62 进制转换处理 TODO
	if toBase <= 36 {
		return strconv.FormatUint(src, toBase)
	}
	if toBase <= 62 {
		bigInt := new(big.Int).SetUint64(src)
		return bigInt.Text(toBase)
	}

	return BaseConvIntByTpl(src, Base64Chars[:toBase])
}

// BaseConvByTpl convert base string by template.
//
// Note: letter case is ignored in src only when all letters of fromBase have the same case.
//
// Usage:
//
//	BaseConvert("123", Base62Chars, Base16Chars) // Output: "1e"
//	BaseConvert("1e", Base16Chars, Base62Chars) // Output: "123"
func BaseConvByTpl(src string, fromBase, toBase string) string {
	if fromBase == toBase {
		return src
	}

	// convert to base 10
	var dec uint64
	if fromBase == Base10Chars {
		var err error
		dec, err = strconv.ParseUint(src, 10, 64)
		if err != nil {
			basefn.Panicf("input is not a valid decimal number: %s(%v)", src, err)
		}
	} else {
		if src == "" {
			basefn.Panicf("input is not a valid number: %s", src)
		}
		digits := []rune(fromBase)
		fLen := uint64(len(digits))
		index := func(c rune) int {
			if len(digits) == len(fromBase) {
				return strings.IndexRune(fromBase, c)
			}
			for i, digit := range digits {
				if digit == c {
					return i
				}
			}
			return -1
		}
		// Letter digits are case-insensitive when all letters of the alphabet
		// have the same case, as in strconv. With both cases in the alphabet
		// (base 37 and up, base58) a missing letter is an invalid digit.
		ignoreCase := strings.IndexFunc(fromBase, unicode.IsUpper) < 0 || strings.IndexFunc(fromBase, unicode.IsLower) < 0
		for _, c := range src {
			digit := index(c)
			if digit < 0 && ignoreCase {
				digit = index(unicode.ToLower(c))
				if digit < 0 {
					digit = index(unicode.ToUpper(c))
				}
			}
			if digit < 0 {
				basefn.Panicf("input is not a valid base-%d number: %s", fLen, src)
			}
			if dec > (math.MaxUint64-uint64(digit))/fLen {
				basefn.Panicf("input is out of range for uint64: %s", src)
			}
			dec = dec*fLen + uint64(digit)
		}
	}

	// convert to new base
	return BaseConvIntByTpl(dec, toBase)
}

// BaseConvIntByTpl convert base int to new base string.
func BaseConvIntByTpl(dec uint64, toBase string) string {
	digits := []rune(toBase)
	if dec == 0 && len(digits) > 0 {
		return string(digits[0])
	}
	// convert to new base
	var res string
	toLen := uint64(len(digits))
	if dec > 0 && toLen < 2 {
		basefn.Panicf("output alphabet needs at least two digits")
	}
	for dec > 0 {
		res = string(digits[dec%toLen]) + res
		dec /= toLen
	}
	return res
}
