package bybit_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requestWithBody calls Client.Request against a server that answers 200 with the body.
func requestWithBody(t *testing.T, body string) error {
	t.Helper()

	const path = "/test"

	server, teardown := testhelper.NewServer(
		testhelper.WithHandlerOption(path, http.MethodGet, http.StatusOK, []byte(body)),
	)
	defer teardown()

	req, err := http.NewRequest(http.MethodGet, server.URL+path, http.NoBody)
	require.NoError(t, err)

	var got any

	return bybit.NewTestClient().WithBaseURL(server.URL).Request(req, &got)
}

func TestClient(t *testing.T) {
	t.Run("rate limit error", func(t *testing.T) {
		var wantErr *bybit.RateLimitV5Error
		require.ErrorAs(t, requestWithBody(t, `{"retCode":10006,"retMsg":"Too many visits!","result":{},"retExtInfo":{},"time":1664610970291}`), &wantErr)
		assert.Equal(t, bybit.RetCodeV5TooManyVisits, wantErr.RetCode)
	})

	t.Run("110043, leverage not modified", func(t *testing.T) {
		var wantErr *bybit.ErrorResponse
		require.ErrorAs(t, requestWithBody(t, `{"retCode":110043,"retMsg":"leverage not modified","result":{},"retExtInfo":{},"time":1664610970291}`), &wantErr)
		assert.Equal(t, 110043, wantErr.RetCode)
	})

	t.Run("10005, permission denied", func(t *testing.T) {
		var wantErr *bybit.ErrorResponse
		require.ErrorAs(t, requestWithBody(t, `{"retCode":10005,"retMsg":"Permission denied, please check your API key permissions.","result":{},"retExtInfo":{},"time":1674306441372}`), &wantErr)
		assert.Equal(t, 10005, wantErr.RetCode)
	})

	t.Run("403, access denied", func(t *testing.T) {
		path := "/test"
		method := http.MethodGet
		status := http.StatusForbidden
		respBody := struct {
			Message string `json:"message"`
		}{
			Message: "ok",
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		req, err := http.NewRequest(method, server.URL+path, http.NoBody)
		require.NoError(t, err)

		client := bybit.NewTestClient().
			WithBaseURL(server.URL)

		var got any

		gotErr := client.Request(req, &got)
		assert.ErrorIs(t, gotErr, bybit.ErrForbiddenRequest)
	})
	t.Run("404, path not found", func(t *testing.T) {
		path := "/test"
		method := http.MethodGet

		server, teardown := testhelper.NewServer()
		defer teardown()

		req, err := http.NewRequest(method, server.URL+path, http.NoBody)
		require.NoError(t, err)

		client := bybit.NewTestClient().
			WithBaseURL(server.URL)

		var got any

		gotErr := client.Request(req, &got)
		assert.ErrorIs(t, gotErr, bybit.ErrPathNotFound)
	})
}

func TestClient_HTTPError(t *testing.T) {
	const path = "/test"

	for _, tt := range []struct {
		name   string
		status int
		want   error
	}{
		{name: "bad request", status: http.StatusBadRequest, want: bybit.ErrBadRequest},
		{name: "unauthorized", status: http.StatusUnauthorized, want: bybit.ErrInvalidRequest},
		{name: "forbidden", status: http.StatusForbidden, want: bybit.ErrForbiddenRequest},
		{name: "not found", status: http.StatusNotFound, want: bybit.ErrPathNotFound},
		{name: "other status", status: http.StatusBadGateway},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, teardown := testhelper.NewServer(
				testhelper.WithHandlerOption(path, http.MethodGet, tt.status, []byte("reason from the server")),
			)
			defer teardown()

			req, err := http.NewRequest(http.MethodGet, server.URL+path, http.NoBody)
			require.NoError(t, err)

			var got any

			err = bybit.NewTestClient().WithBaseURL(server.URL).Request(req, &got)
			require.Error(t, err)

			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
			}

			assert.Contains(t, err.Error(), "reason from the server")
		})
	}
}
