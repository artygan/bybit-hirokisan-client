package bybit

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newV5WebsocketTradeTestService connects to a server that answers every message with respBody.
func newV5WebsocketTradeTestService(t *testing.T, respBody string) V5WebsocketTradeServiceI {
	t.Helper()

	server, teardown := testhelper.NewWebsocketServer(
		testhelper.WithWebsocketHandlerOption(V5WebsocketTradePath, []byte(respBody)),
	)
	t.Cleanup(teardown)

	svc, err := NewTestWebsocketClient().
		WithBaseURL(server.URL).
		WithAuth("test", "test").
		V5().Trade()
	require.NoError(t, err)
	t.Cleanup(func() { _ = svc.Close() })

	return svc
}

func TestV5WebsocketTrade_Login(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := newV5WebsocketTradeTestService(t, `{"retCode":0,"retMsg":"OK","op":"auth","connId":"cnt5leec0hvan15eukcg-2t"}`)

		require.NoError(t, svc.Login())
		assert.NoError(t, svc.Run())
	})
	t.Run("rejected", func(t *testing.T) {
		svc := newV5WebsocketTradeTestService(t, `{"retCode":10004,"retMsg":"Invalid sign","op":"auth","connId":"cnt5leec0hvan15eukcg-2t"}`)

		require.NoError(t, svc.Login())

		err := svc.Run()

		var errResp *ErrorResponse
		require.ErrorAs(t, err, &errResp)
		assert.Equal(t, 10004, errResp.RetCode)
		assert.Equal(t, "Invalid sign", errResp.RetMsg)
	})
}

func TestV5WebsocketTrade_Ping(t *testing.T) {
	svc := newV5WebsocketTradeTestService(t, `{"retCode":0,"retMsg":"OK","op":"pong","data":["1711002002529"],"connId":"cnt5leec0hvan15eukcg-2v"}`)

	require.NoError(t, svc.Ping())
	assert.NoError(t, svc.Run())
}
