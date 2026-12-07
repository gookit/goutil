package strutil_test

import (
	"testing"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/goutil/x/assert"
)

func TestTrim(t *testing.T) {
	is := assert.New(t)

	// Trim
	tests := map[string]string{
		"abc ":  "",
		" abc":  "",
		" abc ": "",
		"abc,,": ",",
		"abc,.": ",.",
	}
	for sample, cutSet := range tests {
		is.Eq("abc", strutil.Trim(sample, cutSet))
	}

	is.Eq("abc", strutil.Trim("abc,.", ".,"))
	is.Eq("abc", strutil.Trim(", abc ,", ",", " "))

	// TrimLeft
	is.Eq("abc ", strutil.Ltrim(" abc "))
	is.Eq("abc ", strutil.LTrim(" abc "))
	is.Eq("abc ,", strutil.TrimLeft(", abc ,", " ,"))
	is.Eq("abc ,", strutil.TrimLeft(", abc ,", ", "))
	is.Eq("abc ,", strutil.TrimLeft(", abc ,", ",", " "))
	is.Eq(" abc ,", strutil.TrimLeft(", abc ,", ","))

	// TrimRight
	is.Eq(" abc", strutil.Rtrim(" abc "))
	is.Eq(" abc", strutil.RTrim(" abc "))
	is.Eq(", abc", strutil.TrimRight(", abc ,", ", "))
	is.Eq(", abc ", strutil.TrimRight(", abc ,", ","))
	is.Eq(", abc", strutil.TrimRight(", abc ,", ",", " "))
}

func TestTrim_emptyFirstCutSet(t *testing.T) {
	for _, tt := range []struct {
		name        string
		trim        func(string, ...string) string
		want        string
		defaultWant string
	}{
		{"Trim", strutil.Trim, " a ", "a"},
		{"TrimLeft", strutil.TrimLeft, " a ,", "\ta\t "},
		{"Ltrim", strutil.Ltrim, " a ,", "\ta\t "},
		{"LTrim", strutil.LTrim, " a ,", "\ta\t "},
		{"TrimRight", strutil.TrimRight, ", a ", " \ta\t"},
		{"Rtrim", strutil.Rtrim, ", a ", " \ta\t"},
		{"RTrim", strutil.RTrim, ", a ", " \ta\t"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			is.Eq(tt.want, tt.trim(", a ,", "", ","))
			is.Eq(tt.want, tt.trim(", a ,", ",", ""))
			is.Eq(tt.defaultWant, tt.trim(" \ta\t "))
			is.Eq(tt.defaultWant, tt.trim(" \ta\t ", "", ""))
		})
	}
}

func TestFilterEmail(t *testing.T) {
	is := assert.New(t)
	is.Eq("THE@inhere.com", strutil.FilterEmail("   THE@INHere.com  "))
	is.Eq("inhere.xyz", strutil.FilterEmail("   inhere.xyz  "))
}
