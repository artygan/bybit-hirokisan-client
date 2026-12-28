package bybit

import (
	"github.com/google/go-querystring/query"
)

// V5PreUpgradeServiceI :
type V5PreUpgradeServiceI interface {
	GetOrderHistory(V5GetPreUpgradeOrderHistoryParam) (*V5GetPreUpgradeOrderHistoryResponse, error)
	GetExecutionList(V5GetPreUpgradeExecutionListParam) (*V5GetPreUpgradeExecutionListResponse, error)
	GetClosedPnL(V5GetPreUpgradeClosedPnLParam) (*V5GetPreUpgradeClosedPnLResponse, error)
	GetTransactionLog(V5GetPreUpgradeTransactionLogParam) (*V5GetPreUpgradeTransactionLogResponse, error)
	GetDeliveryRecord(V5GetPreUpgradeDeliveryRecordParam) (*V5GetPreUpgradeDeliveryRecordResponse, error)
	GetSettlementRecord(V5GetPreUpgradeSettlementRecordParam) (*V5GetPreUpgradeSettlementRecordResponse, error)
}

// V5PreUpgradeService :
// It returns the records made before the account was upgraded to a unified account.
type V5PreUpgradeService struct {
	client *Client
}

// V5GetPreUpgradeOrderHistoryParam :
type V5GetPreUpgradeOrderHistoryParam struct {
	Category CategoryV5 `url:"category"` // linear, inverse, option

	Symbol      *SymbolV5    `url:"symbol,omitempty"`   // Without it the orders with settleCoin USDT are returned. Required for USDC perpetuals
	BaseCoin    *Coin        `url:"baseCoin,omitempty"` // Base coin, uppercase only
	OrderID     *string      `url:"orderId,omitempty"`
	OrderLinkID *string      `url:"orderLinkId,omitempty"`
	OrderFilter *OrderFilter `url:"orderFilter,omitempty"` // Order: active order, StopOrder: conditional order
	OrderStatus *OrderStatus `url:"orderStatus,omitempty"`
	StartTime   *int64       `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime     *int64       `url:"endTime,omitempty"`   // The end timestamp (ms)
	Limit       *int         `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor      *string      `url:"cursor,omitempty"`
}

// V5GetPreUpgradeOrderHistoryResponse :
type V5GetPreUpgradeOrderHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeOrderHistoryResult `json:"result"`
}

// V5GetPreUpgradeOrderHistoryResult :
type V5GetPreUpgradeOrderHistoryResult struct {
	Category       CategoryV5          `json:"category"`
	List           []V5PreUpgradeOrder `json:"list"`
	NextPageCursor string              `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5PreUpgradeOrder :
type V5PreUpgradeOrder struct {
	OrderID            string      `json:"orderId"`
	OrderLinkID        string      `json:"orderLinkId"`
	BlockTradeID       string      `json:"blockTradeId"`
	Symbol             SymbolV5    `json:"symbol"`
	Price              string      `json:"price"` // Order price
	Qty                string      `json:"qty"`   // Order qty
	Side               Side        `json:"side"`
	IsLeverage         string      `json:"isLeverage"` // Useless field for those orders before upgraded
	PositionIdx        int         `json:"positionIdx"`
	OrderStatus        OrderStatus `json:"orderStatus"`
	CancelType         string      `json:"cancelType"`
	RejectReason       string      `json:"rejectReason"`
	AvgPrice           string      `json:"avgPrice"`
	LeavesQty          string      `json:"leavesQty"`    // The remaining qty not executed
	LeavesValue        string      `json:"leavesValue"`  // The estimated value not executed
	CumExecQty         string      `json:"cumExecQty"`   // Cumulative executed order qty
	CumExecValue       string      `json:"cumExecValue"` // Cumulative executed order value
	CumExecFee         string      `json:"cumExecFee"`   // Cumulative executed trading fee
	TimeInForce        TimeInForce `json:"timeInForce"`
	OrderType          OrderType   `json:"orderType"`
	StopOrderType      string      `json:"stopOrderType"`
	OrderIv            string      `json:"orderIv"` // Implied volatility
	TriggerPrice       string      `json:"triggerPrice"`
	TakeProfit         string      `json:"takeProfit"`         // Take profit price
	StopLoss           string      `json:"stopLoss"`           // Stop loss price
	TpTriggerBy        string      `json:"tpTriggerBy"`        // The price type to trigger take profit
	SlTriggerBy        string      `json:"slTriggerBy"`        // The price type to trigger stop loss
	TriggerDirection   int         `json:"triggerDirection"`   // Trigger direction. 1: rise, 2: fall
	TriggerBy          TriggerBy   `json:"triggerBy"`          // The price type of trigger price
	LastPriceOnCreated string      `json:"lastPriceOnCreated"` // Last price when place the order
	ReduceOnly         bool        `json:"reduceOnly"`
	CloseOnTrigger     bool        `json:"closeOnTrigger"`
	PlaceType          string      `json:"placeType"` // Place type, option used. iv, price
	SmpType            SmpTypeV5   `json:"smpType"`
	SmpGroup           int         `json:"smpGroup"` // Smp group ID. If the UID has no group, it is 0 by default
	SmpOrderID         string      `json:"smpOrderId"`
	CreatedTime        string      `json:"createdTime"` // Order created timestamp (ms)
	UpdatedTime        string      `json:"updatedTime"` // Order updated timestamp (ms)
}

// GetOrderHistory : Get Pre-upgrade Order History
// Category spot is off since 2026-08-31, the other categories work.
func (s *V5PreUpgradeService) GetOrderHistory(param V5GetPreUpgradeOrderHistoryParam) (*V5GetPreUpgradeOrderHistoryResponse, error) {
	var res V5GetPreUpgradeOrderHistoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/order/history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPreUpgradeExecutionListParam :
type V5GetPreUpgradeExecutionListParam struct {
	Category CategoryV5 `url:"category"` // linear, inverse, option

	Symbol      *SymbolV5   `url:"symbol,omitempty"`
	OrderID     *string     `url:"orderId,omitempty"`
	OrderLinkID *string     `url:"orderLinkId,omitempty"`
	BaseCoin    *Coin       `url:"baseCoin,omitempty"`  // Base coin, uppercase only
	StartTime   *int64      `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime     *int64      `url:"endTime,omitempty"`   // The end timestamp (ms)
	ExecType    *ExecTypeV5 `url:"execType,omitempty"`
	Limit       *int        `url:"limit,omitempty"` // Limit for data size per page. [1, 100]. Default: 50
	Cursor      *string     `url:"cursor,omitempty"`
}

// V5GetPreUpgradeExecutionListResponse :
type V5GetPreUpgradeExecutionListResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeExecutionListResult `json:"result"`
}

// V5GetPreUpgradeExecutionListResult :
type V5GetPreUpgradeExecutionListResult struct {
	Category       CategoryV5              `json:"category"`
	List           []V5PreUpgradeExecution `json:"list"`
	NextPageCursor string                  `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5PreUpgradeExecution :
type V5PreUpgradeExecution struct {
	Symbol          SymbolV5   `json:"symbol"`
	OrderID         string     `json:"orderId"`
	OrderLinkID     string     `json:"orderLinkId"`
	Side            Side       `json:"side"`
	OrderPrice      string     `json:"orderPrice"`
	OrderQty        string     `json:"orderQty"`
	LeavesQty       string     `json:"leavesQty"` // The remaining qty not executed
	OrderType       OrderType  `json:"orderType"`
	StopOrderType   string     `json:"stopOrderType"`
	ExecFee         string     `json:"execFee"`   // Executed trading fee
	ExecID          string     `json:"execId"`    // Execution ID
	ExecPrice       string     `json:"execPrice"` // Execution price
	ExecQty         string     `json:"execQty"`   // Execution qty
	ExecType        ExecTypeV5 `json:"execType"`
	ExecValue       string     `json:"execValue"` // Executed order value
	ExecTime        string     `json:"execTime"`  // Executed timestamp (ms)
	IsMaker         bool       `json:"isMaker"`
	FeeRate         string     `json:"feeRate"`         // Trading fee rate
	TradeIv         string     `json:"tradeIv"`         // Implied volatility
	MarkIv          string     `json:"markIv"`          // Implied volatility of mark price
	MarkPrice       string     `json:"markPrice"`       // The mark price of the symbol when executing
	IndexPrice      string     `json:"indexPrice"`      // The index price of the symbol when executing
	UnderlyingPrice string     `json:"underlyingPrice"` // The underlying price of the symbol when executing
	BlockTradeID    string     `json:"blockTradeId"`    // Paradigm block trade ID
	ClosedSize      string     `json:"closedSize"`
}

// GetExecutionList : Get Pre-upgrade Trade History
// Category spot is off since 2026-08-31, the other categories work.
func (s *V5PreUpgradeService) GetExecutionList(param V5GetPreUpgradeExecutionListParam) (*V5GetPreUpgradeExecutionListResponse, error) {
	var res V5GetPreUpgradeExecutionListResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/execution/list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPreUpgradeClosedPnLParam :
type V5GetPreUpgradeClosedPnLParam struct {
	Category CategoryV5 `url:"category"` // linear, inverse
	Symbol   SymbolV5   `url:"symbol"`

	StartTime *int64  `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64  `url:"endTime,omitempty"`   // The end timestamp (ms)
	Limit     *int    `url:"limit,omitempty"`     // Limit for data size per page. [1, 100]. Default: 50
	Cursor    *string `url:"cursor,omitempty"`
}

// V5GetPreUpgradeClosedPnLResponse :
type V5GetPreUpgradeClosedPnLResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeClosedPnLResult `json:"result"`
}

// V5GetPreUpgradeClosedPnLResult :
type V5GetPreUpgradeClosedPnLResult struct {
	Category       CategoryV5              `json:"category"`
	List           []V5PreUpgradeClosedPnL `json:"list"`
	NextPageCursor string                  `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5PreUpgradeClosedPnL :
type V5PreUpgradeClosedPnL struct {
	Symbol        SymbolV5   `json:"symbol"`
	OrderID       string     `json:"orderId"`
	Side          Side       `json:"side"`
	Qty           string     `json:"qty"` // Order qty
	OrderPrice    string     `json:"orderPrice"`
	OrderType     OrderType  `json:"orderType"`
	ExecType      ExecTypeV5 `json:"execType"`
	ClosedSize    string     `json:"closedSize"`
	CumEntryValue string     `json:"cumEntryValue"` // Cumulated Position value
	AvgEntryPrice string     `json:"avgEntryPrice"` // Average entry price
	CumExitValue  string     `json:"cumExitValue"`  // Cumulated exit position value
	AvgExitPrice  string     `json:"avgExitPrice"`  // Average exit price
	ClosedPnl     string     `json:"closedPnl"`
	FillCount     string     `json:"fillCount"` // The number of fills in a single order
	Leverage      string     `json:"leverage"`
	CreatedTime   string     `json:"createdTime"` // The created time (ms)
	UpdatedTime   string     `json:"updatedTime"` // The updated time (ms)
}

// GetClosedPnL : Get Pre-upgrade Closed PnL
func (s *V5PreUpgradeService) GetClosedPnL(param V5GetPreUpgradeClosedPnLParam) (*V5GetPreUpgradeClosedPnLResponse, error) {
	var res V5GetPreUpgradeClosedPnLResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/position/closed-pnl", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPreUpgradeTransactionLogParam :
type V5GetPreUpgradeTransactionLogParam struct {
	Category CategoryV5 `url:"category"` // linear, option

	BaseCoin  *Coin                 `url:"baseCoin,omitempty"`
	Type      *TransactionLogTypeV5 `url:"type,omitempty"`
	StartTime *int64                `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64                `url:"endTime,omitempty"`   // The end timestamp (ms)
	Limit     *int                  `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor    *string               `url:"cursor,omitempty"`
}

// V5GetPreUpgradeTransactionLogResponse :
type V5GetPreUpgradeTransactionLogResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeTransactionLogResult `json:"result"`
}

// V5GetPreUpgradeTransactionLogResult :
type V5GetPreUpgradeTransactionLogResult struct {
	List           []V5PreUpgradeTransactionLog `json:"list"`
	NextPageCursor string                       `json:"nextPageCursor"` // Cursor
}

// V5PreUpgradeTransactionLog :
type V5PreUpgradeTransactionLog struct {
	Symbol          SymbolV5             `json:"symbol"`
	Category        CategoryV5           `json:"category"`
	Side            Side                 `json:"side"`
	TransactionTime string               `json:"transactionTime"` // Transaction timestamp (ms)
	Type            TransactionLogTypeV5 `json:"type"`
	Qty             string               `json:"qty"`
	Size            string               `json:"size"`
	Currency        Coin                 `json:"currency"`
	TradePrice      string               `json:"tradePrice"`
	Funding         string               `json:"funding"` // Positive: received, negative: paid
	Fee             string               `json:"fee"`     // Positive: expense, negative: rebate
	CashFlow        string               `json:"cashFlow"`
	Change          string               `json:"change"`
	CashBalance     string               `json:"cashBalance"`
	FeeRate         string               `json:"feeRate"` // Funding fee rate if Type is SETTLEMENT
	BonusChange     string               `json:"bonusChange"`
	TradeID         string               `json:"tradeId"`
	OrderID         string               `json:"orderId"`
	OrderLinkID     string               `json:"orderLinkId"`
}

// GetTransactionLog : Get Pre-upgrade Transaction Log
// It returns the last 6 months of the USDC derivatives wallet.
func (s *V5PreUpgradeService) GetTransactionLog(param V5GetPreUpgradeTransactionLogParam) (*V5GetPreUpgradeTransactionLogResponse, error) {
	var res V5GetPreUpgradeTransactionLogResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/account/transaction-log", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPreUpgradeDeliveryRecordParam :
type V5GetPreUpgradeDeliveryRecordParam struct {
	Category CategoryV5 `url:"category"` // option

	Symbol  *SymbolV5 `url:"symbol,omitempty"`
	ExpDate *string   `url:"expDate,omitempty"` // For example 25MAR22
	Limit   *int      `url:"limit,omitempty"`   // Limit for data size per page. [1, 50]. Default: 20
	Cursor  *string   `url:"cursor,omitempty"`
}

// V5GetPreUpgradeDeliveryRecordResponse :
type V5GetPreUpgradeDeliveryRecordResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeDeliveryRecordResult `json:"result"`
}

// V5GetPreUpgradeDeliveryRecordResult :
type V5GetPreUpgradeDeliveryRecordResult struct {
	Category       CategoryV5             `json:"category"`
	List           []V5PreUpgradeDelivery `json:"list"`
	NextPageCursor string                 `json:"nextPageCursor"` // Cursor
}

// V5PreUpgradeDelivery :
type V5PreUpgradeDelivery struct {
	DeliveryTime  int64    `json:"deliveryTime"` // Timestamp (ms)
	Symbol        SymbolV5 `json:"symbol"`
	Side          Side     `json:"side"`
	Position      string   `json:"position"` // Executed size
	DeliveryPrice string   `json:"deliveryPrice"`
	Strike        string   `json:"strike"`      // Exercise price
	Fee           string   `json:"fee"`         // Trading fee
	DeliveryRpl   string   `json:"deliveryRpl"` // Realized PnL of the delivery
}

// GetDeliveryRecord : Get Pre-upgrade Delivery Record
// It returns the last 6 months.
func (s *V5PreUpgradeService) GetDeliveryRecord(param V5GetPreUpgradeDeliveryRecordParam) (*V5GetPreUpgradeDeliveryRecordResponse, error) {
	var res V5GetPreUpgradeDeliveryRecordResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/asset/delivery-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPreUpgradeSettlementRecordParam :
type V5GetPreUpgradeSettlementRecordParam struct {
	Category CategoryV5 `url:"category"` // linear (USDC contracts)

	Symbol *SymbolV5 `url:"symbol,omitempty"`
	Limit  *int      `url:"limit,omitempty"` // Limit for data size per page. [1, 50]. Default: 20
	Cursor *string   `url:"cursor,omitempty"`
}

// V5GetPreUpgradeSettlementRecordResponse :
type V5GetPreUpgradeSettlementRecordResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPreUpgradeSettlementRecordResult `json:"result"`
}

// V5GetPreUpgradeSettlementRecordResult :
type V5GetPreUpgradeSettlementRecordResult struct {
	Category       CategoryV5               `json:"category"`
	List           []V5PreUpgradeSettlement `json:"list"`
	NextPageCursor string                   `json:"nextPageCursor"` // Cursor
}

// V5PreUpgradeSettlement :
type V5PreUpgradeSettlement struct {
	Symbol          SymbolV5 `json:"symbol"`
	Side            Side     `json:"side"`
	Size            string   `json:"size"`            // Position size
	SessionAvgPrice string   `json:"sessionAvgPrice"` // Settlement price
	MarkPrice       string   `json:"markPrice"`
	RealisedPnl     string   `json:"realisedPnl"`
	CreatedTime     string   `json:"createdTime"` // Timestamp (ms)
}

// GetSettlementRecord : Get Pre-upgrade USDC Session Settlement
// It returns the last 6 months.
func (s *V5PreUpgradeService) GetSettlementRecord(param V5GetPreUpgradeSettlementRecordParam) (*V5GetPreUpgradeSettlementRecordResponse, error) {
	var res V5GetPreUpgradeSettlementRecordResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/pre-upgrade/asset/settlement-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
