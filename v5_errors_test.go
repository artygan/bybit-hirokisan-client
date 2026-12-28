package bybit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5_NilResponseWithError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"retCode":10001,"retMsg":"params error","result":{},"retExtInfo":{},"time":1672211918471}`))
	}))
	defer server.Close()

	const transferID = "42c0cfb0-6bca-c242-bc76-4e6df6cbab16"

	svc := NewTestClient().WithBaseURL(server.URL).WithAuth("test", "test").V5()

	for name, call := range map[string]func() (any, error){
		"CreateInternalTransfer": func() (any, error) {
			return svc.Asset().CreateInternalTransfer(V5CreateInternalTransferParam{
				TransferID: transferID, Coin: CoinBTC, Amount: "1", FromAccountType: AccountTypeV5UNIFIED, ToAccountType: AccountTypeV5FUND,
			})
		},
		"CreateUniversalTransfer": func() (any, error) {
			return svc.Asset().CreateUniversalTransfer(V5CreateUniversalTransferParam{
				TransferID: transferID, Coin: CoinBTC, Amount: "1", FromAccountType: AccountTypeV5UNIFIED, ToAccountType: AccountTypeV5FUND,
			})
		},
		"Withdraw": func() (any, error) {
			return svc.Asset().Withdraw(V5WithdrawParam{AccountType: WithdrawAccountTypeV5FUND})
		},
		"CreateOrder": func() (any, error) {
			return svc.Order().CreateOrder(V5CreateOrderParam{})
		},
		"AmendOrder": func() (any, error) {
			return svc.Order().AmendOrder(V5AmendOrderParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, OrderID: new("1")})
		},
		"CancelOrder": func() (any, error) {
			return svc.Order().CancelOrder(V5CancelOrderParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, OrderID: new("1")})
		},
		"CancelAllOrders": func() (any, error) {
			return svc.Order().CancelAllOrders(V5CancelAllOrdersParam{Category: CategoryV5Linear, Symbol: new(SymbolV5BTCUSDT)})
		},
		"SetLeverage": func() (any, error) {
			return svc.Position().SetLeverage(V5SetLeverageParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, BuyLeverage: "1", SellLeverage: "1"})
		},
		"SetTradingStop": func() (any, error) {
			return svc.Position().SetTradingStop(V5SetTradingStopParam{
				Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, TpslMode: TpSlModeFull, TakeProfit: new("1"),
			})
		},
		"SetTpSlMode": func() (any, error) {
			return svc.Position().SetTpSlMode(V5SetTpSlModeParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT})
		},
		"SwitchPositionMode": func() (any, error) {
			return svc.Position().SwitchPositionMode(V5SwitchPositionModeParam{Category: CategoryV5Linear, Symbol: new(SymbolV5BTCUSDT)})
		},
		"SwitchPositionMarginMode": func() (any, error) {
			return svc.Position().SwitchPositionMarginMode(V5SwitchPositionMarginModeParam{
				Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, BuyLeverage: "1", SellLeverage: "1",
			})
		},
		"SetRiskLimit": func() (any, error) {
			return svc.Position().SetRiskLimit(V5SetRiskLimitParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT})
		},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := call()

			var errResp *ErrorResponse
			require.ErrorAs(t, err, &errResp)
			assert.Equal(t, 10001, errResp.RetCode)
			assert.Nil(t, resp)
		})
	}
}

// The older topics have their own functions to add and find a callback.
func TestV5Websocket_RegistrationErrors(t *testing.T) {
	public := &V5WebsocketPublicService{
		paramOrderBookMap:      map[V5WebsocketPublicOrderBookParamKey]func(V5WebsocketPublicOrderBookResponse) error{},
		paramKlineMap:          map[V5WebsocketPublicKlineParamKey]func(V5WebsocketPublicKlineResponse) error{},
		paramTickerMap:         map[V5WebsocketPublicTickerParamKey]func(V5WebsocketPublicTickerResponse) error{},
		paramTradeMap:          map[V5WebsocketPublicTradeParamKey]func(V5WebsocketPublicTradeResponse) error{},
		paramLiquidationMap:    map[V5WebsocketPublicLiquidationParamKey]func(V5WebsocketPublicLiquidationResponse) error{},
		paramAllLiquidationMap: map[V5WebsocketPublicAllLiquidationParamKey]func(V5WebsocketPublicAllLiquidationResponse) error{},
	}
	private := &V5WebsocketPrivateService{
		paramWalletMap: map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateWalletResponse) error{},
	}

	t.Run("order book", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamOrderBookFunc, public.retrieveOrderBookFunc)
	})
	t.Run("kline", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamKlineFunc, public.retrieveKlineFunc)
	})
	t.Run("ticker", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamTickerFunc, public.retrieveTickerFunc)
	})
	t.Run("trade", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamTradeFunc, public.retrieveTradeFunc)
	})
	t.Run("liquidation", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamLiquidationFunc, public.retrieveLiquidationFunc)
	})
	t.Run("all liquidation", func(t *testing.T) {
		testRegistrationErrors(t, public.addParamAllLiquidationFunc, public.retrieveAllLiquidationFunc)
	})
	t.Run("wallet", func(t *testing.T) {
		testRegistrationErrors(t, private.addParamWalletFunc, private.retrieveWalletFunc)
	})
}

func testRegistrationErrors[K comparable, R any](
	t *testing.T,
	add func(K, func(R) error) error,
	retrieve func(K) (func(R) error, error),
) {
	t.Helper()

	var key K

	_, err := retrieve(key)
	require.ErrorIs(t, err, ErrFuncNotFound)

	require.NoError(t, add(key, func(R) error { return nil }))
	require.ErrorIs(t, add(key, func(R) error { return nil }), ErrAlreadyRegistered)
}

func TestWebSocketClient_AuthRequired(t *testing.T) {
	_, err := NewWebsocketClient().buildAuthParam()
	require.ErrorIs(t, err, ErrAuthRequired)
}
