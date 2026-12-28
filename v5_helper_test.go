package bybit

import (
	"io"
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
)

// v5Request is what the mock server received.
type v5Request struct {
	Method string
	Path   string
	Query  map[string]string
	Body   string
	Header http.Header
}

// newV5CaptureServer serves respBody on the path and records the last request.
func newV5CaptureServer(t *testing.T, path string, respBody string) (string, *v5Request) {
	t.Helper()

	got := &v5Request{}
	server, teardown := testhelper.NewServer(func(mux *http.ServeMux) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			assert.NoError(t, err)

			got.Method = r.Method
			got.Path = r.URL.Path
			got.Query = map[string]string{}
			for k := range r.URL.Query() {
				got.Query[k] = r.URL.Query().Get(k)
			}
			got.Body = string(body)
			got.Header = r.Header

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(respBody))
		})
	})
	t.Cleanup(teardown)

	return server.URL, got
}
