package httpreq_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gookit/goutil/netutil/httpreq"
)

func TestResponseEmptyBody(t *testing.T) {
	t.Run("NoBody without request", func(t *testing.T) {
		response := &http.Response{ContentLength: -1, Body: http.NoBody}
		if !httpreq.NewResp(response).IsEmptyBody() {
			t.Error("http.NoBody should be empty even when the content length is unknown")
		}
	})
	for _, tc := range []struct {
		name, method, body string
		chunked, empty     bool
	}{
		{"chunked content", http.MethodGet, "hello", true, false},
		{"known content", http.MethodGet, "hello", false, false},
		{"empty", http.MethodGet, "", false, true},
		{"HEAD with content length", http.MethodHead, "hello", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.chunked {
					w.(http.Flusher).Flush()
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			response, err := httpreq.New().Send(tc.method, srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if tc.chunked && response.ContentLength != -1 {
				t.Fatalf("expected unknown content length, got %d", response.ContentLength)
			}
			if tc.method == http.MethodHead && response.ContentLength != int64(len(tc.body)) {
				t.Fatalf("expected HEAD representation length, got %d", response.ContentLength)
			}
			if got := httpreq.NewResp(response).IsEmptyBody(); got != tc.empty {
				t.Errorf("IsEmptyBody = %v, want %v (ContentLength %d)", got, tc.empty, response.ContentLength)
			}
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.body
			if tc.method == http.MethodHead {
				want = ""
			}
			if string(body) != want {
				t.Errorf("body after IsEmptyBody = %q, want %q", body, want)
			}
		})
	}
}
