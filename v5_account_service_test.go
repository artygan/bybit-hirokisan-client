package bybit

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5Account_GetWalletBalance(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/account/wallet-balance"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"totalEquity":                "18070.32797922",
						"accountIMRate":              "0.0101",
						"totalMarginBalance":         "18070.32797922",
						"totalInitialMargin":         "182.60183684",
						"accountType":                "UNIFIED",
						"totalAvailableBalance":      "17887.72614237",
						"accountMMRate":              "0",
						"totalPerpUPL":               "-0.11001349",
						"totalWalletBalance":         "18070.43799271",
						"accountLTV":                 "0",
						"totalMaintenanceMargin":     "0.38106773",
						"accountIMRateByMp":          "0",
						"accountMMRateByMp":          "0",
						"totalInitialMarginByMp":     "0",
						"totalMaintenanceMarginByMp": "0",
						"coin": []map[string]interface{}{
							{
								"availableToBorrow":   "2.5",
								"bonus":               "0",
								"accruedInterest":     "0",
								"availableToWithdraw": "0.805994",
								"totalOrderIM":        "0",
								"equity":              "0.805994",
								"totalPositionMM":     "0",
								"usdValue":            "12920.95352538",
								"unrealisedPnl":       "0",
								"collateralSwitch":    true,
								"spotHedgingQty":      "0",
								"borrowAmount":        "0",
								"totalPositionIM":     "0",
								"walletBalance":       "0.805994",
								"free":                "",
								"locked":              "",
								"cumRealisedPnl":      "0",
								"marginCollateral":    true,
								"colRes":              "",
								"spotBorrow":          "0",
								"coin":                "BTC",
							},
						},
					},
				},
			},
		}

		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().GetWalletBalance(AccountTypeV5UNIFIED, nil)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5Account_SetCollateralCoin(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5SetCollateralCoinParam{
			Coin:             CoinBTC,
			CollateralSwitch: CollateralSwitchV5On,
		}

		path := "/v5/account/set-collateral-switch"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{},
		}

		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().SetCollateralCoin(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5Account_BatchSetCollateralCoin(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5BatchSetCollateralCoinParam{
			Request: []V5BatchSetCollateralCoinListItem{
				{Coin: CoinMATIC, CollateralSwitch: CollateralSwitchV5Off},
				{Coin: CoinBTC, CollateralSwitch: CollateralSwitchV5Off},
				{Coin: CoinETH, CollateralSwitch: CollateralSwitchV5Off},
				{Coin: CoinSOL, CollateralSwitch: CollateralSwitchV5Off},
			},
		}

		path := "/v5/account/set-collateral-switch-batch"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"coin":             "MATIC",
						"collateralSwitch": "OFF",
					},
					{
						"coin":             "BTC",
						"collateralSwitch": "OFF",
					},
					{
						"coin":             "ETH",
						"collateralSwitch": "OFF",
					},
					{
						"coin":             "SOL",
						"collateralSwitch": "OFF",
					},
				},
			},
		}

		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().BatchSetCollateralCoin(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5Account_GetCollateralInfo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		currency := "BTC"
		param := V5GetCollateralInfoParam{Currency: &currency}

		path := "/v5/account/collateral-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"availableToBorrow":   "3",
						"freeBorrowingAmount": "",
						"freeBorrowAmount":    "0",
						"maxBorrowingAmount":  "3",
						"hourlyBorrowRate":    "0.00000147",
						"borrowUsageRate":     "0",
						"collateralSwitch":    true,
						"borrowAmount":        "0",
						"otherBorrowAmount":   "0",
						"borrowable":          true,
						"currency":            "BTC",
						"marginCollateral":    true,
						"freeBorrowingLimit":  "0",
						"collateralRatio":     "0.95",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().GetCollateralInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5Account_GetAccountInfo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/account/info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"marginMode":          "REGULAR_MARGIN",
				"isMasterTrader":      false,
				"spotHedgingStatus":   "OFF",
				"dcpStatus":           "OFF",
				"timeWindow":          10,
				"smpGroup":            0,
				"updatedTime":         "1672106576000",
				"unifiedMarginStatus": 3,
			},
		}

		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().GetAccountInfo()
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5Account_GetTransactionLog(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetTransactionLogParam{}

		path := "/v5/account/transaction-log"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"nextPageCursor": "133%3A1%2C133%3A1",
				"list": []map[string]interface{}{
					{
						"symbol":          "BTCUSDT",
						"id":              "592324_XRPUSDT_161440249321",
						"transSubType":    "",
						"extraFees":       "",
						"displayType":     "",
						"category":        "linear",
						"side":            "Sell",
						"transactionTime": "1680525485078",
						"type":            "TRADE",
						"qty":             "0.01",
						"size":            "0",
						"currency":        "USDT",
						"tradePrice":      "28149.9",
						"funding":         "",
						"fee":             "0.16889940",
						"cashFlow":        "0.052",
						"change":          "-0.1168994",
						"cashBalance":     "1149.11399896",
						"feeRate":         "0.0006",
						"bonusChange":     "0",
						"tradeId":         "259f8703-26ff-5e31-b9c6-edf3f2869f9a",
						"orderId":         "bb9020dc-92e2-4216-becf-cf4be4dcc81a",
						"orderLinkId":     "",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Account().GetTransactionLog(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetTransactionLogParam{}

		path := "/v5/account/transaction-log"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"nextPageCursor": "133%3A1%2C133%3A1",
				"list": []map[string]interface{}{
					{
						"symbol":          "BTCUSDT",
						"category":        "linear",
						"side":            "Sell",
						"transactionTime": "1680525485078",
						"type":            "TRADE",
						"qty":             "0.01",
						"size":            "0",
						"currency":        "USDT",
						"tradePrice":      "28149.9",
						"funding":         "",
						"fee":             "0.16889940",
						"cashFlow":        "0.052",
						"change":          "-0.1168994",
						"cashBalance":     "1149.11399896",
						"feeRate":         "0.0006",
						"bonusChange":     "0",
						"tradeId":         "259f8703-26ff-5e31-b9c6-edf3f2869f9a",
						"orderId":         "bb9020dc-92e2-4216-becf-cf4be4dcc81a",
						"orderLinkId":     "",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Account().GetTransactionLog(param)
		assert.Error(t, err)
	})
}

func TestV5Account_GetFeeRate(t *testing.T) {
	symbol := SymbolV5BTCUSDT
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/fee-rate",
		wantQuery: map[string]string{"category": "linear", "symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"symbol": "BTCUSDT",
						"baseCoin": "",
						"takerFeeRate": "0.0006",
						"makerFeeRate": "0.0001",
						"rpiMakerFeeRate": "0.00005"
					}
				]
			},
			"retExtInfo": {},
			"time": 1676360412576
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetFeeRate(V5GetFeeRateParam{Category: CategoryV5Linear, Symbol: &symbol})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetMarginMode(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/set-margin-mode",
		wantBody: `{"setMarginMode": "PORTFOLIO_MARGIN"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "request accepted",
			"result": {
				"reasons": []
			}
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().SetMarginMode(V5SetMarginModeParam{
				MarginMode: MarginModePortfolio,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetSpotHedging(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/set-hedging-mode",
		wantBody: `{"setHedgingMode": "OFF"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "SUCCESS",
			"result": {}
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().SetSpotHedging(V5SetSpotHedgingParam{
				HedgingMode: "OFF",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetDeltaNeutralMode(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/set-delta-mode",
		wantBody: `{"deltaEnable": "1"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {},
			"retExtInfo": {},
			"time": 1773113846355
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().SetDeltaNeutralMode(V5SetDeltaNeutralModeParam{
				DeltaEnable: "1",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetPriceLimitBehaviour(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/set-limit-px-action",
		wantBody: `{"category": "spot", "modifyEnable": true}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {},
			"retExtInfo": {},
			"time": 1753255927952
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().SetPriceLimitBehaviour(V5SetPriceLimitBehaviourParam{
				Category:     CategoryV5Spot,
				ModifyEnable: true,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetTradeBehaviour(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/account/user-setting-config",
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"lpaSpot": false,
				"lpaPerp": false,
				"smsef": false,
				"fmsef": false,
				"smpType": 0,
				"deltaEnable": true
			},
			"retExtInfo": {},
			"time": 1773234932707
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetTradeBehaviour()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_UpgradeToUnifiedAccountPro(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/upgrade-to-uta",
		wantBody: `{}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"unifiedUpdateStatus": "FAIL",
				"unifiedUpdateMsg": {
					"msg": [
						"Update account failed. You have outstanding liabilities in your Spot account.",
						"Update account failed. Please close the usdc perpetual positions in USDC Account.",
						"unable to upgrade, please cancel the usdt perpetual open orders in USDT account."
					]
				}
			},
			"retExtInfo": {},
			"time": 1672125124195
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().UpgradeToUnifiedAccountPro()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_Borrow(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/borrow",
		wantBody: `{"coin": "BTC", "amount": "0.01"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"coin": "BTC",
				"amount": "0.01"
			},
			"retExtInfo": {},
			"time": 1756197991955
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().Borrow(V5BorrowParam{
				Coin:   CoinBTC,
				Amount: "0.01",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetBorrowHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/borrow-history",
		wantQuery: map[string]string{"currency": "BTC", "limit": "1"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "2671153%3A1%2C2671153%3A1",
				"list": [
					{
						"borrowAmount": "1.06333265702840778",
						"costExemption": "0",
						"freeBorrowedAmount": "0",
						"createdTime": 1697439900204,
						"InterestBearingBorrowSize": "1.06333265702840778",
						"currency": "BTC",
						"unrealisedLoss": "0",
						"hourlyBorrowRate": "0.000001216904",
						"borrowCost": "0.00000129"
					}
				]
			},
			"retExtInfo": {},
			"time": 1697442206478
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetBorrowHistory(V5GetBorrowHistoryParam{
				Currency: testhelper.Ptr(CoinBTC),
				Limit:    testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_Repay(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/repay",
		wantBody: `{"coin": "BTC", "amount": "0.01"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"resultStatus": "P"
			},
			"retExtInfo": {},
			"time": 1756295680801
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().Repay(V5RepayParam{
				Coin:   testhelper.Ptr(CoinBTC),
				Amount: testhelper.Ptr("0.01"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_QuickRepayment(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/quick-repayment",
		wantBody: `{"coin": "USDT"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "SUCCESS",
			"result": {
				"list": [
					{
						"coin": "BTC",
						"repaymentQty": "0.10549670"
					},
					{
						"coin": "ETH",
						"repaymentQty": "2.27768114"
					}
				]
			},
			"retExtInfo": {},
			"time": 1701848610941
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().QuickRepayment(V5QuickRepaymentParam{
				Coin: testhelper.Ptr(CoinUSDT),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_RepayWithoutConversion(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/no-convert-repay",
		wantBody: `{"coin": "BTC", "amount": "0.01"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"resultStatus": "P"
			},
			"retExtInfo": {},
			"time": 1756295680801
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().RepayWithoutConversion(V5RepayWithoutConversionParam{
				Coin:   CoinBTC,
				Amount: testhelper.Ptr("0.01"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetMMP(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/mmp-modify",
		wantBody: `{"baseCoin": "ETH", "window": "5000", "frozenPeriod": "100000", "qtyLimit": "50", "deltaLimit": "20"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {}
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().SetMMP(V5SetMMPParam{
				BaseCoin:     CoinETH,
				Window:       "5000",
				FrozenPeriod: "100000",
				QtyLimit:     "50",
				DeltaLimit:   "20",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_ResetMMP(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/account/mmp-reset",
		wantBody: `{"baseCoin": "ETH"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {}
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().ResetMMP(V5ResetMMPParam{
				BaseCoin: CoinETH,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetMMPState(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/mmp-state",
		wantQuery: map[string]string{"baseCoin": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"result": [
					{
						"baseCoin": "BTC",
						"mmpEnabled": true,
						"window": "5000",
						"frozenPeriod": "100000",
						"qtyLimit": "0.01",
						"deltaLimit": "0.01",
						"vegaLimit": "500000",
						"mmpFrozenUntil": "1675760625519",
						"mmpFrozen": false
					}
				]
			},
			"retExtInfo": {},
			"time": 1675843188984
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetMMPState(V5GetMMPStateParam{
				BaseCoin: CoinBTC,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetDCPInfo(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/account/query-dcp-info",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"dcpInfos": [
					{
						"product": "SPOT",
						"dcpStatus": "ON",
						"timeWindow": "10"
					},
					{
						"product": "DERIVATIVES",
						"dcpStatus": "ON",
						"timeWindow": "10"
					}
				]
			},
			"retExtInfo": {},
			"time": 1717065531697
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetDCPInfo()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetSMPGroup(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/account/smp-group",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"smpGroup": 0
			},
			"retExtInfo": {},
			"time": 1702363848539
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetSMPGroup()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetOptionAssetInfo(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/account/option-asset-info",
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"result": [
					{
						"totalDelta": "0.0118",
						"assetIM": "0.0000",
						"totalUPL": "-47.6318",
						"totalRPL": "-0.2790",
						"assetMM": "0.0000",
						"coin": "BTC",
						"sendTime": 1773230923530
					}
				]
			},
			"retExtInfo": {},
			"time": 1773230923533
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetOptionAssetInfo()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetPayInfo(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/pay-info",
		wantQuery: map[string]string{"coin": "SOL"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"collateralInfo": {
					"collateralList": [
						{
							"availableValue": "13038.369918809215134556464993",
							"coinScale": 4,
							"borrowSize": "0",
							"spotHedgeAmount": "0",
							"assetFrozen": "0",
							"availableSize": "13041.904274867704282417",
							"coin": "USDT"
						},
						{
							"availableValue": "4997.9120975285472554850",
							"coinScale": 6,
							"borrowSize": "0",
							"spotHedgeAmount": "0",
							"assetFrozen": "0",
							"availableSize": "4997.912097528547255485",
							"coin": "USDC"
						}
					]
				},
				"borrowInfo": {
					"borrowSize": "0.100068384926503532",
					"assetFrozen": "0",
					"borrowValue": "9.172497619169950215718876",
					"coin": "SOL",
					"availableBalance": "0"
				}
			},
			"retExtInfo": {},
			"time": 1774344990873
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetPayInfo(V5GetPayInfoParam{
				Coin: testhelper.Ptr(CoinSOL),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetTradeInfoForAnalysis(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/trade-info-for-analysis",
		wantQuery: map[string]string{"symbol": "ETHUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"symbolRnl": "0",
				"sumBuyExecValue": "0",
				"sumBuyExecQty": "0",
				"sumSellExecFee": "0",
				"netExecQty": "0",
				"sumExecQty": "0",
				"settleCoin": "USDT",
				"sumExecValue": "0",
				"sumSellExecValue": "0",
				"sumBuyOrderQty": "0",
				"sumSellOrderQty": "0",
				"maxMarginVersion": 0,
				"avgSellExecPrice": "0",
				"avgBuyExecPrice": "0",
				"sumBuyExecFee": "0",
				"sumSellExecQty": "0",
				"baseCoin": "ETH",
				"sumPriceList": [
					{
						"day": "1",
						"sumBuyExecValue": "1",
						"sumSellExecValue": "1",
						"sumExecValue": "1"
					}
				]
			},
			"retExtInfo": {},
			"time": 1773230927308
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetTradeInfoForAnalysis(V5GetTradeInfoForAnalysisParam{
				Symbol: SymbolV5ETHUSDT,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_GetTransferableAmount(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/account/withdrawal",
		wantQuery: map[string]string{"coinName": "BTC,SOL,ETH,XRP"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"availableWithdrawal": "4.54549050",
				"availableWithdrawalMap": {
					"BTC": "4.54549050",
					"SOL": "33.16713007",
					"XRP": "10805.54548970",
					"ETH": "17.76451865"
				}
			},
			"retExtInfo": {},
			"time": 1739858984601
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().GetTransferableAmount(V5GetTransferableAmountParam{
				Coins: []Coin{CoinBTC, CoinSOL, CoinETH, CoinXRP},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Account_SetMarginMode_Rejected(t *testing.T) {
	url, _ := newV5CaptureServer(t, "/v5/account/set-margin-mode", `{
		"retCode": 3400045,
		"retMsg": "Set margin mode failed",
		"result": {
			"reasons": [
				{"reasonCode": "3400000", "reasonMsg": "Equity needs to be equal to or greater than 1000 USDC"}
			]
		}
	}`)

	_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Account().SetMarginMode(V5SetMarginModeParam{
		MarginMode: MarginModePortfolio,
	})
	var apiErr *ErrorResponse
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, 3400045, apiErr.RetCode)

	var result V5SetMarginModeResult
	require.NoError(t, json.Unmarshal(apiErr.Result, &result))
	assert.Equal(t, []V5SetMarginModeReason{{
		ReasonCode: "3400000",
		ReasonMsg:  "Equity needs to be equal to or greater than 1000 USDC",
	}}, result.Reasons)
}

func TestV5RepayParam_validate(t *testing.T) {
	for name, tt := range map[string]struct {
		param V5RepayParam
		ok    bool
	}{
		"coin":                   {V5RepayParam{Coin: testhelper.Ptr(CoinBTC)}, true},
		"coin and amount":        {V5RepayParam{Coin: testhelper.Ptr(CoinBTC), Amount: testhelper.Ptr("1")}, true},
		"all liabilities":        {V5RepayParam{RepaymentType: testhelper.Ptr(RepaymentTypeV5All)}, true},
		"amount without coin":    {V5RepayParam{Amount: testhelper.Ptr("1"), RepaymentType: testhelper.Ptr(RepaymentTypeV5All)}, false},
		"no coin and no type":    {V5RepayParam{}, false},
		"no coin and wrong type": {V5RepayParam{RepaymentType: testhelper.Ptr(RepaymentTypeV5Fixed)}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if tt.ok {
				assert.NoError(t, tt.param.validate())
			} else {
				assert.Error(t, tt.param.validate())
			}
		})
	}
}

func TestV5Account_GetInstrumentsInfo(t *testing.T) {
	t.Run("linear", func(t *testing.T) {
		url, got := newV5CaptureServer(t, "/v5/account/instruments-info", `{
				"retCode": 0,
				"retMsg": "OK",
				"result": {
					"category": "linear",
					"list": [
						{
							"symbol": "1000000BABYDOGEUSDT",
							"symbolId": 527,
							"contractType": "LinearPerpetual",
							"status": "Trading",
							"baseCoin": "1000000BABYDOGE",
							"quoteCoin": "USDT",
							"launchTime": "1718098044000",
							"deliveryTime": "0",
							"deliveryFeeRate": "",
							"priceScale": "7",
							"leverageFilter": {
								"minLeverage": "1",
								"maxLeverage": "25.00",
								"leverageStep": "0.01"
							},
							"priceFilter": {
								"minPrice": "0.0000001",
								"maxPrice": "1.9999998",
								"tickSize": "0.0000001"
							},
							"lotSizeFilter": {
								"maxOrderQty": "60000000",
								"minOrderQty": "100",
								"qtyStep": "100",
								"postOnlyMaxOrderQty": "60000000",
								"maxMktOrderQty": "12000000",
								"minNotionalValue": "5"
							},
							"unifiedMarginTrade": true,
							"fundingInterval": 240,
							"settleCoin": "USDT",
							"copyTrading": "none",
							"upperFundingRate": "0.02",
							"lowerFundingRate": "-0.02",
							"isPreListing": false,
							"preListingInfo": null,
							"riskParameters": {
								"priceLimitRatioX": "0.15",
								"priceLimitRatioY": "0.3"
							},
							"displayName": "",
							"symbolType": "innovation",
							"myRpiPermission": true,
							"isPublicRpi": true
						}
					],
					"nextPageCursor": ""
				},
				"retExtInfo": {},
				"time": 1760510800094
			}`)

		resp, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Account().GetInstrumentsInfo(V5GetAccountInstrumentsInfoParam{
			Category: CategoryV5Linear,
			Symbol:   testhelper.Ptr(SymbolV5("1000000BABYDOGEUSDT")),
		})
		require.NoError(t, err)

		assert.Equal(t, map[string]string{"category": "linear", "symbol": "1000000BABYDOGEUSDT"}, got.Query)
		assert.Nil(t, resp.Result.Spot)
		require.NotNil(t, resp.Result.LinearInverse)
		require.Len(t, resp.Result.LinearInverse.List, 1)
		item := resp.Result.LinearInverse.List[0]
		assert.Equal(t, SymbolV5("1000000BABYDOGEUSDT"), item.Symbol)
		assert.Equal(t, "25.00", item.LeverageFilter.MaxLeverage)
		assert.True(t, item.IsPublicRpi)
		assert.True(t, item.MyRpiPermission)
	})
	t.Run("spot", func(t *testing.T) {
		url, _ := newV5CaptureServer(t, "/v5/account/instruments-info", `{
				"retCode": 0,
				"retMsg": "OK",
				"result": {
					"category": "spot",
					"list": [
						{
							"symbolId": 9,
							"symbol": "BTCUSDT",
							"baseCoin": "BTC",
							"quoteCoin": "USDT",
							"innovation": "0",
							"status": "Trading",
							"marginTrading": "utaOnly",
							"stTag": "0",
							"lotSizeFilter": {
								"basePrecision": "0.000001",
								"quotePrecision": "0.00000001",
								"minOrderQty": "0.000001",
								"maxOrderQty": "17000",
								"minOrderAmt": "5",
								"maxOrderAmt": "1999999999",
								"maxLimitOrderQty": "17000",
								"maxMarketOrderQty": "8500",
								"postOnlyMaxLimitOrderSize": "60000"
							},
							"priceFilter": {
								"tickSize": "0.01"
							},
							"riskParameters": {
								"priceLimitRatioX": "0.05",
								"priceLimitRatioY": "0.05"
							},
							"symbolType": "",
							"isPublicRpi": true,
							"myRpiPermission": true
						}
					]
				},
				"retExtInfo": {},
				"time": 1760682563907
			}`)

		resp, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Account().GetInstrumentsInfo(V5GetAccountInstrumentsInfoParam{
			Category: CategoryV5Spot,
		})
		require.NoError(t, err)

		assert.Nil(t, resp.Result.LinearInverse)
		require.NotNil(t, resp.Result.Spot)
		require.Len(t, resp.Result.Spot.List, 1)
		item := resp.Result.Spot.List[0]
		assert.Equal(t, SymbolV5BTCUSDT, item.Symbol)
		assert.Equal(t, "0.000001", item.LotSizeFilter.BasePrecision)
		assert.True(t, item.IsPublicRpi)
	})
	t.Run("authentication required", func(t *testing.T) {
		_, err := NewTestClient().V5().Account().GetInstrumentsInfo(V5GetAccountInstrumentsInfoParam{Category: CategoryV5Spot})
		assert.Error(t, err)
	})
}

func TestV5Account_RequestDemoFunds(t *testing.T) {
	v5EndpointTest{
		method: http.MethodPost,
		path:   "/v5/account/demo-apply-money",
		wantBody: `{
			"adjustType": 0,
			"utaDemoApplyMoney": [
				{"coin": "USDT", "amountStr": "109"},
				{"coin": "ETH", "amountStr": "1"}
			]
		}`,
		respBody: `{"retCode": 0, "retMsg": "", "result": {}, "retExtInfo": {}, "time": 1711420489915}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Account().RequestDemoFunds(V5RequestDemoFundsParam{
				AdjustType: testhelper.Ptr(0),
				UtaDemoApplyMoney: []V5RequestDemoFundsItem{
					{Coin: CoinUSDT, AmountStr: "109"},
					{Coin: CoinETH, AmountStr: "1"},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}
