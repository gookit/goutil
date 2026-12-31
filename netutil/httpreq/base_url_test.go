package httpreq_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gookit/goutil/netutil/httpreq"
	"github.com/gookit/goutil/x/assert"
)

func TestClient_baseURL_relativeHTTPPrefix(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.Path)
	}))
	defer srv.Close()

	cli := httpreq.New(srv.URL + "/")
	for url, want := range map[string]string{
		"httpbin/get":      "/httpbin/get",
		"https-info":       "/https-info",
		"":                 "/",
		srv.URL + "/other": "/other",
	} {
		resp, err := cli.SendWithOpt(url, nil)
		assert.NoErr(t, err, url)
		bs, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		assert.NoErr(t, err, url)
		assert.Eq(t, want, string(bs), url)
	}
}
