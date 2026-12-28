package bybit

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5Position_GetPositionInfo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetPositionInfoParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/position/list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":                 "BTCUSDT",
						"breakEvenPrice":         "93556.73034991",
						"positionIMByMp":         "0.00010923",
						"positionMMByMp":         "0.0000015",
						"sessionAvgPrice":        "",
						"delta":                  "",
						"gamma":                  "",
						"vega":                   "",
						"theta":                  "",
						"netDeltaRatio":          "",
						"openTime":               1735113600000,
						"leverage":               "1",
						"avgPrice":               "0",
						"liqPrice":               "",
						"riskLimitValue":         "6000000",
						"takeProfit":             "",
						"positionValue":          "",
						"tpslMode":               "Full",
						"riskId":                 3,
						"trailingStop":           "0",
						"unrealisedPnl":          "",
						"curRealisedPnl":         "2.23",
						"markPrice":              "43577.97",
						"cumRealisedPnl":         "-1618.71655122",
						"adlRankIndicator":       0,
						"isReduceOnly":           false,
						"mmrSysUpdatedTime":      "",
						"leverageSysUpdatedTime": "",
						"positionMM":             "0",
						"positionBalance":        "0",
						"createdTime":            "1677287853003",
						"updatedTime":            "1691735404177",
						"seq":                    8093271558,
						"positionIdx":            0,
						"positionIM":             "0",
						"side":                   "",
						"bustPrice":              "",
						"size":                   "0",
						"positionStatus":         "Normal",
						"stopLoss":               "",
						"tradeMode":              0,
						"autoAddMargin":          0,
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

		resp, err := client.V5().Position().GetPositionInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		symbol := SymbolV5BTCUSDT
		param := V5GetPositionInfoParam{
			Category: CategoryV5Linear,
			Symbol:   &symbol,
		}

		path := "/v5/position/list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "",
				"list": []map[string]interface{}{
					{
						"symbol":         "BTCUSDT",
						"leverage":       "2",
						"avgPrice":       "22714",
						"liqPrice":       "0.10",
						"riskLimitValue": "2000000",
						"takeProfit":     "0.00",
						"positionValue":  "22.714",
						"tpslMode":       "Full",
						"riskId":         1,
						"trailingStop":   "0.00",
						"unrealisedPnl":  "1.90344",
						"markPrice":      "24617.44",
						"cumRealisedPnl": "-592.751693",
						"positionMM":     "0.0000005",
						"createdTime":    "1637760408825",
						"positionIdx":    1,
						"positionIM":     "0.22714",
						"updatedTime":    "1676678400081",
						"side":           "Buy",
						"bustPrice":      "0.10",
						"size":           "0.001",
						"positionStatus": "Normal",
						"stopLoss":       "0.00",
						"tradeMode":      0,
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

		_, err = client.V5().Position().GetPositionInfo(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SetLeverage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5SetLeverageParam{
			Category:     CategoryV5Linear,
			Symbol:       SymbolV5BTCUSDT,
			BuyLeverage:  "0",
			SellLeverage: "0",
		}

		path := "/v5/position/set-leverage"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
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

		resp, err := client.V5().Position().SetLeverage(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5SetLeverageParam{
			Category:     CategoryV5Linear,
			Symbol:       SymbolV5BTCUSDT,
			BuyLeverage:  "0",
			SellLeverage: "0",
		}

		path := "/v5/position/set-leverage"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Position().SetLeverage(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SetTradingStop(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		price := "40000"
		param := V5SetTradingStopParam{
			Category:    CategoryV5Linear,
			Symbol:      SymbolV5BTCUSDT,
			PositionIdx: PositionIdxOneWay,
			TpslMode:    TpSlModeFull,
			TakeProfit:  &price,
		}

		path := "/v5/position/trading-stop"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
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

		resp, err := client.V5().Position().SetTradingStop(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		price := "40000"
		param := V5SetTradingStopParam{
			Category:    CategoryV5Linear,
			Symbol:      SymbolV5BTCUSDT,
			PositionIdx: PositionIdxOneWay,
			TpslMode:    TpSlModeFull,
			TakeProfit:  &price,
		}

		path := "/v5/position/trading-stop"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Position().SetTradingStop(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SetTpSlMode(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5SetTpSlModeParam{
			Category: CategoryV5Linear,
			Symbol:   SymbolV5BTCUSDT,
			TpSlMode: TpSlModeFull,
		}

		path := "/v5/position/set-tpsl-mode"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"tpSlMode": "Full",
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

		resp, err := client.V5().Position().SetTpSlMode(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5SetTpSlModeParam{
			Category: CategoryV5Linear,
			Symbol:   SymbolV5BTCUSDT,
			TpSlMode: TpSlModeFull,
		}

		path := "/v5/position/set-tpsl-mode"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"tpSlMode": "Full",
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

		_, err = client.V5().Position().SetTpSlMode(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SwitchPositionMode(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		coin := CoinBTC
		param := V5SwitchPositionModeParam{
			Category: CategoryV5Inverse,
			Mode:     PositionModeBothSides,
			Coin:     &coin,
		}

		path := "/v5/position/switch-mode"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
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

		resp, err := client.V5().Position().SwitchPositionMode(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		coin := CoinBTC
		param := V5SwitchPositionModeParam{
			Category: CategoryV5Inverse,
			Mode:     PositionModeBothSides,
			Coin:     &coin,
		}

		path := "/v5/position/switch-mode"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Position().SwitchPositionMode(param)
		assert.Error(t, err)
	})
}

func TestV5Position_GetClosedPnL(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetClosedPnLParam{
			Category: CategoryV5Linear,
		}

		path := "/v5/position/closed-pnl"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "bb9020dc-92e2-4216-becf-cf4be4dcc81a%3A1680525485073724079%2Cbb9020dc-92e2-4216-becf-cf4be4dcc81a%3A1680525485073724079",
				"list": []map[string]interface{}{
					{
						"symbol":        "BTCUSDT",
						"orderId":       "bb9020dc-92e2-4216-becf-cf4be4dcc81a",
						"side":          "Sell",
						"qty":           "0.01",
						"orderPrice":    "26736.7",
						"orderType":     "Market",
						"execType":      "Trade",
						"closedSize":    "0.01",
						"cumEntryValue": "281.447",
						"avgEntryPrice": "28144.7",
						"cumExitValue":  "281.499",
						"avgExitPrice":  "28149.9",
						"closedPnl":     "-0.2857676",
						"fillCount":     "1",
						"leverage":      "1",
						"openFee":       "",
						"closeFee":      "",
						"createdTime":   "1680525485073",
						"updatedTime":   "1680525485078",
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

		resp, err := client.V5().Position().GetClosedPnL(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetClosedPnLParam{
			Category: CategoryV5Linear,
		}

		path := "/v5/position/closed-pnl"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"nextPageCursor": "bb9020dc-92e2-4216-becf-cf4be4dcc81a%3A1680525485073724079%2Cbb9020dc-92e2-4216-becf-cf4be4dcc81a%3A1680525485073724079",
				"list": []map[string]interface{}{
					{
						"symbol":        "BTCUSDT",
						"orderId":       "bb9020dc-92e2-4216-becf-cf4be4dcc81a",
						"side":          "Sell",
						"qty":           "0.01",
						"orderPrice":    "26736.7",
						"orderType":     "Market",
						"execType":      "Trade",
						"closedSize":    "0.01",
						"cumEntryValue": "281.447",
						"avgEntryPrice": "28144.7",
						"cumExitValue":  "281.499",
						"avgExitPrice":  "28149.9",
						"closedPnl":     "-0.2857676",
						"fillCount":     "1",
						"leverage":      "1",
						"createdTime":   "1680525485073",
						"updatedTime":   "1680525485078",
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

		_, err = client.V5().Position().GetClosedPnL(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SwitchPositionMarginMode(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5SwitchPositionMarginModeParam{
			Category:     CategoryV5Linear,
			TradeMode:    PositionMarginIsolated,
			Symbol:       SymbolV5BTCUSDT,
			BuyLeverage:  "1",
			SellLeverage: "1",
		}

		path := "/v5/position/switch-isolated"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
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

		resp, err := client.V5().Position().SwitchPositionMarginMode(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5SwitchPositionMarginModeParam{
			Category:     CategoryV5Linear,
			TradeMode:    PositionMarginIsolated,
			Symbol:       SymbolV5BTCUSDT,
			BuyLeverage:  "1",
			SellLeverage: "1",
		}

		path := "/v5/position/switch-isolated"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": nil,
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Position().SwitchPositionMarginMode(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SetRiskLimit(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5SetRiskLimitParam{
			Category: CategoryV5Linear,
			Symbol:   SymbolV5BTCUSDT,
			RiskID:   3,
		}

		path := "/v5/position/set-risk-limit"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"riskId":         3,
				"riskLimitValue": "6000000",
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

		resp, err := client.V5().Position().SetRiskLimit(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5SetRiskLimitParam{
			Category: CategoryV5Linear,
			Symbol:   SymbolV5BTCUSDT,
			RiskID:   3,
		}

		path := "/v5/position/set-risk-limit"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"category":       "linear",
				"riskId":         3,
				"riskLimitValue": "6000000",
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

		_, err = client.V5().Position().SetRiskLimit(param)
		assert.Error(t, err)
	})
}

func TestV5Position_SetTradingStop_Request(t *testing.T) {
	const option = SymbolV5("BTC-26MAR27-100000-C-USDT")

	for _, tt := range []struct {
		name    string
		param   V5SetTradingStopParam
		want    string
		wantErr string
	}{
		{
			name:  "trailing stop only",
			param: V5SetTradingStopParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, TpslMode: TpSlModeFull, TrailingStop: testhelper.Ptr("100")},
			want:  `{"category":"linear","symbol":"BTCUSDT","positionIdx":0,"tpslMode":"Full","trailingStop":"100"}`,
		},
		{
			name:  "option",
			param: V5SetTradingStopParam{Category: CategoryV5Option, Symbol: option, TpslMode: TpSlModeFull, TakeProfit: testhelper.Ptr("500")},
			want:  `{"category":"option","symbol":"BTC-26MAR27-100000-C-USDT","positionIdx":0,"tpslMode":"Full","takeProfit":"500"}`,
		},
		{
			name:    "option does not support partial mode",
			param:   V5SetTradingStopParam{Category: CategoryV5Option, Symbol: option, TpslMode: TpSlModePartial, TakeProfit: testhelper.Ptr("500")},
			wantErr: "tpslMode",
		},
		{
			name:    "tpslMode is required",
			param:   V5SetTradingStopParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, TakeProfit: testhelper.Ptr("40000")},
			wantErr: "tpslMode is required",
		},
		{
			name:    "nothing to set",
			param:   V5SetTradingStopParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT, TpslMode: TpSlModeFull},
			wantErr: "needed",
		},
		{
			name:    "spot is not supported",
			param:   V5SetTradingStopParam{Category: CategoryV5Spot, Symbol: SymbolV5BTCUSDT, TpslMode: TpSlModeFull, TakeProfit: testhelper.Ptr("40000")},
			wantErr: "category",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			url, got := newV5CaptureServer(t, "/v5/position/trading-stop", `{"result":{}}`)

			_, err := NewTestClient().WithBaseURL(url).WithAuth("test", "test").V5().Position().SetTradingStop(tt.param)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, got.Body)
		})
	}
}

func TestV5Position_AddMargin(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/position/add-margin",
		wantBody: `{"category": "inverse", "symbol": "ETHUSD", "margin": "0.01", "positionIdx": 0}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"category": "inverse",
				"symbol": "ETHUSD",
				"positionIdx": 0,
				"riskId": 11,
				"riskLimitValue": "500",
				"size": "200",
				"positionValue": "0.11033265",
				"avgPrice": "1812.70004844",
				"liqPrice": "1550.80",
				"bustPrice": "1544.20",
				"markPrice": "1812.90",
				"leverage": "12",
				"autoAddMargin": 0,
				"positionStatus": "Normal",
				"positionIM": "0.01926611",
				"positionMM": "0",
				"unrealisedPnl": "0.00001217",
				"cumRealisedPnl": "-0.04618929",
				"stopLoss": "0.00",
				"takeProfit": "0.00",
				"trailingStop": "0.00",
				"createdTime": "1672737740039",
				"updatedTime": "1684234363788"
			},
			"retExtInfo": {},
			"time": 1684234363789
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().AddMargin(V5AddMarginParam{
				Category:    CategoryV5Inverse,
				Symbol:      SymbolV5ETHUSD,
				Margin:      "0.01",
				PositionIdx: testhelper.Ptr(PositionIdxOneWay),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_SetAutoAddMargin(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/position/set-auto-add-margin",
		wantBody: `{"category": "linear", "symbol": "BTCUSDT", "autoAddMargin": 1}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {},
			"retExtInfo": {},
			"time": 1675255135069
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().SetAutoAddMargin(V5SetAutoAddMarginParam{
				Category:      CategoryV5Linear,
				Symbol:        SymbolV5BTCUSDT,
				AutoAddMargin: 1,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_ConfirmPendingMmr(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/position/confirm-pending-mmr",
		wantBody: `{"category": "linear", "symbol": "BTCUSDT"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {},
			"retExtInfo": {},
			"time": 1698051124588
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().ConfirmPendingMmr(V5ConfirmPendingMmrParam{
				Category: CategoryV5Linear,
				Symbol:   SymbolV5BTCUSDT,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_GetClosedPositions(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/position/get-closed-positions",
		wantQuery: map[string]string{"category": "option", "limit": "1"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "1749726002161%3A0%2C1749715220240%3A1",
				"category": "option",
				"list": [
					{
						"symbol": "BTC-12JUN25-104019-C-USDT",
						"side": "Sell",
						"totalOpenFee": "0.94506647",
						"deliveryFee": "0.32184533",
						"totalCloseFee": "0.00000000",
						"qty": "0.02",
						"closeTime": 1749726002161,
						"avgExitPrice": "107281.77405000",
						"deliveryPrice": "107281.77405031",
						"openTime": 1749722990063,
						"avgEntryPrice": "3371.50000000",
						"totalPnl": "0.90760719"
					},
					{
						"symbol": "BTC-12JUN25-104000-C-USDT",
						"side": "Buy",
						"totalOpenFee": "0.86379999",
						"deliveryFee": "0.32287622",
						"totalCloseFee": "0.00000000",
						"qty": "0.02",
						"closeTime": 1749715220240,
						"avgExitPrice": "107625.40470150",
						"deliveryPrice": "107625.40470159",
						"openTime": 1749710568608,
						"avgEntryPrice": "3946.50000000",
						"totalPnl": "-7.60858218"
					}
				]
			},
			"retExtInfo": {},
			"time": 1749736532193
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().GetClosedPositions(V5GetClosedPositionsParam{
				Category: CategoryV5Option,
				Limit:    testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_MovePositions(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/position/move-positions",
		wantBody: `{"fromUid": "100307601", "toUid": "592324", "list": [{"category": "spot", "symbol": "BTCUSDT", "price": "100", "side": "Sell", "qty": "0.01"}]}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"blockTradeId": "e9bb926c95f54cf1ba3e315a58b8597b",
				"status": "Processing",
				"rejectParty": ""
			}
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().MovePositions(V5MovePositionsParam{
				FromUID: "100307601",
				ToUID:   "592324",
				List: []V5MovePositionsItem{
					{
						Category: CategoryV5Spot,
						Symbol:   SymbolV5BTCUSDT,
						Price:    "100",
						Side:     SideSell,
						Qty:      "0.01",
					},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_GetMoveHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/position/move-history",
		wantQuery: map[string]string{"limit": "1", "status": "Filled"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"blockTradeId": "1a82e5801af74b67b7ad71ba00a7391a",
						"category": "option",
						"orderId": "8e09c5b8-f651-4cec-968d-52764cac11ec",
						"userId": 592324,
						"symbol": "BTC-14OCT23-27000-C",
						"side": "Buy",
						"price": "6",
						"qty": "0.99",
						"execFee": "0",
						"status": "Filled",
						"execId": "677ad344-6bb4-4ace-baca-128fcffcaca7",
						"resultCode": 0,
						"resultMessage": "",
						"createdAt": 1697186522865,
						"updatedAt": 1697186523289,
						"rejectParty": "",
						"reduceOnly": true
					}
				],
				"nextPageCursor": "page_token%3D1241742%26"
			},
			"retExtInfo": {},
			"time": 1697523024386
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().GetMoveHistory(V5GetMoveHistoryParam{
				Status: testhelper.Ptr("Filled"),
				Limit:  testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Position_GetSymbolInfo(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/position/symbol-info",
		wantQuery: map[string]string{"category": "linear", "symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"category": "linear",
				"list": [
					{
						"symbol": "MNTUSDT",
						"leverage": "10",
						"side": "Sell",
						"positionIdx": 2
					},
					{
						"symbol": "MNTUSDT",
						"leverage": "10",
						"side": "Sell",
						"positionIdx": 1
					}
				]
			},
			"retExtInfo": {},
			"time": 1781518340920
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Position().GetSymbolInfo(V5GetSymbolInfoParam{
				Category: CategoryV5Linear,
				Symbol:   testhelper.Ptr(SymbolV5BTCUSDT),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}
