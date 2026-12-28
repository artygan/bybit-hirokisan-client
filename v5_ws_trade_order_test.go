package bybit

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const v5WebsocketTradeTestHeader = `{
	"X-Bapi-Limit": "10",
	"X-Bapi-Limit-Status": "9",
	"X-Bapi-Limit-Reset-Timestamp": "1711001595208",
	"Traceid": "38b7977b430f9bd228f4b19724794dfd",
	"Timenow": "1711001595209"
}`

func TestV5WebsocketTrade_Orders(t *testing.T) {
	const (
		orderData = `{"orderId": "a4c1718e-fe53-4659-a118-1f6ecce04ad9", "orderLinkId": "link-1"}`
		batchData = `{"list": [{"category": "linear", "symbol": "SOLUSDT", "orderId": "a4c1718e", "orderLinkId": "link-1", "createAt": "1711001595208"}]}`
		batchExt  = `{"list": [{"code": 0, "msg": "OK"}]}`
	)

	for _, tt := range []struct {
		op      string
		wantArg string
		data    string
		extInfo string
		send    func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error
	}{
		{
			op:      "order.create",
			wantArg: `{"category": "linear", "symbol": "SOLUSDT", "side": "Buy", "orderType": "Limit", "qty": "10", "price": "500"}`,
			data:    orderData,
			extInfo: `{}`,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.CreateOrder([]*V5CreateOrderParam{{
					Category:  CategoryV5Linear,
					Symbol:    "SOLUSDT",
					Side:      SideBuy,
					OrderType: OrderTypeLimit,
					Qty:       "10",
					Price:     testhelper.Ptr("500"),
				}}, opts...)
			},
		},
		{
			op:      "order.amend",
			wantArg: `{"category": "linear", "symbol": "SOLUSDT", "orderLinkId": "link-1", "qty": "20"}`,
			data:    orderData,
			extInfo: `{}`,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.AmendOrder(V5AmendOrderParam{
					Category:    CategoryV5Linear,
					Symbol:      "SOLUSDT",
					OrderLinkID: testhelper.Ptr("link-1"),
					Qty:         testhelper.Ptr("20"),
				}, opts...)
			},
		},
		{
			op:      "order.cancel",
			wantArg: `{"category": "linear", "symbol": "SOLUSDT", "orderLinkId": "link-1"}`,
			data:    orderData,
			extInfo: `{}`,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.CancelOrder([]*V5CancelOrderParam{{
					Category:    CategoryV5Linear,
					Symbol:      "SOLUSDT",
					OrderLinkID: testhelper.Ptr("link-1"),
				}}, opts...)
			},
		},
		{
			op:      "order.create-batch",
			wantArg: `{"category": "linear", "request": [{"symbol": "SOLUSDT", "side": "Buy", "orderType": "Market", "qty": "10", "orderLinkId": "link-1"}]}`,
			data:    batchData,
			extInfo: batchExt,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.BatchCreateOrder(V5BatchCreateOrderParam{
					Category: CategoryV5Linear,
					Request: []V5BatchCreateOrderItem{{
						Symbol:      "SOLUSDT",
						Side:        SideBuy,
						OrderType:   OrderTypeMarket,
						Qty:         "10",
						OrderLinkID: testhelper.Ptr("link-1"),
					}},
				}, opts...)
			},
		},
		{
			op:      "order.amend-batch",
			wantArg: `{"category": "linear", "request": [{"symbol": "SOLUSDT", "orderLinkId": "link-1", "price": "501"}]}`,
			data:    batchData,
			extInfo: batchExt,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.BatchAmendOrder(V5BatchAmendOrderParam{
					Category: CategoryV5Linear,
					Request: []V5BatchAmendOrderItem{{
						Symbol:      "SOLUSDT",
						OrderLinkID: testhelper.Ptr("link-1"),
						Price:       testhelper.Ptr("501"),
					}},
				}, opts...)
			},
		},
		{
			op:      "order.cancel-batch",
			wantArg: `{"category": "linear", "request": [{"symbol": "SOLUSDT", "orderLinkId": "link-1"}]}`,
			data:    batchData,
			extInfo: batchExt,
			send: func(svc V5WebsocketTradeServiceI, opts ...V5WebsocketTradeOption) error {
				return svc.BatchCancelOrder(V5BatchCancelOrderParam{
					Category: CategoryV5Linear,
					Request: []V5BatchCancelOrderItem{{
						Symbol:      "SOLUSDT",
						OrderLinkID: testhelper.Ptr("link-1"),
					}},
				}, opts...)
			},
		},
	} {
		t.Run(tt.op, func(t *testing.T) {
			respBody := `{"reqId": "test-005", "retCode": 0, "retMsg": "OK", "op": "` + tt.op + `", "data": ` + tt.data +
				`, "retExtInfo": ` + tt.extInfo + `, "header": ` + v5WebsocketTradeTestHeader + `, "connId": "cnt5leec0hvan15eukcg-2v"}`
			client, capture := newV5WebsocketCaptureServer(t, V5WebsocketTradePath, respBody)
			svc, err := client.V5().Trade()
			require.NoError(t, err)

			var responses []V5WebsocketTradeResponse
			svc.HandleResponse(func(resp V5WebsocketTradeResponse) error {
				responses = append(responses, resp)
				return nil
			})

			before := time.Now().UnixMilli()
			require.NoError(t, tt.send(svc, WithReqID("test-005")))

			var request struct {
				ReqID  string            `json:"reqId"`
				Header map[string]string `json:"header"`
				Op     string            `json:"op"`
				Args   []json.RawMessage `json:"args"`
			}
			require.NoError(t, json.Unmarshal([]byte(capture.next(t)), &request))
			assert.Equal(t, "test-005", request.ReqID)
			assert.Equal(t, tt.op, request.Op)
			require.Len(t, request.Args, 1)
			assert.JSONEq(t, tt.wantArg, string(request.Args[0]))
			timestamp, err := strconv.ParseInt(request.Header["X-BAPI-TIMESTAMP"], 10, 64)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, timestamp, before)
			assert.Equal(t, "8000", request.Header["X-BAPI-RECV-WINDOW"])
			assert.NotContains(t, request.Header, "Referer")

			require.NoError(t, svc.Run())
			require.Len(t, responses, 1)
			resp := responses[0]
			assert.NoError(t, resp.Err())
			assert.Equal(t, "test-005", resp.ReqID)
			assert.EqualValues(t, tt.op, resp.Op)
			assert.Equal(t, V5WebsocketTradeHeader{
				TraceID:                 "38b7977b430f9bd228f4b19724794dfd",
				TimeNow:                 "1711001595209",
				RateLimit:               "10",
				RateLimitStatus:         "9",
				RateLimitResetTimestamp: "1711001595208",
			}, resp.Header)
			assert.Equal(t, "cnt5leec0hvan15eukcg-2v", resp.ConnID)
			if tt.data == orderData {
				assert.Equal(t, V5WebsocketTradeData{OrderID: "a4c1718e-fe53-4659-a118-1f6ecce04ad9", OrderLinkID: "link-1"}, resp.Data)
			} else {
				assert.Equal(t, V5WebsocketTradeData{List: []V5BatchCreateOrderResultItem{{
					Category:    CategoryV5Linear,
					Symbol:      "SOLUSDT",
					OrderID:     "a4c1718e",
					OrderLinkID: "link-1",
					CreateAt:    "1711001595208",
				}}}, resp.Data)
			}
		})
	}
}

func TestV5WebsocketTrade_ClientSettings(t *testing.T) {
	client, capture := newV5WebsocketCaptureServer(t, V5WebsocketTradePath, `{}`)
	svc, err := client.WithReferer("bot-001").WithRecvWindow(1500 * time.Millisecond).V5().Trade()
	require.NoError(t, err)

	send := func() (reqID string, header map[string]string) {
		require.NoError(t, svc.CancelOrder([]*V5CancelOrderParam{{Category: CategoryV5Spot, Symbol: SymbolV5BTCUSDT}}))
		var request v5WebsocketTradeRequest
		require.NoError(t, json.Unmarshal([]byte(capture.next(t)), &request))
		return request.ReqID, request.Header
	}

	first, header := send()
	assert.Equal(t, "bot-001", header["Referer"])
	assert.Equal(t, "1500", header["X-BAPI-RECV-WINDOW"])

	second, _ := send()
	assert.NotEmpty(t, first)
	assert.NotEqual(t, first, second, "every request has its own ID by default")
}

func TestV5WebsocketTrade_InvalidRequest(t *testing.T) {
	client, _ := newV5WebsocketCaptureServer(t, V5WebsocketTradePath, `{}`)
	svc, err := client.V5().Trade()
	require.NoError(t, err)

	order := &V5CreateOrderParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT}
	cancel := &V5CancelOrderParam{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT}

	assert.ErrorContains(t, svc.CreateOrder(nil), "exactly one order")
	assert.ErrorContains(t, svc.CreateOrder([]*V5CreateOrderParam{order, order}), "use BatchCreateOrder")
	assert.ErrorContains(t, svc.CancelOrder(nil), "exactly one order")
	assert.ErrorContains(t, svc.CancelOrder([]*V5CancelOrderParam{cancel, cancel}), "use BatchCancelOrder")
	assert.ErrorContains(t, svc.AmendOrder(V5AmendOrderParam{Category: CategoryV5Linear}), "orderId or orderLinkId")
	assert.ErrorContains(t, svc.BatchCreateOrder(V5BatchCreateOrderParam{Category: CategoryV5Linear}), "at least one order")
	assert.ErrorContains(t, svc.BatchAmendOrder(V5BatchAmendOrderParam{Category: CategoryV5Linear}), "at least one order")
	assert.ErrorContains(t, svc.BatchCancelOrder(V5BatchCancelOrderParam{
		Category: CategoryV5Option,
		Request:  make([]V5BatchCancelOrderItem, V5BatchOrderLimitOption+1),
	}), "the limit for option is 5")
	assert.ErrorContains(t, svc.CreateOrder([]*V5CreateOrderParam{order}, WithReqID("")), "reqId")
	assert.ErrorContains(t, svc.CreateOrder([]*V5CreateOrderParam{order}, WithReqID(strings.Repeat("1", 37))), "reqId")
}

func TestV5WebsocketTrade_Rejected(t *testing.T) {
	const batchRejected = `{
		"reqId": "test-005",
		"retCode": 0,
		"retMsg": "OK",
		"op": "order.create-batch",
		"data": {"list": [
			{"category": "linear", "symbol": "SOLUSDT", "orderId": "1", "orderLinkId": "batch-000", "createAt": "1"},
			{"category": "linear", "symbol": "SOLUSDT", "orderId": "", "orderLinkId": "batch-001", "createAt": ""}
		]},
		"retExtInfo": {"list": [{"code": 0, "msg": "OK"}, {"code": 10001, "msg": "position idx not match position mode"}]},
		"header": ` + v5WebsocketTradeTestHeader + `,
		"connId": "cupviqn88smf24t2kpb0-536o"
	}`

	for _, tt := range []struct {
		name     string
		respBody string
		wantCode int
		wantErr  string
	}{
		{
			name:     "request",
			respBody: `{"reqId":"test-005","retCode":110007,"retMsg":"ab not enough for new order","op":"order.create","data":{},"retExtInfo":{},"connId":"1"}`,
			wantCode: 110007,
			wantErr:  "110007, ab not enough for new order",
		},
		{
			name:     "request without op and with unusual data",
			respBody: `{"reqId":"test-005","retCode":10404,"retMsg":"op not found","data":"","retExtInfo":null}`,
			wantCode: 10404,
			wantErr:  "10404, op not found",
		},
		{
			name:     "one order of a batch",
			respBody: batchRejected,
			wantCode: 10001,
			wantErr:  "order 1 (orderLinkId batch-001): 10001, position idx not match position mode",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			send := func(svc V5WebsocketTradeServiceI) {
				require.NoError(t, svc.CreateOrder([]*V5CreateOrderParam{{Category: CategoryV5Linear, Symbol: SymbolV5BTCUSDT}}))
			}

			t.Run("the function gets the error", func(t *testing.T) {
				svc := newV5WebsocketTradeTestService(t, tt.respBody)
				var got error
				svc.HandleResponse(func(resp V5WebsocketTradeResponse) error {
					got = resp.Err()
					return nil
				})
				send(svc)

				assert.NoError(t, svc.Run(), "a rejected order does not close the connection")
				var errResp *ErrorResponse
				require.ErrorAs(t, got, &errResp)
				assert.Equal(t, tt.wantCode, errResp.RetCode)
				assert.EqualError(t, got, tt.wantErr)
			})
			t.Run("the error of the function is returned", func(t *testing.T) {
				svc := newV5WebsocketTradeTestService(t, tt.respBody)
				svc.HandleResponse(func(resp V5WebsocketTradeResponse) error { return resp.Err() })
				send(svc)

				var errResp *ErrorResponse
				assert.True(t, errors.As(svc.Run(), &errResp))
			})
			t.Run("without a function", func(t *testing.T) {
				svc := newV5WebsocketTradeTestService(t, tt.respBody)
				send(svc)

				assert.NoError(t, svc.Run())
			})
		})
	}
}
