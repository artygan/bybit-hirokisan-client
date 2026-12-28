package bybit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// V5WebsocketTradeServiceI :
type V5WebsocketTradeServiceI interface {
	Start(context.Context, ErrHandler) error
	Login() error
	Run() error
	Ping() error
	Close() error

	HandleResponse(func(V5WebsocketTradeResponse) error)

	CreateOrder(orders []*V5CreateOrderParam, opts ...V5WebsocketTradeOption) error
	AmendOrder(param V5AmendOrderParam, opts ...V5WebsocketTradeOption) error
	CancelOrder(orders []*V5CancelOrderParam, opts ...V5WebsocketTradeOption) error
	BatchCreateOrder(param V5BatchCreateOrderParam, opts ...V5WebsocketTradeOption) error
	BatchAmendOrder(param V5BatchAmendOrderParam, opts ...V5WebsocketTradeOption) error
	BatchCancelOrder(param V5BatchCancelOrderParam, opts ...V5WebsocketTradeOption) error
}

// V5WebsocketTradeService :
type V5WebsocketTradeService struct {
	client     *WebSocketClient
	connection *websocket.Conn

	mu sync.Mutex

	responseFunc func(V5WebsocketTradeResponse) error
}

const (
	// V5WebsocketTradePath :
	V5WebsocketTradePath = "/v5/trade"
)

// V5WebsocketTradeTopic :
type V5WebsocketTradeTopic string

const (
	// V5WebsocketTradeTopicPong :
	V5WebsocketTradeTopicPong V5WebsocketTradeTopic = "pong"

	// V5WebsocketTradeTopicAuth :
	V5WebsocketTradeTopicAuth V5WebsocketTradeTopic = "auth"

	// V5WebsocketTradeTopicCreateOrder :
	V5WebsocketTradeTopicCreateOrder V5WebsocketTradeTopic = "order.create"

	// V5WebsocketTradeTopicAmendOrder :
	V5WebsocketTradeTopicAmendOrder V5WebsocketTradeTopic = "order.amend"

	// V5WebsocketTradeTopicCancelOrder :
	V5WebsocketTradeTopicCancelOrder V5WebsocketTradeTopic = "order.cancel"

	// V5WebsocketTradeTopicBatchCreateOrder :
	V5WebsocketTradeTopicBatchCreateOrder V5WebsocketTradeTopic = "order.create-batch"

	// V5WebsocketTradeTopicBatchAmendOrder :
	V5WebsocketTradeTopicBatchAmendOrder V5WebsocketTradeTopic = "order.amend-batch"

	// V5WebsocketTradeTopicBatchCancelOrder :
	V5WebsocketTradeTopicBatchCancelOrder V5WebsocketTradeTopic = "order.cancel-batch"
)

// v5WebsocketTradeAck is the part of the response that all operations have in common.
// Unlike the private channel, this one reports failures in retCode and retMsg.
type v5WebsocketTradeAck struct {
	Op      V5WebsocketTradeTopic `json:"op"`
	RetCode int                   `json:"retCode"`
	RetMsg  string                `json:"retMsg"`
}

func (r v5WebsocketTradeAck) err() error {
	if r.RetCode == 0 {
		return nil
	}

	return &ErrorResponse{RetCode: r.RetCode, RetMsg: r.RetMsg}
}

// Login : Apply for authentication when establishing a connection.
func (s *V5WebsocketTradeService) Login() error {
	param, err := s.client.buildAuthParam()
	if err != nil {
		return err
	}

	if err := s.writeMessage(websocket.TextMessage, param); err != nil {
		return err
	}

	return nil
}

// Start :
func (s *V5WebsocketTradeService) Start(ctx context.Context, errHandler ErrHandler) error {
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer s.connection.Close()

		_ = s.connection.SetReadDeadline(time.Now().Add(60 * time.Second))
		s.connection.SetPongHandler(func(string) error {
			_ = s.connection.SetReadDeadline(time.Now().Add(60 * time.Second))
			return nil
		})

		for {
			if err := s.Run(); err != nil {
				if errHandler == nil {
					return
				}

				errHandler(IsErrWebsocketClosed(err), err)

				return
			}
		}
	}()

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()

	for {
		select {
		case <-done:
			return nil
		case <-ticker.C:
			if err := s.Ping(); err != nil {
				return err
			}
		case <-ctx.Done():
			s.client.debugf("caught websocket trade service interrupt signal")

			if err := s.Close(); err != nil {
				return err
			}

			select {
			case <-done:
			case <-time.After(time.Second):
			}

			return nil
		}
	}
}

// Run :
func (s *V5WebsocketTradeService) Run() error {
	_, message, err := s.connection.ReadMessage()
	if err != nil {
		return err
	}

	var ack v5WebsocketTradeAck
	if err := json.Unmarshal(message, &ack); err != nil {
		return err
	}

	switch ack.Op {
	case V5WebsocketTradeTopicAuth:
		if err := ack.err(); err != nil {
			return fmt.Errorf("auth failed: %w", err)
		}
	case V5WebsocketTradeTopicPong:
		if err := s.connection.PongHandler()("pong"); err != nil {
			return fmt.Errorf("pong: %w", err)
		}
	default:
		return s.handleResponse(message)
	}

	return nil
}

// Ping :
func (s *V5WebsocketTradeService) Ping() error {
	// NOTE: It appears that two messages need to be sent.
	// REF: https://github.com/hirokisan/bybit/pull/127#issuecomment-1537479346
	if err := s.writeControl(websocket.PingMessage, nil); err != nil {
		return err
	}

	if err := s.writeMessage(websocket.TextMessage, []byte(`{"op":"ping"}`)); err != nil {
		return err
	}

	return nil
}

// Close :
func (s *V5WebsocketTradeService) Close() error {
	if err := s.writeControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")); err != nil && !errors.Is(err, websocket.ErrCloseSent) {
		return err
	}

	return nil
}

func (s *V5WebsocketTradeService) writeMessage(messageType int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.connection.SetWriteDeadline(time.Now().Add(60 * time.Second))
	if err := s.connection.WriteMessage(messageType, body); err != nil {
		return err
	}

	return nil
}

func (s *V5WebsocketTradeService) writeControl(messageType int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.connection.WriteControl(messageType, body, time.Now().Add(60*time.Second)); err != nil {
		return err
	}

	return nil
}
