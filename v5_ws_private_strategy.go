package bybit

// SubscribeStrategy : changes of the strategies, such as TWAP, iceberg and chase orders
func (s *V5WebsocketPrivateService) SubscribeStrategy(
	f func(V5WebsocketPrivateStrategyResponse) error,
) (func() error, error) {
	topic := V5WebsocketPrivateTopicStrategy
	return subscribeV5Topic(s.paramStrategyMap, V5WebsocketPrivateParamKey{Topic: topic}, f, string(topic), s.sendTopicCommand)
}

// V5WebsocketPrivateStrategyResponse :
type V5WebsocketPrivateStrategyResponse struct {
	ID           string                           `json:"id"`
	Topic        V5WebsocketPrivateTopic          `json:"topic"`
	CreationTime int64                            `json:"creationTime"`
	Data         []V5WebsocketPrivateStrategyData `json:"data"`
}

// V5WebsocketPrivateStrategyData :
type V5WebsocketPrivateStrategyData struct {
	StrategyID          string   `json:"strategyId"`
	StrategyType        string   `json:"strategyType"` // twap, chaseOrder, iceberg, pov
	Category            string   `json:"category"`     // UTA_USDT, UTA_USDC, UTA_USDC_FUTURE, UTA_SPOT, UTA_INVERSE, UTA_INVERSE_FUTURE, UTA_USDT_FUTURE
	Symbol              SymbolV5 `json:"symbol"`
	Size                string   `json:"size"`
	Side                Side     `json:"side"`
	Duration            int      `json:"duration"`      // Execution duration in seconds. TWAP only
	Status              int      `json:"status"`        // 2: running, 3: terminated, 4: terminated but orders are not filled, 5: paused, 6: not yet triggered
	TerminateType       int      `json:"terminateType"` // 0: not terminated, 1: user stopped, 2: completed normally, 3: insufficient balance
	TerminateRemark     string   `json:"terminateRemark"`
	ExecutedDuration    int      `json:"executedDuration"`
	ExecutedSize        string   `json:"executedSize"`
	ExecutedAvgPrice    string   `json:"executedAvgPrice"`
	ExecutedStartTime   int64    `json:"executedStartTimeE3"` // Timestamp (ms)
	ExecutedEndTime     int64    `json:"executedEndTimeE3"`   // Timestamp (ms). 0 means not yet ended
	CreatedTime         int64    `json:"createdTimeE3"`       // Timestamp (ms)
	UpdatedTime         int64    `json:"updatedTimeE3"`       // Timestamp (ms)
	IsRandom            bool     `json:"isRandom"`            // Whether to randomize order quantity. TWAP only
	ReduceOnly          bool     `json:"reduceOnly"`
	LimitPrice          string   `json:"limitPrice"`
	TriggerCount        int      `json:"triggerCount"`    // Number of times the strategy is executed
	TradingCount        int      `json:"tradingCount"`    // Number of orders placed
	ChaseDistance       string   `json:"chaseDistance"`   // Absolute value. Chase and iceberg
	ChasePercentE4      int      `json:"ChasePercentE4"`  // 100 means 1%. Chase and iceberg
	MaxChasePrice       string   `json:"maxChasePrice"`   // Chase and iceberg
	ChaseOrderPrice     string   `json:"chaseOrderPrice"` // Current price of the chase order. Chase only
	StrategyPrefer      string   `json:"strategyPrefer"`  // limit, priceSpeedBalance, fastestExecution, quickExecution
	Interval            int      `json:"interval"`        // Order interval in seconds. TWAP only
	LeverageType        int      `json:"leverageType"`    // 0: normal, 1: margin (spot only)
	PostOnly            int      `json:"postOnly"`        // 0: non-post-only, 1: post-only. Iceberg only
	TriggerPrice        string   `json:"triggerPrice"`
	IsTriggered         bool     `json:"isTriggered"`
	StrategyTp          string   `json:"strategyTp"`
	StrategySl          string   `json:"strategySl"`
	OrderType           string   `json:"orderType"` // 1: market order, 2: limit order
	OrderPriceOffset    string   `json:"orderPriceOffset"`
	PositionValue       string   `json:"positionValue"` // Empty unless the order is based on value
	FilledPositionValue string   `json:"filledPositionValue"`
}

// Key :
func (r *V5WebsocketPrivateStrategyResponse) Key() V5WebsocketPrivateParamKey {
	return V5WebsocketPrivateParamKey{
		Topic: r.Topic,
	}
}
