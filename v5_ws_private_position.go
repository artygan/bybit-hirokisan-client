package bybit

// SubscribePosition : changes of the positions of all categories
func (s *V5WebsocketPrivateService) SubscribePosition(
	f func(V5WebsocketPrivatePositionResponse) error,
) (func() error, error) {
	return s.subscribePosition(V5WebsocketPrivateTopicPosition, f)
}

// SubscribePositionByCategory : the same for one category only: linear, inverse or option
//
// Bybit does not accept the general topic and the topics of the categories in one request. Every Subscribe method sends
// its own request.
func (s *V5WebsocketPrivateService) SubscribePositionByCategory(
	category CategoryV5,
	f func(V5WebsocketPrivatePositionResponse) error,
) (func() error, error) {
	return s.subscribePosition(V5WebsocketPrivateTopicPosition.withCategory(category), f)
}

func (s *V5WebsocketPrivateService) subscribePosition(
	topic V5WebsocketPrivateTopic,
	f func(V5WebsocketPrivatePositionResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramPositionMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivatePositionResponse :
type V5WebsocketPrivatePositionResponse struct {
	ID           string                           `json:"id"`
	Topic        V5WebsocketPrivateTopic          `json:"topic"`
	CreationTime int64                            `json:"creationTime"`
	Data         []V5WebsocketPrivatePositionData `json:"data"`
}

// V5WebsocketPrivatePositionData :
type V5WebsocketPrivatePositionData struct {
	AutoAddMargin          int              `json:"autoAddMargin"`
	PositionIdx            int              `json:"positionIdx"`
	TradeMode              int              `json:"tradeMode"`
	RiskID                 int              `json:"riskId"`
	RiskLimitValue         string           `json:"riskLimitValue"`
	Symbol                 SymbolV5         `json:"symbol"`
	Side                   Side             `json:"side"`
	Size                   string           `json:"size"`
	EntryPrice             string           `json:"entryPrice"`
	Leverage               string           `json:"leverage"`
	PositionValue          string           `json:"positionValue"`
	MarkPrice              string           `json:"markPrice"`
	PositionBalance        string           `json:"positionBalance"`
	PositionIM             string           `json:"positionIM"`
	PositionMM             string           `json:"positionMM"`
	TakeProfit             string           `json:"takeProfit"`
	StopLoss               string           `json:"stopLoss"`
	TrailingStop           string           `json:"trailingStop"`
	UnrealisedPnl          string           `json:"unrealisedPnl"`
	CumRealisedPnl         string           `json:"cumRealisedPnl"`
	CreatedTime            string           `json:"createdTime"`
	UpdatedTime            string           `json:"updatedTime"`
	TpslMode               TpSlMode         `json:"tpslMode"`
	LiqPrice               string           `json:"liqPrice"`
	BustPrice              string           `json:"bustPrice"`
	Category               CategoryV5       `json:"category"`
	PositionStatus         string           `json:"positionStatus"`
	BreakEvenPrice         string           `json:"breakEvenPrice"`
	CurRealisedPnl         string           `json:"curRealisedPnl"`
	SessionAvgPrice        string           `json:"sessionAvgPrice"`
	Delta                  string           `json:"delta,omitempty"`
	Gamma                  string           `json:"gamma,omitempty"`
	Vega                   string           `json:"vega,omitempty"`
	Theta                  string           `json:"theta,omitempty"`
	NetDeltaRatio          string           `json:"netDeltaRatio"`
	AdlRankIndicator       AdlRankIndicator `json:"adlRankIndicator"`
	IsReduceOnly           bool             `json:"isReduceOnly"`
	OpenTime               int64            `json:"openTime"`
	Seq                    int64            `json:"seq"`
	MmrSysUpdatedTime      string           `json:"mmrSysUpdatedTime"`
	LeverageSysUpdatedTime string           `json:"leverageSysUpdatedTime"`
	PositionIMByMp         string           `json:"positionIMByMp"`
	PositionMMByMp         string           `json:"positionMMByMp"`
}

// Key :
func (r *V5WebsocketPrivatePositionResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}

// category returns the category of the data, which is the same in the whole message of a topic of one category.
func (r *V5WebsocketPrivatePositionResponse) category() CategoryV5 {
	if len(r.Data) == 0 {
		return ""
	}
	return CategoryV5(r.Data[0].Category)
}
