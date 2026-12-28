package bybit

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5MarketGetKline(t *testing.T) {
	param := V5GetKlineParam{
		Category: CategoryV5Spot,
		Symbol:   SymbolV5BTCUSDT,
		Interval: IntervalD,
	}

	path := "/v5/market/kline"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"symbol":   "BTCUSDT",
			"list": [][]string{
				{
					"1713744000000",
					"38515.14",
					"51400",
					"29496.53",
					"43890.18",
					"202399.805532",
					"8017306629.63402469",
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

	resp, err := client.V5().Market().GetKline(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["result"].(map[string]any)["symbol"], string(resp.Result.Symbol))
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][0], resp.Result.List[0].StartTime)
}

func TestV5Market_GetMarkPriceKline(t *testing.T) {
	param := V5GetMarkPriceKlineParam{
		Category: CategoryV5Linear,
		Symbol:   SymbolV5BTCUSDT,
		Interval: IntervalD,
	}

	path := "/v5/market/mark-price-kline"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"symbol":   "BTCUSDT",
			"list": [][]string{
				{
					"1676851200000",
					"24279.66",
					"24978",
					"23851.48",
					"24881.63",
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

	resp, err := client.V5().Market().GetMarkPriceKline(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["result"].(map[string]any)["symbol"], string(resp.Result.Symbol))
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][0], resp.Result.List[0].StartTime)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][1], resp.Result.List[0].Open)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][2], resp.Result.List[0].High)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][3], resp.Result.List[0].Low)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][4], resp.Result.List[0].Close)
}

func TestV5Market_GetMarkPriceKline_Category(t *testing.T) {
	for _, tt := range []struct {
		category CategoryV5
		wantErr  bool
	}{
		{category: CategoryV5Linear},
		{category: CategoryV5Inverse},
		{category: CategoryV5Option},
		{category: CategoryV5Spot, wantErr: true},
	} {
		t.Run(string(tt.category), func(t *testing.T) {
			url, _ := newV5CaptureServer(t, "/v5/market/mark-price-kline", `{"result":{"category":"option","symbol":"BTC-26MAR27-100000-C-USDT","list":[]}}`)

			_, err := NewTestClient().WithBaseURL(url).V5().Market().GetMarkPriceKline(V5GetMarkPriceKlineParam{
				Category: tt.category,
				Symbol:   "BTC-26MAR27-100000-C-USDT",
				Interval: IntervalD,
			})
			if tt.wantErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestV5Market_GetIndexPriceKline(t *testing.T) {
	param := V5GetIndexPriceKlineParam{
		Category: CategoryV5Linear,
		Symbol:   SymbolV5BTCUSDT,
		Interval: IntervalD,
	}

	path := "/v5/market/index-price-kline"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"symbol":   "BTCUSDT",
			"list": [][]string{
				{
					"1659830400000",
					"22952.39",
					"23399.69",
					"22847.34",
					"23175.46",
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

	resp, err := client.V5().Market().GetIndexPriceKline(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["result"].(map[string]any)["symbol"], string(resp.Result.Symbol))
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][0], resp.Result.List[0].StartTime)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][1], resp.Result.List[0].Open)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][2], resp.Result.List[0].High)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][3], resp.Result.List[0].Low)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][4], resp.Result.List[0].Close)
}

func TestV5Market_GetPremiumIndexPriceKline(t *testing.T) {
	param := V5GetPremiumIndexPriceKlineParam{
		Category: CategoryV5Linear,
		Symbol:   SymbolV5BTCUSDT,
		Interval: IntervalD,
	}

	path := "/v5/market/premium-index-price-kline"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"symbol":   "BTCUSDT",
			"list": [][]string{
				{
					"1676246400000",
					"0.000074",
					"0.000508",
					"0.000121",
					"0.000508",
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

	resp, err := client.V5().Market().GetPremiumIndexPriceKline(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["result"].(map[string]any)["symbol"], string(resp.Result.Symbol))
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][0], resp.Result.List[0].StartTime)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][1], resp.Result.List[0].Open)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][2], resp.Result.List[0].High)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][3], resp.Result.List[0].Low)
	assert.Equal(t, respBody["result"].(map[string]any)["list"].([][]string)[0][4], resp.Result.List[0].Close)
}

func TestV5Market_KlineList_UnmarshalJSON(t *testing.T) {
	const (
		klineItem   = `[["1670608800000","17071","17073","17027","17055.5","268611","15.74462667"]]`
		klineNumber = `[["1670608800000","17071","17073","17027",17055.5,"268611","15.74462667"]]`
		priceItem   = `[["1670608800000","17071","17073","17027","17055.5"]]`
		priceNumber = `[["1670608800000","17071","17073","17027",17055.5]]`
	)
	for name, tt := range map[string]struct {
		list   json.Unmarshaler
		want   json.Unmarshaler
		item   string
		number string
	}{
		"kline": {
			list:   &V5GetKlineList{},
			want:   &V5GetKlineList{{"1670608800000", "17071", "17073", "17027", "17055.5", "268611", "15.74462667"}},
			item:   klineItem,
			number: klineNumber,
		},
		"mark price kline": {
			list:   &V5GetMarkPriceKlineList{},
			want:   &V5GetMarkPriceKlineList{{"1670608800000", "17071", "17073", "17027", "17055.5"}},
			item:   priceItem,
			number: priceNumber,
		},
		"index price kline": {
			list:   &V5GetIndexPriceKlineList{},
			want:   &V5GetIndexPriceKlineList{{"1670608800000", "17071", "17073", "17027", "17055.5"}},
			item:   priceItem,
			number: priceNumber,
		},
		"premium index price kline": {
			list:   &V5GetPremiumIndexPriceKlineList{},
			want:   &V5GetPremiumIndexPriceKlineList{{"1670608800000", "17071", "17073", "17027", "17055.5"}},
			item:   priceItem,
			number: priceNumber,
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, json.Unmarshal([]byte(tt.item), tt.list))
			assert.Equal(t, tt.want, tt.list)

			// A value of another type is an error and not a panic.
			var typeErr *json.UnmarshalTypeError
			require.ErrorAs(t, json.Unmarshal([]byte(tt.number), tt.list), &typeErr)
			require.Error(t, json.Unmarshal([]byte(`[["1670608800000"]]`), tt.list))
		})
	}
}

func TestV5Market_GetInstrumentsInfo(t *testing.T) {
	t.Run("linear", func(t *testing.T) {
		param := V5GetInstrumentsInfoParam{
			Category: CategoryV5Linear,
		}

		path := "/v5/market/instruments-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]any{
					{
						"symbol":              "10000NFTUSDT",
						"symbolId":            5,
						"symbolType":          "",
						"isPLP":               false,
						"speedBumpMs":         "",
						"upperFundingRate":    "0.00375",
						"lowerFundingRate":    "-0.00375",
						"displayName":         "BTCUSDT-24SEP27-35000-P",
						"fullName":            "",
						"marketRegion":        "",
						"underlyingTicker":    "",
						"tags":                []string{"crypto"},
						"forbidUplWithdrawal": false,
						"riskParameters": map[string]any{
							"priceLimitRatioX": "0.05",
							"priceLimitRatioY": "0.05",
						},
						"isPreListing": true,
						"preListingInfo": map[string]any{
							"curAuctionPhase": "ContinuousTrading",
							"phases": []map[string]any{
								{
									"phase":     "CallAuction",
									"startTime": "1735113600000",
									"endTime":   "1735116600000",
								},
							},
							"auctionFeeInfo": map[string]any{
								"auctionFeeRate": "0",
								"takerFeeRate":   "0.001",
								"makerFeeRate":   "0.0004",
							},
							"skipCallAuction": false,
						},
						"contractType":    "LinearPerpetual",
						"status":          "Trading",
						"baseCoin":        "10000NFT",
						"quoteCoin":       "USDT",
						"settleCoin":      "USDT",
						"launchTime":      "1643007175000",
						"deliveryTime":    "0",
						"deliveryFeeRate": "",
						"priceScale":      "6",
						"leverageFilter": map[string]any{
							"minLeverage":  "1",
							"maxLeverage":  "12.50",
							"leverageStep": "0.01",
						},
						"priceFilter": map[string]any{
							"minPrice": "0.000005",
							"maxPrice": "9.999990",
							"tickSize": "0.000005",
						},
						"lotSizeFilter": map[string]any{
							"maxOrderQty":         "370000",
							"minOrderQty":         "10",
							"qtyStep":             "10",
							"postOnlyMaxOrderQty": "3700000",
							"maxMktOrderQty":      "100.000",
							"minNotionalValue":    "5",
						},
						"unifiedMarginTrade": true,
						"fundingInterval":    480,
						"copyTrading":        CopyTradingSupportBoth,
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

		resp, err := client.V5().Market().GetInstrumentsInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.LinearInverse)
	})
	t.Run("option", func(t *testing.T) {
		param := V5GetInstrumentsInfoParam{
			Category: CategoryV5Option,
		}

		path := "/v5/market/instruments-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category":       "option",
				"nextPageCursor": "0%2C500",
				"list": []map[string]any{
					{
						"symbol":          "BTC-30JUN23-100000-C",
						"symbolId":        5,
						"displayName":     "BTCUSDT-24SEP27-35000-P",
						"optionsType":     "Call",
						"status":          "ONLINE",
						"baseCoin":        "BTC",
						"quoteCoin":       "USD",
						"settleCoin":      "USDC",
						"launchTime":      "1672905600000",
						"deliveryTime":    "1688112000000",
						"deliveryFeeRate": "0.00015",
						"priceFilter": map[string]any{
							"minPrice": "5",
							"maxPrice": "10000000",
							"tickSizeStep": []map[string]any{
								{
									"min":      "0",
									"max":      "",
									"tickSize": "5",
								},
							},
							"tickSize": "5",
						},
						"lotSizeFilter": map[string]any{
							"maxOrderQty": "10000",
							"minOrderQty": "0.01",
							"qtyStep":     "0.01",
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
			WithBaseURL(server.URL)

		resp, err := client.V5().Market().GetInstrumentsInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.Option)
	})
	t.Run("spot", func(t *testing.T) {
		param := V5GetInstrumentsInfoParam{
			Category: CategoryV5Spot,
		}

		path := "/v5/market/instruments-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category": "spot",
				"list": []map[string]any{
					{
						"symbol":           "BTCUSDT",
						"symbolId":         5,
						"symbolType":       "",
						"xstockMultiplier": "",
						"stTag":            "0",
						"riskParameters": map[string]any{
							"priceLimitRatioX": "0.05",
							"priceLimitRatioY": "0.05",
						},
						"baseCoin":      "BTC",
						"quoteCoin":     "USDT",
						"innovation":    "0",
						"status":        "1",
						"marginTrading": "utaOnly",
						"lotSizeFilter": map[string]any{
							"basePrecision":             "0.000001",
							"quotePrecision":            "0.00000001",
							"maxOrderQty":               "63.01197227",
							"minOrderQty":               "0.00004",
							"maxLimitOrderQty":          "83",
							"maxMarketOrderQty":         "41.5",
							"postOnlyMaxLimitOrderSize": "60000",
							"minOrderAmt":               "1",
							"maxOrderAmt":               "100000",
						},
						"priceFilter": map[string]any{
							"tickSize": "0.01",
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
			WithBaseURL(server.URL)

		resp, err := client.V5().Market().GetInstrumentsInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.Spot)
	})
}

func TestV5Market_GetOrderbook(t *testing.T) {
	param := V5GetOrderbookParam{
		Category: CategoryV5Spot,
		Symbol:   SymbolV5BTCUSDT,
	}

	path := "/v5/market/orderbook"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"s": "BTCUSDT",
			"a": [][]any{
				{
					"16638.64",
					"0.008479",
				},
			},
			"b": [][]any{
				{
					"16638.27",
					"0.305749",
				},
			},
			"ts": 1672765737733,
			"u":  5277055,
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

	resp, err := client.V5().Market().GetOrderbook(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["result"].(map[string]any)["s"], string(resp.Result.Symbol))
	assert.Equal(t, respBody["result"].(map[string]any)["a"].([][]any)[0][0], resp.Result.Asks[0].Price)
	assert.Equal(t, respBody["result"].(map[string]any)["b"].([][]any)[0][0], resp.Result.Bids[0].Price)
}

func TestV5Market_GetTickers(t *testing.T) {
	t.Run("linear", func(t *testing.T) {
		param := V5GetTickersParam{
			Category: CategoryV5Linear,
		}

		path := "/v5/market/tickers"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category": "linear",
				"list": []map[string]any{
					{
						"symbol":                  "BTCUSD",
						"singleOpenInterest":      "",
						"singleOpenInterestValue": "",
						"basis":                   "",
						"basisRateYear":           "",
						"preOpenPrice":            "",
						"preQty":                  "",
						"curPreListingPhase":      "",
						"fundingIntervalHour":     "8",
						"fundingCap":              "0.005",
						"lastPrice":               "16597.00",
						"indexPrice":              "16598.54",
						"markPrice":               "16596.00",
						"prevPrice24h":            "16464.50",
						"price24hPcnt":            "0.008047",
						"highPrice24h":            "30912.50",
						"lowPrice24h":             "15700.00",
						"prevPrice1h":             "16595.50",
						"openInterest":            "373504107",
						"openInterestValue":       "22505.67",
						"turnover24h":             "2352.94950046",
						"volume24h":               "49337318",
						"fundingRate":             "-0.001034",
						"nextFundingTime":         "1672387200000",
						"predictedDeliveryPrice":  "",
						"basisRate":               "",
						"deliveryFeeRate":         "",
						"deliveryTime":            "0",
						"ask1Size":                "1",
						"bid1Price":               "16596.00",
						"ask1Price":               "16597.50",
						"bid1Size":                "1",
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

		resp, err := client.V5().Market().GetTickers(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.LinearInverse)
	})
	t.Run("option", func(t *testing.T) {
		symbol := SymbolV5("BTC-30DEC22-18000-C")
		param := V5GetTickersParam{
			Category: CategoryV5Option,
			Symbol:   &symbol,
		}

		path := "/v5/market/tickers"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category": "option",
				"list": []map[string]any{
					{
						"symbol":                 "BTC-30DEC22-18000-C",
						"bid1Price":              "0",
						"bid1Size":               "0",
						"bid1Iv":                 "0",
						"ask1Price":              "435",
						"ask1Size":               "0.66",
						"ask1Iv":                 "5",
						"lastPrice":              "435",
						"highPrice24h":           "435",
						"lowPrice24h":            "165",
						"markPrice":              "0.00000009",
						"indexPrice":             "16600.55",
						"markIv":                 "0.7567",
						"underlyingPrice":        "16590.42",
						"openInterest":           "6.3",
						"turnover24h":            "2482.73",
						"volume24h":              "0.15",
						"totalVolume":            "99",
						"totalTurnover":          "1967653",
						"delta":                  "0.00000001",
						"gamma":                  "0.00000001",
						"vega":                   "0.00000004",
						"theta":                  "-0.00000152",
						"predictedDeliveryPrice": "0",
						"change24h":              "86",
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

		resp, err := client.V5().Market().GetTickers(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.Option)
	})
	t.Run("spot", func(t *testing.T) {
		param := V5GetTickersParam{
			Category: CategoryV5Spot,
		}

		path := "/v5/market/tickers"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]any{
			"result": map[string]any{
				"category": "spot",
				"list": []map[string]any{
					{
						"symbol":        "BTCUSDT",
						"bid1Price":     "20517.96",
						"bid1Size":      "2",
						"ask1Price":     "20527.77",
						"ask1Size":      "1.862172",
						"lastPrice":     "20533.13",
						"prevPrice24h":  "20393.48",
						"price24hPcnt":  "0.0068",
						"highPrice24h":  "21128.12",
						"lowPrice24h":   "20318.89",
						"turnover24h":   "243765620.65899866",
						"volume24h":     "11801.27771",
						"usdIndexPrice": "20784.12009279",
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

		resp, err := client.V5().Market().GetTickers(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result.Spot)
	})
}

func TestV5Market_GetFundingRateHistory(t *testing.T) {
	param := V5GetFundingRateHistoryParam{
		Category: CategoryV5Linear,
		Symbol:   SymbolV5BTCUSDT,
	}

	path := "/v5/market/funding/history"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"list": []map[string]any{
				{
					"symbol":               "BTCUSDT",
					"fundingRate":          "0.0001",
					"fundingRateTimestamp": "1679702400000",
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

	resp, err := client.V5().Market().GetFundingRateHistory(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	testhelper.Compare(t, respBody["result"], resp.Result)
}

func TestV5Market_GetPublicTradingHistory(t *testing.T) {
	param := V5GetPublicTradingHistoryParam{
		Category: CategoryV5Linear,
		Symbol:   SymbolV5BTCUSDT,
	}

	path := "/v5/market/recent-trade"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"list": []map[string]any{
				{
					"execId":       "ab5c8ff6-79ae-508c-9f38-b6540b4ede73",
					"symbol":       "BTCUSDT",
					"isRPITrade":   true,
					"seq":          "123456",
					"price":        "27858.10",
					"size":         "0.001",
					"side":         "Buy",
					"time":         "1679907414058",
					"isBlockTrade": false,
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

	resp, err := client.V5().Market().GetPublicTradingHistory(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	testhelper.Compare(t, respBody["result"], resp.Result)
}

func TestV5Market_GetOpenInterest(t *testing.T) {
	param := V5GetOpenInterestParam{
		Category:     CategoryV5Linear,
		Symbol:       SymbolV5BTCUSDT,
		IntervalTime: Period1h,
	}

	path := "/v5/market/open-interest"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"symbol":   "BTCUSDT",
			"list": []map[string]any{
				{
					"openInterest":       "60928.34400000",
					"singleOpenInterest": "31955346",
					"timestamp":          "1679907600000",
				},
			},
			"nextPageCursor": "lastid%3D48598748",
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

	resp, err := client.V5().Market().GetOpenInterest(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	testhelper.Compare(t, respBody["result"], resp.Result)
}

func TestV5Market_GetHistoricalVolatility(t *testing.T) {
	param := V5GetHistoricalVolatilityParam{
		Category: CategoryV5Option,
	}

	path := "/v5/market/historical-volatility"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"category": "option",
		"result": []map[string]any{
			{
				"period": 7,
				"value":  "0.67736876",
				"time":   "1679976000000",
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

	resp, err := client.V5().Market().GetHistoricalVolatility(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	assert.Equal(t, respBody["category"], string(resp.Result.Category))
	assert.Equal(t, respBody["result"].([]map[string]any)[0]["period"], resp.Result.List[0].Period)
}

func TestV5Market_GetInsurance(t *testing.T) {
	param := V5GetInsuranceParam{}

	path := "/v5/market/insurance"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"updatedTime": "1682467200000",
			"list": []map[string]any{
				{
					"coin":    "USDT",
					"symbols": "MERLUSDT,10000000AIDOGEUSDT,ZEUSUSDT",
					"balance": "472565175.36148953",
					"value":   "472629325.5808998",
				},
				{
					"coin":    "USDC",
					"symbols": "",
					"balance": "996049.97239122",
					"value":   "996044.9942383142",
				},
				{
					"coin":    "EOS",
					"symbols": "",
					"balance": "767102.58626542",
					"value":   "833072.7720000001",
				},
				{
					"coin":    "BTC",
					"symbols": "",
					"balance": "47533.89021999",
					"value":   "1418307241.21",
				},
				{
					"coin":    "ADA",
					"symbols": "",
					"balance": "895412.56208743",
					"value":   "372849.5568",
				},
				{
					"coin":    "BIT",
					"symbols": "",
					"balance": "101256.65607912",
					"value":   "51903.8256",
				},
				{
					"coin":    "SOL",
					"symbols": "",
					"balance": "7760.59832427",
					"value":   "101888.8",
				},
				{
					"coin":    "LTC",
					"symbols": "",
					"balance": "909951.79684841",
					"value":   "85062219.48",
				},
				{
					"coin":    "DOT",
					"symbols": "",
					"balance": "1103850.50091492",
					"value":   "6832831.5",
				},
				{
					"coin":    "ETH",
					"symbols": "",
					"balance": "981392.36669191",
					"value":   "1922772648.16",
				},
				{
					"coin":    "XRP",
					"symbols": "",
					"balance": "212730.43859841",
					"value":   "102642.22499999999",
				},
				{
					"coin":    "MANA",
					"symbols": "",
					"balance": "4996881.117703",
					"value":   "2875705.0155",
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

	resp, err := client.V5().Market().GetInsurance(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	testhelper.Compare(t, respBody["result"], resp.Result)
}

func TestV5Market_GetRiskLimit(t *testing.T) {
	param := V5GetRiskLimitParam{
		Category: CategoryV5Linear,
	}

	path := "/v5/market/risk-limit"
	method := http.MethodGet
	status := http.StatusOK
	respBody := map[string]any{
		"result": map[string]any{
			"category": "linear",
			"list": []map[string]any{
				{
					"id":                1,
					"symbol":            "BTCUSDT",
					"mmDeduction":       "",
					"riskLimitValue":    "2000000",
					"maintenanceMargin": "0.005",
					"initialMargin":     "0.01",
					"isLowestRisk":      1,
					"maxLeverage":       "100.00",
				},
				{
					"id":                2,
					"symbol":            "BTCUSDT",
					"mmDeduction":       "10000",
					"riskLimitValue":    "4000000",
					"maintenanceMargin": "0.01",
					"initialMargin":     "0.0175",
					"isLowestRisk":      0,
					"maxLeverage":       "57.14",
				},
			},
			"nextPageCursor": "first%3D10000000AIDOGEUSDT%26last%3DAIOZUSDT",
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

	resp, err := client.V5().Market().GetRiskLimit(param)
	require.NoError(t, err)

	require.NotNil(t, resp)
	testhelper.Compare(t, respBody["result"], resp.Result)
}

func TestV5Market_GetServerTime(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/market/time",
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"timeSecond": "1796871467",
				"timeNano": "1796871467036865224",
				"timeMicro": "1796871467036865"
			},
			"retExtInfo": {},
			"time": 1796871467036
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetServerTime()
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetNewDeliveryPrice(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/new-delivery-price",
		wantQuery: map[string]string{"category": "option", "baseCoin": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"category": "option",
				"list": [
					{
						"deliveryPrice": "111675.89830854",
						"deliveryTime": "1756080000000"
					},
					{
						"deliveryPrice": "114990.41430239",
						"deliveryTime": "1755993600000"
					}
				]
			},
			"retExtInfo": {},
			"time": 1756110714178
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetNewDeliveryPrice(V5GetNewDeliveryPriceParam{
				Category: CategoryV5Option,
				BaseCoin: CoinBTC,
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetLongShortRatio(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/account-ratio",
		wantQuery: map[string]string{"category": "linear", "symbol": "BTCUSDT", "period": "1h", "limit": "2", "startTime": "1696089600000", "endTime": "1696262400000"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"symbol": "BTCUSDT",
						"buyRatio": "0.49",
						"sellRatio": "0.51",
						"timestamp": "1696262400000"
					},
					{
						"symbol": "BTCUSDT",
						"buyRatio": "0.4927",
						"sellRatio": "0.5073",
						"timestamp": "1696258800000"
					}
				],
				"nextPageCursor": "lastid%3D0%26lasttime%3D1696258800"
			},
			"retExtInfo": {},
			"time": 1731567491688
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetLongShortRatio(V5GetLongShortRatioParam{
				Category:  CategoryV5Linear,
				Symbol:    SymbolV5BTCUSDT,
				Period:    Period1h,
				StartTime: new(int64(1696089600000)),
				EndTime:   new(int64(1696262400000)),
				Limit:     new(2),
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetAdlAlert(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/adlAlert",
		wantQuery: map[string]string{"symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"updatedTime": "1757733960000",
				"list": [
					{
						"coin": "USDT",
						"symbol": "BTCUSDT",
						"balance": "92203504694.99632",
						"maxBalance": "92231510324.75948",
						"insurancePnlRatio": "-0.3",
						"pnlRatio": "-0.560973",
						"adlTriggerThreshold": "10000",
						"adlStopRatio": "-0.25"
					}
				]
			},
			"retExtInfo": {},
			"time": 1757734022014
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetAdlAlert(V5GetAdlAlertParam{
				Symbol: new(SymbolV5BTCUSDT),
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetCorporateAction(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/corporate-action",
		wantQuery: map[string]string{"category": "option", "baseCoin": "AAPL"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"category": "option",
						"symbol": "AAPLUSDT",
						"baseCoin": "AAPL",
						"actionType": "ForwardSplit",
						"status": "SUCCESS",
						"effectiveTime": 1788278400000,
						"details": {
							"splitFactor": "4",
							"splitType": "FORWARD",
							"dividendAmountPerShare": "1",
							"dividendCurrency": "1",
							"installmentCount": 1,
							"installmentAmountPerShare": "1",
							"installmentCoin": "1",
							"firstSettlementTimeUtc": 1672222064519,
							"installments": [
								{
									"installmentNo": 1,
									"settlementTimeUtc": 1672222064519,
									"status": "1"
								}
							]
						}
					}
				],
				"nextPageCursor": ""
			},
			"retExtInfo": {},
			"time": 1788300000000
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetCorporateAction(V5GetCorporateActionParam{
				Category: new(CategoryV5Option),
				BaseCoin: new(Coin("AAPL")),
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetFeeGroupInfo(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/fee-group-info",
		wantQuery: map[string]string{"productType": "contract"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"groupName": "Innovation-Zone",
						"weightingFactor": 1,
						"symbolsNumbers": 121,
						"symbols": [
							"JELLYJELLYUSDT",
							"TACUSDT",
							"ZKPUSDT"
						],
						"feeRates": {
							"pro": [
								{
									"level": "Pro 1",
									"takerFeeRate": "0.00032",
									"makerFeeRate": "0"
								},
								{
									"level": "Pro 2",
									"takerFeeRate": "0.00032",
									"makerFeeRate": "0"
								}
							],
							"marketMaker": [
								{
									"level": "MM 1",
									"makerRebate": "-0.000025",
									"rpiMakerRebate": "0"
								},
								{
									"level": "MM 2",
									"makerRebate": "-0.00005",
									"rpiMakerRebate": "0"
								}
							]
						},
						"updateTime": "1781605234098"
					},
					{
						"groupName": "Pre-listing",
						"weightingFactor": 1,
						"symbolsNumbers": 4,
						"symbols": [
							"ANTHROPICUSDT",
							"MOONSHOTUSDT",
							"BPUSDT"
						],
						"feeRates": {
							"pro": [
								{
									"level": "Pro 1",
									"takerFeeRate": "0.00032",
									"makerFeeRate": "0"
								},
								{
									"level": "Pro 2",
									"takerFeeRate": "0.00032",
									"makerFeeRate": "0"
								}
							],
							"marketMaker": [
								{
									"level": "MM 1",
									"makerRebate": "-0.000025",
									"rpiMakerRebate": "0"
								},
								{
									"level": "MM 2",
									"makerRebate": "-0.00005",
									"rpiMakerRebate": "0"
								}
							]
						},
						"updateTime": "1781605234098"
					}
				]
			},
			"retExtInfo": {},
			"time": 1787900967496
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetFeeGroupInfo(V5GetFeeGroupInfoParam{
				ProductType: "contract",
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetIndexPriceComponents(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/index-price-components",
		wantQuery: map[string]string{"indexName": "1000BTTUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"indexName": "1000BTTUSDT",
				"lastPrice": "0.0006496",
				"updateTime": "1758182745072",
				"components": [
					{
						"exchange": "GateIO",
						"spotPair": "BTT_USDT",
						"equivalentPrice": "0.0006485",
						"multiplier": "1000",
						"price": "0.0006485",
						"weight": "0.1383220862762299"
					},
					{
						"exchange": "Bybit",
						"spotPair": "BTTUSDT",
						"equivalentPrice": "0.0006502",
						"multiplier": "1000",
						"price": "0.0006502",
						"weight": "0.0407528429737999"
					}
				]
			},
			"retExtInfo": {},
			"time": 1758182745621
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetIndexPriceComponents(V5GetIndexPriceComponentsParam{
				IndexName: "1000BTTUSDT",
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetInstrumentSummary(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/instrument-summary",
		wantQuery: map[string]string{"category": "linear"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"category": "linear",
				"list": [
					{
						"symbol": "0GUSDT",
						"symbolType": "",
						"displayName": "0GUSDT",
						"baseCoin": "0G",
						"settleCoin": "USDT",
						"fullName": "0G",
						"marketRegion": "",
						"underlyingTicker": "",
						"qtyStep": "0.1",
						"tickSize": "0.0001",
						"priceIndex": "",
						"deliveryTime": "0"
					}
				],
				"nextPageCursor": "first%3D0GUSDT%26last%3DMYXUSDT"
			},
			"retExtInfo": {},
			"time": 1791944863432
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetInstrumentSummary(V5GetInstrumentSummaryParam{
				Category: CategoryV5Linear,
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetOptionBaseCoins(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/option-base-coins",
		wantQuery: map[string]string{"underlyingType": "0,2"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"baseCoin": "BTC",
						"quoteCoin": "USDT",
						"settleCoin": "USDT",
						"optionShowName": "BTC-Options",
						"optionOnlineTime": 1739952000000,
						"hasSymbol": 1,
						"underlyingType": 0
					},
					{
						"baseCoin": "SPCX",
						"quoteCoin": "USDT",
						"settleCoin": "USDT",
						"optionShowName": "SPCX-Options",
						"optionOnlineTime": 1789675200000,
						"hasSymbol": 1,
						"underlyingType": 2
					}
				]
			},
			"retExtInfo": {},
			"time": 1790055708162
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetOptionBaseCoins(V5GetOptionBaseCoinsParam{
				UnderlyingType: []int{0, 2},
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetOrderPriceLimit(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/market/price-limit",
		wantQuery: map[string]string{"category": "linear", "symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"symbol": "BTCUSDT",
				"buyLmt": "105878.10",
				"sellLmt": "103781.60",
				"ts": "1750302284491"
			},
			"retExtInfo": {},
			"time": 1750302285376
		}`,
		public: true,
		call: func(s V5ServiceI) (any, error) {
			res, err := s.Market().GetOrderPriceLimit(V5GetOrderPriceLimitParam{
				Symbol:   SymbolV5BTCUSDT,
				Category: new(CategoryV5Linear),
			})
			if err != nil {
				return nil, err
			}

			return res.Result, nil
		},
	}.run(t)
}

func TestV5Market_GetFullOrderbook(t *testing.T) {
	url, got := newV5CaptureServer(t, "/v5/market/full_orderbook", `{
		"retCode": 0,
		"retMsg": "OK",
		"result": {
			"s": "BTCUSDT",
			"a": [["62998.2", "0.198738"], ["62998.3", "0.088547"]],
			"b": [["62998.1", "0.396837"]],
			"ts": 1784103578352,
			"u": 439925,
			"seq": 2164890076,
			"cts": 1784103578350
		},
		"retExtInfo": {},
		"time": 1784103579732
	}`)

	resp, err := NewTestClient().WithBaseURL(url).V5().Market().GetFullOrderbook(V5GetFullOrderbookParam{
		Category: CategoryV5Spot,
		Symbol:   SymbolV5BTCUSDT,
	})
	require.NoError(t, err)

	assert.Equal(t, map[string]string{"category": "spot", "symbol": "BTCUSDT"}, got.Query)
	assert.Equal(t, V5GetOrderbookResult{
		Symbol: SymbolV5BTCUSDT,
		Asks: V5GetOrderbookBidAsks{
			{Price: "62998.2", Quantity: "0.198738"},
			{Price: "62998.3", Quantity: "0.088547"},
		},
		Bids:                    V5GetOrderbookBidAsks{{Price: "62998.1", Quantity: "0.396837"}},
		Timestamp:               1784103578352,
		UpdateID:                439925,
		Seq:                     2164890076,
		MatchingEngineTimestamp: 1784103578350,
	}, resp.Result)
}
