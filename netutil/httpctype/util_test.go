package httpctype_test

import (
	"strings"
	"testing"

	"github.com/gookit/goutil/netutil/httpctype"
	"github.com/gookit/goutil/x/assert"
)

func TestToKind(t *testing.T) {
	tests := []struct {
		cType       string
		defaultType string
		want        string
	}{
		{"", "abc", "abc"},
		{"not-match", "", ""},
		{"not-match", "abc", "abc"},
		{httpctype.JSON, "", httpctype.KindJSON},
		{httpctype.Form, "", httpctype.KindForm},
		{httpctype.FormData, "", httpctype.KindFormData},
		{httpctype.XML, "", httpctype.KindXML},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, httpctype.ToKind(tt.cType, tt.defaultType))
	}

	assert.Eq(t, "", httpctype.ToKindWithFunc("not-match", nil))
	assert.Eq(t, httpctype.KindYAML, httpctype.ToKindWithFunc(httpctype.YAML, func(cType string) string {
		if strings.Contains(cType, "/x-yaml") {
			return httpctype.KindYAML
		}
		return ""
	}))
}

func TestToKindMediaType(t *testing.T) {
	for _, tt := range []struct{ header, want string }{
		{"Application/JSON; charset=UTF-8", httpctype.KindJSON},
		{"application/X-WWW-Form-Urlencoded", httpctype.KindForm},
		{"multipart/Form-Data; boundary=AaB", httpctype.KindFormData},
		{"text/XML", httpctype.KindXML},
		{`application/xml; profile="https://example.org/json"`, httpctype.KindXML},
	} {
		t.Run(tt.header, func(t *testing.T) {
			assert.Eq(t, tt.want, httpctype.ToKind(tt.header, ""))
		})
	}

	const header = `Text/Plain; profile="https://example.org/json"`
	got := httpctype.ToKindWithFunc(header, func(original string) string {
		return original
	})
	assert.Eq(t, header, got)
}
