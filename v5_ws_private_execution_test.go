package bybit

import (
	"encoding/json"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5WebsocketPrivate_Execution(t *testing.T) {
	respBody := `{
		"topic": "execution",
		"id": "386825804_BTCUSDT_140612148849382",
		"creationTime": 1746270400355,
		"data": [
			{
				"category": "linear",
				"symbol": "BTCUSDT",
				"closedSize": "0.5",
				"execFee": "26.3725275",
				"execId": "0ab1bdf7-4219-438b-b30a-32ec863018f7",
				"execPrice": "95900.1",
				"execQty": "0.5",
				"execType": "Trade",
				"execValue": "47950.05",
				"feeRate": "0.00055",
				"tradeIv": "",
				"markIv": "",
				"blockTradeId": "",
				"markPrice": "95901.48",
				"indexPrice": "",
				"underlyingPrice": "",
				"leavesQty": "0",
				"orderId": "9aac161b-8ed6-450d-9cab-c5cc67c21784",
				"orderLinkId": "",
				"orderPrice": "94942.5",
				"orderQty": "0.5",
				"orderType": "Market",
				"stopOrderType": "UNKNOWN",
				"side": "Sell",
				"execTime": "1746270400353",
				"isLeverage": "0",
				"isMaker": false,
				"seq": 140612148849382,
				"marketUnit": "",
				"execPnl": "0.05",
				"createType": "CreateByUser",
				"extraFees": [{"feeCoin": "USDT", "feeType": "GST", "subFeeType": "IND_GST", "feeRate": "0.0000675", "fee": "0.006403779"}],
				"feeCurrency": "USDT"
			}
		]
	}`

	server, teardown := testhelper.NewWebsocketServer(
		testhelper.WithWebsocketHandlerOption(V5WebsocketPrivatePath, []byte(respBody)),
	)
	defer teardown()

	svc, err := NewTestWebsocketClient().
		WithBaseURL(server.URL).
		WithAuth("test", "test").
		V5().Private()
	require.NoError(t, err)
	require.NoError(t, svc.Subscribe())

	var got *V5WebsocketPrivateExecutionResponse

	_, err = svc.SubscribeExecution(func(response V5WebsocketPrivateExecutionResponse) error {
		got = &response
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, svc.Run())
	require.NotNil(t, got)
	assert.Equal(t, ExtraFeeTypeV5Gst, got.Data[0].ExtraFees[0].FeeType)

	body, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, respBody, string(body))

	assert.NoError(t, svc.Close())
}

func TestV5ExtraFees_UnmarshalJSON(t *testing.T) {
	for _, body := range []string{`""`, `null`, `[]`} {
		var fees V5ExtraFees
		require.NoError(t, json.Unmarshal([]byte(body), &fees), body)
		assert.Empty(t, fees, body)
	}

	var fees V5ExtraFees
	assert.Error(t, json.Unmarshal([]byte(`{}`), &fees))
}
