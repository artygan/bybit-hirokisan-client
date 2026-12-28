package bybit

import (
	"encoding/json"
	"fmt"

	"github.com/google/go-querystring/query"
)

// V5PositionServiceI :
type V5PositionServiceI interface {
	GetPositionInfo(V5GetPositionInfoParam) (*V5GetPositionInfoResponse, error)
	SetLeverage(V5SetLeverageParam) (*V5SetLeverageResponse, error)
	SetTradingStop(V5SetTradingStopParam) (*V5SetTradingStopResponse, error)
	// Deprecated: set TpslMode in SetTradingStop instead.
	SetTpSlMode(V5SetTpSlModeParam) (*V5SetTpSlModeResponse, error)
	SwitchPositionMode(V5SwitchPositionModeParam) (*V5SwitchPositionModeResponse, error)
	GetClosedPnL(V5GetClosedPnLParam) (*V5GetClosedPnLResponse, error)
	// Deprecated: the margin mode belongs to the whole account now. Use SetMarginMode of the account service.
	SwitchPositionMarginMode(V5SwitchPositionMarginModeParam) (*V5SwitchPositionMarginModeResponse, error)
	// Deprecated: the risk limit is adjusted automatically, there is no replacement.
	SetRiskLimit(V5SetRiskLimitParam) (*V5SetRiskLimitResponse, error)
	AddMargin(V5AddMarginParam) (*V5AddMarginResponse, error)
	SetAutoAddMargin(V5SetAutoAddMarginParam) (*V5SetAutoAddMarginResponse, error)
	ConfirmPendingMmr(V5ConfirmPendingMmrParam) (*V5ConfirmPendingMmrResponse, error)
	GetClosedPositions(V5GetClosedPositionsParam) (*V5GetClosedPositionsResponse, error)
	MovePositions(V5MovePositionsParam) (*V5MovePositionsResponse, error)
	GetMoveHistory(V5GetMoveHistoryParam) (*V5GetMoveHistoryResponse, error)
	GetSymbolInfo(V5GetSymbolInfoParam) (*V5GetSymbolInfoResponse, error)
}

// V5PositionService :
type V5PositionService struct {
	client *Client
}

// V5GetPositionInfoParam :
type V5GetPositionInfoParam struct {
	Category CategoryV5 `url:"category"`

	Symbol     *SymbolV5 `url:"symbol,omitempty"`
	BaseCoin   *Coin     `url:"baseCoin,omitempty"`   // option only
	SettleCoin *Coin     `url:"settleCoin,omitempty"` // Settle coin. For linear & inverse, either symbol or settleCon is required. symbol has a higher priority
	Limit      *int      `url:"limit,omitempty"`      // Limit for data size per page. [1, 200]. Default: 200
	Cursor     *string   `url:"cursor,omitempty"`     // Cursor. Used for pagination
}

// V5GetPositionInfoResponse :
type V5GetPositionInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPositionInfoResult `json:"result"`
}

// V5GetPositionInfoResult :
type V5GetPositionInfoResult struct {
	Category       CategoryV5            `json:"category"`
	NextPageCursor string                `json:"nextPageCursor"`
	List           V5GetPositionInfoList `json:"list"`
}

// V5GetPositionInfoList :
type V5GetPositionInfoList []V5GetPositionInfoItem

// V5GetPositionInfoItem :
type V5GetPositionInfoItem struct {
	Symbol                 SymbolV5         `json:"symbol"`
	Leverage               string           `json:"leverage"`
	AvgPrice               string           `json:"avgPrice"`
	LiqPrice               string           `json:"liqPrice"`
	RiskLimitValue         string           `json:"riskLimitValue"`
	TakeProfit             string           `json:"takeProfit"`
	PositionValue          string           `json:"positionValue"`
	TpSlMode               TpSlMode         `json:"tpslMode"`
	RiskID                 int              `json:"riskId"`
	TrailingStop           string           `json:"trailingStop"`
	UnrealisedPnl          string           `json:"unrealisedPnl"`
	MarkPrice              string           `json:"markPrice"`
	CurRealisedPnl         string           `json:"curRealisedPnl"`
	CumRealisedPnl         string           `json:"cumRealisedPnl"`
	AdlRankIndicator       AdlRankIndicator `json:"adlRankIndicator"`
	IsReduceOnly           bool             `json:"isReduceOnly"`
	MmrSysUpdatedTime      string           `json:"mmrSysUpdatedTime"`
	LeverageSysUpdatedTime string           `json:"leverageSysUpdatedTime"`
	PositionMM             string           `json:"positionMM"`
	PositionBalance        string           `json:"positionBalance"`
	CreatedTime            string           `json:"createdTime"`
	UpdatedTime            string           `json:"updatedTime"`
	Seq                    int64            `json:"seq"`
	PositionIdx            int              `json:"positionIdx"`
	PositionIM             string           `json:"positionIM"`
	Side                   Side             `json:"side"`
	BustPrice              string           `json:"bustPrice"`
	Size                   string           `json:"size"`
	PositionStatus         string           `json:"positionStatus"`
	StopLoss               string           `json:"stopLoss"`
	TradeMode              int              `json:"tradeMode"`
	AutoAddMargin          int              `json:"autoAddMargin"`
	BreakEvenPrice         string           `json:"breakEvenPrice"`
	PositionIMByMp         string           `json:"positionIMByMp"`
	PositionMMByMp         string           `json:"positionMMByMp"`
	SessionAvgPrice        string           `json:"sessionAvgPrice"`
	Delta                  string           `json:"delta"`
	Gamma                  string           `json:"gamma"`
	Vega                   string           `json:"vega"`
	Theta                  string           `json:"theta"`
	NetDeltaRatio          string           `json:"netDeltaRatio"`
	OpenTime               int64            `json:"openTime"`
}

// GetPositionInfo :
func (s *V5PositionService) GetPositionInfo(param V5GetPositionInfoParam) (*V5GetPositionInfoResponse, error) {
	var res V5GetPositionInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/position/list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetLeverageParam :
type V5SetLeverageParam struct {
	Category     CategoryV5 `json:"category"`
	Symbol       SymbolV5   `json:"symbol"`
	BuyLeverage  string     `json:"buyLeverage"`
	SellLeverage string     `json:"sellLeverage"`
}

// V5SetLeverageResponse :
type V5SetLeverageResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"`
}

// SetLeverage :
func (s *V5PositionService) SetLeverage(param V5SetLeverageParam) (*V5SetLeverageResponse, error) {
	var res V5SetLeverageResponse

	if param.Category == "" || param.Symbol == "" || param.BuyLeverage == "" || param.SellLeverage == "" {
		return nil, fmt.Errorf("category, Symbol, BuyLeverage and SellLeverage needed")
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/set-leverage", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5SetTradingStopParam :
type V5SetTradingStopParam struct {
	Category    CategoryV5  `json:"category"`
	Symbol      SymbolV5    `json:"symbol"`
	PositionIdx PositionIdx `json:"positionIdx"`
	TpslMode    TpSlMode    `json:"tpslMode"` // option supports Full only

	TakeProfit   *string    `json:"takeProfit,omitempty"`
	StopLoss     *string    `json:"stopLoss,omitempty"`
	TrailingStop *string    `json:"trailingStop,omitempty"`
	TpTriggerBy  *TriggerBy `json:"tpTriggerBy,omitempty"`
	SlTriggerBy  *TriggerBy `json:"slTriggerBy,omitempty"`
	ActivePrice  *string    `json:"activePrice,omitempty"`
	TpSize       *string    `json:"tpSize,omitempty"`
	SlSize       *string    `json:"slSize,omitempty"`
	TpLimitPrice *string    `json:"tpLimitPrice,omitempty"`
	SlLimitPrice *string    `json:"slLimitPrice,omitempty"`
	TpOrderType  *OrderType `json:"tpOrderType,omitempty"`
	SlOrderType  *OrderType `json:"slOrderType,omitempty"`
}

func (p V5SetTradingStopParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse && p.Category != CategoryV5Option {
		return fmt.Errorf("only linear, inverse and option are supported for category")
	}
	if p.TpslMode == "" {
		return fmt.Errorf("tpslMode is required")
	}
	if p.Category == CategoryV5Option && p.TpslMode != TpSlModeFull {
		return fmt.Errorf("option supports only Full for tpslMode")
	}
	if p.TakeProfit == nil && p.StopLoss == nil && p.TrailingStop == nil && p.ActivePrice == nil && p.TpLimitPrice == nil && p.SlLimitPrice == nil {
		return fmt.Errorf("takeProfit or stopLoss or trailingStop or activePrice or tpLimitPrice or slLimitPrice needed")
	}
	return nil
}

// V5SetTradingStopResponse :
type V5SetTradingStopResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetTradingStop :
func (s *V5PositionService) SetTradingStop(param V5SetTradingStopParam) (*V5SetTradingStopResponse, error) {
	var res V5SetTradingStopResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/trading-stop", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5SetTpSlModeParam :
type V5SetTpSlModeParam struct {
	Category CategoryV5 `json:"category"`
	Symbol   SymbolV5   `json:"symbol"`
	TpSlMode TpSlMode   `json:"tpSlMode"`
}

func (p V5SetTpSlModeParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse {
		return fmt.Errorf("only linear and inverse are supported for category")
	}
	return nil
}

// V5SetTpSlModeResponse :
type V5SetTpSlModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetTpSlModeResult `json:"result"`
}

// V5SetTpSlModeResult :
type V5SetTpSlModeResult struct {
	TpSlMode TpSlMode `json:"tpSlMode"`
}

// SetTpSlMode :
//
// Deprecated: set TpslMode in SetTradingStop instead.
func (s *V5PositionService) SetTpSlMode(param V5SetTpSlModeParam) (*V5SetTpSlModeResponse, error) {
	var res V5SetTpSlModeResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/set-tpsl-mode", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5SwitchPositionModeParam :
type V5SwitchPositionModeParam struct {
	Category CategoryV5   `json:"category"`
	Mode     PositionMode `json:"mode"`

	Symbol *SymbolV5 `json:"symbol,omitempty"`
	Coin   *Coin     `json:"coin,omitempty"`
}

func (p V5SwitchPositionModeParam) validate() error {
	if p.Symbol == nil && p.Coin == nil {
		return fmt.Errorf("symbol or coin is required")
	}
	return nil
}

// V5SwitchPositionModeResponse :
type V5SwitchPositionModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SwitchPositionMode :
func (s *V5PositionService) SwitchPositionMode(param V5SwitchPositionModeParam) (*V5SwitchPositionModeResponse, error) {
	var res V5SwitchPositionModeResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/switch-mode", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5GetClosedPnLParam :
type V5GetClosedPnLParam struct {
	Category CategoryV5 `url:"category"`

	Symbol    *SymbolV5 `url:"symbol,omitempty"`
	StartTime *int64    `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64    `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit     *int      `url:"limit,omitempty"`     // Limit for data size per page. [1, 100]. Default: 50
	Cursor    *string   `url:"cursor,omitempty"`
}

// V5GetClosedPnLResponse :
type V5GetClosedPnLResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetClosedPnLResult `json:"result"`
}

// V5GetClosedPnLResult :
type V5GetClosedPnLResult struct {
	Category       CategoryV5         `json:"category"`
	NextPageCursor string             `json:"nextPageCursor"`
	List           V5GetClosedPnLList `json:"list"`
}

// V5GetClosedPnLList :
type V5GetClosedPnLList []V5GetClosedPnLItem

// V5GetClosedPnLItem :
type V5GetClosedPnLItem struct {
	Symbol        SymbolV5   `json:"symbol"`
	OrderID       string     `json:"orderId"`
	Side          Side       `json:"side"`
	Qty           string     `json:"qty"`
	OrderPrice    string     `json:"orderPrice"`
	OrderType     OrderType  `json:"orderType"`
	ExecType      ExecTypeV5 `json:"execType"`
	ClosedSize    string     `json:"closedSize"`
	CumEntryValue string     `json:"cumEntryValue"`
	AvgEntryPrice string     `json:"avgEntryPrice"`
	CumExitValue  string     `json:"cumExitValue"`
	AvgExitPrice  string     `json:"avgExitPrice"`
	ClosedPnl     string     `json:"closedPnl"`
	FillCount     string     `json:"fillCount"`
	Leverage      string     `json:"leverage"`
	OpenFee       string     `json:"openFee"`
	CloseFee      string     `json:"closeFee"`
	CreatedTime   string     `json:"createdTime"`
	UpdatedTime   string     `json:"updatedTime"`
}

// GetClosedPnL :
func (s *V5PositionService) GetClosedPnL(param V5GetClosedPnLParam) (*V5GetClosedPnLResponse, error) {
	var res V5GetClosedPnLResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/position/closed-pnl", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SwitchPositionMarginModeParam :
type V5SwitchPositionMarginModeParam struct {
	Category     CategoryV5         `json:"category"`
	TradeMode    PositionMarginMode `json:"tradeMode"`
	Symbol       SymbolV5           `json:"symbol"`
	BuyLeverage  string             `json:"buyLeverage"`
	SellLeverage string             `json:"sellLeverage"`
}

func (p V5SwitchPositionMarginModeParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse {
		return fmt.Errorf("only linear and inverse are supported for category")
	}
	if p.Symbol == "" || p.BuyLeverage == "" || p.SellLeverage == "" {
		return fmt.Errorf("symbol, BuyLeverage and SellLeverage needed")
	}
	return nil
}

// V5SwitchPositionMarginModeResponse :
type V5SwitchPositionMarginModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SwitchPositionMarginMode :
//
// Deprecated: the margin mode belongs to the whole account now. Use SetMarginMode of the account service.
func (s *V5PositionService) SwitchPositionMarginMode(param V5SwitchPositionMarginModeParam) (*V5SwitchPositionMarginModeResponse, error) {
	var res V5SwitchPositionMarginModeResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/switch-isolated", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5SetRiskLimitParam :
type V5SetRiskLimitParam struct {
	Category CategoryV5 `json:"category"`
	Symbol   SymbolV5   `json:"symbol"`
	RiskID   int64      `json:"riskId"`

	PositionIdx *PositionIdx `json:"positionIdx,omitempty"`
}

// V5SetRiskLimitResponse :
type V5SetRiskLimitResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetRiskLimitResult `json:"result"`
}

// V5SetRiskLimitResult :
type V5SetRiskLimitResult struct {
	Category       CategoryV5 `json:"category"`
	RiskID         int64      `json:"riskId"`
	RiskLimitValue string     `json:"riskLimitValue"`
}

// SetRiskLimit :
//
// Deprecated: the risk limit is adjusted automatically, there is no replacement.
func (s *V5PositionService) SetRiskLimit(param V5SetRiskLimitParam) (*V5SetRiskLimitResponse, error) {
	var res V5SetRiskLimitResponse

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/set-risk-limit", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5AddMarginParam :
type V5AddMarginParam struct {
	Category CategoryV5 `json:"category"` // Product type linear, inverse
	Symbol   SymbolV5   `json:"symbol"`   // Symbol name, like BTCUSDT, uppercase only
	Margin   string     `json:"margin"`   // Amount to add, or to reduce when negative. Up to 4 decimal places

	PositionIdx *PositionIdx `json:"positionIdx,omitempty"` // Used to identify positions in different position modes
}

// V5AddMarginResponse :
type V5AddMarginResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5AddMarginResult `json:"result"`
}

// V5AddMarginResult :
type V5AddMarginResult struct {
	Category       CategoryV5  `json:"category"`
	Symbol         SymbolV5    `json:"symbol"`
	PositionIdx    PositionIdx `json:"positionIdx"` // Position idx, used to identify positions in different position modes
	RiskID         int         `json:"riskId"`      // Risk limit ID
	RiskLimitValue string      `json:"riskLimitValue"`
	Size           string      `json:"size"`      // Position size
	AvgPrice       string      `json:"avgPrice"`  // Average entry price
	LiqPrice       string      `json:"liqPrice"`  // Liquidation price
	BustPrice      string      `json:"bustPrice"` // Bankruptcy price
	MarkPrice      string      `json:"markPrice"` // Last mark price
	PositionValue  string      `json:"positionValue"`
	Leverage       string      `json:"leverage"`      // Position leverage
	AutoAddMargin  int         `json:"autoAddMargin"` // Whether to add margin automatically. 0: false, 1: true
	PositionStatus string      `json:"positionStatus"`
	PositionIM     string      `json:"positionIM"`   // Initial margin
	PositionMM     string      `json:"positionMM"`   // Maintenance margin
	TakeProfit     string      `json:"takeProfit"`   // Take profit price
	StopLoss       string      `json:"stopLoss"`     // Stop loss price
	TrailingStop   string      `json:"trailingStop"` // Trailing stop (The distance from market price)
	UnrealisedPnl  string      `json:"unrealisedPnl"`
	CumRealisedPnl string      `json:"cumRealisedPnl"` // Cumulative realised pnl
	CreatedTime    string      `json:"createdTime"`    // Timestamp of the first time a position was created on this symbol (ms)
	UpdatedTime    string      `json:"updatedTime"`    // Position updated timestamp (ms)
}

// AddMargin : Add Or Reduce Margin
func (s *V5PositionService) AddMargin(param V5AddMarginParam) (*V5AddMarginResponse, error) {
	var res V5AddMarginResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/add-margin", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetAutoAddMarginParam :
type V5SetAutoAddMarginParam struct {
	Category      CategoryV5 `json:"category"`      // Product type linear (USDT Contract, USDC Contract)
	Symbol        SymbolV5   `json:"symbol"`        // Symbol name, like BTCUSDT, uppercase only
	AutoAddMargin int        `json:"autoAddMargin"` // Turn on/off. 0: off. 1: on

	PositionIdx *PositionIdx `json:"positionIdx,omitempty"` // Used to identify positions in different position modes
}

// V5SetAutoAddMarginResponse :
type V5SetAutoAddMarginResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetAutoAddMargin : Set Auto Add Margin
func (s *V5PositionService) SetAutoAddMargin(param V5SetAutoAddMarginParam) (*V5SetAutoAddMarginResponse, error) {
	var res V5SetAutoAddMarginResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/set-auto-add-margin", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5ConfirmPendingMmrParam :
type V5ConfirmPendingMmrParam struct {
	Category CategoryV5 `json:"category"` // Product type linear, inverse
	Symbol   SymbolV5   `json:"symbol"`
}

// V5ConfirmPendingMmrResponse :
type V5ConfirmPendingMmrResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// ConfirmPendingMmr : Confirm New Risk Limit
// Call it after adjusting the risk level of a position with IsReduceOnly set. On success the mark is removed.
func (s *V5PositionService) ConfirmPendingMmr(param V5ConfirmPendingMmrParam) (*V5ConfirmPendingMmrResponse, error) {
	var res V5ConfirmPendingMmrResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/confirm-pending-mmr", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetClosedPositionsParam :
type V5GetClosedPositionsParam struct {
	Category CategoryV5 `url:"category"` // option only

	Symbol    *SymbolV5 `url:"symbol,omitempty"`
	StartTime *int64    `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64    `url:"endTime,omitempty"`   // The end timestamp (ms)
	Limit     *int      `url:"limit,omitempty"`     // Limit for data size per page. [1, 100]. Default: 50
	Cursor    *string   `url:"cursor,omitempty"`
}

// V5GetClosedPositionsResponse :
type V5GetClosedPositionsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetClosedPositionsResult `json:"result"`
}

// V5GetClosedPositionsResult :
type V5GetClosedPositionsResult struct {
	NextPageCursor string                     `json:"nextPageCursor"` // Refer to the cursor request parameter
	Category       CategoryV5                 `json:"category"`       // option only
	List           []V5GetClosedPositionsItem `json:"list"`
}

// V5GetClosedPositionsItem :
type V5GetClosedPositionsItem struct {
	Symbol        SymbolV5 `json:"symbol"`
	Side          Side     `json:"side"`
	TotalOpenFee  string   `json:"totalOpenFee"`
	DeliveryFee   string   `json:"deliveryFee"`
	TotalCloseFee string   `json:"totalCloseFee"`
	Qty           string   `json:"qty"`          // Order qty
	CloseTime     int64    `json:"closeTime"`    // The closed time (ms)
	AvgExitPrice  string   `json:"avgExitPrice"` // Average exit price
	DeliveryPrice string   `json:"deliveryPrice"`
	OpenTime      int64    `json:"openTime"`      // The opened time (ms)
	AvgEntryPrice string   `json:"avgEntryPrice"` // Average entry price
	TotalPnl      string   `json:"totalPnl"`
}

// GetClosedPositions : Get Closed Options Positions
func (s *V5PositionService) GetClosedPositions(param V5GetClosedPositionsParam) (*V5GetClosedPositionsResponse, error) {
	var res V5GetClosedPositionsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/position/get-closed-positions", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5MovePositionsParam :
type V5MovePositionsParam struct {
	FromUID string                `json:"fromUid"`
	ToUID   string                `json:"toUid"`
	List    []V5MovePositionsItem `json:"list"`
}

// V5MovePositionsItem :
type V5MovePositionsItem struct {
	Category CategoryV5 `json:"category"`
	Symbol   SymbolV5   `json:"symbol"` // Symbol name, like BTCUSDT, uppercase only
	Price    string     `json:"price"`  // Trade price
	Side     Side       `json:"side"`   // Trading side of fromUid
	Qty      string     `json:"qty"`    // Executed qty

	ReduceOnly *bool `json:"reduceOnly,omitempty"` // Reduces or closes an existing position without opening a position in the opposite direction
}

// V5MovePositionsResponse :
type V5MovePositionsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5MovePositionsResult `json:"result"`
}

// V5MovePositionsResult :
type V5MovePositionsResult struct {
	BlockTradeID string `json:"blockTradeId"`
	Status       string `json:"status"`
	RejectParty  string `json:"rejectParty"` // Empty when the initial validation is passed, then check the order status with GetMoveHistory
}

// MovePositions : Move Position
// A request holds up to 25 legs.
func (s *V5PositionService) MovePositions(param V5MovePositionsParam) (*V5MovePositionsResponse, error) {
	var res V5MovePositionsResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/position/move-positions", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetMoveHistoryParam :
type V5GetMoveHistoryParam struct {
	Category     *CategoryV5 `url:"category,omitempty"`  // Product type linear, inverse, spot, option
	Symbol       *SymbolV5   `url:"symbol,omitempty"`    // Symbol name, like BTCUSDT, uppercase only
	StartTime    *int64      `url:"startTime,omitempty"` // The order creation start timestamp
	EndTime      *int64      `url:"endTime,omitempty"`   // The order creation end timestamp
	Status       *string     `url:"status,omitempty"`    // Order status
	BlockTradeID *string     `url:"blockTradeId,omitempty"`
	Limit        *int        `url:"limit,omitempty"` // Limit for data size per page. [1, 200]. Default: 20
	Cursor       *string     `url:"cursor,omitempty"`
}

// V5GetMoveHistoryResponse :
type V5GetMoveHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMoveHistoryResult `json:"result"`
}

// V5GetMoveHistoryResult :
type V5GetMoveHistoryResult struct {
	List           []V5GetMoveHistoryItem `json:"list"`
	NextPageCursor string                 `json:"nextPageCursor"` // Used to get the next page data
}

// V5GetMoveHistoryItem :
type V5GetMoveHistoryItem struct {
	BlockTradeID  string     `json:"blockTradeId"`
	Category      CategoryV5 `json:"category"` // Product type. linear, spot, option
	OrderID       string     `json:"orderId"`  // Bybit order ID
	UserID        int        `json:"userId"`
	Symbol        SymbolV5   `json:"symbol"`
	Side          Side       `json:"side"`          // Order side from taker's perspective
	Price         string     `json:"price"`         // Order price
	Qty           string     `json:"qty"`           // Order quantity
	ExecFee       string     `json:"execFee"`       // The fee for taker or maker in the base currency paid to the Exchange executing the block trade
	Status        string     `json:"status"`        // Block trade status
	ExecID        string     `json:"execId"`        // The unique trade ID from the exchange
	ReduceOnly    bool       `json:"reduceOnly"`    // Reduce-only flag
	ResultCode    int        `json:"resultCode"`    // The result code of the order. 0 means success
	ResultMessage string     `json:"resultMessage"` // The error message. "" when resultCode=0
	CreatedAt     int64      `json:"createdAt"`     // The timestamp (ms) when the order is created
	UpdatedAt     int64      `json:"updatedAt"`     // The timestamp (ms) when the order is updated
	RejectParty   string     `json:"rejectParty"`   // Empty when the status is Filled
}

// GetMoveHistory : Get Move Position History
func (s *V5PositionService) GetMoveHistory(param V5GetMoveHistoryParam) (*V5GetMoveHistoryResponse, error) {
	var res V5GetMoveHistoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/position/move-history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSymbolInfoParam :
type V5GetSymbolInfoParam struct {
	Category CategoryV5 `url:"category"` // Product type linear(USDT Contract, USDC Contract), inverse

	Symbol *SymbolV5 `url:"symbol,omitempty"` // Symbol name, like BTCUSDT, uppercase only
}

// V5GetSymbolInfoResponse :
type V5GetSymbolInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSymbolInfoResult `json:"result"`
}

// V5GetSymbolInfoResult :
type V5GetSymbolInfoResult struct {
	Category CategoryV5            `json:"category"`
	List     []V5GetSymbolInfoItem `json:"list"`
}

// V5GetSymbolInfoItem :
type V5GetSymbolInfoItem struct {
	Symbol      SymbolV5    `json:"symbol"`
	Leverage    string      `json:"leverage"`
	Side        Side        `json:"side"`        // Meaningless field, pls ignore
	PositionIdx PositionIdx `json:"positionIdx"` // Position mode. 0: one-way; 1: two-way Buy; 2: two-way Sell
}

// GetSymbolInfo : Get Futures Leverage
func (s *V5PositionService) GetSymbolInfo(param V5GetSymbolInfoParam) (*V5GetSymbolInfoResponse, error) {
	var res V5GetSymbolInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/position/symbol-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
