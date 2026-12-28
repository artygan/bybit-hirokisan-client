package bybit

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/go-querystring/query"
)

// V5MarketServiceI :
type V5MarketServiceI interface {
	GetKline(V5GetKlineParam) (*V5GetKlineResponse, error)
	GetMarkPriceKline(V5GetMarkPriceKlineParam) (*V5GetMarkPriceKlineResponse, error)
	GetIndexPriceKline(V5GetIndexPriceKlineParam) (*V5GetIndexPriceKlineResponse, error)
	GetPremiumIndexPriceKline(V5GetPremiumIndexPriceKlineParam) (*V5GetPremiumIndexPriceKlineResponse, error)
	GetInstrumentsInfo(V5GetInstrumentsInfoParam) (*V5GetInstrumentsInfoResponse, error)
	GetOrderbook(V5GetOrderbookParam) (*V5GetOrderbookResponse, error)
	GetFullOrderbook(V5GetFullOrderbookParam) (*V5GetFullOrderbookResponse, error)
	GetTickers(V5GetTickersParam) (*V5GetTickersResponse, error)
	GetFundingRateHistory(V5GetFundingRateHistoryParam) (*V5GetFundingRateHistoryResponse, error)
	GetPublicTradingHistory(V5GetPublicTradingHistoryParam) (*V5GetPublicTradingHistoryResponse, error)
	GetOpenInterest(V5GetOpenInterestParam) (*V5GetOpenInterestResponse, error)
	GetHistoricalVolatility(V5GetHistoricalVolatilityParam) (*V5GetHistoricalVolatilityResponse, error)
	GetInsurance(V5GetInsuranceParam) (*V5GetInsuranceResponse, error)
	GetRiskLimit(V5GetRiskLimitParam) (*V5GetRiskLimitResponse, error)
	GetServerTime() (*V5GetServerTimeResponse, error)
	GetNewDeliveryPrice(V5GetNewDeliveryPriceParam) (*V5GetNewDeliveryPriceResponse, error)
	GetLongShortRatio(V5GetLongShortRatioParam) (*V5GetLongShortRatioResponse, error)
	GetAdlAlert(V5GetAdlAlertParam) (*V5GetAdlAlertResponse, error)
	GetCorporateAction(V5GetCorporateActionParam) (*V5GetCorporateActionResponse, error)
	GetFeeGroupInfo(V5GetFeeGroupInfoParam) (*V5GetFeeGroupInfoResponse, error)
	GetIndexPriceComponents(V5GetIndexPriceComponentsParam) (*V5GetIndexPriceComponentsResponse, error)
	GetInstrumentSummary(V5GetInstrumentSummaryParam) (*V5GetInstrumentSummaryResponse, error)
	GetOptionBaseCoins(V5GetOptionBaseCoinsParam) (*V5GetOptionBaseCoinsResponse, error)
	GetOrderPriceLimit(V5GetOrderPriceLimitParam) (*V5GetOrderPriceLimitResponse, error)
}

// V5MarketService :
type V5MarketService struct {
	client *Client
}

// V5GetKlineParam :
type V5GetKlineParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`
	Interval Interval   `url:"interval"`
	Start    *int64     `url:"start,omitempty"` // timestamp point for result, in milliseconds
	End      *int64     `url:"end,omitempty"`   // timestamp point for result, in milliseconds

	Limit *int `url:"limit,omitempty"` // Limit for data size per page. [1, 200]. Default: 200
}

// V5GetKlineResponse :
type V5GetKlineResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetKlineResult `json:"result"`
}

// V5GetKlineResult :
type V5GetKlineResult struct {
	Category CategoryV5     `json:"category"`
	Symbol   SymbolV5       `json:"symbol"`
	List     V5GetKlineList `json:"list"`
}

// V5GetKlineList :
type V5GetKlineList []V5GetKlineItem

// V5GetKlineItem :
type V5GetKlineItem struct {
	StartTime string
	Open      string
	High      string
	Low       string
	Close     string
	Volume    string
	Turnover  string
}

// UnmarshalJSON :
func (l *V5GetKlineList) UnmarshalJSON(data []byte) error {
	parsedData := [][]interface{}{}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}
	for _, d := range parsedData {
		if len(d) != 7 {
			return errors.New("so far len(items) must be 7, please check it on documents")
		}
		*l = append(*l, V5GetKlineItem{
			StartTime: d[0].(string),
			Open:      d[1].(string),
			High:      d[2].(string),
			Low:       d[3].(string),
			Close:     d[4].(string),
			Volume:    d[5].(string),
			Turnover:  d[6].(string),
		})
	}
	return nil
}

// GetKline :
func (s *V5MarketService) GetKline(param V5GetKlineParam) (*V5GetKlineResponse, error) {
	var res V5GetKlineResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/kline", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetMarkPriceKlineParam :
type V5GetMarkPriceKlineParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`
	Interval Interval   `url:"interval"`
	Start    *int64     `url:"start,omitempty"` // timestamp point for result, in milliseconds
	End      *int64     `url:"end,omitempty"`   // timestamp point for result, in milliseconds
	Limit    *int       `url:"limit,omitempty"` // Limit for data size per page. [1, 200]. Default: 200
}

// V5GetMarkPriceKlineResponse :
type V5GetMarkPriceKlineResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMarkPriceKlineResult `json:"result"`
}

// V5GetMarkPriceKlineResult :
type V5GetMarkPriceKlineResult struct {
	Category CategoryV5              `json:"category"`
	Symbol   SymbolV5                `json:"symbol"`
	List     V5GetMarkPriceKlineList `json:"list"`
}

// V5GetMarkPriceKlineList :
type V5GetMarkPriceKlineList []V5GetMarkPriceKlineItem

// V5GetMarkPriceKlineItem :
type V5GetMarkPriceKlineItem struct {
	StartTime string
	Open      string
	High      string
	Low       string
	Close     string
}

// UnmarshalJSON :
func (l *V5GetMarkPriceKlineList) UnmarshalJSON(data []byte) error {
	parsedData := [][]interface{}{}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}
	for _, d := range parsedData {
		if len(d) != 5 {
			return errors.New("so far len(items) must be 5, please check it on documents")
		}
		*l = append(*l, V5GetMarkPriceKlineItem{
			StartTime: d[0].(string),
			Open:      d[1].(string),
			High:      d[2].(string),
			Low:       d[3].(string),
			Close:     d[4].(string),
		})
	}
	return nil
}

// GetMarkPriceKline :
func (s *V5MarketService) GetMarkPriceKline(param V5GetMarkPriceKlineParam) (*V5GetMarkPriceKlineResponse, error) {
	var res V5GetMarkPriceKlineResponse

	if param.Category != CategoryV5Linear && param.Category != CategoryV5Inverse && param.Category != CategoryV5Option {
		return nil, fmt.Errorf("category should be linear, inverse or option")
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/mark-price-kline", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetIndexPriceKlineParam :
type V5GetIndexPriceKlineParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`
	Interval Interval   `url:"interval"`
	Start    *int64     `url:"start,omitempty"` // timestamp point for result, in milliseconds
	End      *int64     `url:"end,omitempty"`   // timestamp point for result, in milliseconds
	Limit    *int       `url:"limit,omitempty"` // Limit for data size per page. [1, 200]. Default: 200
}

// V5GetIndexPriceKlineResponse :
type V5GetIndexPriceKlineResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetIndexPriceKlineResult `json:"result"`
}

// V5GetIndexPriceKlineResult :
type V5GetIndexPriceKlineResult struct {
	Category CategoryV5               `json:"category"`
	Symbol   SymbolV5                 `json:"symbol"`
	List     V5GetIndexPriceKlineList `json:"list"`
}

// V5GetIndexPriceKlineList :
type V5GetIndexPriceKlineList []V5GetIndexPriceKlineItem

// V5GetIndexPriceKlineItem :
type V5GetIndexPriceKlineItem struct {
	StartTime string
	Open      string
	High      string
	Low       string
	Close     string
}

// UnmarshalJSON :
func (l *V5GetIndexPriceKlineList) UnmarshalJSON(data []byte) error {
	parsedData := [][]interface{}{}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}
	for _, d := range parsedData {
		if len(d) != 5 {
			return errors.New("so far len(items) must be 5, please check it on documents")
		}
		*l = append(*l, V5GetIndexPriceKlineItem{
			StartTime: d[0].(string),
			Open:      d[1].(string),
			High:      d[2].(string),
			Low:       d[3].(string),
			Close:     d[4].(string),
		})
	}
	return nil
}

// GetIndexPriceKline :
func (s *V5MarketService) GetIndexPriceKline(param V5GetIndexPriceKlineParam) (*V5GetIndexPriceKlineResponse, error) {
	var res V5GetIndexPriceKlineResponse

	if param.Category != CategoryV5Linear && param.Category != CategoryV5Inverse {
		return nil, fmt.Errorf("category should be linear or inverse")
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/index-price-kline", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPremiumIndexPriceKlineParam :
type V5GetPremiumIndexPriceKlineParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`
	Interval Interval   `url:"interval"`
	Start    *int64     `url:"start,omitempty"` // timestamp point for result, in milliseconds
	End      *int64     `url:"end,omitempty"`   // timestamp point for result, in milliseconds
	Limit    *int       `url:"limit,omitempty"` // Limit for data size per page. [1, 200]. Default: 200
}

// V5GetPremiumIndexPriceKlineResponse :
type V5GetPremiumIndexPriceKlineResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPremiumIndexPriceKlineResult `json:"result"`
}

// V5GetPremiumIndexPriceKlineResult :
type V5GetPremiumIndexPriceKlineResult struct {
	Category CategoryV5                      `json:"category"`
	Symbol   SymbolV5                        `json:"symbol"`
	List     V5GetPremiumIndexPriceKlineList `json:"list"`
}

// V5GetPremiumIndexPriceKlineList :
type V5GetPremiumIndexPriceKlineList []V5GetPremiumIndexPriceKlineItem

// V5GetPremiumIndexPriceKlineItem :
type V5GetPremiumIndexPriceKlineItem struct {
	StartTime string
	Open      string
	High      string
	Low       string
	Close     string
}

// UnmarshalJSON :
func (l *V5GetPremiumIndexPriceKlineList) UnmarshalJSON(data []byte) error {
	parsedData := [][]interface{}{}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}
	for _, d := range parsedData {
		if len(d) != 5 {
			return errors.New("so far len(items) must be 5, please check it on documents")
		}
		logger.Printf("parse v5 get premium index price kline list item: %v", d)
		*l = append(*l, V5GetPremiumIndexPriceKlineItem{
			StartTime: d[0].(string),
			Open:      d[1].(string),
			High:      d[2].(string),
			Low:       d[3].(string),
			Close:     d[4].(string),
		})
	}
	return nil
}

// GetPremiumIndexPriceKline :
func (s *V5MarketService) GetPremiumIndexPriceKline(param V5GetPremiumIndexPriceKlineParam) (*V5GetPremiumIndexPriceKlineResponse, error) {
	var res V5GetPremiumIndexPriceKlineResponse

	if param.Category != CategoryV5Linear {
		return nil, fmt.Errorf("category should be linear")
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/premium-index-price-kline", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetInstrumentsInfoParam :
// Spot does not support pagination, so limit, cursor are invalid.
// When query by baseCoin, regardless of category=linear or inverse, the result will have Linear contract and Inverse contract symbols.
type V5GetInstrumentsInfoParam struct {
	Category CategoryV5 `url:"category"`

	Symbol     *SymbolV5         `url:"symbol,omitempty"`
	SymbolType *SymbolTypeV5     `url:"symbolType,omitempty"` // linear, inverse and spot only
	Status     *InstrumentStatus `url:"status,omitempty"`     // By default Trading and PendingOpen for linear, inverse and spot; PreLaunch, Trading and Delivering for option
	BaseCoin   *Coin             `url:"baseCoin,omitempty"`   // Base coin. linear,inverse,option only
	Limit      *int              `url:"limit,omitempty"`      // Limit for data size per page. [1, 1000]. Default: 500
	Cursor     *string           `url:"cursor,omitempty"`
}

// V5GetInstrumentsInfoResponse :
type V5GetInstrumentsInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetInstrumentsInfoResult `json:"result"`
}

// V5GetInstrumentsInfoResult :
// Responses are filled according to category.
type V5GetInstrumentsInfoResult struct {
	LinearInverse *V5GetInstrumentsInfoLinearInverseResult
	Option        *V5GetInstrumentsInfoOptionResult
	Spot          *V5GetInstrumentsInfoSpotResult
}

// UnmarshalJSON :
func (r *V5GetInstrumentsInfoResult) UnmarshalJSON(data []byte) error {
	var categoryJudge struct {
		Category CategoryV5 `json:"category"`
	}
	if err := json.Unmarshal(data, &categoryJudge); err != nil {
		return err
	}
	switch categoryJudge.Category {
	case CategoryV5Linear, CategoryV5Inverse:
		if err := json.Unmarshal(data, &r.LinearInverse); err != nil {
			return err
		}
	case CategoryV5Option:
		if err := json.Unmarshal(data, &r.Option); err != nil {
			return err
		}
	case CategoryV5Spot:
		if err := json.Unmarshal(data, &r.Spot); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unexpected category %s given", categoryJudge.Category)
	}
	return nil
}

// V5GetInstrumentsInfoLinearInverseResult :
type V5GetInstrumentsInfoLinearInverseResult struct {
	Category       CategoryV5                              `json:"category"`
	NextPageCursor string                                  `json:"nextPageCursor"`
	List           []V5GetInstrumentsInfoLinearInverseItem `json:"list"`
}

type LinearInverseLeverageFilterV5 struct {
	MinLeverage  string `json:"minLeverage"`
	MaxLeverage  string `json:"maxLeverage"`
	LeverageStep string `json:"leverageStep"`
}

type V5GetInstrumentsInfoLinearInverseItem struct {
	Symbol              SymbolV5                      `json:"symbol"`
	ContractType        ContractType                  `json:"contractType"`
	Status              InstrumentStatus              `json:"status"`
	BaseCoin            Coin                          `json:"baseCoin"`
	QuoteCoin           Coin                          `json:"quoteCoin"`
	SettleCoin          Coin                          `json:"settleCoin"`
	LaunchTime          string                        `json:"launchTime"`
	DeliveryTime        string                        `json:"deliveryTime"`
	DeliveryFeeRate     string                        `json:"deliveryFeeRate"`
	PriceScale          string                        `json:"priceScale"`
	LeverageFilter      LinearInverseLeverageFilterV5 `json:"leverageFilter"`
	PriceFilter         LinearInversePriceFilterV5    `json:"priceFilter"`
	LotSizeFilter       LinearInverseLotSizeFilterV5  `json:"lotSizeFilter"`
	UnifiedMarginTrade  bool                          `json:"unifiedMarginTrade"`
	FundingInterval     int                           `json:"fundingInterval"`
	CopyTrading         CopyTradingSupport            `json:"copyTrading"`
	SymbolID            int                           `json:"symbolId"`
	SymbolType          SymbolTypeV5                  `json:"symbolType"`
	IsPLP               bool                          `json:"isPLP"`       // Whether Passive Liquidity Protection is applied
	SpeedBumpMs         string                        `json:"speedBumpMs"` // Delay of taker orders under PLP (ms)
	UpperFundingRate    string                        `json:"upperFundingRate"`
	LowerFundingRate    string                        `json:"lowerFundingRate"`
	DisplayName         string                        `json:"displayName"`
	FullName            string                        `json:"fullName"`
	MarketRegion        string                        `json:"marketRegion"`
	UnderlyingTicker    string                        `json:"underlyingTicker"`
	Tags                []string                      `json:"tags"`
	ForbidUplWithdrawal bool                          `json:"forbidUplWithdrawal"`
	RiskParameters      RiskParametersV5              `json:"riskParameters"`
	IsPreListing        bool                          `json:"isPreListing"`
	PreListingInfo      *PreListingInfoV5             `json:"preListingInfo"` // nil unless isPreListing is true
}

type LinearInversePriceFilterV5 struct {
	MinPrice string `json:"minPrice"`
	MaxPrice string `json:"maxPrice"`
	TickSize string `json:"tickSize"`
}

type LinearInverseLotSizeFilterV5 struct {
	MaxOrderQty         string `json:"maxOrderQty"`
	MinOrderQty         string `json:"minOrderQty"`
	QtyStep             string `json:"qtyStep"`
	PostOnlyMaxOrderQty string `json:"postOnlyMaxOrderQty"`
	MaxMktOrderQty      string `json:"maxMktOrderQty"`
	MinNotionalValue    string `json:"minNotionalValue"`
}

// V5GetInstrumentsInfoOptionResult :
type V5GetInstrumentsInfoOptionResult struct {
	Category       CategoryV5                       `json:"category"`
	NextPageCursor string                           `json:"nextPageCursor"`
	List           []V5GetInstrumentsInfoOptionItem `json:"list"`
}

type V5GetInstrumentsInfoOptionItem struct {
	Symbol          SymbolV5              `json:"symbol"`
	OptionsType     OptionsType           `json:"optionsType"`
	Status          InstrumentStatus      `json:"status"`
	BaseCoin        Coin                  `json:"baseCoin"`
	QuoteCoin       Coin                  `json:"quoteCoin"`
	SettleCoin      Coin                  `json:"settleCoin"`
	LaunchTime      string                `json:"launchTime"`
	DeliveryTime    string                `json:"deliveryTime"`
	DeliveryFeeRate string                `json:"deliveryFeeRate"`
	PriceFilter     OptionPriceFilterV5   `json:"priceFilter"`
	LotSizeFilter   OptionLotSizeFilterV5 `json:"lotSizeFilter"`
	SymbolID        int                   `json:"symbolId"`
	DisplayName     string                `json:"displayName"`
}

type OptionPriceFilterV5 struct {
	MinPrice     string                 `json:"minPrice"`
	MaxPrice     string                 `json:"maxPrice"`
	TickSize     string                 `json:"tickSize"`
	TickSizeStep []OptionTickSizeStepV5 `json:"tickSizeStep"`
}

// OptionTickSizeStepV5 : Order price tick size within a price range
type OptionTickSizeStepV5 struct {
	Min      string `json:"min"`
	Max      string `json:"max"` // Empty if there is no upper bound
	TickSize string `json:"tickSize"`
}

type OptionLotSizeFilterV5 struct {
	MaxOrderQty string `json:"maxOrderQty"`
	MinOrderQty string `json:"minOrderQty"`
	QtyStep     string `json:"qtyStep"`
}

// V5GetInstrumentsInfoSpotResult :
type V5GetInstrumentsInfoSpotResult struct {
	Category CategoryV5                     `json:"category"`
	List     []V5GetInstrumentsInfoSpotItem `json:"list"`
}

type V5GetInstrumentsInfoSpotItem struct {
	Symbol           SymbolV5            `json:"symbol"`
	BaseCoin         Coin                `json:"baseCoin"`
	QuoteCoin        Coin                `json:"quoteCoin"`
	Innovation       Innovation          `json:"innovation"`
	Status           InstrumentStatus    `json:"status"`
	MarginTrading    string              `json:"marginTrading"`
	LotSizeFilter    SpotLotSizeFilterV5 `json:"lotSizeFilter"`
	PriceFilter      SpotPriceFilterV5   `json:"priceFilter"`
	SymbolID         int                 `json:"symbolId"`
	SymbolType       SymbolTypeV5        `json:"symbolType"`
	XstockMultiplier string              `json:"xstockMultiplier"`
	StTag            string              `json:"stTag"`
	RiskParameters   RiskParametersV5    `json:"riskParameters"`
}

type SpotLotSizeFilterV5 struct {
	BasePrecision             string `json:"basePrecision"`
	QuotePrecision            string `json:"quotePrecision"`
	MaxOrderQty               string `json:"maxOrderQty"`
	MinOrderQty               string `json:"minOrderQty"`
	MinOrderAmt               string `json:"minOrderAmt"`
	MaxOrderAmt               string `json:"maxOrderAmt"`
	MaxLimitOrderQty          string `json:"maxLimitOrderQty"`
	MaxMarketOrderQty         string `json:"maxMarketOrderQty"`
	PostOnlyMaxLimitOrderSize string `json:"postOnlyMaxLimitOrderSize"`
}

// RiskParametersV5 : Price limit parameters of linear, inverse and spot instruments
type RiskParametersV5 struct {
	PriceLimitRatioX string `json:"priceLimitRatioX"`
	PriceLimitRatioY string `json:"priceLimitRatioY"`
}

// PreListingInfoV5 : Pre-market contract information
type PreListingInfoV5 struct {
	CurAuctionPhase AuctionPhaseV5             `json:"curAuctionPhase"`
	Phases          []PreListingPhaseV5        `json:"phases"`
	AuctionFeeInfo  PreListingAuctionFeeInfoV5 `json:"auctionFeeInfo"`
	SkipCallAuction bool                       `json:"skipCallAuction"`
}

// PreListingPhaseV5 :
type PreListingPhaseV5 struct {
	Phase     AuctionPhaseV5 `json:"phase"`
	StartTime string         `json:"startTime"`
	EndTime   string         `json:"endTime"`
}

// PreListingAuctionFeeInfoV5 :
type PreListingAuctionFeeInfoV5 struct {
	AuctionFeeRate string `json:"auctionFeeRate"`
	TakerFeeRate   string `json:"takerFeeRate"`
	MakerFeeRate   string `json:"makerFeeRate"`
}

type SpotPriceFilterV5 struct {
	TickSize string `json:"tickSize"`
}

// GetInstrumentsInfo :
func (s *V5MarketService) GetInstrumentsInfo(param V5GetInstrumentsInfoParam) (*V5GetInstrumentsInfoResponse, error) {
	var res V5GetInstrumentsInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/instruments-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOrderbookParam :
type V5GetOrderbookParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`

	// spot: [1, 1000]. Default: 1.
	// linear&inverse: [1, 1000]. Default: 25.
	// option: [1, 25]. Default: 1.
	Limit *int `url:"limit,omitempty"`
}

// V5GetOrderbookResponse :
type V5GetOrderbookResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOrderbookResult `json:"result"`
}

// V5GetOrderbookResult :
type V5GetOrderbookResult struct {
	Symbol                  SymbolV5              `json:"s"`
	Bids                    V5GetOrderbookBidAsks `json:"b"`
	Asks                    V5GetOrderbookBidAsks `json:"a"`
	Timestamp               int64                 `json:"ts"`
	UpdateID                int                   `json:"u"`
	Seq                     int64                 `json:"seq"` // Cross sequence
	MatchingEngineTimestamp int64                 `json:"cts"` // The timestamp (ms) from the matching engine when this orderbook data is produced
}

// V5GetOrderbookBidAsks :
type V5GetOrderbookBidAsks []V5GetOrderbookBidAsk

// UnmarshalJSON :
func (b *V5GetOrderbookBidAsks) UnmarshalJSON(data []byte) error {
	parsedData := [][]string{}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}
	items := V5GetOrderbookBidAsks{}
	for _, item := range parsedData {
		item := item
		if len(item) != 2 {
			return errors.New("so far len(item) must be 2, please check it on documents")
		}
		items = append(items, V5GetOrderbookBidAsk{
			Price:    item[0],
			Quantity: item[1],
		})
	}
	*b = items
	return nil
}

// V5GetOrderbookBidAsk :
type V5GetOrderbookBidAsk struct {
	Price    string `json:"price"`
	Quantity string `json:"quantity"`
}

// GetOrderbook :
func (s *V5MarketService) GetOrderbook(param V5GetOrderbookParam) (*V5GetOrderbookResponse, error) {
	var res V5GetOrderbookResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/orderbook", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTickersParam :
type V5GetTickersParam struct {
	Category CategoryV5 `url:"category"`

	Symbol   *SymbolV5 `url:"symbol,omitempty"`
	BaseCoin *Coin     `url:"baseCoin,omitempty"` // Base coin. For option only
	ExpDate  *string   `url:"expDate,omitempty"`  // Expiry date. e.g., 25DEC22. For option only
}

func (p V5GetTickersParam) validate() error {
	if p.Category == CategoryV5Option && (p.Symbol == nil && p.BaseCoin == nil) {
		return fmt.Errorf("symbol or baseCoin must be passed for option")
	}
	if p.BaseCoin != nil && p.Category != CategoryV5Option {
		return fmt.Errorf("baseCoin is for option only")
	}
	if p.ExpDate != nil && p.Category != CategoryV5Option {
		return fmt.Errorf("expDate is for option only")
	}
	return nil
}

// V5GetTickersResponse :
type V5GetTickersResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTickersResult `json:"result"`
}

// V5GetTickersResult :
// Responses are filled according to category.
type V5GetTickersResult struct {
	LinearInverse *V5GetTickersLinearInverseResult
	Option        *V5GetTickersOptionResult
	Spot          *V5GetTickersSpotResult
}

// UnmarshalJSON :
func (r *V5GetTickersResult) UnmarshalJSON(data []byte) error {
	var categoryJudge struct {
		Category CategoryV5 `json:"category"`
	}
	if err := json.Unmarshal(data, &categoryJudge); err != nil {
		return err
	}
	switch categoryJudge.Category {
	case CategoryV5Linear, CategoryV5Inverse:
		if err := json.Unmarshal(data, &r.LinearInverse); err != nil {
			return err
		}
	case CategoryV5Option:
		if err := json.Unmarshal(data, &r.Option); err != nil {
			return err
		}
	case CategoryV5Spot:
		if err := json.Unmarshal(data, &r.Spot); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unexpected category %s given", categoryJudge.Category)
	}
	return nil
}

// V5GetTickersLinearInverseResult :
type V5GetTickersLinearInverseResult struct {
	Category CategoryV5                      `json:"category"`
	List     []V5GetTickersLinearInverseItem `json:"list"`
}

type V5GetTickersLinearInverseItem struct {
	Symbol                  SymbolV5       `json:"symbol"`
	LastPrice               string         `json:"lastPrice"`
	IndexPrice              string         `json:"indexPrice"`
	MarkPrice               string         `json:"markPrice"`
	PrevPrice24H            string         `json:"prevPrice24h"`
	Price24HPcnt            string         `json:"price24hPcnt"`
	HighPrice24H            string         `json:"highPrice24h"`
	LowPrice24H             string         `json:"lowPrice24h"`
	PrevPrice1H             string         `json:"prevPrice1h"`
	OpenInterest            string         `json:"openInterest"`
	OpenInterestValue       string         `json:"openInterestValue"`
	Turnover24H             string         `json:"turnover24h"`
	Volume24H               string         `json:"volume24h"`
	FundingRate             string         `json:"fundingRate"`
	NextFundingTime         string         `json:"nextFundingTime"`
	PredictedDeliveryPrice  string         `json:"predictedDeliveryPrice"`
	BasisRate               string         `json:"basisRate"`
	DeliveryFeeRate         string         `json:"deliveryFeeRate"`
	DeliveryTime            string         `json:"deliveryTime"`
	Ask1Size                string         `json:"ask1Size"`
	Bid1Price               string         `json:"bid1Price"`
	Ask1Price               string         `json:"ask1Price"`
	Bid1Size                string         `json:"bid1Size"`
	SingleOpenInterest      string         `json:"singleOpenInterest"`
	SingleOpenInterestValue string         `json:"singleOpenInterestValue"`
	Basis                   string         `json:"basis"`
	BasisRateYear           string         `json:"basisRateYear"`
	PreOpenPrice            string         `json:"preOpenPrice"`
	PreQty                  string         `json:"preQty"`
	CurPreListingPhase      AuctionPhaseV5 `json:"curPreListingPhase"`
	FundingIntervalHour     string         `json:"fundingIntervalHour"`
	FundingCap              string         `json:"fundingCap"`
}

// V5GetTickersOptionResult :
type V5GetTickersOptionResult struct {
	Category CategoryV5               `json:"category"`
	List     []V5GetTickersOptionItem `json:"list"`
}

type V5GetTickersOptionItem struct {
	Symbol                 SymbolV5 `json:"symbol"`
	Bid1Price              string   `json:"bid1Price"`
	Bid1Size               string   `json:"bid1Size"`
	Bid1Iv                 string   `json:"bid1Iv"`
	Ask1Price              string   `json:"ask1Price"`
	Ask1Size               string   `json:"ask1Size"`
	Ask1Iv                 string   `json:"ask1Iv"`
	LastPrice              string   `json:"lastPrice"`
	HighPrice24H           string   `json:"highPrice24h"`
	LowPrice24H            string   `json:"lowPrice24h"`
	MarkPrice              string   `json:"markPrice"`
	IndexPrice             string   `json:"indexPrice"`
	MarkIv                 string   `json:"markIv"`
	UnderlyingPrice        string   `json:"underlyingPrice"`
	OpenInterest           string   `json:"openInterest"`
	Turnover24H            string   `json:"turnover24h"`
	Volume24H              string   `json:"volume24h"`
	TotalVolume            string   `json:"totalVolume"`
	TotalTurnover          string   `json:"totalTurnover"`
	Delta                  string   `json:"delta"`
	Gamma                  string   `json:"gamma"`
	Vega                   string   `json:"vega"`
	Theta                  string   `json:"theta"`
	PredictedDeliveryPrice string   `json:"predictedDeliveryPrice"`
	Change24H              string   `json:"change24h"`
}

// V5GetTickersSpotResult :
type V5GetTickersSpotResult struct {
	Category CategoryV5             `json:"category"`
	List     []V5GetTickersSpotItem `json:"list"`
}

type V5GetTickersSpotItem struct {
	Symbol        SymbolV5 `json:"symbol"`
	Bid1Price     string   `json:"bid1Price"`
	Bid1Size      string   `json:"bid1Size"`
	Ask1Price     string   `json:"ask1Price"`
	Ask1Size      string   `json:"ask1Size"`
	LastPrice     string   `json:"lastPrice"`
	PrevPrice24H  string   `json:"prevPrice24h"`
	Price24HPcnt  string   `json:"price24hPcnt"`
	HighPrice24H  string   `json:"highPrice24h"`
	LowPrice24H   string   `json:"lowPrice24h"`
	Turnover24H   string   `json:"turnover24h"`
	Volume24H     string   `json:"volume24h"`
	UsdIndexPrice string   `json:"usdIndexPrice"`
}

// GetTickers :
func (s *V5MarketService) GetTickers(param V5GetTickersParam) (*V5GetTickersResponse, error) {
	var res V5GetTickersResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/tickers", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFundingRateHistoryParam :
type V5GetFundingRateHistoryParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol"`

	StartTime *int64 `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64 `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit     *int   `url:"limit,omitempty"`     // Limit for data size per page. [1, 200]. Default: 200
}

func (p V5GetFundingRateHistoryParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse {
		return fmt.Errorf("only linear and inverse are supported for category")
	}
	return nil
}

// V5GetFundingRateHistoryResponse :
type V5GetFundingRateHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFundingRateHistoryResult `json:"result"`
}

// V5GetFundingRateHistoryResult :
type V5GetFundingRateHistoryResult struct {
	Category CategoryV5                    `json:"category"`
	List     []V5GetFundingRateHistoryItem `json:"list"`
}

type V5GetFundingRateHistoryItem struct {
	Symbol               SymbolV5 `json:"symbol"`
	FundingRate          string   `json:"fundingRate"`
	FundingRateTimestamp string   `json:"fundingRateTimestamp"`
}

// GetFundingRateHistory :
func (s *V5MarketService) GetFundingRateHistory(param V5GetFundingRateHistoryParam) (*V5GetFundingRateHistoryResponse, error) {
	var res V5GetFundingRateHistoryResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/funding/history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPublicTradingHistoryParam :
type V5GetPublicTradingHistoryParam struct {
	Category CategoryV5 `url:"category"`
	Symbol   SymbolV5   `url:"symbol,omitempty"` // Required for spot, linear and inverse. Optional for option

	BaseCoin   *Coin        `url:"baseCoin,omitempty"` // For option only. If not passed, return BTC data by default
	OptionType *OptionsType `url:"optionType,omitempty"`

	// Limit for data size per page.
	// - spot: [1,60], default: 60
	// - others: [1,1000], default: 500
	Limit *int `url:"limit,omitempty"`
}

func (p V5GetPublicTradingHistoryParam) validate() error {
	if p.BaseCoin != nil && p.Category != CategoryV5Option {
		return fmt.Errorf("baseCoin is for option only")
	}
	if p.Symbol == "" && p.Category != CategoryV5Option {
		return fmt.Errorf("symbol is required except for option")
	}
	return nil
}

// V5GetPublicTradingHistoryResponse :
type V5GetPublicTradingHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPublicTradingHistoryResult `json:"result"`
}

// V5GetPublicTradingHistoryResult :
type V5GetPublicTradingHistoryResult struct {
	Category CategoryV5                      `json:"category"`
	List     []V5GetPublicTradingHistoryItem `json:"list"`
}

type V5GetPublicTradingHistoryItem struct {
	ExecID       string   `json:"execId"`
	Symbol       SymbolV5 `json:"symbol"`
	Price        string   `json:"price"`
	Size         string   `json:"size"`
	Side         Side     `json:"side"`
	Time         string   `json:"time"`
	IsBlockTrade bool     `json:"isBlockTrade"`
	IsRPITrade   bool     `json:"isRPITrade"`
	MarkPrice    string   `json:"mP,omitempty"`  // option only
	IndexPrice   string   `json:"iP,omitempty"`  // option only
	MarkIv       string   `json:"mIv,omitempty"` // option only
	Iv           string   `json:"iv,omitempty"`  // option only
	Seq          string   `json:"seq"`           // Cross sequence
}

// GetPublicTradingHistory :
func (s *V5MarketService) GetPublicTradingHistory(param V5GetPublicTradingHistoryParam) (*V5GetPublicTradingHistoryResponse, error) {
	var res V5GetPublicTradingHistoryResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/recent-trade", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOpenInterestParam :
type V5GetOpenInterestParam struct {
	Category     CategoryV5 `url:"category"`
	Symbol       SymbolV5   `url:"symbol"`
	IntervalTime Period     `url:"intervalTime"`

	StartTime *int64  `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64  `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit     *int    `url:"limit,omitempty"`     // Limit for data size per page. [1, 200]. Default: 50
	Cursor    *string `url:"cursor,omitempty"`
}

func (p V5GetOpenInterestParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse {
		return fmt.Errorf("only linear and inverse are supported for category")
	}
	return nil
}

// V5GetOpenInterestResponse :
type V5GetOpenInterestResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOpenInterestResult `json:"result"`
}

// V5GetOpenInterestResult :
type V5GetOpenInterestResult struct {
	Category       CategoryV5              `json:"category"`
	Symbol         SymbolV5                `json:"symbol"`
	List           []V5GetOpenInterestItem `json:"list"`
	NextPageCursor string                  `json:"nextPageCursor"`
}

type V5GetOpenInterestItem struct {
	OpenInterest       string `json:"openInterest"`
	SingleOpenInterest string `json:"singleOpenInterest"`
	Timestamp          string `json:"timestamp"`
}

// GetOpenInterest :
func (s *V5MarketService) GetOpenInterest(param V5GetOpenInterestParam) (*V5GetOpenInterestResponse, error) {
	var res V5GetOpenInterestResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/open-interest", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetHistoricalVolatilityParam :
type V5GetHistoricalVolatilityParam struct {
	Category CategoryV5 `url:"category"` // option only

	BaseCoin  *Coin  `url:"baseCoin,omitempty"`
	QuoteCoin *Coin  `url:"quoteCoin,omitempty"` // USD (default) or USDT
	Period    *int   `url:"period,omitempty"`
	StartTime *int64 `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64 `url:"endTime,omitempty"`   // The start timestamp (ms)
}

func (p V5GetHistoricalVolatilityParam) validate() error {
	if p.Category != CategoryV5Option {
		return fmt.Errorf("only option is supported")
	}
	return nil
}

// V5GetHistoricalVolatilityResponse :
type V5GetHistoricalVolatilityResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetHistoricalVolatilityResult `json:"result"`
}

// UnmarshalJSON : Because the response structure is different from others
func (r *V5GetHistoricalVolatilityResponse) UnmarshalJSON(data []byte) error {
	var tmp struct {
		CommonV5Response `json:",inline"`
		Category         CategoryV5                          `json:"category"`
		List             []V5GetHistoricalVolatilityListItem `json:"result"`
	}
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*r = V5GetHistoricalVolatilityResponse{
		CommonV5Response: tmp.CommonV5Response,
		Result: V5GetHistoricalVolatilityResult{
			Category: tmp.Category,
			List:     tmp.List,
		},
	}

	return nil
}

// V5GetHistoricalVolatilityResult :
type V5GetHistoricalVolatilityResult struct {
	Category CategoryV5                          `json:"category"`
	List     []V5GetHistoricalVolatilityListItem `json:"list"`
}

// V5GetHistoricalVolatilityListItem :
type V5GetHistoricalVolatilityListItem struct {
	Period int    `json:"period"`
	Value  string `json:"value"`
	Time   string `json:"time"`
}

// GetHistoricalVolatility :
func (s *V5MarketService) GetHistoricalVolatility(param V5GetHistoricalVolatilityParam) (*V5GetHistoricalVolatilityResponse, error) {
	var res V5GetHistoricalVolatilityResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/historical-volatility", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetInsuranceParam :
type V5GetInsuranceParam struct {
	Coin *Coin `url:"coin,omitempty"`
}

// V5GetInsuranceResponse :
type V5GetInsuranceResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetInsuranceResult `json:"result"`
}

// V5GetInsuranceResult :
type V5GetInsuranceResult struct {
	UpdatedTime string               `json:"updatedTime"`
	List        []V5GetInsuranceItem `json:"list"`
}

type V5GetInsuranceItem struct {
	Coin    Coin   `json:"coin"`
	Balance string `json:"balance"`
	Value   string `json:"value"`
	Symbols string `json:"symbols"` // Comma-separated symbols of an isolated pool
}

// GetInsurance :
func (s *V5MarketService) GetInsurance(param V5GetInsuranceParam) (*V5GetInsuranceResponse, error) {
	var res V5GetInsuranceResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/insurance", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetRiskLimitParam :
type V5GetRiskLimitParam struct {
	Category CategoryV5 `url:"category"`

	Symbol *SymbolV5 `url:"symbol,omitempty"`
	Cursor *string   `url:"cursor,omitempty"`
}

func (p V5GetRiskLimitParam) validate() error {
	if p.Category != CategoryV5Linear && p.Category != CategoryV5Inverse {
		return fmt.Errorf("only linear and inverse are supported for category")
	}
	return nil
}

// V5GetRiskLimitResponse :
type V5GetRiskLimitResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetRiskLimitResult `json:"result"`
}

// V5GetRiskLimitResult :
type V5GetRiskLimitResult struct {
	Category       CategoryV5           `json:"category"`
	List           []V5GetRiskLimitItem `json:"list"`
	NextPageCursor string               `json:"nextPageCursor"`
}

type V5GetRiskLimitItem struct {
	ID                int64        `json:"id"`
	Symbol            SymbolV5     `json:"symbol"`
	RiskLimitValue    string       `json:"riskLimitValue"`
	MaintenanceMargin string       `json:"maintenanceMargin"`
	InitialMargin     string       `json:"initialMargin"`
	IsLowestRisk      IsLowestRisk `json:"isLowestRisk"`
	MaxLeverage       string       `json:"maxLeverage"`
	MmDeduction       string       `json:"mmDeduction"`
}

// GetRiskLimit :
func (s *V5MarketService) GetRiskLimit(param V5GetRiskLimitParam) (*V5GetRiskLimitResponse, error) {
	var res V5GetRiskLimitResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/risk-limit", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetServerTimeResponse :
type V5GetServerTimeResponse struct {
	CommonV5Response `json:",inline"`
	Result           GetServerTimeResult `json:"result"`
}

// GetServerTime : Get Bybit Server Time
func (s *V5MarketService) GetServerTime() (*V5GetServerTimeResponse, error) {
	var res V5GetServerTimeResponse

	if err := s.client.getPublicly("/v5/market/time", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetNewDeliveryPriceParam :
type V5GetNewDeliveryPriceParam struct {
	Category CategoryV5 `url:"category"`
	BaseCoin Coin       `url:"baseCoin"` // Base coin, uppercase only

	SettleCoin *Coin `url:"settleCoin,omitempty"` // Settle coin, uppercase only
}

// V5GetNewDeliveryPriceResponse :
type V5GetNewDeliveryPriceResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetNewDeliveryPriceResult `json:"result"`
}

// V5GetNewDeliveryPriceResult :
type V5GetNewDeliveryPriceResult struct {
	Category CategoryV5                  `json:"category"`
	List     []V5GetNewDeliveryPriceItem `json:"list"`
}

// V5GetNewDeliveryPriceItem :
type V5GetNewDeliveryPriceItem struct {
	DeliveryPrice string `json:"deliveryPrice"`
	DeliveryTime  string `json:"deliveryTime"` // Represents the settlement date
}

// GetNewDeliveryPrice : Get New Delivery Price
// It returns the delivery prices of options for the past settlements, the latest 50 by default.
func (s *V5MarketService) GetNewDeliveryPrice(param V5GetNewDeliveryPriceParam) (*V5GetNewDeliveryPriceResponse, error) {
	var res V5GetNewDeliveryPriceResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/new-delivery-price", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetLongShortRatioParam :
type V5GetLongShortRatioParam struct {
	Category CategoryV5 `url:"category"` // Product type. linear(USDT Contract),inverse
	Symbol   SymbolV5   `url:"symbol"`   // Symbol name, like BTCUSDT, uppercase only
	Period   Period     `url:"period"`

	StartTime *int64  `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64  `url:"endTime,omitempty"`   // The end timestamp (ms)
	Limit     *int    `url:"limit,omitempty"`     // Limit for data size per page. [1, 500]. Default: 50
	Cursor    *string `url:"cursor,omitempty"`
}

// V5GetLongShortRatioResponse :
type V5GetLongShortRatioResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetLongShortRatioResult `json:"result"`
}

// V5GetLongShortRatioResult :
type V5GetLongShortRatioResult struct {
	List           []V5GetLongShortRatioItem `json:"list"`
	NextPageCursor string                    `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetLongShortRatioItem :
type V5GetLongShortRatioItem struct {
	Symbol    SymbolV5 `json:"symbol"`
	BuyRatio  string   `json:"buyRatio"`  // Share of accounts with long positions
	SellRatio string   `json:"sellRatio"` // Share of accounts with short positions
	Timestamp string   `json:"timestamp"` // Timestamp (ms)
}

// GetLongShortRatio : Get Long Short Ratio
func (s *V5MarketService) GetLongShortRatio(param V5GetLongShortRatioParam) (*V5GetLongShortRatioResponse, error) {
	var res V5GetLongShortRatioResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/account-ratio", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAdlAlertParam :
type V5GetAdlAlertParam struct {
	Symbol *SymbolV5 `url:"symbol,omitempty"` // Contract name
}

// V5GetAdlAlertResponse :
type V5GetAdlAlertResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAdlAlertResult `json:"result"`
}

// V5GetAdlAlertResult :
type V5GetAdlAlertResult struct {
	List        []V5GetAdlAlertItem `json:"list"`
	UpdatedTime string              `json:"updatedTime"` // Latest data update timestamp (ms)
}

// V5GetAdlAlertItem :
type V5GetAdlAlertItem struct {
	Coin                Coin     `json:"coin"`                // Token of the insurance pool
	Symbol              SymbolV5 `json:"symbol"`              // Trading pair name
	Balance             string   `json:"balance"`             // Balance of the insurance fund
	MaxBalance          string   `json:"maxBalance"`          // Always empty
	InsurancePnlRatio   string   `json:"insurancePnlRatio"`   // PnL ratio threshold for triggering contract PnL drawdown ADL
	PnlRatio            string   `json:"pnlRatio"`            // Symbol's PnL drawdown ratio in the last 8 hours
	AdlTriggerThreshold string   `json:"adlTriggerThreshold"` // Trigger threshold for contract PnL drawdown ADL
	AdlStopRatio        string   `json:"adlStopRatio"`        // Stop ratio threshold for contract PnL drawdown ADL
}

// GetAdlAlert : Get ADL Alert
// The data is updated every minute.
func (s *V5MarketService) GetAdlAlert(param V5GetAdlAlertParam) (*V5GetAdlAlertResponse, error) {
	var res V5GetAdlAlertResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/adlAlert", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetCorporateActionParam :
type V5GetCorporateActionParam struct {
	Category   *CategoryV5 `url:"category,omitempty"`   // Product category: option or linear
	BaseCoin   *Coin       `url:"baseCoin,omitempty"`   // Underlying asset ticker, such as AAPL
	ActionType *string     `url:"actionType,omitempty"` // ForwardSplit, ReverseSplit or Dividend
	Limit      *int        `url:"limit,omitempty"`      // Limit for data size per page
	Cursor     *string     `url:"cursor,omitempty"`
}

// V5GetCorporateActionResponse :
type V5GetCorporateActionResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetCorporateActionResult `json:"result"`
}

// V5GetCorporateActionResult :
type V5GetCorporateActionResult struct {
	NextPageCursor string                     `json:"nextPageCursor"` // Cursor for the next page
	List           []V5GetCorporateActionItem `json:"list"`           // List of corporate action records
}

// V5GetCorporateActionItem :
type V5GetCorporateActionItem struct {
	Category      CategoryV5                  `json:"category"`      // Product category
	Symbol        SymbolV5                    `json:"symbol"`        // Symbol name, such as NVDAUSDT
	BaseCoin      Coin                        `json:"baseCoin"`      // Underlying asset ticker, such as NVDA
	ActionType    string                      `json:"actionType"`    // ForwardSplit, ReverseSplit or Dividend
	Status        string                      `json:"status"`        // Corporate action status
	EffectiveTime int64                       `json:"effectiveTime"` // Effective timestamp (ms)
	Details       V5GetCorporateActionDetails `json:"details"`       // Corporate-action-specific details
}

// V5GetCorporateActionDetails :
type V5GetCorporateActionDetails struct {
	SplitFactor               string                                   `json:"splitFactor"`               // Splits only
	SplitType                 string                                   `json:"splitType"`                 // FORWARD or REVERSE. Splits only
	DividendAmountPerShare    string                                   `json:"dividendAmountPerShare"`    // This and the next fields are for dividends only
	DividendCurrency          string                                   `json:"dividendCurrency"`          // Currency of dividendAmountPerShare
	InstallmentCount          int                                      `json:"installmentCount"`          // Number of dividend installments
	InstallmentAmountPerShare string                                   `json:"installmentAmountPerShare"` // Dividend amount per share in each installment
	InstallmentCoin           string                                   `json:"installmentCoin"`           // Settlement coin for the installment
	FirstSettlementTimeUtc    int64                                    `json:"firstSettlementTimeUtc"`    // First dividend installment settlement timestamp (ms)
	Installments              []V5GetCorporateActionDetailsInstallment `json:"installments"`              // Dividend installment details
}

// V5GetCorporateActionDetailsInstallment :
type V5GetCorporateActionDetailsInstallment struct {
	InstallmentNo     int    `json:"installmentNo"`     // Installment sequence number
	SettlementTimeUtc int64  `json:"settlementTimeUtc"` // Installment settlement timestamp (ms)
	Status            string `json:"status"`            // Installment status
}

// GetCorporateAction : Query Corporate Action
// It lists the splits and dividends of TradFi options for the last 14 days.
func (s *V5MarketService) GetCorporateAction(param V5GetCorporateActionParam) (*V5GetCorporateActionResponse, error) {
	var res V5GetCorporateActionResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/corporate-action", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFeeGroupInfoParam :
type V5GetFeeGroupInfoParam struct {
	ProductType string `url:"productType"` // Product type. contract only

	GroupID *string `url:"groupId,omitempty"` // Group ID. 1, 5, 6, 7, 9
}

// V5GetFeeGroupInfoResponse :
type V5GetFeeGroupInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFeeGroupInfoResult `json:"result"`
}

// V5GetFeeGroupInfoResult :
type V5GetFeeGroupInfoResult struct {
	List []V5GetFeeGroupInfoItem `json:"list"` // List of fee group objects
}

// V5GetFeeGroupInfoItem :
type V5GetFeeGroupInfoItem struct {
	GroupName       string                    `json:"groupName"`       // Fee group name
	WeightingFactor int                       `json:"weightingFactor"` // Group weighting factor
	SymbolsNumbers  int                       `json:"symbolsNumbers"`  // No. of symbols
	Symbols         []string                  `json:"symbols"`
	FeeRates        V5GetFeeGroupInfoFeeRates `json:"feeRates"`   // Fee rate details for different categories. pro, marketMaker
	UpdateTime      string                    `json:"updateTime"` // Latest data update timestamp (ms)
}

// V5GetFeeGroupInfoFeeRates :
type V5GetFeeGroupInfoFeeRates struct {
	Pro         []V5GetFeeGroupInfoFeeRatesPro         `json:"pro"`         // Pro-level fee structures
	MarketMaker []V5GetFeeGroupInfoFeeRatesMarketMaker `json:"marketMaker"` // Market Maker-level fee structures
}

// V5GetFeeGroupInfoFeeRatesPro :
type V5GetFeeGroupInfoFeeRatesPro struct {
	Level        string `json:"level"` // Pro level name
	TakerFeeRate string `json:"takerFeeRate"`
	MakerFeeRate string `json:"makerFeeRate"`
}

// V5GetFeeGroupInfoFeeRatesMarketMaker :
type V5GetFeeGroupInfoFeeRatesMarketMaker struct {
	Level          string `json:"level"`          // Market Maker level name
	MakerRebate    string `json:"makerRebate"`    // Maker rebate fee rate
	RpiMakerRebate string `json:"rpiMakerRebate"` // Maker rebate fee rate for RPI orders
}

// GetFeeGroupInfo : Get Fee Group Structure
func (s *V5MarketService) GetFeeGroupInfo(param V5GetFeeGroupInfoParam) (*V5GetFeeGroupInfoResponse, error) {
	var res V5GetFeeGroupInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/fee-group-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetIndexPriceComponentsParam :
type V5GetIndexPriceComponentsParam struct {
	IndexName string `url:"indexName"` // Index name, like BTCUSDT
}

// V5GetIndexPriceComponentsResponse :
type V5GetIndexPriceComponentsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetIndexPriceComponentsResult `json:"result"`
}

// V5GetIndexPriceComponentsResult :
type V5GetIndexPriceComponentsResult struct {
	IndexName  string                               `json:"indexName"`  // Name of the index (e.g., BTCUSDT)
	LastPrice  string                               `json:"lastPrice"`  // Last price of the index
	UpdateTime string                               `json:"updateTime"` // Timestamp of the last update in milliseconds
	Components []V5GetIndexPriceComponentsComponent `json:"components"` // List of components contributing to the index price
}

// V5GetIndexPriceComponentsComponent :
type V5GetIndexPriceComponentsComponent struct {
	Exchange        string `json:"exchange"` // Name of the exchange
	SpotPair        string `json:"spotPair"` // Spot trading pair on the exchange (e.g., BTCUSDT)
	EquivalentPrice string `json:"equivalentPrice"`
	Multiplier      string `json:"multiplier"` // Multiplier used for the component price
	Price           string `json:"price"`      // Actual price
	Weight          string `json:"weight"`     // Weight in the index calculation
}

// GetIndexPriceComponents : Get Index Price Components
func (s *V5MarketService) GetIndexPriceComponents(param V5GetIndexPriceComponentsParam) (*V5GetIndexPriceComponentsResponse, error) {
	var res V5GetIndexPriceComponentsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/index-price-components", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetInstrumentSummaryParam :
type V5GetInstrumentSummaryParam struct {
	Category CategoryV5 `url:"category"` // Product type. linear, option

	Symbol       *SymbolV5     `url:"symbol,omitempty"`
	SymbolType   *SymbolTypeV5 `url:"symbolType,omitempty"`   // Instrument type
	MarketRegion *string       `url:"marketRegion,omitempty"` // Market region: HK, US, CN, KR, etc
	BaseCoin     *Coin         `url:"baseCoin,omitempty"`
	Limit        *int          `url:"limit,omitempty"` // Limit for data size per page. [1, 1000]. Default: 500
	Cursor       *string       `url:"cursor,omitempty"`
}

// V5GetInstrumentSummaryResponse :
type V5GetInstrumentSummaryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetInstrumentSummaryResult `json:"result"`
}

// V5GetInstrumentSummaryResult :
type V5GetInstrumentSummaryResult struct {
	Category       CategoryV5                   `json:"category"`
	NextPageCursor string                       `json:"nextPageCursor"` // Cursor for the next page
	List           []V5GetInstrumentSummaryItem `json:"list"`
}

// V5GetInstrumentSummaryItem :
type V5GetInstrumentSummaryItem struct {
	Symbol           SymbolV5     `json:"symbol"`
	SymbolType       SymbolTypeV5 `json:"symbolType"`  // Instrument type
	DisplayName      string       `json:"displayName"` // Display name shown in the UI
	BaseCoin         Coin         `json:"baseCoin"`
	SettleCoin       Coin         `json:"settleCoin"`       // Settlement coin
	FullName         string       `json:"fullName"`         // Empty for option
	MarketRegion     string       `json:"marketRegion"`     // Market region of the underlying asset, used to determine its trading calendar and market hours
	UnderlyingTicker string       `json:"underlyingTicker"` // Stock ticker, security code, or asset symbol in the underlying asset's native market
	PriceIndex       string       `json:"priceIndex"`       // TradFi perpetual symbol used as the price index
	QtyStep          string       `json:"qtyStep"`          // Quantity step
	TickSize         string       `json:"tickSize"`         // Price tick size
	DeliveryTime     string       `json:"deliveryTime"`     // Delivery timestamp (ms), 0 for linear
}

// GetInstrumentSummary : Get Instrument Summary
func (s *V5MarketService) GetInstrumentSummary(param V5GetInstrumentSummaryParam) (*V5GetInstrumentSummaryResponse, error) {
	var res V5GetInstrumentSummaryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/instrument-summary", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOptionBaseCoinsParam :
type V5GetOptionBaseCoinsParam struct {
	UnderlyingType []int `url:"underlyingType,comma,omitempty"` // Underlying asset type. 0: Crypto; 1: Commodity; 2: Stock; 3: Forex; 4: Oil
}

// V5GetOptionBaseCoinsResponse :
type V5GetOptionBaseCoinsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOptionBaseCoinsResult `json:"result"`
}

// V5GetOptionBaseCoinsResult :
type V5GetOptionBaseCoinsResult struct {
	List []V5GetOptionBaseCoinsItem `json:"list"` // List of option base coins
}

// V5GetOptionBaseCoinsItem :
type V5GetOptionBaseCoinsItem struct {
	BaseCoin         Coin   `json:"baseCoin"`
	QuoteCoin        Coin   `json:"quoteCoin"`
	SettleCoin       Coin   `json:"settleCoin"`
	OptionShowName   string `json:"optionShowName"`   // Option display name
	OptionOnlineTime int64  `json:"optionOnlineTime"` // Option launch time, a 64-bit UTC timestamp in milliseconds
	HasSymbol        int    `json:"hasSymbol"`        // Whether this base coin currently has tradable option symbols. 1: Yes; 0: No
	UnderlyingType   int    `json:"underlyingType"`   // Underlying asset type. 0: Crypto; 1: Commodity; 2: Stock; 3: Forex; 4: Oil
}

// GetOptionBaseCoins : Get Option Base Coins
func (s *V5MarketService) GetOptionBaseCoins(param V5GetOptionBaseCoinsParam) (*V5GetOptionBaseCoinsResponse, error) {
	var res V5GetOptionBaseCoinsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/option-base-coins", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOrderPriceLimitParam :
type V5GetOrderPriceLimitParam struct {
	Symbol SymbolV5 `url:"symbol"` // Symbol name, like BTCUSDT, uppercase only

	Category *CategoryV5 `url:"category,omitempty"` // Product type. spot,linear,inverse
}

// V5GetOrderPriceLimitResponse :
type V5GetOrderPriceLimitResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOrderPriceLimitResult `json:"result"`
}

// V5GetOrderPriceLimitResult :
type V5GetOrderPriceLimitResult struct {
	Symbol    SymbolV5 `json:"symbol"`
	BuyLmt    string   `json:"buyLmt"`  // Highest Bid Price
	SellLmt   string   `json:"sellLmt"` // Lowest Ask Price
	Timestamp string   `json:"ts"`      // Timestamp in milliseconds
}

// GetOrderPriceLimit : Get Order Price Limit
func (s *V5MarketService) GetOrderPriceLimit(param V5GetOrderPriceLimitParam) (*V5GetOrderPriceLimitResponse, error) {
	var res V5GetOrderPriceLimitResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/price-limit", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFullOrderbookParam :
type V5GetFullOrderbookParam struct {
	Category CategoryV5 `url:"category"` // spot, linear, inverse
	Symbol   SymbolV5   `url:"symbol"`
}

// V5GetFullOrderbookResponse :
type V5GetFullOrderbookResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOrderbookResult `json:"result"`
}

// GetFullOrderbook : Get Full Depth Orderbook
//
// It returns a snapshot of up to 10,000 levels per side, without RPI orders. Use it to initialize a local
// order book, then apply the updates of the "orderbook.full" WebSocket topic.
func (s *V5MarketService) GetFullOrderbook(param V5GetFullOrderbookParam) (*V5GetFullOrderbookResponse, error) {
	var res V5GetFullOrderbookResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/market/full_orderbook", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
