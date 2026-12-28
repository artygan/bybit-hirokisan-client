package bybit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_WithContext(t *testing.T) {
	requests := map[string]func(*Client) error{
		"public get": func(c *Client) error {
			_, err := c.NewTimeService().GetServerTime()
			return err
		},
		"private get": func(c *Client) error {
			_, err := c.V5().User().GetAPIKey()
			return err
		},
		"private post": func(c *Client) error {
			_, err := c.V5().Order().CreateOrder(V5CreateOrderParam{})
			return err
		},
	}

	t.Run("cancel", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","result":{}}`))
		}))
		defer server.Close()

		client := NewClient().WithBaseURL(server.URL).WithAuth("key", "secret")
		ctx, cancel := context.WithCancel(t.Context())
		withContext := client.WithContext(ctx)

		for name, request := range requests {
			require.NoError(t, request(withContext), name)
		}

		cancel()

		for name, request := range requests {
			require.ErrorIs(t, request(withContext), context.Canceled, name)
			require.NoError(t, request(client), "%s: the original client must not change", name)
		}
	})

	t.Run("deadline of a request in progress", func(t *testing.T) {
		release := make(chan struct{})

		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			<-release
		}))
		defer server.Close()
		defer close(release)

		client := NewClient().WithBaseURL(server.URL).WithAuth("key", "secret")

		for name, request := range requests {
			ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
			require.ErrorIs(t, request(client.WithContext(ctx)), context.DeadlineExceeded, name)
			cancel()
		}
	})
}

func TestClient_DefaultTimeout(t *testing.T) {
	assert.Equal(t, 30*time.Second, NewClient().httpClient.Timeout)
	assert.Equal(t, 30*time.Second, NewTestClient().httpClient.Timeout)

	custom := &http.Client{}
	assert.Same(t, custom, NewClient().WithHTTPClient(custom).httpClient)
}
