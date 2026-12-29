//go:build integrationtest

package integrationtestwsv5

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest-ws/testhelper"
	resthelper "github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func newPublicService(t *testing.T, category bybit.CategoryV5) bybit.V5WebsocketPublicServiceI {
	t.Helper()

	svc, err := testhelper.NewPublicClient().V5().Public(category)
	require.NoError(t, err)

	return svc
}

// withKey binds the key of a topic to its subscribe method.
func withKey[K, T any](subscribe func(K, func(T) error) (func() error, error), key K) testhelper.SubscribeFunc[T] {
	return func(f func(T) error) (func() error, error) { return subscribe(key, f) }
}

func TestV5Public_OrderBook(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicOrderBookParamKey{Depth: 1, Symbol: bybit.SymbolV5BTCUSDT}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-orderbook.json", withKey(svc.SubscribeOrderBook, key), nil)
}

func TestV5Public_Kline(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicKlineParamKey{Interval: bybit.Interval5, Symbol: bybit.SymbolV5BTCUSDT}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-kline.json", withKey(svc.SubscribeKline, key), nil)
}

func TestV5Public_Klines(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	keys := []bybit.V5WebsocketPublicKlineParamKey{
		{Interval: bybit.Interval1, Symbol: bybit.SymbolV5BTCUSDT},
		{Interval: bybit.Interval5, Symbol: bybit.SymbolV5BTCUSDT},
	}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-kline.json", withKey(svc.SubscribeKlines, keys), nil)
}

func TestV5Public_Ticker(t *testing.T) {
	// Options expire, and Bybit accepts a subscription to a symbol that does not exist.
	options, err := resthelper.NewPublicClient().V5().Market().GetTickers(bybit.V5GetTickersParam{
		Category: bybit.CategoryV5Option,
		BaseCoin: new(bybit.CoinBTC),
	})
	require.NoError(t, err)
	require.NotEmpty(t, options.Result.Option.List)

	for _, tt := range []struct {
		category bybit.CategoryV5
		symbol   bybit.SymbolV5
	}{
		{bybit.CategoryV5Linear, bybit.SymbolV5BTCUSDT},
		{bybit.CategoryV5Inverse, "BTCUSD"},
		{bybit.CategoryV5Option, options.Result.Option.List[0].Symbol},
		{bybit.CategoryV5Spot, bybit.SymbolV5BTCUSDT},
	} {
		t.Run(string(tt.category), func(t *testing.T) {
			svc := newPublicService(t, tt.category)
			key := bybit.V5WebsocketPublicTickerParamKey{Symbol: tt.symbol}
			testhelper.TestTopic(t, svc, "./testdata/public-v5-ticker-"+string(tt.category)+".json", withKey(svc.SubscribeTicker, key), nil)
		})
	}
}

func TestV5Public_Tickers(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	keys := []bybit.V5WebsocketPublicTickerParamKey{{Symbol: bybit.SymbolV5BTCUSDT}, {Symbol: bybit.SymbolV5ETHUSDT}}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-ticker-linear.json", withKey(svc.SubscribeTickers, keys), nil)
}

func TestV5Public_Trade(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicTradeParamKey{Symbol: bybit.SymbolV5BTCUSDT}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-trade.json", withKey(svc.SubscribeTrade, key), nil)
}

func TestV5Public_AllLiquidation(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicAllLiquidationParamKey{Symbol: bybit.SymbolV5BTCUSDT}

	if !testhelper.ReceiveTopic(t, svc, "./testdata/public-v5-all-liquidation.json", withKey(svc.SubscribeAllLiquidation, key), nil) {
		t.Skip("nobody was liquidated during the test")
	}
}

func TestV5Public_FullOrderBook(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicFullOrderBookParamKey{Symbol: bybit.SymbolV5BTCUSDT}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-full-orderbook.json", withKey(svc.SubscribeFullOrderBook, key), nil)
}

func TestV5Public_AdlAlert(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Inverse)
	key := bybit.V5WebsocketPublicAdlAlertParamKey{ContractGroup: bybit.ContractGroupV5Inverse}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-adl-alert.json", withKey(svc.SubscribeAdlAlert, key), nil)
}

func TestV5Public_Insurance(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Inverse)
	key := bybit.V5WebsocketPublicInsuranceParamKey{ContractGroup: bybit.ContractGroupV5Inverse}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-insurance.json", withKey(svc.SubscribeInsurance, key), nil)
}

func TestV5Public_PriceLimit(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)
	key := bybit.V5WebsocketPublicPriceLimitParamKey{Symbol: bybit.SymbolV5BTCUSDT}
	testhelper.TestTopic(t, svc, "./testdata/public-v5-price-limit.json", withKey(svc.SubscribePriceLimit, key), nil)
}

func TestV5Public_RejectedSubscription(t *testing.T) {
	svc := newPublicService(t, bybit.CategoryV5Linear)

	_, err := svc.SubscribeTicker(
		bybit.V5WebsocketPublicTickerParamKey{Symbol: "WRONG"},
		func(bybit.V5WebsocketPublicTickerResponse) error { return nil },
	)
	require.NoError(t, err)

	require.ErrorContains(t, svc.Run(), "subscribe failed")
}
