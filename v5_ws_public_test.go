package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	v5FullOrderBookMessage = `{
		"topic": "orderbook.full.MNTUSDT",
		"ts": 1784103477732,
		"type": "delta",
		"data": {
			"s": "MNTUSDT",
			"b": [["0.4758", "2342.47"], ["0.4757", "0"]],
			"a": [],
			"u": 278547,
			"seq": 1501100579
		},
		"cts": 1784103477730
	}`
	v5InsuranceMessage = `{
		"topic": "insurance.USDT",
		"type": "delta",
		"ts": 1747722930000,
		"data": [
			{"coin": "USDT", "symbols": "GRIFFAINUSDT", "balance": "25614.92972633", "updateTime": "1747722930000"}
		]
	}`
	v5PriceLimitMessage = `{
		"topic": "priceLimit.BTCUSDT",
		"data": {"symbol": "BTCUSDT", "buyLmt": "114450.00", "sellLmt": "103550.00"},
		"ts": 1750059683782
	}`
	v5AdlAlertMessage = `{
		"topic": "adlAlert.inverse",
		"type": "snapshot",
		"ts": 1757736794000,
		"data": [
			{"c": "BTC", "s": "BTCUSD", "b": -5421.29889888, "mb": "", "i_pr": -0.3, "pr": 0, "adl_tt": "10000", "adl_sr": null}
		]
	}`
)

func TestV5WebsocketPublic_NewTopics(t *testing.T) {
	errStop := errors.New("stop")

	for _, tt := range []struct {
		topic   string
		message string
		// want is the message as it is passed to the function, if it differs from the original one
		want      string
		subscribe func(svc V5WebsocketPublicServiceI, f func(resp any) error) (func() error, error)
	}{
		{
			topic:   "orderbook.full.MNTUSDT",
			message: v5FullOrderBookMessage,
			want: `{
				"topic": "orderbook.full.MNTUSDT",
				"ts": 1784103477732,
				"type": "delta",
				"data": {
					"s": "MNTUSDT",
					"b": [{"price": "0.4758", "size": "2342.47"}, {"price": "0.4757", "size": "0"}],
					"a": [],
					"u": 278547,
					"seq": 1501100579
				},
				"cts": 1784103477730
			}`,
			subscribe: func(svc V5WebsocketPublicServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeFullOrderBook(
					V5WebsocketPublicFullOrderBookParamKey{Symbol: "MNTUSDT"},
					func(resp V5WebsocketPublicFullOrderBookResponse) error { return f(resp) },
				)
			},
		},
		{
			topic:   "adlAlert.inverse",
			message: v5AdlAlertMessage,
			want: `{
				"topic": "adlAlert.inverse",
				"type": "snapshot",
				"ts": 1757736794000,
				"data": [
					{"c": "BTC", "s": "BTCUSD", "b": "-5421.29889888", "mb": "", "i_pr": "-0.3", "pr": "0", "adl_tt": "10000", "adl_sr": ""}
				]
			}`,
			subscribe: func(svc V5WebsocketPublicServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeAdlAlert(
					V5WebsocketPublicAdlAlertParamKey{ContractGroup: ContractGroupV5Inverse},
					func(resp V5WebsocketPublicAdlAlertResponse) error { return f(resp) },
				)
			},
		},
		{
			topic:   "insurance.USDT",
			message: v5InsuranceMessage,
			subscribe: func(svc V5WebsocketPublicServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribeInsurance(
					V5WebsocketPublicInsuranceParamKey{ContractGroup: ContractGroupV5USDT},
					func(resp V5WebsocketPublicInsuranceResponse) error { return f(resp) },
				)
			},
		},
		{
			topic:   "priceLimit.BTCUSDT",
			message: v5PriceLimitMessage,
			subscribe: func(svc V5WebsocketPublicServiceI, f func(resp any) error) (func() error, error) {
				return svc.SubscribePriceLimit(
					V5WebsocketPublicPriceLimitParamKey{Symbol: SymbolV5BTCUSDT},
					func(resp V5WebsocketPublicPriceLimitResponse) error { return f(resp) },
				)
			},
		},
	} {
		t.Run(tt.topic, func(t *testing.T) {
			client, capture := newV5WebsocketCaptureServer(t, V5WebsocketPublicPathFor(CategoryV5Linear), tt.message)
			svc, err := client.V5().Public(CategoryV5Linear)
			require.NoError(t, err)

			var got any

			f := func(resp any) error {
				got = resp
				return errStop
			}
			unsubscribe, err := tt.subscribe(svc, f)
			require.NoError(t, err)
			assert.JSONEq(t, fmt.Sprintf(`{"op": "subscribe", "args": [%q]}`, tt.topic), capture.next(t))

			_, err = tt.subscribe(svc, f)
			require.ErrorIs(t, err, ErrAlreadyRegistered, "the second subscription to the same topic")

			require.ErrorIs(t, svc.Run(), errStop, "the error of the function is returned")

			want := tt.want
			if want == "" {
				want = tt.message
			}

			body, err := json.Marshal(got)
			require.NoError(t, err)
			assert.JSONEq(t, want, string(body))

			require.NoError(t, unsubscribe())
			assert.JSONEq(t, fmt.Sprintf(`{"op": "unsubscribe", "args": [%q]}`, tt.topic), capture.next(t))
			require.ErrorIs(t, svc.Run(), ErrFuncNotFound, "a message after unsubscribe")
			assert.NoError(t, svc.Close())
		})
	}
}

func TestV5WebsocketPublic_JudgeTopic(t *testing.T) {
	svc := &V5WebsocketPublicService{}

	for topic, want := range map[string]V5WebsocketPublicTopic{
		"orderbook.50.BTCUSDT":      V5WebsocketPublicTopicOrderBook,
		"orderbook.full.BTCUSDT":    V5WebsocketPublicTopicFullOrderBook,
		"kline.5.BTCUSDT":           V5WebsocketPublicTopicKline,
		"tickers.BTCUSDT":           V5WebsocketPublicTopicTicker,
		"publicTrade.BTCUSDT":       V5WebsocketPublicTopicTrade,
		"liquidation.BTCUSDT":       V5WebsocketPublicTopicLiquidation,
		"allLiquidation.BTCUSDT":    V5WebsocketPublicTopicAllLiquidation,
		"adlAlert.USDT":             V5WebsocketPublicTopicAdlAlert,
		"insurance.USDC":            V5WebsocketPublicTopicInsurance,
		"priceLimit.BTCUSDT":        V5WebsocketPublicTopicPriceLimit,
		"unknown.orderbook.BTCUSDT": "",
		"orderbooks.BTCUSDT":        "",
	} {
		t.Run(topic, func(t *testing.T) {
			got, err := svc.judgeTopic([]byte(fmt.Sprintf(`{"topic": %q}`, topic)))
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestV5WebsocketPublic_CommandResponse(t *testing.T) {
	for _, tt := range []struct {
		name     string
		category CategoryV5
		respBody string
		wantErr  string
	}{
		{
			name:     "accepted",
			category: CategoryV5Linear,
			respBody: `{"success":true,"ret_msg":"","conn_id":"3cd84cb1-4d06-4a05-930a-2efe5fc70f0f","req_id":"","op":"subscribe"}`,
		},
		{
			name:     "accepted for option",
			category: CategoryV5Option,
			respBody: `{"success":true,"conn_id":"aa01fbfffe80af37","data":{"failTopics":[],"successTopics":["tickers.BTC-6JAN23-18000-C"]},"type":"COMMAND_RESP"}`,
		},
		{
			name:     "pong of option",
			category: CategoryV5Option,
			respBody: `{"args":["1672916271846"],"op":"pong"}`,
		},
		{
			name:     "rejected",
			category: CategoryV5Linear,
			respBody: `{"success":false,"ret_msg":"error:handler not found,topic:tickers.WRONG","conn_id":"3cd84cb1","req_id":"","op":"subscribe"}`,
			wantErr:  "subscribe failed: error:handler not found,topic:tickers.WRONG",
		},
		{
			name:     "rejected for option",
			category: CategoryV5Option,
			respBody: `{"success":true,"conn_id":"aa01fbfffe80af37","data":{"failTopics":["tickers.WRONG"],"successTopics":[]},"type":"COMMAND_RESP"}`,
			wantErr:  "request failed: tickers.WRONG",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, teardown := testhelper.NewWebsocketServer(
				testhelper.WithWebsocketHandlerOption(V5WebsocketPublicPathFor(tt.category), []byte(tt.respBody)),
			)
			defer teardown()

			svc, err := NewTestWebsocketClient().WithBaseURL(server.URL).V5().Public(tt.category)
			require.NoError(t, err)
			_, err = svc.SubscribeTicker(
				V5WebsocketPublicTickerParamKey{Symbol: "WRONG"},
				func(V5WebsocketPublicTickerResponse) error { return nil },
			)
			require.NoError(t, err)

			err = svc.Run()
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}
