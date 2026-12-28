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

func TestV5Order_BatchCreateOrder(t *testing.T) {
	v5EndpointTest{
		method: http.MethodPost,
		path:   "/v5/order/create-batch",
		wantBody: `{
			"category": "spot",
			"request": [
				{"symbol": "BTCUSDT", "side": "Buy", "orderType": "Limit", "isLeverage": 0, "qty": "0.05", "price": "30000", "timeInForce": "GTC", "orderLinkId": "spot-btc-03"},
				{"symbol": "ATOMUSDT", "side": "Sell", "orderType": "Limit", "isLeverage": 0, "qty": "2", "price": "12", "timeInForce": "GTC", "orderLinkId": "spot-atom-03"}
			]
		}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{"category": "spot", "symbol": "BTCUSDT", "orderId": "1666800494330512128", "orderLinkId": "spot-btc-03", "createAt": "1713434102752"},
					{"category": "spot", "symbol": "ATOMUSDT", "orderId": "1666800494330512129", "orderLinkId": "spot-atom-03", "createAt": "1713434102752"}
				]
			},
			"retExtInfo": {"list": [{"code": 0, "msg": "OK"}, {"code": 0, "msg": "OK"}]},
			"time": 1713434102753
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().BatchCreateOrder(V5BatchCreateOrderParam{
				Category: CategoryV5Spot,
				Request: []V5BatchCreateOrderItem{
					{
						Symbol:      SymbolV5BTCUSDT,
						Side:        SideBuy,
						OrderType:   OrderTypeLimit,
						IsLeverage:  testhelper.Ptr(IsLeverageFalse),
						Qty:         "0.05",
						Price:       testhelper.Ptr("30000"),
						TimeInForce: testhelper.Ptr(TimeInForceGTC),
						OrderLinkID: testhelper.Ptr("spot-btc-03"),
					},
					{
						Symbol:      SymbolV5("ATOMUSDT"),
						Side:        SideSell,
						OrderType:   OrderTypeLimit,
						IsLeverage:  testhelper.Ptr(IsLeverageFalse),
						Qty:         "2",
						Price:       testhelper.Ptr("12"),
						TimeInForce: testhelper.Ptr(TimeInForceGTC),
						OrderLinkID: testhelper.Ptr("spot-atom-03"),
					},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, res.RetExtInfo.Err()
		},
	}.run(t)
}

func TestV5Order_BatchAmendOrder(t *testing.T) {
	v5EndpointTest{
		method: http.MethodPost,
		path:   "/v5/order/amend-batch",
		wantBody: `{
			"category": "option",
			"request": [
				{"symbol": "ETH-30DEC22-500-C", "orderIv": "6.8", "orderId": "b551f227-7059-4fb5-a6a6-699c04dbd2f2"},
				{"symbol": "ETH-30DEC22-700-C", "price": "650", "orderId": "fa6a595f-1a57-483f-b9d3-30e9c8235a52"}
			]
		}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{"category": "option", "symbol": "ETH-30DEC22-500-C", "orderId": "b551f227-7059-4fb5-a6a6-699c04dbd2f2", "orderLinkId": ""},
					{"category": "option", "symbol": "ETH-30DEC22-700-C", "orderId": "fa6a595f-1a57-483f-b9d3-30e9c8235a52", "orderLinkId": ""}
				]
			},
			"retExtInfo": {"list": [{"code": 0, "msg": "OK"}, {"code": 0, "msg": "OK"}]},
			"time": 1672222808060
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().BatchAmendOrder(V5BatchAmendOrderParam{
				Category: CategoryV5Option,
				Request: []V5BatchAmendOrderItem{
					{
						Symbol:  SymbolV5("ETH-30DEC22-500-C"),
						OrderIv: testhelper.Ptr("6.8"),
						OrderID: testhelper.Ptr("b551f227-7059-4fb5-a6a6-699c04dbd2f2"),
					},
					{
						Symbol:  SymbolV5("ETH-30DEC22-700-C"),
						Price:   testhelper.Ptr("650"),
						OrderID: testhelper.Ptr("fa6a595f-1a57-483f-b9d3-30e9c8235a52"),
					},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, res.RetExtInfo.Err()
		},
	}.run(t)
}

func TestV5Order_BatchCancelOrder(t *testing.T) {
	const respBody = `{
		"retCode": 0,
		"retMsg": "OK",
		"result": {
			"list": [
				{"category": "spot", "symbol": "BTCUSDT", "orderId": "1666800494330512128", "orderLinkId": "spot-btc-03"},
				{"category": "spot", "symbol": "ATOMUSDT", "orderId": "", "orderLinkId": "1666800494330512129"}
			]
		},
		"retExtInfo": {"list": [{"code": 0, "msg": "OK"}, {"code": 170213, "msg": "Order does not exist."}]},
		"time": 1713434299047
	}`
	param := V5BatchCancelOrderParam{
		Category: CategoryV5Spot,
		Request: []V5BatchCancelOrderItem{
			{Symbol: SymbolV5BTCUSDT, OrderID: testhelper.Ptr("1666800494330512128")},
			{Symbol: SymbolV5("ATOMUSDT"), OrderLinkID: testhelper.Ptr("1666800494330512129")},
		},
	}

	v5EndpointTest{
		method: http.MethodPost,
		path:   "/v5/order/cancel-batch",
		wantBody: `{
			"category": "spot",
			"request": [
				{"symbol": "BTCUSDT", "orderId": "1666800494330512128"},
				{"symbol": "ATOMUSDT", "orderLinkId": "1666800494330512129"}
			]
		}`,
		respBody: respBody,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().BatchCancelOrder(param)
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)

	t.Run("rejected order", func(t *testing.T) {
		url, _ := newV5CaptureServer(t, "/v5/order/cancel-batch", respBody)

		res, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Order().BatchCancelOrder(param)
		require.NoError(t, err)
		require.Len(t, res.RetExtInfo.List, 2)
		assert.NoError(t, res.RetExtInfo.List[0].Err())

		var orderErr *ErrorResponse
		require.ErrorAs(t, res.RetExtInfo.List[1].Err(), &orderErr)
		assert.Equal(t, 170213, orderErr.RetCode)

		orderErr = nil
		require.ErrorAs(t, res.RetExtInfo.Err(), &orderErr)
		assert.Equal(t, "Order does not exist.", orderErr.RetMsg)
		assert.ErrorContains(t, res.RetExtInfo.Err(), "order 1")
	})
}

func TestV5Order_BatchValidation(t *testing.T) {
	order := NewTestClient().WithAuth("test", "test").V5().Order()
	id := testhelper.Ptr("1")

	for _, tt := range []struct {
		category CategoryV5
		limit    int
	}{
		{CategoryV5Option, 5},
		{CategoryV5Linear, 20},
		{CategoryV5Inverse, 20},
		{CategoryV5Spot, 10},
	} {
		t.Run(string(tt.category), func(t *testing.T) {
			assert.NoError(t, V5BatchCreateOrderParam{Category: tt.category, Request: make([]V5BatchCreateOrderItem, tt.limit)}.validate())

			_, err := order.BatchCreateOrder(V5BatchCreateOrderParam{Category: tt.category, Request: make([]V5BatchCreateOrderItem, tt.limit+1)})
			assert.ErrorContains(t, err, "the limit for")
			_, err = order.BatchAmendOrder(V5BatchAmendOrderParam{Category: tt.category, Request: make([]V5BatchAmendOrderItem, tt.limit+1)})
			assert.ErrorContains(t, err, "the limit for")
			_, err = order.BatchCancelOrder(V5BatchCancelOrderParam{Category: tt.category, Request: make([]V5BatchCancelOrderItem, tt.limit+1)})
			assert.ErrorContains(t, err, "the limit for")
		})
	}

	t.Run("no orders", func(t *testing.T) {
		_, err := order.BatchCreateOrder(V5BatchCreateOrderParam{Category: CategoryV5Spot})
		assert.ErrorContains(t, err, "at least one order")
	})
	t.Run("no category", func(t *testing.T) {
		_, err := order.BatchCreateOrder(V5BatchCreateOrderParam{Request: make([]V5BatchCreateOrderItem, 1)})
		assert.ErrorContains(t, err, "unsupported category")
	})
	t.Run("no order id", func(t *testing.T) {
		_, err := order.BatchAmendOrder(V5BatchAmendOrderParam{Category: CategoryV5Spot, Request: []V5BatchAmendOrderItem{{OrderID: id}, {}}})
		assert.ErrorContains(t, err, "order 1: orderId or orderLinkId")
		_, err = order.BatchCancelOrder(V5BatchCancelOrderParam{Category: CategoryV5Spot, Request: []V5BatchCancelOrderItem{{OrderID: id}, {}}})
		assert.ErrorContains(t, err, "order 1: orderId or orderLinkId")
	})
	t.Run("orderIv is for option only", func(t *testing.T) {
		_, err := order.BatchAmendOrder(V5BatchAmendOrderParam{Category: CategoryV5Linear, Request: []V5BatchAmendOrderItem{{OrderID: id, OrderIv: id}}})
		assert.ErrorContains(t, err, "orderIv is for option only")
	})
}

func TestV5Order_PreCheckOrder(t *testing.T) {
	v5EndpointTest{
		method: http.MethodPost,
		path:   "/v5/order/pre-check",
		wantBody: `{
			"category": "linear", "symbol": "BTCUSDT", "side": "Sell", "orderType": "Limit", "qty": "1", "price": "30000",
			"timeInForce": "GTC", "positionIdx": 0, "orderLinkId": "usdt-test-02", "reduceOnly": true
		}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"orderId": "24920bdb-4019-4e37-ad1c-876e3a855ac3",
				"orderLinkId": "test129",
				"preImrE4": "30",
				"preMmrE4": "21",
				"postImrE4": "357",
				"postMmrE4": "294"
			},
			"retExtInfo": {},
			"time": 1749541599589
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().PreCheckOrder(V5CreateOrderParam{
				Category:    CategoryV5Linear,
				Symbol:      SymbolV5BTCUSDT,
				Side:        SideSell,
				OrderType:   OrderTypeLimit,
				Qty:         "1",
				Price:       testhelper.Ptr("30000"),
				TimeInForce: testhelper.Ptr(TimeInForceGTC),
				PositionIdx: testhelper.Ptr(PositionIdxOneWay),
				OrderLinkID: testhelper.Ptr("usdt-test-02"),
				ReduceOnly:  testhelper.Ptr(true),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Order_GetSpotBorrowQuota(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/order/spot-borrow-check",
		wantQuery: map[string]string{"category": "spot", "symbol": "BTCUSDT", "side": "Buy"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"symbol": "BTCUSDT",
				"maxTradeQty": "6.6065",
				"side": "Buy",
				"spotMaxTradeAmount": "9004.75628594",
				"maxTradeAmount": "218014.01330797",
				"borrowCoin": "USDT",
				"spotMaxTradeQty": "0.2728"
			},
			"retExtInfo": {},
			"time": 1698895841534
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().GetSpotBorrowQuota(V5GetSpotBorrowQuotaParam{
				Category: CategoryV5Spot,
				Symbol:   SymbolV5BTCUSDT,
				Side:     SideBuy,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Order_SetDisconnectCancelAll(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/order/disconnected-cancel-all",
		wantBody: `{"product": "SPOT", "timeWindow": 40}`,
		respBody: `{"retCode": 0, "retMsg": "success"}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Order().SetDisconnectCancelAll(V5SetDisconnectCancelAllParam{
				TimeWindow: 40,
				Product:    testhelper.Ptr(DcpProductV5Spot),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)

	for _, timeWindow := range []int{0, 2, 301} {
		_, err := NewTestClient().WithAuth("test", "test").V5().Order().SetDisconnectCancelAll(V5SetDisconnectCancelAllParam{TimeWindow: timeWindow})
		assert.ErrorContains(t, err, "timeWindow must be from 3 to 300 seconds")
	}
}
