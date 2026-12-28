package bybit

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5Order_CreateOrder(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		price := "10000.0"
		param := V5CreateOrderParam{
			Category:  CategoryV5Spot,
			Symbol:    SymbolV5BTCUSDT,
			Side:      SideBuy,
			OrderType: OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		}

		path := "/v5/order/create"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     "1358868270414852352",
				"orderLinkId": "1676725721103693",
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

		resp, err := client.V5().Order().CreateOrder(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})

	t.Run("success with slippage tolerance", func(t *testing.T) {
		slippageToleranceType := SlippageToleranceTypePercent
		slippageTolerance := "0.5"
		param := V5CreateOrderParam{
			Category:              CategoryV5Spot,
			Symbol:                SymbolV5BTCUSDT,
			Side:                  SideBuy,
			OrderType:             OrderTypeMarket,
			Qty:                   "0.01",
			SlippageToleranceType: &slippageToleranceType,
			SlippageTolerance:     &slippageTolerance,
		}

		path := "/v5/order/create"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     "1358868270414852353",
				"orderLinkId": "1676725721103694",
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

		resp, err := client.V5().Order().CreateOrder(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})

	t.Run("reduce only is sent as reduceOnly", func(t *testing.T) {
		reduceOnly := true
		param := V5CreateOrderParam{
			Category:   CategoryV5Linear,
			Symbol:     SymbolV5BTCUSDT,
			Side:       SideSell,
			OrderType:  OrderTypeMarket,
			Qty:        "0.01",
			ReduceOnly: &reduceOnly,
		}

		var reqBody map[string]interface{}
		server, teardown := testhelper.NewServer(func(mux *http.ServeMux) {
			mux.HandleFunc("/v5/order/create", func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&reqBody))
				_, _ = w.Write([]byte(`{"result":{}}`))
			})
		})
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		_, err := client.V5().Order().CreateOrder(param)
		require.NoError(t, err)

		assert.Equal(t, true, reqBody["reduceOnly"])
		assert.NotContains(t, reqBody, "reduce_only")
	})

	t.Run("authentication required", func(t *testing.T) {
		price := "10000.0"
		param := V5CreateOrderParam{
			Category:  CategoryV5Spot,
			Symbol:    SymbolV5BTCUSDT,
			Side:      SideBuy,
			OrderType: OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		}

		path := "/v5/order/create"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     "1358868270414852352",
				"orderLinkId": "1676725721103693",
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

		_, err = client.V5().Order().CreateOrder(param)
		assert.Error(t, err)
	})
}

func TestV5Order_AmendOrder(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		orderID := "1358868270414852352"
		price := "10000.0"
		param := V5AmendOrderParam{
			Category: CategoryV5Spot,
			Symbol:   SymbolV5BTCUSDT,
			OrderID:  &orderID,
			Price:    &price,
		}

		path := "/v5/order/amend"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     "28902376-ea8a-46d8-b440-5db48dfdf467",
				"orderLinkId": "",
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

		resp, err := client.V5().Order().AmendOrder(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		orderID := "1358868270414852352"
		price := "10000.0"
		param := V5AmendOrderParam{
			Category: CategoryV5Spot,
			Symbol:   SymbolV5BTCUSDT,
			OrderID:  &orderID,
			Price:    &price,
		}

		path := "/v5/order/amend"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     "28902376-ea8a-46d8-b440-5db48dfdf467",
				"orderLinkId": "",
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

		_, err = client.V5().Order().AmendOrder(param)
		assert.Error(t, err)
	})
}

func TestV5Order_CancelOrder(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		orderID := "1358868270414852352"
		param := V5CancelOrderParam{
			Category: CategoryV5Spot,
			Symbol:   SymbolV5BTCUSDT,
			OrderID:  &orderID,
		}

		path := "/v5/order/cancel"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     orderID,
				"orderLinkId": "1676725721103693",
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

		resp, err := client.V5().Order().CancelOrder(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		orderID := "1358868270414852352"
		param := V5CancelOrderParam{
			Category: CategoryV5Spot,
			Symbol:   SymbolV5BTCUSDT,
			OrderID:  &orderID,
		}

		path := "/v5/order/cancel"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"orderId":     orderID,
				"orderLinkId": "1676725721103693",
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

		_, err = client.V5().Order().CancelOrder(param)
		assert.Error(t, err)
	})
}

func TestV5Order_GetOpenOrders(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetOpenOrdersParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/order/realtime"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":            "ETHUSDT",
						"orderType":         "Limit",
						"orderLinkId":       "1672217748277652",
						"parentOrderLinkId": "",
						"blockTradeId":      "",
						"isPLP":             false,
						"createType":        "",
						"marketUnit":        "",
						"tpslMode":          "",
						"ocoTriggerBy":      "",
						"tpLimitPrice":      "",
						"slLimitPrice":      "",
						"basePrice":         "",
						"placeType":         "",
						"smpType":           "None",
						"smpGroup":          "0",
						"smpOrderId":        "",
						"cumFeeDetail": map[string]string{
							"MNT": "0.0024",
						},
						"orderId":               "1321052653536515584",
						"cancelType":            "UNKNOWN",
						"avgPrice":              "",
						"stopOrderType":         "tpslOrder",
						"lastPriceOnCreated":    "",
						"orderStatus":           "Cancelled",
						"takeProfit":            "",
						"cumExecValue":          "0",
						"triggerDirection":      0,
						"isLeverage":            "0",
						"rejectReason":          "",
						"price":                 "1000",
						"orderIv":               "",
						"createdTime":           "1672217748287",
						"tpTriggerBy":           "",
						"positionIdx":           0,
						"timeInForce":           "GTC",
						"leavesValue":           "500",
						"updatedTime":           "1672217748287",
						"side":                  "Buy",
						"triggerPrice":          "1500",
						"cumExecFee":            "0",
						"leavesQty":             "0",
						"slTriggerBy":           "",
						"closeOnTrigger":        false,
						"cumExecQty":            "0",
						"reduceOnly":            false,
						"qty":                   "0.5",
						"stopLoss":              "",
						"triggerBy":             "1192.5",
						"slippageTolerance":     "",
						"slippageToleranceType": "",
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

		resp, err := client.V5().Order().GetOpenOrders(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetOpenOrdersParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/order/realtime"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":                "ETHUSDT",
						"orderType":             "Limit",
						"orderLinkId":           "1672217748277652",
						"orderId":               "1321052653536515584",
						"cancelType":            "UNKNOWN",
						"avgPrice":              "",
						"stopOrderType":         "tpslOrder",
						"lastPriceOnCreated":    "",
						"orderStatus":           "Cancelled",
						"takeProfit":            "",
						"cumExecValue":          "0",
						"triggerDirection":      0,
						"isLeverage":            "0",
						"rejectReason":          "",
						"price":                 "1000",
						"orderIv":               "",
						"createdTime":           "1672217748287",
						"tpTriggerBy":           "",
						"positionIdx":           0,
						"timeInForce":           "GTC",
						"leavesValue":           "500",
						"updatedTime":           "1672217748287",
						"side":                  "Buy",
						"triggerPrice":          "1500",
						"cumExecFee":            "0",
						"leavesQty":             "0",
						"slTriggerBy":           "",
						"closeOnTrigger":        false,
						"cumExecQty":            "0",
						"reduceOnly":            false,
						"qty":                   "0.5",
						"stopLoss":              "",
						"triggerBy":             "1192.5",
						"slippageTolerance":     "",
						"slippageToleranceType": "",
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

		_, err = client.V5().Order().GetOpenOrders(param)
		assert.Error(t, err)
	})
}

func TestV5Order_GetHistoryOrders(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetHistoryOrdersParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/order/history"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":            "ETHUSDT",
						"orderType":         "Limit",
						"orderLinkId":       "1672217748277652",
						"parentOrderLinkId": "",
						"blockTradeId":      "",
						"isPLP":             false,
						"createType":        "",
						"marketUnit":        "",
						"tpslMode":          "",
						"ocoTriggerBy":      "",
						"tpLimitPrice":      "",
						"slLimitPrice":      "",
						"basePrice":         "",
						"placeType":         "",
						"smpType":           "None",
						"smpGroup":          "0",
						"smpOrderId":        "",
						"cumFeeDetail": map[string]string{
							"MNT": "0.0024",
						},
						"rpiTakerAccess":        true,
						"rpiMatchedQty":         "0.001",
						"orderId":               "1321052653536515584",
						"cancelType":            "UNKNOWN",
						"avgPrice":              "",
						"stopOrderType":         "tpslOrder",
						"lastPriceOnCreated":    "",
						"orderStatus":           "Cancelled",
						"takeProfit":            "",
						"cumExecValue":          "0",
						"triggerDirection":      0,
						"isLeverage":            "0",
						"rejectReason":          "",
						"price":                 "1000",
						"orderIv":               "",
						"createdTime":           "1672217748287",
						"tpTriggerBy":           "",
						"positionIdx":           0,
						"timeInForce":           "GTC",
						"leavesValue":           "500",
						"updatedTime":           "1672217748287",
						"side":                  "Buy",
						"triggerPrice":          "1500",
						"cumExecFee":            "0",
						"leavesQty":             "0",
						"slTriggerBy":           "",
						"closeOnTrigger":        false,
						"cumExecQty":            "0",
						"reduceOnly":            false,
						"qty":                   "0.5",
						"stopLoss":              "",
						"triggerBy":             "1192.5",
						"slippageTolerance":     "Percent",
						"slippageToleranceType": "0.5",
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

		resp, err := client.V5().Order().GetHistoryOrders(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetHistoryOrdersParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/order/history"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":                "ETHUSDT",
						"orderType":             "Limit",
						"orderLinkId":           "1672217748277652",
						"orderId":               "1321052653536515584",
						"cancelType":            "UNKNOWN",
						"avgPrice":              "",
						"stopOrderType":         "tpslOrder",
						"lastPriceOnCreated":    "",
						"orderStatus":           "Cancelled",
						"takeProfit":            "",
						"cumExecValue":          "0",
						"triggerDirection":      0,
						"isLeverage":            "0",
						"rejectReason":          "",
						"price":                 "1000",
						"orderIv":               "",
						"createdTime":           "1672217748287",
						"tpTriggerBy":           "",
						"positionIdx":           0,
						"timeInForce":           "GTC",
						"leavesValue":           "500",
						"updatedTime":           "1672217748287",
						"side":                  "Buy",
						"triggerPrice":          "1500",
						"cumExecFee":            "0",
						"leavesQty":             "0",
						"slTriggerBy":           "",
						"closeOnTrigger":        false,
						"cumExecQty":            "0",
						"reduceOnly":            false,
						"qty":                   "0.5",
						"stopLoss":              "",
						"triggerBy":             "1192.5",
						"slippageTolerance":     "Percent",
						"slippageToleranceType": "0.5",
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

		_, err = client.V5().Order().GetHistoryOrders(param)
		assert.Error(t, err)
	})
}

func TestV5Order_CancelAllOrders(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		t.Run("linear", func(t *testing.T) {
			symbol := SymbolV5BTCUSDT
			param := V5CancelAllOrdersParam{
				Category: CategoryV5Linear,
				Symbol:   &symbol,
			}

			path := "/v5/order/cancel-all"
			method := http.MethodPost
			status := http.StatusOK
			respBody := map[string]interface{}{
				"result": map[string]interface{}{
					"list": []map[string]interface{}{
						{
							"orderId":     "f6a73e1f-39b5-4dee-af21-1460b2e3b27c",
							"orderLinkId": "a001",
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

			resp, err := client.V5().Order().CancelAllOrders(param)
			require.NoError(t, err)

			require.NotNil(t, resp)
			testhelper.Compare(t, respBody["result"], resp.Result.LinearInverseOption)
		})
		t.Run("spot", func(t *testing.T) {
			param := V5CancelAllOrdersParam{
				Category: CategoryV5Spot,
			}

			path := "/v5/order/cancel-all"
			method := http.MethodPost
			status := http.StatusOK
			respBody := map[string]interface{}{
				"result": map[string]interface{}{
					"success": "1",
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

			resp, err := client.V5().Order().CancelAllOrders(param)
			require.NoError(t, err)

			require.NotNil(t, resp)
			testhelper.Compare(t, respBody["result"], resp.Result.Spot)
		})
	})
	t.Run("authentication required", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5CancelAllOrdersParam{
			Category: CategoryV5Spot,
			Symbol:   &symbol,
		}

		path := "/v5/order/cancel-all"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"success": "1",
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

		_, err = client.V5().Order().CancelAllOrders(param)
		assert.Error(t, err)
	})
}

func TestV5Order_CancelAllOrders_OrderFilter(t *testing.T) {
	symbol := SymbolV5BTCUSDT

	for _, tt := range []struct {
		name     string
		category CategoryV5
		filter   OrderFilter
		wantErr  bool
	}{
		{name: "linear order", category: CategoryV5Linear, filter: "Order"},
		{name: "linear stop order", category: CategoryV5Linear, filter: "StopOrder"},
		{name: "inverse open order", category: CategoryV5Inverse, filter: "OpenOrder"},
		{name: "linear tpsl order", category: CategoryV5Linear, filter: "tpslOrder", wantErr: true},
		{name: "option order", category: CategoryV5Option, filter: "Order"},
		{name: "option stop order", category: CategoryV5Option, filter: "StopOrder"},
		{name: "option open order", category: CategoryV5Option, filter: "OpenOrder", wantErr: true},
		{name: "spot tpsl order", category: CategoryV5Spot, filter: "tpslOrder"},
		{name: "spot oco order", category: CategoryV5Spot, filter: "OcoOrder"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			url, got := newV5CaptureServer(t, "/v5/order/cancel-all", `{"result":{"list":[],"success":"1"}}`)

			_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").
				V5().Order().CancelAllOrders(V5CancelAllOrdersParam{
				Category:    tt.category,
				Symbol:      &symbol,
				OrderFilter: &tt.filter,
			})
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.JSONEq(t, `{"category":"`+string(tt.category)+`","symbol":"BTCUSDT","orderFilter":"`+string(tt.filter)+`"}`, got.Body)
		})
	}
}

func TestV5Order_CancelAllOrders_StopOrderType(t *testing.T) {
	url, got := newV5CaptureServer(t, "/v5/order/cancel-all", `{"result":{"list":[],"success":"1"}}`)

	_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Order().CancelAllOrders(V5CancelAllOrdersParam{
		Category:      CategoryV5Linear,
		SettleCoin:    testhelper.Ptr(CoinUSDT),
		OrderFilter:   testhelper.Ptr(OrderFilterStopOrder),
		StopOrderType: testhelper.Ptr(StopOrderTypeV5Stop),
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"category":"linear","settleCoin":"USDT","orderFilter":"StopOrder","stopOrderType":"Stop"}`, got.Body)
}

func TestV5Order_CreateOrder_TimeInForce(t *testing.T) {
	for want, timeInForce := range map[string]TimeInForce{
		"GTC":      TimeInForceGTC,
		"IOC":      TimeInForceIOC,
		"FOK":      TimeInForceFOK,
		"PostOnly": TimeInForcePostOnly,
		"RPI":      TimeInForceRPI,
	} {
		t.Run(want, func(t *testing.T) {
			url, got := newV5CaptureServer(t, "/v5/order/create", `{"result":{}}`)

			_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Order().CreateOrder(V5CreateOrderParam{
				Category:    CategoryV5Linear,
				Symbol:      SymbolV5BTCUSDT,
				Side:        SideBuy,
				OrderType:   OrderTypeLimit,
				Qty:         "0.01",
				Price:       testhelper.Ptr("10000"),
				TimeInForce: testhelper.Ptr(timeInForce),
			})
			require.NoError(t, err)

			var body map[string]interface{}
			require.NoError(t, json.Unmarshal([]byte(got.Body), &body))
			assert.Equal(t, want, body["timeInForce"])
		})
	}
}

func TestV5Order_GetHistoryOrders_Status(t *testing.T) {
	const respBody = `{"result":{"category":"linear","nextPageCursor":"","list":[]}}`

	for _, tt := range []struct {
		name  string
		param V5GetHistoryOrdersParam
		want  map[string]string
	}{
		{
			name:  "one status",
			param: V5GetHistoryOrdersParam{Category: CategoryV5Linear, OrderStatus: testhelper.Ptr(OrderStatusCancelled)},
			want:  map[string]string{"category": "linear", "orderStatus": "Cancelled"},
		},
		{
			name:  "several statuses",
			param: V5GetHistoryOrdersParam{Category: CategoryV5Linear, OrderStatuses: []OrderStatus{OrderStatusFilled, OrderStatusCancelled, OrderStatusRejected}},
			want:  map[string]string{"category": "linear", "orderStatus": "Filled,Cancelled,Rejected"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			url, got := newV5CaptureServer(t, "/v5/order/history", respBody)

			_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Order().GetHistoryOrders(tt.param)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.Query)
		})
	}

	t.Run("both params", func(t *testing.T) {
		_, err := NewTestClient().WithAuth("test", "test").V5().Order().GetHistoryOrders(V5GetHistoryOrdersParam{
			Category:      CategoryV5Linear,
			OrderStatus:   testhelper.Ptr(OrderStatusFilled),
			OrderStatuses: []OrderStatus{OrderStatusCancelled},
		})
		assert.ErrorContains(t, err, "can not be used together")
	})
}
