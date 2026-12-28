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

// V5WebsocketPrivateServiceI :
type V5WebsocketPrivateServiceI interface {
	Start(context.Context, ErrHandler) error
	Subscribe() error
	Run() error
	Ping() error
	Close() error

	SubscribeOrder(
		func(V5WebsocketPrivateOrderResponse) error,
	) (func() error, error)

	SubscribeOrderByCategory(
		CategoryV5,
		func(V5WebsocketPrivateOrderResponse) error,
	) (func() error, error)

	SubscribePosition(
		func(V5WebsocketPrivatePositionResponse) error,
	) (func() error, error)

	SubscribePositionByCategory(
		CategoryV5,
		func(V5WebsocketPrivatePositionResponse) error,
	) (func() error, error)

	SubscribeExecution(
		func(V5WebsocketPrivateExecutionResponse) error,
	) (func() error, error)

	SubscribeExecutionByCategory(
		CategoryV5,
		func(V5WebsocketPrivateExecutionResponse) error,
	) (func() error, error)

	SubscribeWallet(
		func(V5WebsocketPrivateWalletResponse) error,
	) (func() error, error)

	SubscribeFastExecution(
		func(V5WebsocketPrivateFastExecutionResponse) error,
	) (func() error, error)

	SubscribeFastExecutionByCategory(
		CategoryV5,
		func(V5WebsocketPrivateFastExecutionResponse) error,
	) (func() error, error)

	SubscribeGreeks(
		func(V5WebsocketPrivateGreeksResponse) error,
	) (func() error, error)

	SubscribeStrategy(
		func(V5WebsocketPrivateStrategyResponse) error,
	) (func() error, error)

	SubscribeDcp(V5WebsocketPrivateDcpProduct) (func() error, error)
}

// V5WebsocketPrivateService :
type V5WebsocketPrivateService struct {
	client     *WebSocketClient
	connection *websocket.Conn

	mu sync.Mutex

	paramOrderMap         map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateOrderResponse) error
	paramPositionMap      map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivatePositionResponse) error
	paramExecutionMap     map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateExecutionResponse) error
	paramWalletMap        map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateWalletResponse) error
	paramFastExecutionMap map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateFastExecutionResponse) error
	paramGreeksMap        map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateGreeksResponse) error
	paramStrategyMap      map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateStrategyResponse) error
}

const (
	// V5WebsocketPrivatePath :
	V5WebsocketPrivatePath = "/v5/private"
)

// V5WebsocketPrivateTopic :
type V5WebsocketPrivateTopic string

const (
	// V5WebsocketPrivateTopicPong :
	V5WebsocketPrivateTopicPong V5WebsocketPrivateTopic = "pong"

	// V5WebsocketPrivateTopicOrder :
	V5WebsocketPrivateTopicOrder V5WebsocketPrivateTopic = "order"

	// V5WebsocketPrivateTopicPosition :
	V5WebsocketPrivateTopicPosition V5WebsocketPrivateTopic = "position"

	// V5WebsocketPrivateTopicExecution :
	V5WebsocketPrivateTopicExecution V5WebsocketPrivateTopic = "execution"

	// V5WebsocketPrivateTopicWallet :
	V5WebsocketPrivateTopicWallet V5WebsocketPrivateTopic = "wallet"
	// V5WebsocketPrivateTopicFastExecution :
	V5WebsocketPrivateTopicFastExecution V5WebsocketPrivateTopic = "execution.fast"
	// V5WebsocketPrivateTopicGreeks :
	V5WebsocketPrivateTopicGreeks V5WebsocketPrivateTopic = "greeks"
	// V5WebsocketPrivateTopicStrategy :
	V5WebsocketPrivateTopicStrategy V5WebsocketPrivateTopic = "strategy"
	// V5WebsocketPrivateTopicDcp :
	V5WebsocketPrivateTopicDcp V5WebsocketPrivateTopic = "dcp"
)

// V5WebsocketPrivateParamKey :
type V5WebsocketPrivateParamKey struct {
	Topic V5WebsocketPrivateTopic
}

// v5WebsocketPrivateTopics lists the known topics. A topic that continues another one, such as execution.fast, goes first.
var v5WebsocketPrivateTopics = []V5WebsocketPrivateTopic{
	V5WebsocketPrivateTopicOrder,
	V5WebsocketPrivateTopicPosition,
	V5WebsocketPrivateTopicFastExecution,
	V5WebsocketPrivateTopicExecution,
	V5WebsocketPrivateTopicWallet,
	V5WebsocketPrivateTopicGreeks,
	V5WebsocketPrivateTopicStrategy,
}

// judgeTopic returns the topic of a message without the category, or an empty one when there is nothing to handle.
// A rejected authentication or subscription is returned as an error.
func (s *V5WebsocketPrivateService) judgeTopic(respBody []byte) (V5WebsocketPrivateTopic, error) {
	var parsedData struct {
		Op    string `json:"op"`
		Topic string `json:"topic"`
	}
	if err := json.Unmarshal(respBody, &parsedData); err != nil {
		return "", err
	}

	if parsedData.Op == "pong" {
		return V5WebsocketPrivateTopicPong, nil
	}

	if parsedData.Topic == "" {
		return "", parseV5WebsocketCommandResponse(respBody)
	}

	for _, topic := range v5WebsocketPrivateTopics {
		if isV5Topic(parsedData.Topic, string(topic)) {
			return topic, nil
		}
	}

	return "", nil
}

// withCategory returns the topic that is limited to one category, such as order.linear.
func (t V5WebsocketPrivateTopic) withCategory(category CategoryV5) V5WebsocketPrivateTopic {
	return t + "." + V5WebsocketPrivateTopic(category)
}

// callV5PrivateTopicFunc passes the message to the function that is registered for its topic.
//
// The documentation does not show which topic the messages of a subscription such as order.linear have. If it is just
// order and there is no function for all categories, the function is chosen by the category of the data.
func callV5PrivateTopicFunc[R any](
	funcs map[V5WebsocketPrivateParamKey]func(R) error,
	key V5WebsocketPrivateParamKey,
	category CategoryV5,
	resp R,
) error {
	if _, exist := funcs[key]; !exist && category != "" {
		key.Topic = key.Topic.withCategory(category)
	}

	return callV5TopicFunc(funcs, key, resp)
}

// parseResponse :
func (s *V5WebsocketPrivateService) parseResponse(respBody []byte, response any) error {
	if err := json.Unmarshal(respBody, &response); err != nil {
		return err
	}

	return nil
}

// Subscribe : Apply for authentication when establishing a connection.
func (s *V5WebsocketPrivateService) Subscribe() error {
	param, err := s.client.buildAuthParam()
	if err != nil {
		return err
	}

	if err := s.writeMessage(websocket.TextMessage, param); err != nil {
		return err
	}

	return nil
}

// ErrHandler :
type ErrHandler func(isWebsocketClosed bool, err error)

// Start :
func (s *V5WebsocketPrivateService) Start(ctx context.Context, errHandler ErrHandler) error {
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
			s.client.debugf("caught websocket private service interrupt signal")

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
func (s *V5WebsocketPrivateService) Run() error {
	_, message, err := s.connection.ReadMessage()
	if err != nil {
		return err
	}

	topic, err := s.judgeTopic(message)
	if err != nil {
		return err
	}

	switch topic {
	case V5WebsocketPrivateTopicPong:
		if err := s.connection.PongHandler()("pong"); err != nil {
			return fmt.Errorf("pong: %w", err)
		}
	case V5WebsocketPrivateTopicOrder:
		var resp V5WebsocketPrivateOrderResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5PrivateTopicFunc(s.paramOrderMap, resp.Key(), resp.category(), resp)
	case V5WebsocketPrivateTopicPosition:
		var resp V5WebsocketPrivatePositionResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5PrivateTopicFunc(s.paramPositionMap, resp.Key(), resp.category(), resp)
	case V5WebsocketPrivateTopicExecution:
		var resp V5WebsocketPrivateExecutionResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5PrivateTopicFunc(s.paramExecutionMap, resp.Key(), resp.category(), resp)
	case V5WebsocketPrivateTopicWallet:
		var resp V5WebsocketPrivateWalletResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		f, err := s.retrieveWalletFunc(resp.Key())
		if err != nil {
			return err
		}

		if err := f(resp); err != nil {
			return err
		}
	case V5WebsocketPrivateTopicFastExecution:
		var resp V5WebsocketPrivateFastExecutionResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5PrivateTopicFunc(s.paramFastExecutionMap, resp.Key(), resp.category(), resp)
	case V5WebsocketPrivateTopicGreeks:
		var resp V5WebsocketPrivateGreeksResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5TopicFunc(s.paramGreeksMap, resp.Key(), resp)
	case V5WebsocketPrivateTopicStrategy:
		var resp V5WebsocketPrivateStrategyResponse
		if err := s.parseResponse(message, &resp); err != nil {
			return err
		}

		return callV5TopicFunc(s.paramStrategyMap, resp.Key(), resp)
	}

	return nil
}

// Ping :
func (s *V5WebsocketPrivateService) Ping() error {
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
func (s *V5WebsocketPrivateService) Close() error {
	if err := s.writeControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")); err != nil && !errors.Is(err, websocket.ErrCloseSent) {
		return err
	}

	return nil
}

// sendTopicCommand : op is subscribe or unsubscribe
func (s *V5WebsocketPrivateService) sendTopicCommand(op string, topic string) error {
	buf, err := buildV5TopicCommand(op, topic)
	if err != nil {
		return err
	}

	return s.writeMessage(websocket.TextMessage, buf)
}

func (s *V5WebsocketPrivateService) writeMessage(messageType int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.connection.SetWriteDeadline(time.Now().Add(60 * time.Second))
	if err := s.connection.WriteMessage(messageType, body); err != nil {
		return err
	}

	return nil
}

func (s *V5WebsocketPrivateService) writeControl(messageType int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.connection.WriteControl(messageType, body, time.Now().Add(60*time.Second)); err != nil {
		return err
	}

	return nil
}
