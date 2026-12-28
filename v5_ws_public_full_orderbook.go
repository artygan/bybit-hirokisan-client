package bybit

// SubscribeFullOrderBook : the whole depth of the order book, for spot, linear and inverse
//
// Only the changes are pushed, every 200 ms, and the first message is not a snapshot: take it from
// V5MarketService.GetFullOrderbook. Take it again when UpdateID is 1 or does not follow the previous one.
func (s *V5WebsocketPublicService) SubscribeFullOrderBook(
	key V5WebsocketPublicFullOrderBookParamKey,
	f func(V5WebsocketPublicFullOrderBookResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramFullOrderBookMap, key, f, key.Topic(), s.sendTopicCommand)
}

// V5WebsocketPublicFullOrderBookParamKey :
type V5WebsocketPublicFullOrderBookParamKey struct {
	Symbol SymbolV5
}

// Topic :
func (k *V5WebsocketPublicFullOrderBookParamKey) Topic() string {
	return V5WebsocketPublicTopicFullOrderBook.String() + "." + string(k.Symbol)
}

// V5WebsocketPublicFullOrderBookResponse :
type V5WebsocketPublicFullOrderBookResponse struct {
	Topic                   string                         `json:"topic"`
	Type                    string                         `json:"type"` // Always delta
	TimeStamp               int64                          `json:"ts"`
	Data                    V5WebsocketPublicOrderBookData `json:"data"` // Size 0 means that the price level should be deleted
	MatchingEngineTimestamp int64                          `json:"cts"`  // The timestamp (ms) from the matching engine when this orderbook data is produced
}

// Key :
func (r *V5WebsocketPublicFullOrderBookResponse) Key() V5WebsocketPublicFullOrderBookParamKey {
	return V5WebsocketPublicFullOrderBookParamKey{
		Symbol: SymbolV5(v5TopicFilter(r.Topic, V5WebsocketPublicTopicFullOrderBook.String())),
	}
}
