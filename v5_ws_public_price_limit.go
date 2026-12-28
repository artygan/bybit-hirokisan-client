package bybit

// SubscribePriceLimit : highest bid and lowest ask price allowed for an order, pushed every 300 ms
func (s *V5WebsocketPublicService) SubscribePriceLimit(
	key V5WebsocketPublicPriceLimitParamKey,
	f func(V5WebsocketPublicPriceLimitResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramPriceLimitMap, key, f, key.Topic(), s.sendTopicCommand)
}

// V5WebsocketPublicPriceLimitParamKey :
type V5WebsocketPublicPriceLimitParamKey struct {
	Symbol SymbolV5
}

// Topic :
func (k *V5WebsocketPublicPriceLimitParamKey) Topic() string {
	return V5WebsocketPublicTopicPriceLimit.String() + "." + string(k.Symbol)
}

// V5WebsocketPublicPriceLimitResponse :
type V5WebsocketPublicPriceLimitResponse struct {
	Topic     string                          `json:"topic"`
	TimeStamp int64                           `json:"ts"`
	Data      V5WebsocketPublicPriceLimitData `json:"data"`
}

// V5WebsocketPublicPriceLimitData :
type V5WebsocketPublicPriceLimitData struct {
	Symbol    SymbolV5 `json:"symbol"`
	BuyLimit  string   `json:"buyLmt"`  // Highest bid price
	SellLimit string   `json:"sellLmt"` // Lowest ask price
}

// Key :
func (r *V5WebsocketPublicPriceLimitResponse) Key() V5WebsocketPublicPriceLimitParamKey {
	return V5WebsocketPublicPriceLimitParamKey{
		Symbol: SymbolV5(v5TopicFilter(r.Topic, V5WebsocketPublicTopicPriceLimit.String())),
	}
}
