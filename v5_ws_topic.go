package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// isV5Topic reports whether the topic of a message is name itself or name with a filter,
// as "order" and "order.linear" are for "order".
func isV5Topic(topic string, name string) bool {
	return topic == name || strings.HasPrefix(topic, name+".")
}

// v5TopicFilter returns what follows name in a topic: "BTCUSDT" of "orderbook.full.BTCUSDT" for "orderbook.full".
func v5TopicFilter(topic string, name string) string {
	if !strings.HasPrefix(topic, name+".") {
		return ""
	}
	return strings.TrimPrefix(topic, name+".")
}

// v5WebsocketCommandResponse is the answer of the public and private channels to auth, subscribe and unsubscribe.
type v5WebsocketCommandResponse struct {
	Success *bool  `json:"success"`
	RetMsg  string `json:"ret_msg"`
	Op      string `json:"op"`
	// Data is an object with the topics for option. Other shapes are not expected and must not break the connection.
	Data json.RawMessage `json:"data"`
}

// parseV5WebsocketCommandResponse returns an error when the exchange rejects the command.
func parseV5WebsocketCommandResponse(respBody []byte) error {
	var resp v5WebsocketCommandResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return err
	}
	op := resp.Op
	if op == "" {
		op = "request"
	}
	var data struct {
		FailTopics []string `json:"failTopics"`
	}
	_ = json.Unmarshal(resp.Data, &data)

	reason := resp.RetMsg
	if len(data.FailTopics) != 0 {
		reason = strings.TrimSpace(strings.Join(data.FailTopics, ", ") + " " + reason)
	}
	if len(data.FailTopics) != 0 || (resp.Success != nil && !*resp.Success) {
		return fmt.Errorf("%s failed: %s", op, reason)
	}
	return nil
}

// buildV5TopicCommand returns the body of a subscribe or unsubscribe request.
func buildV5TopicCommand(op string, topic string) ([]byte, error) {
	return json.Marshal(struct {
		Op   string   `json:"op"`
		Args []string `json:"args"`
	}{
		Op:   op,
		Args: []string{topic},
	})
}

// subscribeV5Topic registers f, subscribes to the topic and returns a function that undoes both.
// send writes a subscribe or unsubscribe request for the topic.
func subscribeV5Topic[K comparable, R any](
	funcs map[K]func(R) error,
	key K,
	f func(R) error,
	topic string,
	send func(op string, topic string) error,
) (func() error, error) {
	if _, exist := funcs[key]; exist {
		return nil, errors.New("already registered for this key")
	}
	funcs[key] = f
	if err := send("subscribe", topic); err != nil {
		delete(funcs, key)
		return nil, err
	}
	return func() error {
		if err := send("unsubscribe", topic); err != nil {
			return err
		}
		delete(funcs, key)
		return nil
	}, nil
}

// callV5TopicFunc passes the message to the function that is registered for the key.
func callV5TopicFunc[K comparable, R any](funcs map[K]func(R) error, key K, resp R) error {
	f, exist := funcs[key]
	if !exist {
		return errors.New("func not found")
	}
	return f(resp)
}
