package bybit

import (
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
)

func TestV5SpotMarginTrade_GetState(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/spot-margin-trade/state",
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"spotLeverage": "10",
				"spotMarginMode": "1",
				"effectiveLeverage": "1"
			},
			"retExtInfo": {},
			"time": 1692696841231
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetState()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_SwitchMode(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/switch-mode",
		wantBody: `{"spotMarginMode": "0"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"spotMarginMode": "0"
			},
			"retExtInfo": {},
			"time": 1672297795542
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().SwitchMode(V5SwitchSpotMarginModeParam{
				SpotMarginMode: "0",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_SetLeverage(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/set-leverage",
		wantBody: `{"leverage": "4"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {},
			"retExtInfo": {},
			"time": 1672710944282
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().SetLeverage(V5SetSpotMarginLeverageParam{
				Leverage: "4",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetVIPMarginData(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/data",
		wantQuery: map[string]string{"vipLevel": "No VIP"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"vipCoinList": [
					{
						"list": [
							{
								"borrowable": true,
								"collateralRatio": "0.95",
								"currency": "BTC",
								"hourlyBorrowRate": "0.0000015021220000",
								"liquidationOrder": "11",
								"marginCollateral": true,
								"maxBorrowingAmount": "3"
							}
						],
						"vipLevel": "No VIP"
					}
				]
			}
		}`,
		public: true,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetVIPMarginData(V5GetVIPMarginDataParam{
				VipLevel: testhelper.Ptr("No VIP"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetCurrencyData(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/currency-data",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"currency": "BTC",
						"flexibleManualBorrowable": true,
						"minFlexibleManualBorrowQty": "0.001",
						"flexibleManualBorrowAccuracy": "8",
						"fixedManualBorrowable": false,
						"minFixedManualBorrowQty": "",
						"fixedManualBorrowAccuracy": "",
						"fixedInterestRateAccuracy": "",
						"minFixedInterestRate": "",
						"maxFixedInterestRate": ""
					}
				]
			},
			"retExtInfo": "{}",
			"time": 1773220082091
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetCurrencyData(V5GetSpotMarginCurrencyDataParam{
				Currency: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetCoinState(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/spot-margin-trade/coinstate",
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"list": [
					{
						"spotLeverage": "3",
						"currency": "BTC"
					},
					{
						"spotLeverage": "",
						"currency": "ETH"
					}
				]
			},
			"retExtInfo": {},
			"time": 1672222064519
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetCoinState(V5GetSpotMarginCoinStateParam{})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetTieredCollateralRatio(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/collateral",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"currency": "BTC",
						"collateralRatioList": [
							{
								"minQty": "0",
								"maxQty": "1000000",
								"collateralRatio": "0.85"
							},
							{
								"minQty": "1000000",
								"maxQty": "",
								"collateralRatio": "0"
							}
						]
					}
				]
			},
			"retExtInfo": "{}",
			"time": 1739848984945
		}`,
		public: true,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetTieredCollateralRatio(V5GetTieredCollateralRatioParam{
				Currency: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetPositionTiers(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/position-tiers",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"currency": "BTC",
						"positionTiersRatioList": [
							{
								"tier": "1",
								"borrowLimit": "390",
								"positionMMR": "0.04",
								"positionIMR": "0.2",
								"maxLeverage": "5"
							},
							{
								"tier": "2",
								"borrowLimit": "391",
								"positionMMR": "0.04",
								"positionIMR": "0.25",
								"maxLeverage": "4"
							}
						]
					}
				]
			},
			"retExtInfo": "{}",
			"time": 1756272543440
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetPositionTiers(V5GetSpotMarginPositionTiersParam{
				Currency: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetHistoricalInterestRate(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/interest-rate-history",
		wantQuery: map[string]string{"currency": "USDC", "vipLevel": "No VIP", "startTime": "1721458800000", "endTime": "1721469600000"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"timestamp": 1721469600000,
						"currency": "USDC",
						"hourlyBorrowRate": "0.000014621596",
						"vipLevel": "No VIP"
					},
					{
						"timestamp": 1721466000000,
						"currency": "USDC",
						"hourlyBorrowRate": "0.000014621596",
						"vipLevel": "No VIP"
					}
				]
			},
			"retExtInfo": "{}",
			"time": 1721899048991
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetHistoricalInterestRate(V5GetHistoricalInterestRateParam{
				Currency:  Coin("USDC"),
				VipLevel:  testhelper.Ptr("No VIP"),
				StartTime: testhelper.Ptr(int64(1721458800000)),
				EndTime:   testhelper.Ptr(int64(1721469600000)),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetLiability(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/liability",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"currency": "BTC",
				"totalBorrowAmount": "0.05000000",
				"fixedBorrowAmount": "0.02000000",
				"flexibleBorrowAmount": "0.03000000",
				"spotTotalBorrow": "0.04000000",
				"derivativesBorrow": "0.01000000"
			},
			"retExtInfo": {},
			"time": 1756273388821
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetLiability(V5GetSpotMarginLiabilityParam{
				Currency: CoinBTC,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetMaxBorrowable(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/max-borrowable",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"maxLoan": "17.54689892",
				"currency": "BTC"
			},
			"retExtInfo": {},
			"time": 1756261353733
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetMaxBorrowable(V5GetMaxBorrowableParam{
				Currency: CoinBTC,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetRepaymentAvailableAmount(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/repayment-available-amount",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"lossLessRepaymentAmount": "0.02000000",
				"currency": "BTC"
			},
			"retExtInfo": {},
			"time": 1756273388821
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetRepaymentAvailableAmount(V5GetRepaymentAvailableAmountParam{
				Currency: CoinBTC,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetAutoRepayMode(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/get-auto-repay-mode",
		wantQuery: map[string]string{"currency": "ETH"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"data": [
					{
						"autoRepayMode": "1",
						"currency": "ETH"
					}
				]
			},
			"retExtInfo": {},
			"time": 1766977353904
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetAutoRepayMode(V5GetAutoRepayModeParam{
				Currency: testhelper.Ptr(CoinETH),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_SetAutoRepayMode(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/set-auto-repay-mode",
		wantBody: `{"currency": "ETH", "autoRepayMode": "1"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"data": [
					{
						"currency": "ETH",
						"autoRepayMode": "1"
					}
				]
			},
			"retExtInfo": {},
			"time": 1766976677678
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().SetAutoRepayMode(V5SetAutoRepayModeParam{
				AutoRepayMode: "1",
				Currency:      testhelper.Ptr(CoinETH),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetTradeAutoRepay(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/spot-margin-trade/get-trade-auto-repay",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"autoRepay": "1"
			},
			"retExtInfo": {},
			"time": 1792117143000
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetTradeAutoRepay()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_SetTradeAutoRepay(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/set-trade-auto-repay",
		wantBody: `{"autoRepay": "1"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"autoRepay": "1"
			},
			"retExtInfo": {},
			"time": 1792117143000
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().SetTradeAutoRepay(V5SetTradeAutoRepayParam{
				AutoRepay: "1",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_CreateFixedBorrow(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/fixedborrow",
		wantBody: `{"orderCurrency": "BTC", "orderAmount": "0.01", "annualRate": "0.02", "term": "30"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"orderId": "FIXED_BORROW_4563567182f746ec9f73e4357264d8c7187"
			},
			"retExtInfo": {},
			"time": 1775616124837
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().CreateFixedBorrow(V5CreateFixedBorrowParam{
				OrderCurrency: CoinBTC,
				OrderAmount:   "0.01",
				AnnualRate:    "0.02",
				Term:          "30",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFixedBorrowContracts(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/fixedborrow-contract-info",
		wantQuery: map[string]string{"orderCurrency": "USDT", "limit": "10"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"annualRate": "1.000000000000000000",
						"borrowCurrency": "USDT",
						"borrowTime": "1764162490000",
						"interestPaid": "1.065753424657534247",
						"loanId": "2092341042506646784",
						"orderId": "FIXED_BORROW_a17089fc526441faa52eb99b0b9feb69185",
						"repaymentTime": "1764288000000",
						"residualPenaltyInterest": "0",
						"residualPrincipal": "0.000000000000000000",
						"status": 3,
						"term": "1",
						"repayType": "1",
						"strategyType": "PARTIAL"
					},
					{
						"annualRate": "1.000000000000000000",
						"borrowCurrency": "USDT",
						"borrowTime": "1764149170000",
						"interestPaid": "0.030136986301369864",
						"loanId": "2092229306860452864",
						"orderId": "FIXED_BORROW_a17089fc526441faa52eb99b0b9feb69185",
						"repaymentTime": "1764244800000",
						"residualPenaltyInterest": "0",
						"residualPrincipal": "0.000000000000000000",
						"status": 3,
						"term": "1",
						"repayType": "1",
						"strategyType": "PARTIAL"
					}
				],
				"nextPageCursor": "0"
			},
			"retExtInfo": {},
			"time": 1775617311081
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFixedBorrowContracts(V5GetFixedBorrowContractsParam{
				OrderCurrency: testhelper.Ptr(CoinUSDT),
				Limit:         testhelper.Ptr(10),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFixedBorrowPenaltyInterest(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/fixedborrow-interest-accrued",
		wantQuery: map[string]string{"orderCurrency": "USDT", "limit": "10"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"refId": "26",
						"currency": "USDT",
						"orderId": "FIXED_BORROW_example",
						"loanAmt": "6.019203532535780822",
						"interest": "0.000206137107278623",
						"interestRate": "0.30",
						"ts": "1792117143000"
					}
				],
				"nextPageCursor": "eyJ0aW1lIjoxNzkyMTE3MTQzLCJpZCI6MjZ9"
			},
			"retExtInfo": {},
			"time": 1792117143000
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFixedBorrowPenaltyInterest(V5GetFixedBorrowPenaltyInterestParam{
				OrderCurrency: testhelper.Ptr(CoinUSDT),
				Limit:         testhelper.Ptr(10),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_CancelFixedBorrow(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/fixedborrow-order-cancel",
		wantBody: `{"orderId": "FIXED_BORROW_example"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {},
			"retExtInfo": {},
			"time": 1792117143000
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().CancelFixedBorrow(V5CancelFixedBorrowParam{
				OrderID: "FIXED_BORROW_example",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFixedBorrowOrders(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/fixedborrow-order-info",
		wantQuery: map[string]string{"orderCurrency": "ETH", "limit": "10"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"annualRate": "0.070000000000000000",
						"orderId": "FIXED_BORROW_4563567182f746ec9f73e4357264d8c7187",
						"orderTime": "1775616125000",
						"filledQty": "0.000000000000000000",
						"orderQty": "1.000000000000000000",
						"orderCurrency": "ETH",
						"state": 1,
						"term": 7,
						"repayType": "1",
						"strategyType": "FULL"
					},
					{
						"annualRate": "1.000000000000000000",
						"orderId": "FIXED_BORROW_a17089fc526441faa52eb99b0b9feb69185",
						"orderTime": "1764120783000",
						"filledQty": "1000.000000000000000000",
						"orderQty": "1000.000000000000000000",
						"orderCurrency": "USDT",
						"state": 3,
						"term": 1,
						"repayType": "1",
						"strategyType": "PARTIAL"
					}
				],
				"nextPageCursor": "30"
			},
			"retExtInfo": {},
			"time": 1775616669348
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFixedBorrowOrders(V5GetFixedBorrowOrdersParam{
				OrderCurrency: testhelper.Ptr(CoinETH),
				Limit:         testhelper.Ptr(10),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFixedBorrowQuotes(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/fixedborrow-order-quote",
		wantQuery: map[string]string{"orderCurrency": "ETH", "orderBy": "apy", "limit": "10"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"orderCurrency": "ETH",
						"term": 30,
						"annualRate": "0.026",
						"qty": "0.1"
					},
					{
						"orderCurrency": "ETH",
						"term": 60,
						"annualRate": "0.033",
						"qty": "0.1"
					}
				]
			},
			"retExtInfo": {},
			"time": 1775617874744
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFixedBorrowQuotes(V5GetFixedBorrowQuotesParam{
				OrderCurrency: CoinETH,
				OrderBy:       testhelper.Ptr("apy"),
				Limit:         testhelper.Ptr(10),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_RenewFixedBorrow(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/spot-margin-trade/fixedborrow-renew",
		wantBody: `{"loanId": "2092341042506646784"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": "Success",
			"retExtInfo": {},
			"time": 1775617874744
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().RenewFixedBorrow(V5RenewFixedBorrowParam{
				LoanID: "2092341042506646784",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFixedAvailableInventory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/fixed-available-inventory",
		wantQuery: map[string]string{"currency": "USDT", "term": "7", "annualRate": "0.02"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"currency": "USDT",
				"term": "7",
				"annualRate": "0.02",
				"availableInventory": "500000",
				"updateTime": "1699272487"
			},
			"retExtInfo": {},
			"time": 1672221263862
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFixedAvailableInventory(V5GetFixedAvailableInventoryParam{
				Currency:   CoinUSDT,
				Term:       "7",
				AnnualRate: "0.02",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5SpotMarginTrade_GetFlexibleAvailableInventory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/spot-margin-trade/flexible-available-inventory",
		wantQuery: map[string]string{"currency": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"currency": "BTC",
				"availableInventory": "17.54689892",
				"updateTime": "1756261353733"
			},
			"retExtInfo": {},
			"time": 1756261353733
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.SpotMarginTrade().GetFlexibleAvailableInventory(V5GetFlexibleAvailableInventoryParam{
				Currency: CoinBTC,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}
