package bybit

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	v5FastExecutionMessage = `{
		"topic": "execution.fast",
		"creationTime": 1716800399338,
		"data": [
			{
				"category": "linear",
				"symbol": "ICPUSDT",
				"execId": "3510f361-0add-5c7b-a2e7-9679810944fc",
				"execPrice": "12.015",
				"execQty": "3000",
				"orderId": "443d63fa-b4c3-4297-b7b1-23bca88b04dc",
				"isMaker": false,
				"orderLinkId": "test-00001",
				"side": "Sell",
				"execTime": "1716800399334",
				"seq": 34771365464
			}
		]
	}`
	v5GreeksMessage = `{
		"id": "592324fa945a30-2603-49a5-b865-21668c29f2a6",
		"topic": "greeks",
		"creationTime": 1672364262482,
		"data": [
			{"baseCoin": "ETH", "totalDelta": "0.06999986", "totalGamma": "-0.00000001", "totalVega": "-0.00000024", "totalTheta": "0.00001314"}
		]
	}`
	v5StrategyMessage = `{
		"id": "62f79ebea4794f767cad0bd937f7ad01",
		"topic": "strategy",
		"creationTime": 1776734985598,
		"data": [
			{
				"strategyId": "cf7303ae-29c0-480a-8f3d-eaa9330054bc",
				"strategyType": "iceberg",
				"category": "UTA_USDT",
				"symbol": "BTCUSDT",
				"size": "0.36",
				"side": "Buy",
				"duration": 0,
				"status": 3,
				"terminateType": 2,
				"terminateRemark": "RunningStop",
				"executedDuration": 268,
				"executedSize": "0.36",
				"executedAvgPrice": "134301.53",
				"executedStartTimeE3": 1776734716717,
				"executedEndTimeE3": 1776734985592,
				"createdTimeE3": 1776734716717,
				"updatedTimeE3": 1776734985592,
				"isRandom": false,
				"reduceOnly": false,
				"limitPrice": "",
				"triggerCount": 0,
				"tradingCount": 0,
				"chaseDistance": "0",
				"ChasePercentE4": 0,
				"maxChasePrice": "198000",
				"chaseOrderPrice": "135682.4",
				"strategyPrefer": "quickExecution",
				"interval": 30,
				"leverageType": 0,
				"postOnly": 0,
				"triggerPrice": "",
				"isTriggered": false,
				"strategyTp": "",
				"strategySl": "",
				"orderType": "UNKNOWN",
				"orderPriceOffset": "",
				"positionValue": "",
				"filledPositionValue": ""
			}
		]
	}`
)

func TestV5WebsocketPrivate_NewTopics(t *testing.T) {
	for _, tt := range []struct {
		topic     string
		message   string
		subscribe func(svc V5WebsocketPrivateServiceI, f func(resp any) error) (func() error, error)
	}{
		{
			topic:   "execution.fast",
			message: v5FastExecutionMessage,
			subscribe: func(svc V5WebsocketPrivateServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeFastExecution(func(resp V5WebsocketPrivateFastExecutionResponse) error { return f(resp) })
			},
		},
		{
			topic:   "execution.fast.linear",
			message: strings.Replace(v5FastExecutionMessage, `"execution.fast"`, `"execution.fast.linear"`, 1),
			subscribe: func(svc V5WebsocketPrivateServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeFastExecutionByCategory(CategoryV5Linear, func(resp V5WebsocketPrivateFastExecutionResponse) error { return f(resp) })
			},
		},
		{
			topic:   "greeks",
			message: v5GreeksMessage,
			subscribe: func(svc V5WebsocketPrivateServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeGreeks(func(resp V5WebsocketPrivateGreeksResponse) error { return f(resp) })
			},
		},
		{
			topic:   "strategy",
			message: v5StrategyMessage,
			subscribe: func(svc V5WebsocketPrivateServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeStrategy(func(resp V5WebsocketPrivateStrategyResponse) error { return f(resp) })
			},
		},
	} {
		t.Run(tt.topic, func(t *testing.T) {
			client, capture := newV5WebsocketCaptureServer(t, V5WebsocketPrivatePath, tt.message)
			svc, err := client.V5().Private()
			require.NoError(t, err)

			var got any

			f := func(resp any) error {
				got = resp
				return nil
			}
			unsubscribe, err := tt.subscribe(svc, f)
			require.NoError(t, err)
			assert.JSONEq(t, fmt.Sprintf(`{"op": "subscribe", "args": [%q]}`, tt.topic), capture.next(t))

			_, err = tt.subscribe(svc, f)
			require.ErrorIs(t, err, ErrAlreadyRegistered, "the second subscription to the same topic")

			require.NoError(t, svc.Run())

			body, err := json.Marshal(got)
			require.NoError(t, err)
			assert.JSONEq(t, tt.message, string(body))

			require.NoError(t, unsubscribe())
			assert.JSONEq(t, fmt.Sprintf(`{"op": "unsubscribe", "args": [%q]}`, tt.topic), capture.next(t))
			require.ErrorIs(t, svc.Run(), ErrFuncNotFound, "a message after unsubscribe")
			assert.NoError(t, svc.Close())
		})
	}
}

func TestV5WebsocketPrivate_CategoryTopics(t *testing.T) {
	for _, tt := range []struct {
		name      string
		category  CategoryV5
		subscribe func(svc V5WebsocketPrivateServiceI, category CategoryV5, called *V5WebsocketPrivateTopic) (func() error, error)
	}{
		{
			name:     "order",
			category: CategoryV5Spot,
			subscribe: func(svc V5WebsocketPrivateServiceI, category CategoryV5, called *V5WebsocketPrivateTopic) (func() error, error) {
				return svc.SubscribeOrderByCategory(category, func(resp V5WebsocketPrivateOrderResponse) error {
					*called = resp.Topic
					return nil
				})
			},
		},
		{
			name:     "position",
			category: CategoryV5Inverse,
			subscribe: func(svc V5WebsocketPrivateServiceI, category CategoryV5, called *V5WebsocketPrivateTopic) (func() error, error) {
				return svc.SubscribePositionByCategory(category, func(resp V5WebsocketPrivatePositionResponse) error {
					*called = resp.Topic
					return nil
				})
			},
		},
		{
			name:     "execution",
			category: CategoryV5Option,
			subscribe: func(svc V5WebsocketPrivateServiceI, category CategoryV5, called *V5WebsocketPrivateTopic) (func() error, error) {
				return svc.SubscribeExecutionByCategory(category, func(resp V5WebsocketPrivateExecutionResponse) error {
					*called = resp.Topic
					return nil
				})
			},
		},
	} {
		categoryTopic := tt.name + "." + string(tt.category)

		// The message may have the topic of the subscription or only its general part.
		for _, topic := range []string{categoryTopic, tt.name} {
			t.Run(categoryTopic+" as "+topic, func(t *testing.T) {
				client, capture := newV5WebsocketCaptureServer(t, V5WebsocketPrivatePath,
					fmt.Sprintf(`{"topic": %q, "data": [{"category": %q}]}`, topic, tt.category))
				svc, err := client.V5().Private()
				require.NoError(t, err)

				var called V5WebsocketPrivateTopic

				_, err = tt.subscribe(svc, tt.category, &called)
				require.NoError(t, err)
				assert.JSONEq(t, fmt.Sprintf(`{"op": "subscribe", "args": [%q]}`, categoryTopic), capture.next(t))

				require.NoError(t, svc.Run())
				assert.EqualValues(t, topic, called)
			})
		}
	}

	t.Run("the general function is preferred for the general topic", func(t *testing.T) {
		client, _ := newV5WebsocketCaptureServer(t, V5WebsocketPrivatePath, `{"topic": "order", "data": [{"category": "linear"}]}`)
		svc, err := client.V5().Private()
		require.NoError(t, err)

		var general, linear int

		_, err = svc.SubscribeOrder(func(V5WebsocketPrivateOrderResponse) error { general++; return nil })
		require.NoError(t, err)
		_, err = svc.SubscribeOrderByCategory(CategoryV5Linear, func(V5WebsocketPrivateOrderResponse) error { linear++; return nil })
		require.NoError(t, err)

		require.NoError(t, svc.Run())
		assert.Equal(t, 1, general)
		assert.Equal(t, 0, linear)
	})
}

func TestV5WebsocketPrivate_Dcp(t *testing.T) {
	client, capture := newV5WebsocketCaptureServer(t, V5WebsocketPrivatePath, `{"success":true,"ret_msg":"","op":"subscribe","conn_id":"cejreassvfrsfvb9v1a0-2m"}`)
	svc, err := client.V5().Private()
	require.NoError(t, err)

	unsubscribe, err := svc.SubscribeDcp(V5WebsocketPrivateDcpProductFuture)
	require.NoError(t, err)
	assert.JSONEq(t, `{"op": "subscribe", "args": ["dcp.future"]}`, capture.next(t))
	assert.NoError(t, svc.Run())

	require.NoError(t, unsubscribe())
	assert.JSONEq(t, `{"op": "unsubscribe", "args": ["dcp.future"]}`, capture.next(t))
}

func TestV5WebsocketPrivate_Rejected(t *testing.T) {
	for _, tt := range []struct {
		name     string
		respBody string
		wantErr  string
	}{
		{
			name:     "auth",
			respBody: `{"success":false,"ret_msg":"Params Error","op":"auth","conn_id":"cejreaspqfh3sjdnldmg-p"}`,
			wantErr:  "auth failed: Params Error",
		},
		{
			name:     "subscribe",
			respBody: `{"success":false,"ret_msg":"topic order.linear conflicts with order","op":"subscribe","conn_id":"cejreaspqfh3sjdnldmg-p"}`,
			wantErr:  "subscribe failed: topic order.linear conflicts with order",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, teardown := testhelper.NewWebsocketServer(
				testhelper.WithWebsocketHandlerOption(V5WebsocketPrivatePath, []byte(tt.respBody)),
			)
			defer teardown()

			svc, err := NewTestWebsocketClient().WithBaseURL(server.URL).WithAuth("test", "test").V5().Private()
			require.NoError(t, err)
			require.NoError(t, svc.Subscribe())
			assert.EqualError(t, svc.Run(), tt.wantErr)
		})
	}
}
