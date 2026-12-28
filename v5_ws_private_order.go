package bybit

// SubscribeOrder : changes of the orders of all categories
func (s *V5WebsocketPrivateService) SubscribeOrder(
	f func(V5WebsocketPrivateOrderResponse) error,
) (func() error, error) {
	return s.subscribeOrder(V5WebsocketPrivateTopicOrder, f)
}

// SubscribeOrderByCategory : the same for one category only: spot, linear, inverse or option
//
// Bybit does not accept the general topic and the topics of the categories in one request. Every Subscribe method sends
// its own request.
func (s *V5WebsocketPrivateService) SubscribeOrderByCategory(
	category CategoryV5,
	f func(V5WebsocketPrivateOrderResponse) error,
) (func() error, error) {
	return s.subscribeOrder(V5WebsocketPrivateTopicOrder.withCategory(category), f)
}

func (s *V5WebsocketPrivateService) subscribeOrder(
	topic V5WebsocketPrivateTopic,
	f func(V5WebsocketPrivateOrderResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramOrderMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivateOrderResponse :
type V5WebsocketPrivateOrderResponse struct {
	ID           string                        `json:"id"`
	Topic        V5WebsocketPrivateTopic       `json:"topic"`
	CreationTime int64                         `json:"creationTime"`
	Data         []V5WebsocketPrivateOrderData `json:"data"`
}

// V5WebsocketPrivateOrderData :
type V5WebsocketPrivateOrderData struct {
	AvgPrice              string                `json:"avgPrice"`
	BlockTradeID          string                `json:"blockTradeId"`
	CancelType            string                `json:"cancelType"`
	Category              string                `json:"category"`
	CloseOnTrigger        bool                  `json:"closeOnTrigger"`
	CreatedTime           string                `json:"createdTime"`
	CumExecFee            string                `json:"cumExecFee"`
	CumExecQty            string                `json:"cumExecQty"`
	CumExecValue          string                `json:"cumExecValue"`
	LeavesQty             string                `json:"leavesQty"`
	LeavesValue           string                `json:"leavesValue"`
	OrderID               string                `json:"orderId"`
	OrderIv               string                `json:"orderIv"`
	IsLeverage            string                `json:"isLeverage"`
	LastPriceOnCreated    string                `json:"lastPriceOnCreated"`
	OrderStatus           OrderStatus           `json:"orderStatus"`
	OrderLinkID           string                `json:"orderLinkId"`
	OrderType             OrderType             `json:"orderType"`
	PositionIdx           int                   `json:"positionIdx"`
	Price                 string                `json:"price"`
	Qty                   string                `json:"qty"`
	ReduceOnly            bool                  `json:"reduceOnly"`
	RejectReason          string                `json:"rejectReason"`
	Side                  Side                  `json:"side"`
	SlTriggerBy           TriggerBy             `json:"slTriggerBy"`
	StopLoss              string                `json:"stopLoss"`
	StopOrderType         string                `json:"stopOrderType"`
	Symbol                SymbolV5              `json:"symbol"`
	TakeProfit            string                `json:"takeProfit"`
	TimeInForce           TimeInForce           `json:"timeInForce"`
	TpTriggerBy           TriggerBy             `json:"tpTriggerBy"`
	TriggerBy             TriggerBy             `json:"triggerBy"`
	TriggerDirection      TriggerDirection      `json:"triggerDirection"`
	TriggerPrice          string                `json:"triggerPrice"`
	UpdatedTime           string                `json:"updatedTime"`
	ParentOrderLinkID     string                `json:"parentOrderLinkId"`
	IsPLP                 bool                  `json:"isPlp"`
	BrokerOrderPrice      string                `json:"brokerOrderPrice"`
	CreateType            CreateTypeV5          `json:"createType"`
	ClosedPnl             string                `json:"closedPnl"`
	FeeCurrency           string                `json:"feeCurrency"`
	OcoTriggerBy          string                `json:"ocoTriggerBy"`
	MarketUnit            MarketUnit            `json:"marketUnit"`
	SlippageToleranceType SlippageToleranceType `json:"slippageToleranceType"`
	SlippageTolerance     string                `json:"slippageTolerance"`
	TpSlMode              TpSlMode              `json:"tpslMode"`
	TpLimitPrice          string                `json:"tpLimitPrice"`
	SlLimitPrice          string                `json:"slLimitPrice"`
	PlaceType             string                `json:"placeType"`
	SmpType               SmpTypeV5             `json:"smpType"`
	SmpGroup              string                `json:"smpGroup"`
	SmpOrderID            string                `json:"smpOrderId"`
	CumFeeDetail          V5CumFeeDetail        `json:"cumFeeDetail"`
	RpiTakerAccess        bool                  `json:"rpiTakerAccess"`
	RpiMatchedQty         string                `json:"rpiMatchedQty"`
}

// Key :
func (r *V5WebsocketPrivateOrderResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}

// category returns the category of the data, which is the same in the whole message of a topic of one category.
func (r *V5WebsocketPrivateOrderResponse) category() CategoryV5 {
	if len(r.Data) == 0 {
		return ""
	}

	return CategoryV5(r.Data[0].Category)
}
