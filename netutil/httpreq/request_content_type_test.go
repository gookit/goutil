package httpreq_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gookit/goutil/netutil/httpctype"
	"github.com/gookit/goutil/netutil/httpreq"
)

func TestRequestContentTypeOverridesDefaultEncoding(t *testing.T) {
	cases := []struct{ name, defaultType, optionType, want string }{
		{"JSON over form", httpctype.Form, httpctype.JSON, httpctype.JSON},
		{"form over JSON", httpctype.JSON, httpctype.Form, httpctype.Form},
		{"default JSON", httpctype.JSON, "", httpctype.JSON},
		{"option JSON", "", httpctype.JSON, httpctype.JSON},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if r.Header.Get("Content-Type") != tc.want {
					t.Errorf("content type %q want%q", r.Header.Get("Content-Type"), tc.want)
				}
				if tc.want == httpctype.JSON {
					var v map[string]string
					err = json.Unmarshal(data, &v)
					if err != nil || v["name"] != "Ada" {
						t.Errorf("invalid JSON body %q: %v", data, err)
					}
				} else {
					v, err := url.ParseQuery(string(data))
					if err != nil || v.Get("name") != "Ada" {
						t.Errorf("invalid form %q: %v", data, err)
					}
				}
			}))
			defer srv.Close()
			opt := httpreq.New().ContentType(tc.defaultType).WithData(map[string]string{"name": "Ada"}).WithContentType(tc.optionType)
			response, err := opt.Send(http.MethodPost, srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()
		})
	}
}

func TestClientDefaultContentTypeEncodesBody(t *testing.T) {
	var gotType, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		gotType, gotBody = r.Header.Get("Content-Type"), string(data)
	}))
	defer srv.Close()

	type user struct {
		Name string `json:"name"`
	}
	mp := map[string]string{"name": "Ada"}
	jsonCli := httpreq.New(srv.URL).ContentType(httpctype.JSON)

	const jsonBody, formBody = `{"name":"Ada"}` + "\n", "name=Ada"
	cases := []struct {
		name               string
		send               func() (*http.Response, error)
		wantType, wantBody string
	}{
		{"post map", func() (*http.Response, error) { return jsonCli.Post("/", mp) }, httpctype.JSON, jsonBody},
		{"post struct", func() (*http.Response, error) { return jsonCli.Post("/", user{"Ada"}) }, httpctype.JSON, jsonBody},
		{"put map", func() (*http.Response, error) { return jsonCli.Put("/", mp) }, httpctype.JSON, jsonBody},
		{"any body", func() (*http.Response, error) { return jsonCli.AnyBody(mp).Send(http.MethodPost, "/") }, httpctype.JSON, jsonBody},
		{"option type wins", func() (*http.Response, error) {
			return jsonCli.Post("/", mp, func(opt *httpreq.Option) { opt.ContentType = httpctype.Form })
		}, httpctype.Form, formBody},
		{"no default type", func() (*http.Response, error) { return httpreq.New(srv.URL).Post("/", mp) }, "", formBody},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := tc.send()
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if gotType != tc.wantType || gotBody != tc.wantBody {
				t.Errorf("got %q body %q, want %q body %q", gotType, gotBody, tc.wantType, tc.wantBody)
			}
		})
	}
}
