package httpreq_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gookit/goutil/netutil/httpreq"
	"github.com/gookit/goutil/x/assert"
)

func TestClient_SendRequest_keepRequestHeaders(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Header
	}))
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	assert.NoErr(t, err)
	req.Header.Set("X-Token", "request")

	cli := httpreq.New().DefaultHeader("x-token", "default").DefaultHeader("X-App", "default")
	resp, err := cli.SendRequest(req, &httpreq.Option{})
	assert.NoErr(t, err)
	_ = resp.Body.Close()

	assert.Eq(t, "request", got.Get("X-Token"))
	assert.Eq(t, "default", got.Get("X-App"))
}
