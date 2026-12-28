package bybit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5Websocket_MaxActiveTime(t *testing.T) {
	channels := map[string]func(*WebSocketClient) error{
		V5WebsocketPrivatePath: func(client *WebSocketClient) error {
			_, err := client.V5().Private()
			return err
		},
		V5WebsocketTradePath: func(client *WebSocketClient) error {
			_, err := client.V5().Trade()
			return err
		},
	}
	for path, connect := range channels {
		t.Run(path, func(t *testing.T) {
			for name, tt := range map[string]struct {
				activeTime time.Duration
				wantQuery  string
			}{
				"default": {wantQuery: ""},
				"min":     {activeTime: 30 * time.Second, wantQuery: "max_active_time=30s"},
				"max":     {activeTime: 10 * time.Minute, wantQuery: "max_active_time=600s"},
			} {
				t.Run(name, func(t *testing.T) {
					client, capture := newV5WebsocketCaptureServer(t, path, `{}`)
					require.NoError(t, connect(client.WithMaxActiveTime(tt.activeTime)))
					assert.Equal(t, tt.wantQuery, <-capture.query)
				})
			}

			for name, activeTime := range map[string]time.Duration{
				"too short": 29 * time.Second,
				"too long":  601 * time.Second,
			} {
				t.Run(name, func(t *testing.T) {
					client, _ := newV5WebsocketCaptureServer(t, path, `{}`)
					assert.ErrorContains(t, connect(client.WithMaxActiveTime(activeTime)), "max active time")
				})
			}
		})
	}

	t.Run("public has no such parameter", func(t *testing.T) {
		client, capture := newV5WebsocketCaptureServer(t, V5WebsocketPublicPathFor(CategoryV5Spot), `{}`)
		_, err := client.WithMaxActiveTime(time.Minute).V5().Public(CategoryV5Spot)
		require.NoError(t, err)
		assert.Empty(t, <-capture.query)
	})
}
