package bybit

// SubscribeGreeks : changes of the greeks, option only
func (s *V5WebsocketPrivateService) SubscribeGreeks(
	f func(V5WebsocketPrivateGreeksResponse) error,
) (func() error, error) {
	topic := V5WebsocketPrivateTopicGreeks
	return subscribeV5Topic(s.paramGreeksMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivateGreeksResponse :
type V5WebsocketPrivateGreeksResponse struct {
	ID           string                         `json:"id"`
	Topic        V5WebsocketPrivateTopic        `json:"topic"`
	CreationTime int64                          `json:"creationTime"`
	Data         []V5WebsocketPrivateGreeksData `json:"data"`
}

// V5WebsocketPrivateGreeksData :
type V5WebsocketPrivateGreeksData struct {
	BaseCoin   Coin   `json:"baseCoin"`
	TotalDelta string `json:"totalDelta"`
	TotalGamma string `json:"totalGamma"`
	TotalVega  string `json:"totalVega"`
	TotalTheta string `json:"totalTheta"`
}

// Key :
func (r *V5WebsocketPrivateGreeksResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}
