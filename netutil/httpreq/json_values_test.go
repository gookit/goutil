package httpreq_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/gookit/goutil/netutil/httpctype"
	"github.com/gookit/goutil/netutil/httpreq"
)

func TestRequestBodyValuesContentType(t *testing.T) {
	values := url.Values{"tag": {"go", "cli"}, "text": {"a&b<>"}, "empty": {""}}
	for _, tc := range []struct {
		name string
		data any
	}{
		{"values", values},
		{"map", map[string][]string(values)},
		{"nil values", url.Values(nil)},
		{"nil map", map[string][]string(nil)},
	} {
		for _, contentType := range []string{httpctype.JSON, "application/json", httpctype.Form, ""} {
			t.Run(tc.name+"/"+contentType, func(t *testing.T) {
				body, err := io.ReadAll(httpreq.ToRequestBody(tc.data, contentType))
				if err != nil {
					t.Fatal(err)
				}
				if contentType == httpctype.JSON || contentType == "application/json" {
					var got url.Values
					if err := json.Unmarshal(body, &got); err != nil {
						t.Fatalf("invalid JSON body %q: %v", body, err)
					}
					want := values
					if tc.name == "nil values" || tc.name == "nil map" {
						want = nil
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("decoded values = %v, want %v", got, want)
					}
				} else {
					want := values.Encode()
					if tc.name == "nil values" || tc.name == "nil map" {
						want = ""
					}
					if string(body) != want {
						t.Fatalf("form body = %q, want %q", body, want)
					}
				}
			})
		}
	}
}

func TestPostJSONValues(t *testing.T) {
	want := url.Values{"tag": {"go", "cli"}, "text": {"a&b<>"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != httpctype.JSON {
			t.Errorf("Content-Type = %q", r.Header.Get("Content-Type"))
		}
		var got url.Values
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode JSON request: %v", err)
		} else if !reflect.DeepEqual(got, want) {
			t.Errorf("request values = %v, want %v", got, want)
		}
	}))
	defer srv.Close()
	response, err := httpreq.New().PostJSON(srv.URL, want)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
}
