package bybit

import (
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestV5_OptionalParams checks the names under which optional parameters are sent.
func TestV5_OptionalParams(t *testing.T) {
	symbolType, status := SymbolTypeV5Innovation, InstrumentStatusPreLaunch
	coin := CoinUSDT
	bboSide, tpslMode := BboSideTypeV5Queue, TpSlModePartial

	for _, tt := range []struct {
		name      string
		path      string
		respBody  string
		wantQuery map[string]string
		wantBody  string
		call      func(V5ServiceI) error
	}{
		{
			name:      "instruments info",
			path:      "/v5/market/instruments-info",
			respBody:  `{"result":{"category":"linear"}}`,
			wantQuery: map[string]string{"category": "linear", "symbolType": "innovation", "status": "PreLaunch"},
			call: func(s V5ServiceI) error {
				_, err := s.Market().GetInstrumentsInfo(V5GetInstrumentsInfoParam{Category: CategoryV5Linear, SymbolType: &symbolType, Status: &status})
				return err
			},
		},
		{
			name:      "historical volatility",
			path:      "/v5/market/historical-volatility",
			respBody:  `{"result":[]}`,
			wantQuery: map[string]string{"category": "option", "quoteCoin": "USDT"},
			call: func(s V5ServiceI) error {
				_, err := s.Market().GetHistoricalVolatility(V5GetHistoricalVolatilityParam{Category: CategoryV5Option, QuoteCoin: &coin})
				return err
			},
		},
		{
			name:      "recent trades of options without symbol",
			path:      "/v5/market/recent-trade",
			wantQuery: map[string]string{"category": "option"},
			call: func(s V5ServiceI) error {
				_, err := s.Market().GetPublicTradingHistory(V5GetPublicTradingHistoryParam{Category: CategoryV5Option})
				return err
			},
		},
		{
			name:      "insurance without coin",
			path:      "/v5/market/insurance",
			wantQuery: map[string]string{},
			call: func(s V5ServiceI) error {
				_, err := s.Market().GetInsurance(V5GetInsuranceParam{})
				return err
			},
		},
		{
			name:     "create order",
			path:     "/v5/order/create",
			wantBody: `{"category":"linear","symbol":"BTCUSDT","side":"Buy","orderType":"Limit","qty":"1","bboSideType":"Queue","bboLevel":"1","rpiTakerAccess":true}`,
			call: func(s V5ServiceI) error {
				_, err := s.Order().CreateOrder(V5CreateOrderParam{
					Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, Side: SideBuy, OrderType: OrderTypeLimit, Qty: "1",
					BboSideType: &bboSide, BboLevel: testhelper.Ptr("1"), RpiTakerAccess: testhelper.Ptr(true),
				})
				return err
			},
		},
		{
			name:     "amend order",
			path:     "/v5/order/amend",
			wantBody: `{"category":"linear","symbol":"BTCUSDT","orderId":"1","tpslMode":"Partial","tpLimitPrice":"2","slLimitPrice":"3"}`,
			call: func(s V5ServiceI) error {
				_, err := s.Order().AmendOrder(V5AmendOrderParam{
					Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, OrderID: testhelper.Ptr("1"),
					TpSlMode: &tpslMode, TpLimitPrice: testhelper.Ptr("2"), SlLimitPrice: testhelper.Ptr("3"),
				})
				return err
			},
		},
		{
			name:      "order history",
			path:      "/v5/order/history",
			wantQuery: map[string]string{"category": "linear", "settleCoin": "USDT"},
			call: func(s V5ServiceI) error {
				_, err := s.Order().GetHistoryOrders(V5GetHistoryOrdersParam{Category: CategoryV5Linear, SettleCoin: &coin})
				return err
			},
		},
		{
			name:      "executions",
			path:      "/v5/execution/list",
			wantQuery: map[string]string{"category": "linear", "settleCoin": "USDT"},
			call: func(s V5ServiceI) error {
				_, err := s.Execution().GetExecutionList(V5GetExecutionParam{Category: CategoryV5Linear, SettleCoin: &coin})
				return err
			},
		},
		{
			name:      "closed pnl of options",
			path:      "/v5/position/closed-pnl",
			wantQuery: map[string]string{"category": "option"},
			call: func(s V5ServiceI) error {
				_, err := s.Position().GetClosedPnL(V5GetClosedPnLParam{Category: CategoryV5Option})
				return err
			},
		},
		{
			name:      "transaction log",
			path:      "/v5/account/transaction-log",
			wantQuery: map[string]string{"transSubType": "movePosition"},
			call: func(s V5ServiceI) error {
				_, err := s.Account().GetTransactionLog(V5GetTransactionLogParam{TransSubType: testhelper.Ptr("movePosition")})
				return err
			},
		},
		{
			name:      "deposit records",
			path:      "/v5/asset/deposit/query-record",
			wantQuery: map[string]string{"id": "1", "txID": "2"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetDepositRecords(V5GetDepositRecordsParam{ID: testhelper.Ptr("1"), TxID: testhelper.Ptr("2")})
				return err
			},
		},
		{
			name:      "sub deposit records",
			path:      "/v5/asset/deposit/query-sub-member-record",
			wantQuery: map[string]string{"subMemberId": "3", "id": "1", "txID": "2"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetSubDepositRecords(V5GetSubDepositRecordsParam{SubMemberID: "3", ID: testhelper.Ptr("1"), TxID: testhelper.Ptr("2")})
				return err
			},
		},
		{
			name:      "internal deposit records",
			path:      "/v5/asset/deposit/query-internal-record",
			wantQuery: map[string]string{"txID": "2"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetInternalDepositRecords(V5GetInternalDepositRecordsParam{TxID: testhelper.Ptr("2")})
				return err
			},
		},
		{
			name:      "universal transfer records",
			path:      "/v5/asset/transfer/query-universal-transfer-list",
			wantQuery: map[string]string{"fromMemberId": "1", "toMemberId": "2"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetUniversalTransferRecords(V5GetUniversalTransferRecordsParam{FromMemberID: testhelper.Ptr("1"), ToMemberID: testhelper.Ptr("2")})
				return err
			},
		},
		{
			name:      "withdrawal records",
			path:      "/v5/asset/withdraw/query-record",
			wantQuery: map[string]string{"withdrawID": "1", "txID": "2"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetWithdrawalRecords(V5GetWithdrawalRecordsParam{WithdrawID: testhelper.Ptr("1"), TxID: testhelper.Ptr("2")})
				return err
			},
		},
		{
			name:      "all coins balance",
			path:      "/v5/asset/transfer/query-account-coins-balance",
			wantQuery: map[string]string{"accountType": "FUND", "withBonus": "1"},
			call: func(s V5ServiceI) error {
				_, err := s.Asset().GetAllCoinsBalance(V5GetAllCoinsBalanceParam{AccountType: AccountTypeV5FUND, WithBonus: 1})
				return err
			},
		},
		{
			name:     "create sub uid",
			path:     "/v5/user/create-sub-member",
			wantBody: `{"username":"xxxxx","memberType":1,"isUta":true}`,
			call: func(s V5ServiceI) error {
				_, err := s.User().CreateSubUID(V5CreateSubUIDParam{Username: "xxxxx", MemberType: 1, IsUta: testhelper.Ptr(true)})
				return err
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.respBody == "" {
				tt.respBody = `{"result":{}}`
			}
			url, got := newV5CaptureServer(t, tt.path, tt.respBody)

			require.NoError(t, tt.call(NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5()))
			if tt.wantBody != "" {
				assert.Equal(t, http.MethodPost, got.Method)
				assert.JSONEq(t, tt.wantBody, got.Body)
				return
			}
			assert.Equal(t, http.MethodGet, got.Method)
			assert.Equal(t, tt.wantQuery, got.Query)
		})
	}
}

func TestV5Market_GetPublicTradingHistory_SymbolRequired(t *testing.T) {
	_, err := NewTestClient().V5().Market().GetPublicTradingHistory(V5GetPublicTradingHistoryParam{Category: CategoryV5Linear})
	assert.ErrorContains(t, err, "symbol is required")
}
