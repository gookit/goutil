package comfunc_test

import (
	"testing"

	"github.com/gookit/goutil/internal/comfunc"
	"github.com/gookit/goutil/x/assert"
)

func TestSplitLineToKv(t *testing.T) {
	tests := []struct {
		line string
		k, v string
	}{
		{"key=val", "key", "val"},
		{"key = val ", "key", "val"},
		{"key =val\n", "key", "val"},
		{"key= val\r\n", "key", "val"},
		{" key=val\r", "key", "val"},
		{"key=val\t ", "key", "val"},
		{" key=val\t\n", "key", "val"},
		{"key=val\t\r\n", "key", "val"},
		{"key = val\nue", "key", "val\nue"},
		{" key-one =val ", "key-one", "val"},
		{" key_one = val", "key_one", "val"},
		{" valid=", "valid", ""},
		// invalid input
		{"invalid", "", ""},
		{"=invalid", "", ""},
		{" = invalid", "", ""},
		{"  ", "", ""},
	}

	for _, tt := range tests {
		k, v := comfunc.SplitLineToKv(tt.line, "=")
		assert.Eq(t, tt.k, k)
		assert.Eq(t, tt.v, v)
	}
}

func TestParseEnvLines_quotedInlineComments(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{`KEY="val" # comment`, "val"},
		{`KEY='val' # comment`, "val"},
		// a ' #' inside quotes is part of the value
		{`KEY="pass #1" # comment`, "pass #1"},
		{`KEY='pass #1' # comment`, "pass #1"},
		{`KEY="pass #1"`, "pass #1"},
		{`KEY="a" #c "d"`, "a"},
		// an unclosed quote must not panic
		{`KEY=" # comment`, `"`},
		{`KEY=' # comment`, `'`},
		// unchanged
		{`KEY=val # comment`, "val"},
		{`KEY="a"b"`, `a"b`},
		{`KEY="a" b`, `"a" b`},
	}

	for _, tt := range tests {
		mp, err := comfunc.ParseEnvLines(tt.line, comfunc.ParseEnvLineOption{})
		assert.NoErr(t, err)
		assert.Eq(t, tt.want, mp["KEY"], tt.line)
	}

	// without inline comments, text after the closing quote is kept
	mp, err := comfunc.ParseEnvLines(`KEY="a" # b`, comfunc.ParseEnvLineOption{NotInlineComments: true})
	assert.NoErr(t, err)
	assert.Eq(t, `"a" # b`, mp["KEY"])
}

func TestParseEnvLines_exportPrefixAndBOM(t *testing.T) {
	// a UTF-8 BOM (eg: .env saved by a Windows editor) must not
	// become part of the first key or hide the first comment line.
	mp, err := comfunc.ParseEnvLines("\ufeff# comment\nKEY=val\nOTHER=1", comfunc.ParseEnvLineOption{})
	assert.NoErr(t, err)
	assert.Eq(t, "val", mp["KEY"])
	assert.Eq(t, "1", mp["OTHER"])
	assert.Len(t, mp, 2)

	mp, err = comfunc.ParseEnvLines("\ufeffKEY=val", comfunc.ParseEnvLineOption{})
	assert.NoErr(t, err)
	assert.Eq(t, map[string]string{"KEY": "val"}, mp)

	// shell-style export prefix, common when copying from a shell profile
	for _, line := range []string{
		"export KEY=val",
		"export\tKEY=val",
		"  export KEY = val",
	} {
		mp, err = comfunc.ParseEnvLines(line, comfunc.ParseEnvLineOption{})
		assert.NoErr(t, err)
		assert.Eq(t, map[string]string{"KEY": "val"}, mp, line)
	}

	// a key that is, or merely starts with, "export" is kept as-is
	for _, line := range []string{"export=val", "exportKEY=val"} {
		mp, err = comfunc.ParseEnvLines(line, comfunc.ParseEnvLineOption{})
		assert.NoErr(t, err)
		assert.Len(t, mp, 1, line)
		for k := range mp {
			assert.Eq(t, "val", mp[k], line)
			assert.True(t, k == "export" || k == "exportKEY", line)
		}
	}

	// single line parsing agrees
	k, v := comfunc.SplitLineToKv("export KEY=val", "=")
	assert.Eq(t, "KEY", k)
	assert.Eq(t, "val", v)
	k, v = comfunc.SplitLineToKv("\ufeffKEY=val", "=")
	assert.Eq(t, "KEY", k)
	assert.Eq(t, "val", v)
}
