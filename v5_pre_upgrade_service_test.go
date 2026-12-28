package bybit

import (
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
)

func TestV5PreUpgrade_GetOrderHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/order/history",
		wantQuery: map[string]string{"category": "linear", "limit": "1", "orderStatus": "Filled"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"orderId": "67836246-460e-4c52-a009-af0c3e1d12bc",
						"orderLinkId": "",
						"blockTradeId": "",
						"symbol": "BTCUSDT",
						"price": "27203.40",
						"qty": "0.200",
						"side": "Sell",
						"isLeverage": "",
						"positionIdx": 0,
						"orderStatus": "Filled",
						"cancelType": "UNKNOWN",
						"rejectReason": "EC_NoError",
						"avgPrice": "28632.126000",
						"leavesQty": "0.000",
						"leavesValue": "0",
						"cumExecQty": "0.200",
						"cumExecValue": "5726.4252",
						"cumExecFee": "3.43585512",
						"timeInForce": "IOC",
						"orderType": "Market",
						"stopOrderType": "UNKNOWN",
						"orderIv": "",
						"triggerPrice": "0.00",
						"takeProfit": "0.00",
						"stopLoss": "0.00",
						"tpTriggerBy": "UNKNOWN",
						"slTriggerBy": "UNKNOWN",
						"triggerDirection": 0,
						"triggerBy": "UNKNOWN",
						"lastPriceOnCreated": "0.00",
						"reduceOnly": true,
						"closeOnTrigger": true,
						"smpType": "None",
						"smpGroup": 0,
						"smpOrderId": "",
						"createdTime": "1682487465732",
						"updatedTime": "1682487465735",
						"placeType": ""
					}
				],
				"nextPageCursor": "page_token%3D69406%26",
				"category": "linear"
			},
			"retExtInfo": {},
			"time": 1682576940540
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetOrderHistory(V5GetPreUpgradeOrderHistoryParam{
				Category:    CategoryV5Linear,
				OrderStatus: testhelper.Ptr(OrderStatusFilled),
				Limit:       testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5PreUpgrade_GetExecutionList(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/execution/list",
		wantQuery: map[string]string{"category": "linear", "limit": "1", "execType": "Funding", "symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"symbol": "BTCUSDT",
						"orderId": "1682553600-BTCUSDT-592334-Sell",
						"orderLinkId": "",
						"side": "Sell",
						"orderPrice": "0.00",
						"orderQty": "0.000",
						"leavesQty": "0.000",
						"orderType": "UNKNOWN",
						"stopOrderType": "UNKNOWN",
						"execFee": "0.6364003",
						"execId": "11f1c4ed-ff20-4d73-acb7-96e43a917f25",
						"execPrice": "28399.90",
						"execQty": "0.011",
						"execType": "Funding",
						"execValue": "312.3989",
						"execTime": "1682553600000",
						"isMaker": false,
						"feeRate": "0.00203714",
						"tradeIv": "",
						"markIv": "",
						"markPrice": "28399.90",
						"indexPrice": "",
						"underlyingPrice": "",
						"blockTradeId": "",
						"closedSize": "0.000"
					}
				],
				"nextPageCursor": "page_token%3D96184191%26",
				"category": "linear"
			},
			"retExtInfo": {},
			"time": 1682580752717
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetExecutionList(V5GetPreUpgradeExecutionListParam{
				Category: CategoryV5Linear,
				Symbol:   testhelper.Ptr(SymbolV5BTCUSDT),
				ExecType: testhelper.Ptr(ExecTypeV5Funding),
				Limit:    testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5PreUpgrade_GetClosedPnL(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/position/closed-pnl",
		wantQuery: map[string]string{"category": "linear", "symbol": "BTCUSDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"symbol": "BTCUSDT",
						"orderId": "67836246-460e-4c52-a009-af0c3e1d12bc",
						"side": "Sell",
						"qty": "0.200",
						"orderPrice": "27203.40",
						"orderType": "Market",
						"execType": "Trade",
						"closedSize": "0.200",
						"cumEntryValue": "5588.88",
						"avgEntryPrice": "27944.40",
						"cumExitValue": "5726.4252",
						"avgExitPrice": "28632.13",
						"closedPnl": "204.25510011",
						"fillCount": "22",
						"leverage": "10",
						"createdTime": "1682487465732",
						"updatedTime": "1682487465732"
					}
				],
				"category": "linear",
				"nextPageCursor": ""
			},
			"retExtInfo": {},
			"time": 1682580912259
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetClosedPnL(V5GetPreUpgradeClosedPnLParam{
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

func TestV5PreUpgrade_GetTransactionLog(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/account/transaction-log",
		wantQuery: map[string]string{"category": "option"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "21%3A0%2C21%3A0",
				"list": [
					{
						"symbol": "ETH-14JUN23-1750-C",
						"side": "Buy",
						"funding": "",
						"orderLinkId": "",
						"orderId": "",
						"fee": "0",
						"change": "0",
						"cashFlow": "0",
						"transactionTime": "1686729604507",
						"type": "DELIVERY",
						"feeRate": "0",
						"bonusChange": "",
						"size": "0",
						"qty": "0.5",
						"cashBalance": "1001.1438885",
						"currency": "USDC",
						"category": "option",
						"tradePrice": "1740.25036667",
						"tradeId": ""
					}
				]
			},
			"retExtInfo": {},
			"time": 1686809006792
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetTransactionLog(V5GetPreUpgradeTransactionLogParam{
				Category: CategoryV5Option,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5PreUpgrade_GetDeliveryRecord(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/asset/delivery-record",
		wantQuery: map[string]string{"category": "option"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "21%3A0%2C21%3A0",
				"category": "option",
				"list": [
					{
						"symbol": "ETH-14JUN23-1750-C",
						"side": "Buy",
						"deliveryTime": 1686729604507,
						"strike": "1750",
						"fee": "0",
						"position": "0.5",
						"deliveryPrice": "1740.25036667",
						"deliveryRpl": "0.175"
					}
				]
			},
			"retExtInfo": {},
			"time": 1686796328492
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetDeliveryRecord(V5GetPreUpgradeDeliveryRecordParam{
				Category: CategoryV5Option,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5PreUpgrade_GetSettlementRecord(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/pre-upgrade/asset/settlement-record",
		wantQuery: map[string]string{"category": "linear", "symbol": "ETHPERP", "limit": "1"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "25%3A0%2C25%3A0",
				"category": "linear",
				"list": [
					{
						"realisedPnl": "45.76",
						"symbol": "ETHPERP",
						"side": "Sell",
						"markPrice": "1668.44",
						"size": "-0.5",
						"createdTime": "1686787200000",
						"sessionAvgPrice": "1668.41"
					}
				]
			},
			"retExtInfo": {},
			"time": 1686809851749
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.PreUpgrade().GetSettlementRecord(V5GetPreUpgradeSettlementRecordParam{
				Category: CategoryV5Linear,
				Symbol:   testhelper.Ptr(SymbolV5ETHPERP),
				Limit:    testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}
