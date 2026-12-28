package bybit

// SubscribeFastExecution : executions of all categories with less delay and fewer fields than SubscribeExecution, only of the type Trade
func (s *V5WebsocketPrivateService) SubscribeFastExecution(
	f func(V5WebsocketPrivateFastExecutionResponse) error,
) (func() error, error) {
	return s.subscribeFastExecution(V5WebsocketPrivateTopicFastExecution, f)
}

// SubscribeFastExecutionByCategory : the same for one category only: spot, linear, inverse or option
//
// Bybit does not accept the general topic and the topics of the categories in one request. Every Subscribe method sends
// its own request.
func (s *V5WebsocketPrivateService) SubscribeFastExecutionByCategory(
	category CategoryV5,
	f func(V5WebsocketPrivateFastExecutionResponse) error,
) (func() error, error) {
	return s.subscribeFastExecution(V5WebsocketPrivateTopicFastExecution.withCategory(category), f)
}

func (s *V5WebsocketPrivateService) subscribeFastExecution(
	topic V5WebsocketPrivateTopic,
	f func(V5WebsocketPrivateFastExecutionResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramFastExecutionMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivateFastExecutionResponse :
type V5WebsocketPrivateFastExecutionResponse struct {
	Topic        V5WebsocketPrivateTopic               `json:"topic"`
	CreationTime int64                                 `json:"creationTime"`
	Data         []V5WebsocketPrivateFastExecutionData `json:"data"`
}

// V5WebsocketPrivateFastExecutionData :
type V5WebsocketPrivateFastExecutionData struct {
	Category    CategoryV5 `json:"category"`
	Symbol      SymbolV5   `json:"symbol"`
	OrderID     string     `json:"orderId"`
	IsMaker     bool       `json:"isMaker"`
	OrderLinkID string     `json:"orderLinkId"` // Always empty for a maker trade
	ExecID      string     `json:"execId"`
	ExecPrice   string     `json:"execPrice"`
	ExecQty     string     `json:"execQty"`
	Side        Side       `json:"side"`
	ExecTime    string     `json:"execTime"` // Executed timestamp (ms)
	Seq         int64      `json:"seq"`      // Cross sequence. Different symbols may have the same one
}

// Key :
func (r *V5WebsocketPrivateFastExecutionResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}

// category returns the category of the data, which is the same in the whole message of a topic of one category.
func (r *V5WebsocketPrivateFastExecutionResponse) category() CategoryV5 {
	if len(r.Data) == 0 {
		return ""
	}
	return CategoryV5(r.Data[0].Category)
}
