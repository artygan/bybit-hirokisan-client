package bybit

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/go-querystring/query"
)

// V5OrderServiceI :
type V5OrderServiceI interface {
	CreateOrder(V5CreateOrderParam) (*V5CreateOrderResponse, error)
	AmendOrder(V5AmendOrderParam) (*V5AmendOrderResponse, error)
	CancelOrder(V5CancelOrderParam) (*V5CancelOrderResponse, error)
	GetOpenOrders(V5GetOpenOrdersParam) (*V5GetOrdersResponse, error)
	CancelAllOrders(V5CancelAllOrdersParam) (*V5CancelAllOrdersResponse, error)
	GetHistoryOrders(V5GetHistoryOrdersParam) (*V5GetOrdersResponse, error)
	BatchCreateOrder(V5BatchCreateOrderParam) (*V5BatchCreateOrderResponse, error)
	BatchAmendOrder(V5BatchAmendOrderParam) (*V5BatchAmendOrderResponse, error)
	BatchCancelOrder(V5BatchCancelOrderParam) (*V5BatchCancelOrderResponse, error)
	PreCheckOrder(V5CreateOrderParam) (*V5PreCheckOrderResponse, error)
	GetSpotBorrowQuota(V5GetSpotBorrowQuotaParam) (*V5GetSpotBorrowQuotaResponse, error)
	SetDisconnectCancelAll(V5SetDisconnectCancelAllParam) (*V5SetDisconnectCancelAllResponse, error)
}

// V5OrderService :
type V5OrderService struct {
	client *Client
}

// V5CreateOrderParam :
type V5CreateOrderParam struct {
	Category  CategoryV5 `json:"category"`
	Symbol    SymbolV5   `json:"symbol"`
	Side      Side       `json:"side"`
	OrderType OrderType  `json:"orderType"`
	Qty       string     `json:"qty"`

	IsLeverage            *IsLeverage            `json:"isLeverage,omitempty"`
	Price                 *string                `json:"price,omitempty"`
	TriggerDirection      *TriggerDirection      `json:"triggerDirection,omitempty"`
	OrderFilter           *OrderFilter           `json:"orderFilter,omitempty"` // If not passed, Order by default
	TriggerPrice          *string                `json:"triggerPrice,omitempty"`
	TriggerBy             *TriggerBy             `json:"triggerBy,omitempty"`
	OrderIv               *string                `json:"orderIv,omitempty"`     // option only.
	TimeInForce           *TimeInForce           `json:"timeInForce,omitempty"` // If not passed, GTC is used by default
	PositionIdx           *PositionIdx           `json:"positionIdx,omitempty"` // Under hedge-mode, this param is required
	OrderLinkID           *string                `json:"orderLinkId,omitempty"`
	TakeProfit            *string                `json:"takeProfit,omitempty"`
	StopLoss              *string                `json:"stopLoss,omitempty"`
	TpTriggerBy           *TriggerBy             `json:"tpTriggerBy,omitempty"`
	SlTriggerBy           *TriggerBy             `json:"slTriggerBy,omitempty"`
	ReduceOnly            *bool                  `json:"reduceOnly,omitempty"`
	CloseOnTrigger        *bool                  `json:"closeOnTrigger,omitempty"`
	SmpType               *string                `json:"smpType,omitempty"`
	MarketMakerProtection *bool                  `json:"mmp,omitempty"` // option only
	TpSlMode              *TpSlMode              `json:"tpslMode,omitempty"`
	TpLimitPrice          *string                `json:"tpLimitPrice,omitempty"`
	SlLimitPrice          *string                `json:"slLimitPrice,omitempty"`
	TpOrderType           *OrderType             `json:"tpOrderType,omitempty"`
	SlOrderType           *OrderType             `json:"slOrderType,omitempty"`
	MarketUnit            *MarketUnit            `json:"marketUnit,omitempty"`            // The unit for qty when create Spot market orders for UTA account.
	SlippageToleranceType *SlippageToleranceType `json:"slippageToleranceType,omitempty"` // Slippage tolerance type for market order, TickSize or Percent
	SlippageTolerance     *string                `json:"slippageTolerance,omitempty"`     // Slippage tolerance value
	BboSideType           *BboSideTypeV5         `json:"bboSideType,omitempty"`           // linear and inverse only
	BboLevel              *string                `json:"bboLevel,omitempty"`              // 1 to 5, linear and inverse only
	RpiTakerAccess        *bool                  `json:"rpiTakerAccess,omitempty"`        // Whether the order may match RPI quotes. For market orders and for limit orders with IOC or FOK
}

// V5CreateOrderResponse :
type V5CreateOrderResponse struct {
	CommonV5Response
	Result V5CreateOrderResult `json:"result"`
}

// V5CreateOrderResult :
type V5CreateOrderResult struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// CreateOrder :
func (s *V5OrderService) CreateOrder(param V5CreateOrderParam) (*V5CreateOrderResponse, error) {
	var res V5CreateOrderResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/create", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5AmendOrderParam :
type V5AmendOrderParam struct {
	Category CategoryV5 `json:"category"`
	Symbol   SymbolV5   `json:"symbol"`

	OrderID      *string    `json:"orderId,omitempty"`
	OrderLinkID  *string    `json:"orderLinkId,omitempty"`
	OrderIv      *string    `json:"orderIv,omitempty"`
	TriggerPrice *string    `json:"triggerPrice,omitempty"`
	Qty          *string    `json:"qty,omitempty"`
	Price        *string    `json:"price,omitempty"`
	TakeProfit   *string    `json:"takeProfit,omitempty"`
	StopLoss     *string    `json:"stopLoss,omitempty"`
	TpTriggerBy  *TriggerBy `json:"tpTriggerBy,omitempty"`
	SlTriggerBy  *TriggerBy `json:"slTriggerBy,omitempty"`
	TriggerBy    *TriggerBy `json:"triggerBy,omitempty"`
	TpSlMode     *TpSlMode  `json:"tpslMode,omitempty"`
	TpLimitPrice *string    `json:"tpLimitPrice,omitempty"`
	SlLimitPrice *string    `json:"slLimitPrice,omitempty"`
}

func (p V5AmendOrderParam) validate() error {
	if p.OrderID == nil && p.OrderLinkID == nil {
		return errors.New("orderId or orderLinkId must be passed")
	}

	if p.Category != CategoryV5Option && p.OrderIv != nil {
		return errors.New("orderIv is for option only")
	}

	return nil
}

// V5AmendOrderResponse :
type V5AmendOrderResponse struct {
	CommonV5Response
	Result V5AmendOrderResult `json:"result"`
}

// V5AmendOrderResult :
type V5AmendOrderResult struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// AmendOrder :
func (s *V5OrderService) AmendOrder(param V5AmendOrderParam) (*V5AmendOrderResponse, error) {
	var res V5AmendOrderResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/amend", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CancelOrderParam :
type V5CancelOrderParam struct {
	Category CategoryV5 `json:"category"`
	Symbol   SymbolV5   `json:"symbol"`

	OrderID     *string      `json:"orderId,omitempty"`
	OrderLinkID *string      `json:"orderLinkId,omitempty"`
	OrderFilter *OrderFilter `json:"orderFilter,omitempty"` // If not passed, Order by default
}

// V5CancelOrderResponse :
type V5CancelOrderResponse struct {
	CommonV5Response
	Result V5CancelOrderResult `json:"result"`
}

// V5CancelOrderResult :
type V5CancelOrderResult struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// CancelOrder :
func (s *V5OrderService) CancelOrder(param V5CancelOrderParam) (*V5CancelOrderResponse, error) {
	var res V5CancelOrderResponse

	if param.OrderID == nil && param.OrderLinkID == nil {
		return nil, errors.New("either OrderID or OrderLinkID needed")
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/cancel", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOpenOrdersParam :
type V5GetOpenOrdersParam struct {
	Category CategoryV5 `url:"category"`

	Symbol      *SymbolV5    `url:"symbol,omitempty"`
	BaseCoin    *Coin        `url:"baseCoin,omitempty"`
	SettleCoin  *Coin        `url:"settleCoin,omitempty"`
	OrderID     *string      `url:"orderId,omitempty"`
	OrderLinkID *string      `url:"orderLinkId,omitempty"`
	OpenOnly    *int         `url:"openOnly,omitempty"`
	OrderFilter *OrderFilter `url:"orderFilter,omitempty"` // If not passed, Order by default
	Limit       *int         `url:"limit,omitempty"`
	Cursor      *string      `url:"cursor,omitempty"`
}

// V5GetHistoryOrdersParam :
//
// Since December 3, 2026 the result does not include Cancelled, Rejected and Deactivated orders
// unless they are requested with OrderStatus or OrderStatuses. Orders in these statuses are available
// for the past 24 hours only, and the result is then limited to the most recent 10,000 orders.
// A request with Cancelled does not return partially filled orders: to get them omit the status,
// or query by OrderID or OrderLinkID.
type V5GetHistoryOrdersParam struct {
	Category CategoryV5 `url:"category"`

	Symbol      *SymbolV5    `url:"symbol,omitempty"`
	BaseCoin    *Coin        `url:"baseCoin,omitempty"`
	SettleCoin  *Coin        `url:"settleCoin,omitempty"`
	OrderID     *string      `url:"orderId,omitempty"`
	OrderLinkID *string      `url:"orderLinkId,omitempty"`
	OrderFilter *OrderFilter `url:"orderFilter,omitempty"` // If not passed, Order by default
	OrderStatus *OrderStatus `url:"orderStatus,omitempty"`
	// OrderStatuses requests several statuses at once. It can not be combined with OrderStatus.
	OrderStatuses []OrderStatus `url:"orderStatus,comma,omitempty"`
	StartTime     *int          `url:"startTime,omitempty"`
	EndTime       *int          `url:"endTime,omitempty"`
	Limit         *int          `url:"limit,omitempty"`
	Cursor        *string       `url:"cursor,omitempty"`
}

func (p V5GetHistoryOrdersParam) validate() error {
	if p.Category == "" {
		return errors.New("category needed")
	}

	if p.OrderStatus != nil && len(p.OrderStatuses) > 0 {
		return errors.New("orderStatus and orderStatuses can not be used together")
	}

	return nil
}

// V5GetOrdersResponse :
type V5GetOrdersResponse struct {
	CommonV5Response
	Result V5GetOrdersResult `json:"result"`
}

// V5GetOrdersResult :
type V5GetOrdersResult struct {
	Category       CategoryV5   `json:"category"`
	NextPageCursor string       `json:"nextPageCursor"`
	List           []V5GetOrder `json:"list"`
}

type V5GetOrder struct {
	Symbol                SymbolV5              `json:"symbol"`
	OrderType             OrderType             `json:"orderType"`
	OrderLinkID           string                `json:"orderLinkId"`
	OrderID               string                `json:"orderId"`
	CancelType            string                `json:"cancelType"`
	AvgPrice              string                `json:"avgPrice"`
	StopOrderType         string                `json:"stopOrderType"`
	LastPriceOnCreated    string                `json:"lastPriceOnCreated"`
	OrderStatus           OrderStatus           `json:"orderStatus"`
	TakeProfit            string                `json:"takeProfit"`
	CumExecValue          string                `json:"cumExecValue"`
	TriggerDirection      int                   `json:"triggerDirection"`
	IsLeverage            string                `json:"isLeverage"`
	RejectReason          string                `json:"rejectReason"`
	Price                 string                `json:"price"`
	OrderIv               string                `json:"orderIv"`
	CreatedTime           string                `json:"createdTime"`
	TpTriggerBy           string                `json:"tpTriggerBy"`
	PositionIdx           int                   `json:"positionIdx"`
	TimeInForce           TimeInForce           `json:"timeInForce"`
	LeavesValue           string                `json:"leavesValue"`
	UpdatedTime           string                `json:"updatedTime"`
	Side                  Side                  `json:"side"`
	TriggerPrice          string                `json:"triggerPrice"`
	CumExecFee            string                `json:"cumExecFee"`
	LeavesQty             string                `json:"leavesQty"`
	SlTriggerBy           string                `json:"slTriggerBy"`
	CloseOnTrigger        bool                  `json:"closeOnTrigger"`
	CumExecQty            string                `json:"cumExecQty"`
	ReduceOnly            bool                  `json:"reduceOnly"`
	Qty                   string                `json:"qty"`
	StopLoss              string                `json:"stopLoss"`
	TriggerBy             TriggerBy             `json:"triggerBy"`
	SlippageToleranceType SlippageToleranceType `json:"slippageToleranceType"`
	SlippageTolerance     string                `json:"slippageTolerance"`
	ParentOrderLinkID     string                `json:"parentOrderLinkId"`
	BlockTradeID          string                `json:"blockTradeId"`
	IsPLP                 bool                  `json:"isPLP"`
	CreateType            CreateTypeV5          `json:"createType"`
	MarketUnit            MarketUnit            `json:"marketUnit"`
	TpSlMode              TpSlMode              `json:"tpslMode"`
	OcoTriggerBy          string                `json:"ocoTriggerBy"`
	TpLimitPrice          string                `json:"tpLimitPrice"`
	SlLimitPrice          string                `json:"slLimitPrice"`
	BasePrice             string                `json:"basePrice"`
	PlaceType             string                `json:"placeType"`
	SmpType               SmpTypeV5             `json:"smpType"`
	SmpGroup              string                `json:"smpGroup"`
	SmpOrderID            string                `json:"smpOrderId"`
	CumFeeDetail          V5CumFeeDetail        `json:"cumFeeDetail"`
	ActivationPrice       string                `json:"activationPrice,omitempty"`    // Open orders only, not documented
	TrailingValue         string                `json:"trailingValue,omitempty"`      // Open orders only, not documented
	TrailingPercentage    string                `json:"trailingPercentage,omitempty"` // Open orders only, not documented
	ExtraFees             string                `json:"extraFees,omitempty"`          // Order history only
	RpiTakerAccess        bool                  `json:"rpiTakerAccess,omitempty"`     // Order history only
	RpiMatchedQty         string                `json:"rpiMatchedQty,omitempty"`      // Order history only
}

// GetOpenOrders :
func (s *V5OrderService) GetOpenOrders(param V5GetOpenOrdersParam) (*V5GetOrdersResponse, error) {
	var res V5GetOrdersResponse

	if param.Category == "" {
		return nil, errors.New("category needed")
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/order/realtime", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetHistoryOrders :
func (s *V5OrderService) GetHistoryOrders(param V5GetHistoryOrdersParam) (*V5GetOrdersResponse, error) {
	var res V5GetOrdersResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/order/history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CancelAllOrdersParam :
// If you pass multiple of these params, the system will process one of param, which priority is symbol > baseCoin > settleCoin.
type V5CancelAllOrdersParam struct {
	Category CategoryV5 `json:"category"`

	Symbol     *SymbolV5 `json:"symbol,omitempty"`
	BaseCoin   *Coin     `json:"baseCoin,omitempty"`
	SettleCoin *Coin     `json:"settleCoin,omitempty"`
	// If not passed, spot cancels Order only, other categories cancel all kinds of orders.
	// spot: Order, tpslOrder, StopOrder, OcoOrder, BidirectionalTpslOrder
	// linear, inverse: Order, StopOrder, OpenOrder
	// option: Order, StopOrder
	OrderFilter *OrderFilter `json:"orderFilter,omitempty"`
	// Stop cancels conditional orders except TP/SL and trailing stop ones.
	// Used only for linear and inverse with the StopOrder filter.
	StopOrderType *StopOrderTypeV5 `json:"stopOrderType,omitempty"`
}

func (p V5CancelAllOrdersParam) validate() error {
	if p.Category == CategoryV5Linear || p.Category == CategoryV5Inverse {
		if p.Symbol == nil && p.BaseCoin == nil && p.SettleCoin == nil {
			return errors.New("symbol or baseCoin or settleCoin is needed for linear and inverse")
		}
	}

	if p.OrderFilter != nil {
		switch p.Category {
		case CategoryV5Linear, CategoryV5Inverse:
			switch *p.OrderFilter {
			case OrderFilterOrder, OrderFilterStopOrder, OrderFilterOpenOrder:
			default:
				return errors.New("orderFilter should be Order, StopOrder or OpenOrder for linear and inverse")
			}
		case CategoryV5Option:
			switch *p.OrderFilter {
			case OrderFilterOrder, OrderFilterStopOrder:
			default:
				return errors.New("orderFilter should be Order or StopOrder for option")
			}
		}
	}

	return nil
}

// V5CancelAllOrdersResponse :
type V5CancelAllOrdersResponse struct {
	CommonV5Response
	Result V5CancelAllOrdersResult `json:"result"`
}

// V5CancelAllOrdersResult :
type V5CancelAllOrdersResult struct {
	LinearInverseOption *V5CancelAllOrdersLinearInverseOptionResult
	Spot                *V5CancelAllOrdersSpotResult
}

// UnmarshalJSON :
func (r *V5CancelAllOrdersResult) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &r.LinearInverseOption); err != nil {
		return err
	}

	if err := json.Unmarshal(data, &r.Spot); err != nil {
		return err
	}

	return nil
}

// V5CancelAllOrdersLinearInverseOptionResult :
type V5CancelAllOrdersLinearInverseOptionResult struct {
	List []struct {
		OrderID     string `json:"orderId"`
		OrderLinkID string `json:"orderLinkId"`
	} `json:"list"`
}

// V5CancelAllOrdersSpotResult :
type V5CancelAllOrdersSpotResult struct {
	Success string `json:"success"` // 1: success, 0: fail
}

// CancelAllOrders :
func (s *V5OrderService) CancelAllOrders(param V5CancelAllOrdersParam) (*V5CancelAllOrdersResponse, error) {
	var res V5CancelAllOrdersResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/cancel-all", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// Maximum number of orders in one batch request
const (
	V5BatchOrderLimitOption     = 5
	V5BatchOrderLimitDerivative = 20 // linear and inverse
	V5BatchOrderLimitSpot       = 10
)

func validateV5BatchSize(category CategoryV5, size int) error {
	limit := V5BatchOrderLimitDerivative

	switch category {
	case CategoryV5Linear, CategoryV5Inverse:
	case CategoryV5Option:
		limit = V5BatchOrderLimitOption
	case CategoryV5Spot:
		limit = V5BatchOrderLimitSpot
	default:
		return fmt.Errorf("unsupported category: %q", category)
	}

	if size == 0 {
		return errors.New("request needs at least one order")
	}

	if size > limit {
		return fmt.Errorf("request has %d orders, the limit for %s is %d", size, category, limit)
	}

	return nil
}

// V5BatchRetExtInfo : statuses of the single orders of a batch, in the order of the list of the result
//
// That order may differ from the order of the request, match the orders by OrderLinkID.
type V5BatchRetExtInfo struct {
	List []V5BatchOrderStatus `json:"list"`
}

// Err returns the errors of all rejected orders joined together, or nil when every order is accepted.
func (i V5BatchRetExtInfo) Err() error {
	var errs []error

	for n, status := range i.List {
		if err := status.Err(); err != nil {
			errs = append(errs, fmt.Errorf("order %d: %w", n, err))
		}
	}

	return errors.Join(errs...)
}

// V5BatchOrderStatus :
type V5BatchOrderStatus struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

// Err returns *ErrorResponse when the order is rejected.
func (s V5BatchOrderStatus) Err() error {
	if s.Code == 0 {
		return nil
	}

	return &ErrorResponse{RetCode: s.Code, RetMsg: s.Msg}
}

// V5BatchCreateOrderParam :
type V5BatchCreateOrderParam struct {
	Category CategoryV5               `json:"category"`
	Request  []V5BatchCreateOrderItem `json:"request"`
}

// V5BatchCreateOrderItem :
type V5BatchCreateOrderItem struct {
	Symbol    SymbolV5  `json:"symbol"`
	Side      Side      `json:"side"`
	OrderType OrderType `json:"orderType"`
	Qty       string    `json:"qty"`

	IsLeverage            *IsLeverage       `json:"isLeverage,omitempty"`
	MarketUnit            *MarketUnit       `json:"marketUnit,omitempty"` // The unit for qty when create Spot market orders for UTA account.
	Price                 *string           `json:"price,omitempty"`
	TriggerDirection      *TriggerDirection `json:"triggerDirection,omitempty"`
	OrderFilter           *OrderFilter      `json:"orderFilter,omitempty"` // If not passed, Order by default
	TriggerPrice          *string           `json:"triggerPrice,omitempty"`
	TriggerBy             *TriggerBy        `json:"triggerBy,omitempty"`
	OrderIv               *string           `json:"orderIv,omitempty"`     // option only.
	TimeInForce           *TimeInForce      `json:"timeInForce,omitempty"` // If not passed, GTC is used by default
	PositionIdx           *PositionIdx      `json:"positionIdx,omitempty"` // Under hedge-mode, this param is required
	OrderLinkID           *string           `json:"orderLinkId,omitempty"`
	TakeProfit            *string           `json:"takeProfit,omitempty"`
	StopLoss              *string           `json:"stopLoss,omitempty"`
	TpTriggerBy           *TriggerBy        `json:"tpTriggerBy,omitempty"`
	SlTriggerBy           *TriggerBy        `json:"slTriggerBy,omitempty"`
	ReduceOnly            *bool             `json:"reduceOnly,omitempty"`
	CloseOnTrigger        *bool             `json:"closeOnTrigger,omitempty"`
	SmpType               *string           `json:"smpType,omitempty"`
	MarketMakerProtection *bool             `json:"mmp,omitempty"` // option only
	TpSlMode              *TpSlMode         `json:"tpslMode,omitempty"`
	TpLimitPrice          *string           `json:"tpLimitPrice,omitempty"`
	SlLimitPrice          *string           `json:"slLimitPrice,omitempty"`
	TpOrderType           *OrderType        `json:"tpOrderType,omitempty"`
	SlOrderType           *OrderType        `json:"slOrderType,omitempty"`
}

func (p V5BatchCreateOrderParam) validate() error {
	return validateV5BatchSize(p.Category, len(p.Request))
}

// V5BatchCreateOrderResponse :
type V5BatchCreateOrderResponse struct {
	CommonV5Response
	Result     V5BatchCreateOrderResult `json:"result"`
	RetExtInfo V5BatchRetExtInfo        `json:"retExtInfo"`
}

// V5BatchCreateOrderResult :
type V5BatchCreateOrderResult struct {
	List []V5BatchCreateOrderResultItem `json:"list"`
}

// V5BatchCreateOrderResultItem :
type V5BatchCreateOrderResultItem struct {
	Category    CategoryV5 `json:"category"`
	Symbol      SymbolV5   `json:"symbol"`
	OrderID     string     `json:"orderId"`
	OrderLinkID string     `json:"orderLinkId"`
	CreateAt    string     `json:"createAt"` // Order created time (ms)
}

// BatchCreateOrder : Batch Place Order
//
// An error is returned only when the whole request is rejected. A nil error does not mean that every order
// is accepted: check V5BatchRetExtInfo of the response, which has one entry per order.
func (s *V5OrderService) BatchCreateOrder(param V5BatchCreateOrderParam) (*V5BatchCreateOrderResponse, error) {
	var res V5BatchCreateOrderResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/create-batch", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5BatchAmendOrderParam :
type V5BatchAmendOrderParam struct {
	Category CategoryV5              `json:"category"`
	Request  []V5BatchAmendOrderItem `json:"request"`
}

// V5BatchAmendOrderItem :
type V5BatchAmendOrderItem struct {
	Symbol SymbolV5 `json:"symbol"`

	OrderID      *string    `json:"orderId,omitempty"`
	OrderLinkID  *string    `json:"orderLinkId,omitempty"`
	OrderIv      *string    `json:"orderIv,omitempty"`
	TriggerPrice *string    `json:"triggerPrice,omitempty"`
	Qty          *string    `json:"qty,omitempty"`
	Price        *string    `json:"price,omitempty"`
	TpSlMode     *TpSlMode  `json:"tpslMode,omitempty"`
	TakeProfit   *string    `json:"takeProfit,omitempty"`
	StopLoss     *string    `json:"stopLoss,omitempty"`
	TpTriggerBy  *TriggerBy `json:"tpTriggerBy,omitempty"`
	SlTriggerBy  *TriggerBy `json:"slTriggerBy,omitempty"`
	TriggerBy    *TriggerBy `json:"triggerBy,omitempty"`
	TpLimitPrice *string    `json:"tpLimitPrice,omitempty"`
	SlLimitPrice *string    `json:"slLimitPrice,omitempty"`
}

func (p V5BatchAmendOrderParam) validate() error {
	if err := validateV5BatchSize(p.Category, len(p.Request)); err != nil {
		return err
	}

	for n := range p.Request {
		item := &p.Request[n]
		if item.OrderID == nil && item.OrderLinkID == nil {
			return fmt.Errorf("order %d: orderId or orderLinkId must be passed", n)
		}

		if p.Category != CategoryV5Option && item.OrderIv != nil {
			return fmt.Errorf("order %d: orderIv is for option only", n)
		}
	}

	return nil
}

// V5BatchAmendOrderResponse :
type V5BatchAmendOrderResponse struct {
	CommonV5Response
	Result     V5BatchAmendOrderResult `json:"result"`
	RetExtInfo V5BatchRetExtInfo       `json:"retExtInfo"`
}

// V5BatchAmendOrderResult :
type V5BatchAmendOrderResult struct {
	List []V5BatchOrderResultItem `json:"list"`
}

// V5BatchOrderResultItem :
type V5BatchOrderResultItem struct {
	Category    CategoryV5 `json:"category"`
	Symbol      SymbolV5   `json:"symbol"`
	OrderID     string     `json:"orderId"`
	OrderLinkID string     `json:"orderLinkId"`
}

// BatchAmendOrder : Batch Amend Order
//
// An error is returned only when the whole request is rejected. A nil error does not mean that every order
// is accepted: check V5BatchRetExtInfo of the response, which has one entry per order.
func (s *V5OrderService) BatchAmendOrder(param V5BatchAmendOrderParam) (*V5BatchAmendOrderResponse, error) {
	var res V5BatchAmendOrderResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/amend-batch", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5BatchCancelOrderParam :
type V5BatchCancelOrderParam struct {
	Category CategoryV5               `json:"category"`
	Request  []V5BatchCancelOrderItem `json:"request"`
}

// V5BatchCancelOrderItem :
type V5BatchCancelOrderItem struct {
	Symbol SymbolV5 `json:"symbol"`

	OrderID     *string `json:"orderId,omitempty"`
	OrderLinkID *string `json:"orderLinkId,omitempty"`
}

func (p V5BatchCancelOrderParam) validate() error {
	if err := validateV5BatchSize(p.Category, len(p.Request)); err != nil {
		return err
	}

	for n, item := range p.Request {
		if item.OrderID == nil && item.OrderLinkID == nil {
			return fmt.Errorf("order %d: orderId or orderLinkId must be passed", n)
		}
	}

	return nil
}

// V5BatchCancelOrderResponse :
type V5BatchCancelOrderResponse struct {
	CommonV5Response
	Result     V5BatchCancelOrderResult `json:"result"`
	RetExtInfo V5BatchRetExtInfo        `json:"retExtInfo"`
}

// V5BatchCancelOrderResult :
type V5BatchCancelOrderResult struct {
	List []V5BatchOrderResultItem `json:"list"`
}

// BatchCancelOrder : Batch Cancel Order
//
// An error is returned only when the whole request is rejected. A nil error does not mean that every order
// is accepted: check V5BatchRetExtInfo of the response, which has one entry per order.
func (s *V5OrderService) BatchCancelOrder(param V5BatchCancelOrderParam) (*V5BatchCancelOrderResponse, error) {
	var res V5BatchCancelOrderResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/cancel-batch", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5PreCheckOrderResponse :
type V5PreCheckOrderResponse struct {
	CommonV5Response
	Result V5PreCheckOrderResult `json:"result"`
}

// V5PreCheckOrderResult : rates keep four decimal places, 30 means 30/1e4 = 0.30%
type V5PreCheckOrderResult struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
	PreImrE4    string `json:"preImrE4"`  // Initial margin rate before the order
	PreMmrE4    string `json:"preMmrE4"`  // Maintenance margin rate before the order
	PostImrE4   string `json:"postImrE4"` // Initial margin rate after the order
	PostMmrE4   string `json:"postMmrE4"` // Maintenance margin rate after the order
}

// PreCheckOrder : Pre Check Order
//
// It calculates the margin rates of the account before and after the order, without placing it.
// Cross margin and portfolio margin only; conditional orders are not supported.
func (s *V5OrderService) PreCheckOrder(param V5CreateOrderParam) (*V5PreCheckOrderResponse, error) {
	var res V5PreCheckOrderResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/pre-check", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSpotBorrowQuotaParam :
type V5GetSpotBorrowQuotaParam struct {
	Category CategoryV5 `url:"category"` // spot
	Symbol   SymbolV5   `url:"symbol"`
	Side     Side       `url:"side"`
}

// V5GetSpotBorrowQuotaResponse :
type V5GetSpotBorrowQuotaResponse struct {
	CommonV5Response
	Result V5GetSpotBorrowQuotaResult `json:"result"`
}

// V5GetSpotBorrowQuotaResult :
type V5GetSpotBorrowQuotaResult struct {
	Symbol             SymbolV5 `json:"symbol"`
	Side               Side     `json:"side"`
	MaxTradeQty        string   `json:"maxTradeQty"`        // Maximum base coin qty, borrowed funds included when margin trading is on
	MaxTradeAmount     string   `json:"maxTradeAmount"`     // Maximum quote coin amount, borrowed funds included when margin trading is on
	SpotMaxTradeQty    string   `json:"spotMaxTradeQty"`    // Maximum base coin qty without borrowing
	SpotMaxTradeAmount string   `json:"spotMaxTradeAmount"` // Maximum quote coin amount without borrowing
	BorrowCoin         Coin     `json:"borrowCoin"`
}

// GetSpotBorrowQuota : Get Borrow Quota (Spot)
func (s *V5OrderService) GetSpotBorrowQuota(param V5GetSpotBorrowQuotaParam) (*V5GetSpotBorrowQuotaResponse, error) {
	var res V5GetSpotBorrowQuotaResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/order/spot-borrow-check", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetDisconnectCancelAllParam :
type V5SetDisconnectCancelAllParam struct {
	TimeWindow int `json:"timeWindow"` // Disconnection timing window, from 3 to 300 seconds

	Product *DcpProductV5 `json:"product,omitempty"` // If not passed, OPTIONS by default
}

func (p V5SetDisconnectCancelAllParam) validate() error {
	if p.TimeWindow < 3 || p.TimeWindow > 300 {
		return fmt.Errorf("timeWindow must be from 3 to 300 seconds, got %d", p.TimeWindow)
	}

	return nil
}

// V5SetDisconnectCancelAllResponse :
type V5SetDisconnectCancelAllResponse struct {
	CommonV5Response
	Result any `json:"result"` // no content
}

// SetDisconnectCancelAll : Set Disconnect Cancel All (DCP)
//
// DCP is available for institutional clients only and works while a private WebSocket connection is subscribed
// to the "dcp" topic. New settings need about 10 seconds to take effect.
func (s *V5OrderService) SetDisconnectCancelAll(param V5SetDisconnectCancelAllParam) (*V5SetDisconnectCancelAllResponse, error) {
	var res V5SetDisconnectCancelAllResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/order/disconnected-cancel-all", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
