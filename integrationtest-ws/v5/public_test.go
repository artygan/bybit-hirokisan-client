//go:build integrationtestwsv5

package integrationtestwsv5

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest-ws/testhelper"
	"github.com/stretchr/testify/require"
)

func TestV5Public_OrderBook(t *testing.T) {
	wsClient := bybit.NewTestWebsocketClient().WithAuthFromEnv()
	svc, err := wsClient.V5().Public(bybit.CategoryV5Linear)
	require.NoError(t, err)

	_, err = svc.SubscribeOrderBook(
		bybit.V5WebsocketPublicOrderBookParamKey{
			Depth:  1,
			Symbol: bybit.SymbolV5BTCUSDT,
		},
		func(response bybit.V5WebsocketPublicOrderBookResponse) error {
			goldenFilename := "./testdata/public-v5-orderbook.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	require.NoError(t, svc.Run())
}

func TestV5Public_Kline(t *testing.T) {
	wsClient := bybit.NewTestWebsocketClient().WithAuthFromEnv()
	svc, err := wsClient.V5().Public(bybit.CategoryV5Linear)
	require.NoError(t, err)

	_, err = svc.SubscribeKline(
		bybit.V5WebsocketPublicKlineParamKey{
			Interval: bybit.Interval5,
			Symbol:   bybit.SymbolV5BTCUSDT,
		},
		func(response bybit.V5WebsocketPublicKlineResponse) error {
			goldenFilename := "./testdata/public-v5-kline.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	require.NoError(t, svc.Run())
}

func TestV5Public_Ticker(t *testing.T) {
	wsClient := bybit.NewTestWebsocketClient().WithAuthFromEnv()
	{
		svc, err := wsClient.V5().Public(bybit.CategoryV5Linear)
		require.NoError(t, err)

		_, err = svc.SubscribeTicker(
			bybit.V5WebsocketPublicTickerParamKey{
				Symbol: bybit.SymbolV5BTCUSDT,
			},
			func(response bybit.V5WebsocketPublicTickerResponse) error {
				goldenFilename := "./testdata/public-v5-ticker-inverse.json"
				testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
				testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

				return nil
			},
		)
		require.NoError(t, err)
		require.NoError(t, svc.Run())
	}
	{
		svc, err := wsClient.V5().Public(bybit.CategoryV5Option)
		require.NoError(t, err)

		_, err = svc.SubscribeTicker(
			bybit.V5WebsocketPublicTickerParamKey{
				Symbol: bybit.SymbolV5BTCUSDT,
			},
			func(response bybit.V5WebsocketPublicTickerResponse) error {
				goldenFilename := "./testdata/public-v5-ticker-option.json"
				testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
				testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

				return nil
			},
		)
		require.NoError(t, err)
		require.NoError(t, svc.Run())
	}
	{
		svc, err := wsClient.V5().Public(bybit.CategoryV5Spot)
		require.NoError(t, err)

		_, err = svc.SubscribeTicker(
			bybit.V5WebsocketPublicTickerParamKey{
				Symbol: bybit.SymbolV5BTCUSDT,
			},
			func(response bybit.V5WebsocketPublicTickerResponse) error {
				goldenFilename := "./testdata/public-v5-ticker-spot.json"
				testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
				testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

				return nil
			},
		)
		require.NoError(t, err)
		require.NoError(t, svc.Run())
	}
}

// runUntil reads messages until the function of the subscription is called: the answer to the subscription may come
// before the first message of the topic or after it.
func runUntil(t *testing.T, svc bybit.V5WebsocketPublicServiceI, called *bool) {
	t.Helper()

	for i := 0; i < 10 && !*called; i++ {
		require.NoError(t, svc.Run())
	}

	require.True(t, *called, "no message of the topic")
}

func TestV5Public_FullOrderBook(t *testing.T) {
	svc, err := bybit.NewTestWebsocketClient().V5().Public(bybit.CategoryV5Linear)
	require.NoError(t, err)

	var called bool

	_, err = svc.SubscribeFullOrderBook(
		bybit.V5WebsocketPublicFullOrderBookParamKey{Symbol: bybit.SymbolV5BTCUSDT},
		func(response bybit.V5WebsocketPublicFullOrderBookResponse) error {
			called = true
			goldenFilename := "./testdata/public-v5-full-orderbook.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	runUntil(t, svc, &called)
}

func TestV5Public_AdlAlert(t *testing.T) {
	svc, err := bybit.NewTestWebsocketClient().V5().Public(bybit.CategoryV5Inverse)
	require.NoError(t, err)

	var called bool

	_, err = svc.SubscribeAdlAlert(
		bybit.V5WebsocketPublicAdlAlertParamKey{ContractGroup: bybit.ContractGroupV5Inverse},
		func(response bybit.V5WebsocketPublicAdlAlertResponse) error {
			called = true
			goldenFilename := "./testdata/public-v5-adl-alert.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	runUntil(t, svc, &called)
}

func TestV5Public_Insurance(t *testing.T) {
	svc, err := bybit.NewTestWebsocketClient().V5().Public(bybit.CategoryV5Inverse)
	require.NoError(t, err)

	var called bool

	_, err = svc.SubscribeInsurance(
		bybit.V5WebsocketPublicInsuranceParamKey{ContractGroup: bybit.ContractGroupV5Inverse},
		func(response bybit.V5WebsocketPublicInsuranceResponse) error {
			called = true
			goldenFilename := "./testdata/public-v5-insurance.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	runUntil(t, svc, &called)
}

func TestV5Public_PriceLimit(t *testing.T) {
	svc, err := bybit.NewTestWebsocketClient().V5().Public(bybit.CategoryV5Linear)
	require.NoError(t, err)

	var called bool

	_, err = svc.SubscribePriceLimit(
		bybit.V5WebsocketPublicPriceLimitParamKey{Symbol: bybit.SymbolV5BTCUSDT},
		func(response bybit.V5WebsocketPublicPriceLimitResponse) error {
			called = true
			goldenFilename := "./testdata/public-v5-price-limit.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(response))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(response))

			return nil
		},
	)
	require.NoError(t, err)

	runUntil(t, svc, &called)
}

func TestV5Public_RejectedSubscription(t *testing.T) {
	svc, err := bybit.NewTestWebsocketClient().V5().Public(bybit.CategoryV5Linear)
	require.NoError(t, err)

	_, err = svc.SubscribeTicker(
		bybit.V5WebsocketPublicTickerParamKey{Symbol: "WRONG"},
		func(bybit.V5WebsocketPublicTickerResponse) error { return nil },
	)
	require.NoError(t, err)

	require.ErrorContains(t, svc.Run(), "subscribe failed")
}
