package bybit

// SubscribeExecution : executions of all categories
func (s *V5WebsocketPrivateService) SubscribeExecution(
	f func(V5WebsocketPrivateExecutionResponse) error,
) (func() error, error) {
	return s.subscribeExecution(V5WebsocketPrivateTopicExecution, f)
}

// SubscribeExecutionByCategory : the same for one category only: spot, linear, inverse or option
//
// Bybit does not accept the general topic and the topics of the categories in one request. Every Subscribe method sends
// its own request.
func (s *V5WebsocketPrivateService) SubscribeExecutionByCategory(
	category CategoryV5,
	f func(V5WebsocketPrivateExecutionResponse) error,
) (func() error, error) {
	return s.subscribeExecution(V5WebsocketPrivateTopicExecution.withCategory(category), f)
}

func (s *V5WebsocketPrivateService) subscribeExecution(
	topic V5WebsocketPrivateTopic,
	f func(V5WebsocketPrivateExecutionResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramExecutionMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivateExecutionResponse :
type V5WebsocketPrivateExecutionResponse struct {
	ID           string                            `json:"id"`
	Topic        V5WebsocketPrivateTopic           `json:"topic"`
	CreationTime int64                             `json:"creationTime"`
	Data         []V5WebsocketPrivateExecutionData `json:"data"`
}

// V5WebsocketPrivateExecutionData :
type V5WebsocketPrivateExecutionData struct {
	Category        CategoryV5   `json:"category"`
	Symbol          SymbolV5     `json:"symbol"`
	ExecFee         string       `json:"execFee"`
	ExecID          string       `json:"execId"`
	ExecPrice       string       `json:"execPrice"`
	ExecQty         string       `json:"execQty"`
	ExecType        ExecTypeV5   `json:"execType"`
	ExecValue       string       `json:"execValue"`
	IsMaker         bool         `json:"isMaker"`
	FeeRate         string       `json:"feeRate"`
	TradeIv         string       `json:"tradeIv"`
	MarkIv          string       `json:"markIv"`
	BlockTradeID    string       `json:"blockTradeId"`
	MarkPrice       string       `json:"markPrice"`
	IndexPrice      string       `json:"indexPrice"`
	UnderlyingPrice string       `json:"underlyingPrice"`
	LeavesQty       string       `json:"leavesQty"`
	OrderID         string       `json:"orderId"`
	OrderLinkID     string       `json:"orderLinkId"`
	OrderPrice      string       `json:"orderPrice"`
	OrderQty        string       `json:"orderQty"`
	OrderType       OrderType    `json:"orderType"`
	StopOrderType   string       `json:"stopOrderType"`
	Side            Side         `json:"side"`
	ExecTime        string       `json:"execTime"`
	IsLeverage      string       `json:"isLeverage"`
	ClosedSize      string       `json:"closedSize"`
	CrossSequence   int64        `json:"seq"`
	CreateType      CreateTypeV5 `json:"createType"`
	ExecPnl         string       `json:"execPnl"`
	ExtraFees       V5ExtraFees  `json:"extraFees"`
	FeeCurrency     string       `json:"feeCurrency"`
	MarketUnit      MarketUnit   `json:"marketUnit"`
}

// Key :
func (r *V5WebsocketPrivateExecutionResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}

// category returns the category of the data, which is the same in the whole message of a topic of one category.
func (r *V5WebsocketPrivateExecutionResponse) category() CategoryV5 {
	if len(r.Data) == 0 {
		return ""
	}
	return CategoryV5(r.Data[0].Category)
}
