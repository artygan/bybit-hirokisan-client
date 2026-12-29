package testhelper

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	resthelper "github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
)

// NewPublicClient returns a client for the public topics. Demo trading has no public stream of its own, its market data
// is that of mainnet.
func NewPublicClient() *bybit.WebSocketClient {
	return bybit.NewWebsocketClient()
}

// NewPrivateClient returns a client for the private topics of the demo trading account.
func NewPrivateClient(t *testing.T) *bybit.WebSocketClient {
	t.Helper()

	return bybit.NewWebsocketClient().WithBaseURL(bybit.DemoWebsocketBaseURL).WithAuth(resthelper.Credentials(t))
}
