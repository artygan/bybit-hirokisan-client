package bybit

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	// v5WebsocketTradeRecvWindow is used unless WebSocketClient.WithRecvWindow sets another one.
	v5WebsocketTradeRecvWindow = 8 * time.Second

	// v5WebsocketTradeMaxReqIDLength : Bybit rejects a longer reqId
	v5WebsocketTradeMaxReqIDLength = 36
)

// v5WebsocketTradeRequest :
type v5WebsocketTradeRequest struct {
	ReqID  string                `json:"reqId"`
	Header map[string]string     `json:"header"`
	Op     V5WebsocketTradeTopic `json:"op"`
	Args   []interface{}         `json:"args"`
}

// V5WebsocketTradeOption : optional setting of one order request
type V5WebsocketTradeOption func(*v5WebsocketTradeRequest)

// WithReqID sets the ID that the response to the request will have. It has at most 36 characters, and Bybit rejects
// an ID that is already used. Without this option the ID is a random UUID.
func WithReqID(reqID string) V5WebsocketTradeOption {
	return func(r *v5WebsocketTradeRequest) {
		r.ReqID = reqID
	}
}

// CreateOrder sends one order. Bybit accepts only one order in this request, use BatchCreateOrder for more.
//
// A nil error means that the request is sent. The result comes to the function set with HandleResponse.
func (s *V5WebsocketTradeService) CreateOrder(orders []*V5CreateOrderParam, opts ...V5WebsocketTradeOption) error {
	if len(orders) != 1 {
		return fmt.Errorf("request must have exactly one order, got %d: use BatchCreateOrder", len(orders))
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicCreateOrder, orders[0], opts)
}

// AmendOrder sends an amendment of one order.
//
// A nil error means that the request is sent. The result comes to the function set with HandleResponse.
func (s *V5WebsocketTradeService) AmendOrder(param V5AmendOrderParam, opts ...V5WebsocketTradeOption) error {
	if err := param.validate(); err != nil {
		return fmt.Errorf("validate param: %w", err)
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicAmendOrder, param, opts)
}

// CancelOrder sends a cancellation of one order. Bybit accepts only one order in this request, use BatchCancelOrder
// for more.
//
// A nil error means that the request is sent. The result comes to the function set with HandleResponse.
func (s *V5WebsocketTradeService) CancelOrder(orders []*V5CancelOrderParam, opts ...V5WebsocketTradeOption) error {
	if len(orders) != 1 {
		return fmt.Errorf("request must have exactly one order, got %d: use BatchCancelOrder", len(orders))
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicCancelOrder, orders[0], opts)
}

// BatchCreateOrder sends several orders of one category.
//
// A nil error means that the request is sent. The results come to the function set with HandleResponse. Give every order
// an OrderLinkID to find its result.
func (s *V5WebsocketTradeService) BatchCreateOrder(param V5BatchCreateOrderParam, opts ...V5WebsocketTradeOption) error {
	if err := param.validate(); err != nil {
		return fmt.Errorf("validate param: %w", err)
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicBatchCreateOrder, param, opts)
}

// BatchAmendOrder sends amendments of several orders of one category.
//
// A nil error means that the request is sent. The results come to the function set with HandleResponse.
func (s *V5WebsocketTradeService) BatchAmendOrder(param V5BatchAmendOrderParam, opts ...V5WebsocketTradeOption) error {
	if err := param.validate(); err != nil {
		return fmt.Errorf("validate param: %w", err)
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicBatchAmendOrder, param, opts)
}

// BatchCancelOrder sends cancellations of several orders of one category.
//
// A nil error means that the request is sent. The results come to the function set with HandleResponse.
func (s *V5WebsocketTradeService) BatchCancelOrder(param V5BatchCancelOrderParam, opts ...V5WebsocketTradeOption) error {
	if err := param.validate(); err != nil {
		return fmt.Errorf("validate param: %w", err)
	}
	return s.sendOrderRequest(V5WebsocketTradeTopicBatchCancelOrder, param, opts)
}

func (s *V5WebsocketTradeService) sendOrderRequest(op V5WebsocketTradeTopic, arg interface{}, opts []V5WebsocketTradeOption) error {
	recvWindow := s.client.recvWindow
	if recvWindow == 0 {
		recvWindow = v5WebsocketTradeRecvWindow
	}
	request := v5WebsocketTradeRequest{
		ReqID: uuid.New().String(),
		Header: map[string]string{
			"X-BAPI-TIMESTAMP":   strconv.FormatInt(time.Now().UnixMilli(), 10),
			"X-BAPI-RECV-WINDOW": strconv.FormatInt(recvWindow.Milliseconds(), 10),
		},
		Op:   op,
		Args: []interface{}{arg},
	}
	if s.client.referer != "" {
		request.Header["Referer"] = s.client.referer
	}
	for _, opt := range opts {
		opt(&request)
	}
	if request.ReqID == "" || len(request.ReqID) > v5WebsocketTradeMaxReqIDLength {
		return fmt.Errorf("reqId must have from 1 to %d characters, got %d", v5WebsocketTradeMaxReqIDLength, len(request.ReqID))
	}

	buf, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	return s.writeMessage(websocket.TextMessage, buf)
}
