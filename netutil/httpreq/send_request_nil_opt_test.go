package httpreq_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gookit/goutil/netutil/httpreq"
	"github.com/gookit/goutil/x/assert"
)

func TestClient_SendRequest_nilOption(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	assert.NoErr(t, err)

	resp, err := httpreq.New().SendRequest(req, nil)
	assert.NoErr(t, err)
	defer resp.Body.Close()
	assert.Eq(t, http.StatusNoContent, resp.StatusCode)
}
