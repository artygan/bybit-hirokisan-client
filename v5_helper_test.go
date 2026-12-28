package bybit

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
func newV5CaptureServer(t *testing.T, path, respBody string) (string, *v5Request) {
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

// v5EndpointTest checks one REST method against a request and a response body.
type v5EndpointTest struct {
	method string
	path   string
	// wantQuery is compared with the query string of a GET request.
	wantQuery map[string]string
	// wantBody is compared as JSON with the body of a POST request.
	wantBody string
	// respBody is a whole response, envelope included. Its result has to survive decoding unchanged.
	respBody string
	// public is true for endpoints that need no authentication.
	public bool
	// call returns the decoded result.
	call func(V5ServiceI) (any, error)
}

func (tt v5EndpointTest) run(t *testing.T) {
	t.Helper()

	t.Run("success", func(t *testing.T) {
		url, got := newV5CaptureServer(t, tt.path, tt.respBody)

		client := NewTestClient().WithBaseURL(url)
		if !tt.public {
			client = client.WithAuth("test", "test")
		}

		result, err := tt.call(client.V5())
		require.NoError(t, err)

		assert.Equal(t, tt.method, got.Method)

		if tt.method == http.MethodGet {
			want := tt.wantQuery
			if want == nil {
				want = map[string]string{}
			}

			assert.Equal(t, want, got.Query)
		} else {
			assert.JSONEq(t, tt.wantBody, got.Body)
		}

		var want struct {
			Result any `json:"result"`
		}
		require.NoError(t, json.Unmarshal([]byte(tt.respBody), &want))
		testhelper.Compare(t, want.Result, result)
	})

	if tt.public {
		return
	}

	t.Run("authentication required", func(t *testing.T) {
		url, got := newV5CaptureServer(t, tt.path, tt.respBody)

		_, err := tt.call(NewTestClient().WithBaseURL(url).V5())
		require.ErrorIs(t, err, ErrAuthRequired)
		assert.Empty(t, got.Method, "no request should be sent without credentials")
	})
}
