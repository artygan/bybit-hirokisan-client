package bybit

import (
	"net/http"
	"testing"
	"time"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

// v5WebsocketCapture records what a client sends to the test server.
type v5WebsocketCapture struct {
	query    chan string
	messages chan string
}

// next returns the next message of the client.
func (c *v5WebsocketCapture) next(t *testing.T) string {
	t.Helper()

	select {
	case message := <-c.messages:
		return message
	case <-time.After(5 * time.Second):
		require.Fail(t, "the client has sent nothing")
		return ""
	}
}

// newV5WebsocketCaptureServer answers every message on the path with respBody and records the messages.
func newV5WebsocketCaptureServer(t *testing.T, path, respBody string) (*WebSocketClient, *v5WebsocketCapture) {
	t.Helper()

	capture := &v5WebsocketCapture{query: make(chan string, 1), messages: make(chan string, 16)}
	server, teardown := testhelper.NewWebsocketServer(func(mux *http.ServeMux) {
		upgrader := websocket.Upgrader{}

		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			capture.query <- r.URL.RawQuery

			c, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer c.Close()

			for {
				_, message, err := c.ReadMessage()
				if err != nil {
					return
				}

				capture.messages <- string(message)

				if err := c.WriteMessage(websocket.TextMessage, []byte(respBody)); err != nil {
					return
				}
			}
		})
	})
	t.Cleanup(teardown)

	return NewTestWebsocketClient().WithBaseURL(server.URL).WithAuth("test", "test"), capture
}
