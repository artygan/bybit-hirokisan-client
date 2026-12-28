package bybit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// HandleResponse sets the function that receives the result of every order request. Call it before Start.
//
// Check V5WebsocketTradeResponse.Err: a rejected request also comes here, and it does not close the connection. An error
// returned by f does close it. Without f the results are dropped, and the rejections are written to the debug log.
func (s *V5WebsocketTradeService) HandleResponse(f func(V5WebsocketTradeResponse) error) {
	s.responseFunc = f
}

// V5WebsocketTradeResponse : result of one order request
//
// An accepted request does not mean that the order is executed. Follow the order with
// V5WebsocketPrivateService.SubscribeOrder.
type V5WebsocketTradeResponse struct {
	ReqID      string                 `json:"reqId"` // ID of the request, see WithReqID
	RetCode    int                    `json:"retCode"`
	RetMsg     string                 `json:"retMsg"`
	Op         V5WebsocketTradeTopic  `json:"op"`
	Data       V5WebsocketTradeData   `json:"data"`
	RetExtInfo V5BatchRetExtInfo      `json:"retExtInfo"` // Statuses of the orders of a batch, in the order of Data.List
	Header     V5WebsocketTradeHeader `json:"header"`
	ConnID     string                 `json:"connId"`
}

// Err returns *ErrorResponse when the whole request is rejected. For a batch it returns the errors of the rejected
// orders joined together. It returns nil when everything is accepted.
func (r *V5WebsocketTradeResponse) Err() error {
	if r.RetCode != 0 {
		return &ErrorResponse{RetCode: r.RetCode, RetMsg: r.RetMsg}
	}

	var errs []error

	for n, status := range r.RetExtInfo.List {
		err := status.Err()
		if err == nil {
			continue
		}

		name := fmt.Sprintf("order %d", n)
		if n < len(r.Data.List) && r.Data.List[n].OrderLinkID != "" {
			name += fmt.Sprintf(" (orderLinkId %s)", r.Data.List[n].OrderLinkID)
		}

		errs = append(errs, fmt.Errorf("%s: %w", name, err))
	}

	return errors.Join(errs...)
}

// V5WebsocketTradeData : one order has OrderID and OrderLinkID, a batch has List
type V5WebsocketTradeData struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`

	// List may be in another order than the request, match the items by OrderLinkID. CreateAt is set for created orders.
	List []V5BatchCreateOrderResultItem `json:"list"`
}

// UnmarshalJSON : a rejected request has no data, and whatever stands in its place must not break the connection.
func (d *V5WebsocketTradeData) UnmarshalJSON(data []byte) error {
	if !bytes.HasPrefix(data, []byte("{")) {
		return nil
	}

	type plain V5WebsocketTradeData

	return json.Unmarshal(data, (*plain)(d))
}

// V5WebsocketTradeHeader :
type V5WebsocketTradeHeader struct {
	TraceID                 string `json:"Traceid"`
	TimeNow                 string `json:"Timenow"`                      // Current timestamp (ms)
	RateLimit               string `json:"X-Bapi-Limit"`                 // Total rate limit of the account for this operation
	RateLimitStatus         string `json:"X-Bapi-Limit-Status"`          // Remaining rate limit of the account for this operation
	RateLimitResetTimestamp string `json:"X-Bapi-Limit-Reset-Timestamp"` // When the limit resets if it is exceeded, otherwise the current timestamp
}

func (s *V5WebsocketTradeService) handleResponse(message []byte) error {
	var resp V5WebsocketTradeResponse
	if err := json.Unmarshal(message, &resp); err != nil {
		return err
	}

	if s.responseFunc != nil {
		return s.responseFunc(resp)
	}

	if err := resp.Err(); err != nil {
		s.client.debugf("websocket trade request %s %s is rejected: %s", resp.Op, resp.ReqID, err)
	}

	return nil
}
