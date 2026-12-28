package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/go-querystring/query"
)

// V5SpotMarginTradeServiceI :
type V5SpotMarginTradeServiceI interface {
	GetState() (*V5GetSpotMarginStateResponse, error)
	SwitchMode(V5SwitchSpotMarginModeParam) (*V5SwitchSpotMarginModeResponse, error)
	SetLeverage(V5SetSpotMarginLeverageParam) (*V5SetSpotMarginLeverageResponse, error)
	GetVIPMarginData(V5GetVIPMarginDataParam) (*V5GetVIPMarginDataResponse, error)
	GetCurrencyData(V5GetSpotMarginCurrencyDataParam) (*V5GetSpotMarginCurrencyDataResponse, error)
	GetCoinState(V5GetSpotMarginCoinStateParam) (*V5GetSpotMarginCoinStateResponse, error)
	GetTieredCollateralRatio(V5GetTieredCollateralRatioParam) (*V5GetTieredCollateralRatioResponse, error)
	GetPositionTiers(V5GetSpotMarginPositionTiersParam) (*V5GetSpotMarginPositionTiersResponse, error)
	GetHistoricalInterestRate(V5GetHistoricalInterestRateParam) (*V5GetHistoricalInterestRateResponse, error)
	GetLiability(V5GetSpotMarginLiabilityParam) (*V5GetSpotMarginLiabilityResponse, error)
	GetMaxBorrowable(V5GetMaxBorrowableParam) (*V5GetMaxBorrowableResponse, error)
	GetRepaymentAvailableAmount(V5GetRepaymentAvailableAmountParam) (*V5GetRepaymentAvailableAmountResponse, error)
	GetAutoRepayMode(V5GetAutoRepayModeParam) (*V5GetAutoRepayModeResponse, error)
	SetAutoRepayMode(V5SetAutoRepayModeParam) (*V5SetAutoRepayModeResponse, error)
	GetTradeAutoRepay() (*V5GetTradeAutoRepayResponse, error)
	SetTradeAutoRepay(V5SetTradeAutoRepayParam) (*V5SetTradeAutoRepayResponse, error)
	CreateFixedBorrow(V5CreateFixedBorrowParam) (*V5CreateFixedBorrowResponse, error)
	GetFixedBorrowContracts(V5GetFixedBorrowContractsParam) (*V5GetFixedBorrowContractsResponse, error)
	GetFixedBorrowPenaltyInterest(V5GetFixedBorrowPenaltyInterestParam) (*V5GetFixedBorrowPenaltyInterestResponse, error)
	CancelFixedBorrow(V5CancelFixedBorrowParam) (*V5CancelFixedBorrowResponse, error)
	GetFixedBorrowOrders(V5GetFixedBorrowOrdersParam) (*V5GetFixedBorrowOrdersResponse, error)
	GetFixedBorrowQuotes(V5GetFixedBorrowQuotesParam) (*V5GetFixedBorrowQuotesResponse, error)
	RenewFixedBorrow(V5RenewFixedBorrowParam) (*V5RenewFixedBorrowResponse, error)
	GetFixedAvailableInventory(V5GetFixedAvailableInventoryParam) (*V5GetFixedAvailableInventoryResponse, error)
	GetFlexibleAvailableInventory(V5GetFlexibleAvailableInventoryParam) (*V5GetFlexibleAvailableInventoryResponse, error)
}

// V5SpotMarginTradeService :
type V5SpotMarginTradeService struct {
	client *Client
}

// V5GetSpotMarginStateResponse :
type V5GetSpotMarginStateResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSpotMarginStateResult `json:"result"`
}

// V5GetSpotMarginStateResult :
type V5GetSpotMarginStateResult struct {
	SpotLeverage      string `json:"spotLeverage"`      // Empty if the margin trade is turned off
	SpotMarginMode    string `json:"spotMarginMode"`    // 1: on, 0: off
	EffectiveLeverage string `json:"effectiveLeverage"` // Actual leverage ratio
}

// GetState : Get Status And Leverage
func (s *V5SpotMarginTradeService) GetState() (*V5GetSpotMarginStateResponse, error) {
	var res V5GetSpotMarginStateResponse

	if err := s.client.getV5Privately("/v5/spot-margin-trade/state", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SwitchSpotMarginModeParam :
type V5SwitchSpotMarginModeParam struct {
	SpotMarginMode string `json:"spotMarginMode"` // 1: on, 0: off
}

// V5SwitchSpotMarginModeResponse :
type V5SwitchSpotMarginModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SwitchSpotMarginModeResult `json:"result"`
}

// V5SwitchSpotMarginModeResult :
type V5SwitchSpotMarginModeResult struct {
	SpotMarginMode string `json:"spotMarginMode"` // 1: on, 0: off
}

// SwitchMode : Toggle Margin Trade
// Spot margin has to be activated on the web or in the app first.
func (s *V5SpotMarginTradeService) SwitchMode(param V5SwitchSpotMarginModeParam) (*V5SwitchSpotMarginModeResponse, error) {
	var res V5SwitchSpotMarginModeResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/switch-mode", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetSpotMarginLeverageParam :
type V5SetSpotMarginLeverageParam struct {
	Leverage string `json:"leverage"` // [2, 10], up to the maximum leverage of the currency

	Currency *Coin `json:"currency,omitempty"` // Coin name, uppercase only
}

// V5SetSpotMarginLeverageResponse :
type V5SetSpotMarginLeverageResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetLeverage : Set Leverage
// It sets the maximum leverage of spot cross margin.
func (s *V5SpotMarginTradeService) SetLeverage(param V5SetSpotMarginLeverageParam) (*V5SetSpotMarginLeverageResponse, error) {
	var res V5SetSpotMarginLeverageResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/set-leverage", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetVIPMarginDataParam :
type V5GetVIPMarginDataParam struct {
	VipLevel *string `url:"vipLevel,omitempty"`
	Currency *Coin   `url:"currency,omitempty"` // Coin name, uppercase only
}

// V5GetVIPMarginDataResponse :
type V5GetVIPMarginDataResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetVIPMarginDataResult `json:"result"`
}

// V5GetVIPMarginDataResult :
type V5GetVIPMarginDataResult struct {
	VipCoinList []V5GetVIPMarginDataItem `json:"vipCoinList"`
}

// V5GetVIPMarginDataItem :
type V5GetVIPMarginDataItem struct {
	List     []V5GetVIPMarginDataCoin `json:"list"`
	VipLevel string                   `json:"vipLevel"`
}

// V5GetVIPMarginDataCoin :
type V5GetVIPMarginDataCoin struct {
	Borrowable         bool   `json:"borrowable"`      // Whether it is allowed to be borrowed
	CollateralRatio    string `json:"collateralRatio"` // Not accurate since February 19, 2025, see GetTieredCollateralRatio
	Currency           Coin   `json:"currency"`
	HourlyBorrowRate   string `json:"hourlyBorrowRate"` // Borrow interest rate per hour
	LiquidationOrder   string `json:"liquidationOrder"`
	MarginCollateral   bool   `json:"marginCollateral"`   // Whether it can be used as a margin collateral currency
	MaxBorrowingAmount string `json:"maxBorrowingAmount"` // Max borrow amount
}

// GetVIPMarginData : Get VIP Margin Data
func (s *V5SpotMarginTradeService) GetVIPMarginData(param V5GetVIPMarginDataParam) (*V5GetVIPMarginDataResponse, error) {
	var res V5GetVIPMarginDataResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/spot-margin-trade/data", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSpotMarginCurrencyDataParam :
type V5GetSpotMarginCurrencyDataParam struct {
	Currency *Coin `url:"currency,omitempty"` // Coin name, uppercase only
}

// V5GetSpotMarginCurrencyDataResponse :
type V5GetSpotMarginCurrencyDataResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSpotMarginCurrencyDataResult `json:"result"`
}

// V5GetSpotMarginCurrencyDataResult :
type V5GetSpotMarginCurrencyDataResult struct {
	List []V5GetSpotMarginCurrencyDataItem `json:"list"`
}

// V5GetSpotMarginCurrencyDataItem :
type V5GetSpotMarginCurrencyDataItem struct {
	Currency                     Coin   `json:"currency"`
	FlexibleManualBorrowable     bool   `json:"flexibleManualBorrowable"`
	MinFlexibleManualBorrowQty   string `json:"minFlexibleManualBorrowQty"`
	FlexibleManualBorrowAccuracy string `json:"flexibleManualBorrowAccuracy"`
	FixedManualBorrowable        bool   `json:"fixedManualBorrowable"`
	MinFixedManualBorrowQty      string `json:"minFixedManualBorrowQty"`
	FixedManualBorrowAccuracy    string `json:"fixedManualBorrowAccuracy"`
	FixedInterestRateAccuracy    string `json:"fixedInterestRateAccuracy"`
	MinFixedInterestRate         string `json:"minFixedInterestRate"` // For example 0.01
	MaxFixedInterestRate         string `json:"maxFixedInterestRate"` // For example 0.8
}

// GetCurrencyData : Get Currency Data
// The settings of a disabled borrow type are empty.
func (s *V5SpotMarginTradeService) GetCurrencyData(param V5GetSpotMarginCurrencyDataParam) (*V5GetSpotMarginCurrencyDataResponse, error) {
	var res V5GetSpotMarginCurrencyDataResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/currency-data", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSpotMarginCoinStateParam :
type V5GetSpotMarginCoinStateParam struct {
	Currency *Coin `url:"currency,omitempty"` // Coin name, uppercase only
}

// V5GetSpotMarginCoinStateResponse :
type V5GetSpotMarginCoinStateResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSpotMarginCoinStateResult `json:"result"`
}

// V5GetSpotMarginCoinStateResult :
type V5GetSpotMarginCoinStateResult struct {
	List []V5GetSpotMarginCoinStateItem `json:"list"`
}

// V5GetSpotMarginCoinStateItem :
type V5GetSpotMarginCoinStateItem struct {
	Currency     Coin   `json:"currency"`     // Coin name, uppercase only
	SpotLeverage string `json:"spotLeverage"` // Empty if the margin trade is turned off
}

// UnmarshalJSON :
// Bybit sends the leverage as a number, or as an empty string if the margin trade is turned off.
func (i *V5GetSpotMarginCoinStateItem) UnmarshalJSON(data []byte) error {
	var raw struct {
		Currency     Coin            `json:"currency"`
		SpotLeverage json.RawMessage `json:"spotLeverage"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	i.Currency = raw.Currency
	i.SpotLeverage = strings.Trim(string(raw.SpotLeverage), `"`)
	return nil
}

// GetCoinState : Get Coin State
func (s *V5SpotMarginTradeService) GetCoinState(param V5GetSpotMarginCoinStateParam) (*V5GetSpotMarginCoinStateResponse, error) {
	var res V5GetSpotMarginCoinStateResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/coinstate", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTieredCollateralRatioParam :
type V5GetTieredCollateralRatioParam struct {
	Currency *Coin `url:"currency,omitempty"` // Coin name, uppercase only
}

// V5GetTieredCollateralRatioResponse :
type V5GetTieredCollateralRatioResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTieredCollateralRatioResult `json:"result"`
}

// V5GetTieredCollateralRatioResult :
type V5GetTieredCollateralRatioResult struct {
	List []V5GetTieredCollateralRatioItem `json:"list"`
}

// V5GetTieredCollateralRatioItem :
type V5GetTieredCollateralRatioItem struct {
	Currency            Coin                      `json:"currency"`
	CollateralRatioList []V5TieredCollateralRatio `json:"collateralRatioList"`
}

// V5TieredCollateralRatio :
type V5TieredCollateralRatio struct {
	MaxQty          string `json:"maxQty"` // Upper limit of the tier in coin. Empty means infinity
	MinQty          string `json:"minQty"` // Lower limit of the tier in coin
	CollateralRatio string `json:"collateralRatio"`
}

// GetTieredCollateralRatio : Get Tiered Collateral Ratio
func (s *V5SpotMarginTradeService) GetTieredCollateralRatio(param V5GetTieredCollateralRatioParam) (*V5GetTieredCollateralRatioResponse, error) {
	var res V5GetTieredCollateralRatioResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getPublicly("/v5/spot-margin-trade/collateral", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSpotMarginPositionTiersParam :
type V5GetSpotMarginPositionTiersParam struct {
	Currency *Coin `url:"currency,omitempty"`
}

// V5GetSpotMarginPositionTiersResponse :
type V5GetSpotMarginPositionTiersResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSpotMarginPositionTiersResult `json:"result"`
}

// V5GetSpotMarginPositionTiersResult :
type V5GetSpotMarginPositionTiersResult struct {
	List []V5GetSpotMarginPositionTiersItem `json:"list"`
}

// V5GetSpotMarginPositionTiersItem :
type V5GetSpotMarginPositionTiersItem struct {
	Currency               Coin                       `json:"currency"`
	PositionTiersRatioList []V5SpotMarginPositionTier `json:"positionTiersRatioList"`
}

// V5SpotMarginPositionTier :
type V5SpotMarginPositionTier struct {
	Tier        string `json:"tier"`
	BorrowLimit string `json:"borrowLimit"` // Accumulated borrow limit
	PositionMMR string `json:"positionMMR"` // Loan maintenance margin rate
	PositionIMR string `json:"positionIMR"` // Loan initial margin rate
	MaxLeverage string `json:"maxLeverage"` // Max Loan Leverage
}

// GetPositionTiers : Get Position Tiers
func (s *V5SpotMarginTradeService) GetPositionTiers(param V5GetSpotMarginPositionTiersParam) (*V5GetSpotMarginPositionTiersResponse, error) {
	var res V5GetSpotMarginPositionTiersResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/position-tiers", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetHistoricalInterestRateParam :
type V5GetHistoricalInterestRateParam struct {
	Currency Coin `url:"currency"` // Coin name, uppercase only

	VipLevel  *string `url:"vipLevel,omitempty"`  // For example "No VIP". By default the level of the account
	StartTime *int64  `url:"startTime,omitempty"` // Timestamp (ms). Up to 30 days between StartTime and EndTime, the last 7 days by default
	EndTime   *int64  `url:"endTime,omitempty"`   // The end timestamp (ms)
}

func (p V5GetHistoricalInterestRateParam) validate() error {
	if (p.StartTime == nil) != (p.EndTime == nil) {
		return errors.New("startTime and endTime must be passed together")
	}
	return nil
}

// V5GetHistoricalInterestRateResponse :
type V5GetHistoricalInterestRateResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetHistoricalInterestRateResult `json:"result"`
}

// V5GetHistoricalInterestRateResult :
type V5GetHistoricalInterestRateResult struct {
	List []V5GetHistoricalInterestRateItem `json:"list"`
}

// V5GetHistoricalInterestRateItem :
type V5GetHistoricalInterestRateItem struct {
	Timestamp        int64  `json:"timestamp"`
	Currency         Coin   `json:"currency"`
	HourlyBorrowRate string `json:"hourlyBorrowRate"` // Hourly borrowing rate
	VipLevel         string `json:"vipLevel"`         // For example "No VIP". By default the level of the account
}

// GetHistoricalInterestRate : Get Historical Interest Rate
// It covers the last six months.
func (s *V5SpotMarginTradeService) GetHistoricalInterestRate(param V5GetHistoricalInterestRateParam) (*V5GetHistoricalInterestRateResponse, error) {
	var res V5GetHistoricalInterestRateResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/interest-rate-history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSpotMarginLiabilityParam :
type V5GetSpotMarginLiabilityParam struct {
	Currency Coin `url:"currency"` // Coin name, uppercase only
}

// V5GetSpotMarginLiabilityResponse :
type V5GetSpotMarginLiabilityResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSpotMarginLiabilityResult `json:"result"`
}

// V5GetSpotMarginLiabilityResult :
type V5GetSpotMarginLiabilityResult struct {
	Currency             Coin   `json:"currency"`             // Coin name, uppercase only
	TotalBorrowAmount    string `json:"totalBorrowAmount"`    // Total liability
	FixedBorrowAmount    string `json:"fixedBorrowAmount"`    // Fixed-rate liability
	FlexibleBorrowAmount string `json:"flexibleBorrowAmount"` // Floating-rate liability
	SpotTotalBorrow      string `json:"spotTotalBorrow"`      // Spot liability + open order liability
	DerivativesBorrow    string `json:"derivativesBorrow"`    // Derivatives liability
}

// GetLiability : Get Liability Info
func (s *V5SpotMarginTradeService) GetLiability(param V5GetSpotMarginLiabilityParam) (*V5GetSpotMarginLiabilityResponse, error) {
	var res V5GetSpotMarginLiabilityResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/liability", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetMaxBorrowableParam :
type V5GetMaxBorrowableParam struct {
	Currency Coin `url:"currency"` // Coin name, uppercase only
}

// V5GetMaxBorrowableResponse :
type V5GetMaxBorrowableResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMaxBorrowableResult `json:"result"`
}

// V5GetMaxBorrowableResult :
type V5GetMaxBorrowableResult struct {
	Currency Coin   `json:"currency"` // Coin name, uppercase only
	MaxLoan  string `json:"maxLoan"`  // Max borrowable amount
}

// GetMaxBorrowable : Get Max Borrowable Amount
func (s *V5SpotMarginTradeService) GetMaxBorrowable(param V5GetMaxBorrowableParam) (*V5GetMaxBorrowableResponse, error) {
	var res V5GetMaxBorrowableResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/max-borrowable", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetRepaymentAvailableAmountParam :
type V5GetRepaymentAvailableAmountParam struct {
	Currency Coin `url:"currency"` // Coin name, uppercase only
}

// V5GetRepaymentAvailableAmountResponse :
type V5GetRepaymentAvailableAmountResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetRepaymentAvailableAmountResult `json:"result"`
}

// V5GetRepaymentAvailableAmountResult :
type V5GetRepaymentAvailableAmountResult struct {
	Currency                Coin   `json:"currency"`                // Coin name, uppercase only
	LossLessRepaymentAmount string `json:"lossLessRepaymentAmount"` // The smaller of the available spot balance and the borrowed amount
}

// GetRepaymentAvailableAmount : Get Available Amount to Repay
func (s *V5SpotMarginTradeService) GetRepaymentAvailableAmount(param V5GetRepaymentAvailableAmountParam) (*V5GetRepaymentAvailableAmountResponse, error) {
	var res V5GetRepaymentAvailableAmountResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/repayment-available-amount", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAutoRepayModeParam :
type V5GetAutoRepayModeParam struct {
	Currency *Coin `url:"currency,omitempty"` // Coin name, uppercase only
}

// V5GetAutoRepayModeResponse :
type V5GetAutoRepayModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAutoRepayModeResult `json:"result"`
}

// V5GetAutoRepayModeResult :
type V5GetAutoRepayModeResult struct {
	Data []V5AutoRepayMode `json:"data"`
}

// V5AutoRepayMode :
type V5AutoRepayMode struct {
	Currency      Coin   `json:"currency"`      // Coin name, uppercase only
	AutoRepayMode string `json:"autoRepayMode"` // 1: on, 0: off
}

// GetAutoRepayMode : Get Auto Repay Mode
func (s *V5SpotMarginTradeService) GetAutoRepayMode(param V5GetAutoRepayModeParam) (*V5GetAutoRepayModeResponse, error) {
	var res V5GetAutoRepayModeResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/get-auto-repay-mode", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetAutoRepayModeParam :
type V5SetAutoRepayModeParam struct {
	AutoRepayMode string `json:"autoRepayMode"` // 1: on, 0: off

	Currency *Coin `json:"currency,omitempty"` // Coin name, uppercase only
}

// V5SetAutoRepayModeResponse :
type V5SetAutoRepayModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetAutoRepayModeResult `json:"result"`
}

// V5SetAutoRepayModeResult :
type V5SetAutoRepayModeResult struct {
	Data []V5AutoRepayMode `json:"data"`
}

// SetAutoRepayMode : Set Auto Repay Mode
// Without Currency it sets the global switch for all currencies.
func (s *V5SpotMarginTradeService) SetAutoRepayMode(param V5SetAutoRepayModeParam) (*V5SetAutoRepayModeResponse, error) {
	var res V5SetAutoRepayModeResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/set-auto-repay-mode", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTradeAutoRepayResponse :
type V5GetTradeAutoRepayResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTradeAutoRepayResult `json:"result"`
}

// V5GetTradeAutoRepayResult :
type V5GetTradeAutoRepayResult struct {
	AutoRepay string `json:"autoRepay"` // 1: on, 0: off
}

// GetTradeAutoRepay : Get Trade Auto Repay
func (s *V5SpotMarginTradeService) GetTradeAutoRepay() (*V5GetTradeAutoRepayResponse, error) {
	var res V5GetTradeAutoRepayResponse

	if err := s.client.getV5Privately("/v5/spot-margin-trade/get-trade-auto-repay", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetTradeAutoRepayParam :
type V5SetTradeAutoRepayParam struct {
	AutoRepay string `json:"autoRepay"` // 1: on, 0: off
}

// V5SetTradeAutoRepayResponse :
type V5SetTradeAutoRepayResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetTradeAutoRepayResult `json:"result"`
}

// V5SetTradeAutoRepayResult :
type V5SetTradeAutoRepayResult struct {
	AutoRepay string `json:"autoRepay"` // 1: on, 0: off
}

// SetTradeAutoRepay : Set Trade Auto Repay
// With it a coin credited by a spot trade repays its own flexible-rate liability. It works in the cross and portfolio margin modes only.
func (s *V5SpotMarginTradeService) SetTradeAutoRepay(param V5SetTradeAutoRepayParam) (*V5SetTradeAutoRepayResponse, error) {
	var res V5SetTradeAutoRepayResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/set-trade-auto-repay", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CreateFixedBorrowParam :
type V5CreateFixedBorrowParam struct {
	OrderCurrency Coin   `json:"orderCurrency"` // Currency to borrow
	OrderAmount   string `json:"orderAmount"`
	AnnualRate    string `json:"annualRate"` // For example 0.02 means 2%
	Term          string `json:"term"`       // Fixed term in days: 7, 14, 30, 90, 180

	RepayType    *string `json:"repayType,omitempty"`    // 1: auto repayment (default), 2: transfer to flexible loan
	StrategyType *string `json:"strategyType,omitempty"` // PARTIAL (default): allow partial fill, FULL: full fill only
}

// V5CreateFixedBorrowResponse :
type V5CreateFixedBorrowResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateFixedBorrowResult `json:"result"`
}

// V5CreateFixedBorrowResult :
type V5CreateFixedBorrowResult struct {
	OrderID string `json:"orderId"` // Loan order ID
}

// CreateFixedBorrow : Fixed-Rate Borrow
func (s *V5SpotMarginTradeService) CreateFixedBorrow(param V5CreateFixedBorrowParam) (*V5CreateFixedBorrowResponse, error) {
	var res V5CreateFixedBorrowResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/fixedborrow", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFixedBorrowContractsParam :
type V5GetFixedBorrowContractsParam struct {
	OrderID       *string `url:"orderId,omitempty"`       // Loan order ID
	OrderCurrency *Coin   `url:"orderCurrency,omitempty"` // Loan coin name
	Term          *string `url:"term,omitempty"`          // Fixed term in days: 7, 14, 30, 90, 180
	Limit         *int    `url:"limit,omitempty"`         // Limit for data size per page. [1, 100]. Default: 10
	Cursor        *string `url:"cursor,omitempty"`
}

// V5GetFixedBorrowContractsResponse :
type V5GetFixedBorrowContractsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFixedBorrowContractsResult `json:"result"`
}

// V5GetFixedBorrowContractsResult :
type V5GetFixedBorrowContractsResult struct {
	List           []V5GetFixedBorrowContractsItem `json:"list"`
	NextPageCursor string                          `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetFixedBorrowContractsItem :
type V5GetFixedBorrowContractsItem struct {
	AnnualRate              string `json:"annualRate"`
	BorrowCurrency          Coin   `json:"borrowCurrency"`          // Loan coin
	BorrowTime              string `json:"borrowTime"`              // Loan order timestamp
	InterestPaid            string `json:"interestPaid"`            // Paid interest
	LoanID                  string `json:"loanId"`                  // Loan contract ID
	OrderID                 string `json:"orderId"`                 // Loan order ID
	RepaymentTime           string `json:"repaymentTime"`           // Time to repay
	ResidualPenaltyInterest string `json:"residualPenaltyInterest"` // Unpaid interest
	ResidualPrincipal       string `json:"residualPrincipal"`       // Unpaid principal
	Status                  int    `json:"status"`                  // 1: unrepaid, 2: fully repaid, 3: overdue
	Term                    string `json:"term"`                    // Fixed term in days: 7, 14, 30, 90, 180
	RepayType               string `json:"repayType"`               // 1: auto repayment, 2: transfer to flexible loan, 0: no automatic repayment
	StrategyType            string `json:"strategyType"`            // PARTIAL or FULL
}

// GetFixedBorrowContracts : Get Fixed-Rate Borrow Contract Info
func (s *V5SpotMarginTradeService) GetFixedBorrowContracts(param V5GetFixedBorrowContractsParam) (*V5GetFixedBorrowContractsResponse, error) {
	var res V5GetFixedBorrowContractsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/fixedborrow-contract-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFixedBorrowPenaltyInterestParam :
type V5GetFixedBorrowPenaltyInterestParam struct {
	OrderID       *string `url:"orderId,omitempty"`       // Fixed-rate borrow order ID
	OrderCurrency *Coin   `url:"orderCurrency,omitempty"` // Borrow coin name
	Limit         *int    `url:"limit,omitempty"`         // Limit for data size per page. [1, 100]. Default: 10
	Cursor        *string `url:"cursor,omitempty"`
}

// V5GetFixedBorrowPenaltyInterestResponse :
type V5GetFixedBorrowPenaltyInterestResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFixedBorrowPenaltyInterestResult `json:"result"`
}

// V5GetFixedBorrowPenaltyInterestResult :
type V5GetFixedBorrowPenaltyInterestResult struct {
	List           []V5GetFixedBorrowPenaltyInterestItem `json:"list"`
	NextPageCursor string                                `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetFixedBorrowPenaltyInterestItem :
type V5GetFixedBorrowPenaltyInterestItem struct {
	RefID        string `json:"refId"`        // Penalty interest detail ID
	Currency     Coin   `json:"currency"`     // Borrow coin
	OrderID      string `json:"orderId"`      // Fixed-rate borrow order ID
	LoanAmt      string `json:"loanAmt"`      // Outstanding principal
	Interest     string `json:"interest"`     // Penalty interest deducted for this record
	InterestRate string `json:"interestRate"` // Annual penalty rate
	Timestamp    string `json:"ts"`           // (ms)
}

// GetFixedBorrowPenaltyInterest : Query Fixed-Rate Borrow Penalty Interest
// Without Cursor it returns the records of the last 30 days.
func (s *V5SpotMarginTradeService) GetFixedBorrowPenaltyInterest(param V5GetFixedBorrowPenaltyInterestParam) (*V5GetFixedBorrowPenaltyInterestResponse, error) {
	var res V5GetFixedBorrowPenaltyInterestResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/fixedborrow-interest-accrued", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CancelFixedBorrowParam :
type V5CancelFixedBorrowParam struct {
	OrderID string `json:"orderId"` // Fixed-rate borrow order ID
}

// V5CancelFixedBorrowResponse :
type V5CancelFixedBorrowResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// CancelFixedBorrow : Cancel Fixed-Rate Borrow Order
// The response only confirms the request, check the final state with GetFixedBorrowOrders.
func (s *V5SpotMarginTradeService) CancelFixedBorrow(param V5CancelFixedBorrowParam) (*V5CancelFixedBorrowResponse, error) {
	var res V5CancelFixedBorrowResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/fixedborrow-order-cancel", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFixedBorrowOrdersParam :
type V5GetFixedBorrowOrdersParam struct {
	OrderID       *string `url:"orderId,omitempty"`       // Loan order ID
	OrderCurrency *Coin   `url:"orderCurrency,omitempty"` // Loan coin name
	State         *string `url:"state,omitempty"`         // 1: matching, 2: partially filled and cancelled, 3: fully filled, 4: cancelled, 5: failed
	Term          *string `url:"term,omitempty"`          // Fixed term in days: 7, 14, 30, 90, 180
	Limit         *int    `url:"limit,omitempty"`         // Limit for data size per page. [1, 100]. Default: 10
	Cursor        *string `url:"cursor,omitempty"`
}

// V5GetFixedBorrowOrdersResponse :
type V5GetFixedBorrowOrdersResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFixedBorrowOrdersResult `json:"result"`
}

// V5GetFixedBorrowOrdersResult :
type V5GetFixedBorrowOrdersResult struct {
	List           []V5GetFixedBorrowOrdersItem `json:"list"`
	NextPageCursor string                       `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetFixedBorrowOrdersItem :
type V5GetFixedBorrowOrdersItem struct {
	AnnualRate    string `json:"annualRate"`
	OrderID       string `json:"orderId"`   // Loan order ID
	OrderTime     string `json:"orderTime"` // Order created time
	FilledQty     string `json:"filledQty"` // Filled quantity
	OrderQty      string `json:"orderQty"`  // Order quantity
	OrderCurrency Coin   `json:"orderCurrency"`
	State         int    `json:"state"`        // 1: matching, 2: partially filled and cancelled, 3: fully filled, 4: cancelled, 5: failed
	Term          int    `json:"term"`         // Fixed term in days: 7, 14, 30, 90, 180
	RepayType     string `json:"repayType"`    // 1: auto repayment, 2: transfer to flexible loan
	StrategyType  string `json:"strategyType"` // PARTIAL or FULL
}

// GetFixedBorrowOrders : Get Fixed-Rate Borrow Order Info
func (s *V5SpotMarginTradeService) GetFixedBorrowOrders(param V5GetFixedBorrowOrdersParam) (*V5GetFixedBorrowOrdersResponse, error) {
	var res V5GetFixedBorrowOrdersResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/fixedborrow-order-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFixedBorrowQuotesParam :
type V5GetFixedBorrowQuotesParam struct {
	OrderCurrency Coin `url:"orderCurrency"`

	Term    *string `url:"term,omitempty"`    // Fixed term in days
	OrderBy *string `url:"orderBy,omitempty"` // apy, term, quantity
	Sort    *int    `url:"sort,omitempty"`    // 0 (default): ascending, 1: descending
	Limit   *int    `url:"limit,omitempty"`   // Limit for data size per page. [1, 100]. Default: 10
}

// V5GetFixedBorrowQuotesResponse :
type V5GetFixedBorrowQuotesResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFixedBorrowQuotesResult `json:"result"`
}

// V5GetFixedBorrowQuotesResult :
type V5GetFixedBorrowQuotesResult struct {
	List []V5GetFixedBorrowQuotesItem `json:"list"`
}

// V5GetFixedBorrowQuotesItem :
type V5GetFixedBorrowQuotesItem struct {
	OrderCurrency Coin   `json:"orderCurrency"`
	Term          int    `json:"term"` // Fixed term in days
	AnnualRate    string `json:"annualRate"`
	Qty           string `json:"qty"` // Quantity
}

// GetFixedBorrowQuotes : Get Fixed-Rate Borrow Order Quote
func (s *V5SpotMarginTradeService) GetFixedBorrowQuotes(param V5GetFixedBorrowQuotesParam) (*V5GetFixedBorrowQuotesResponse, error) {
	var res V5GetFixedBorrowQuotesResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/fixedborrow-order-quote", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RenewFixedBorrowParam :
type V5RenewFixedBorrowParam struct {
	LoanID string `json:"loanId"`

	Qty *string `json:"qty,omitempty"` // By default the entire remaining amount
}

// V5RenewFixedBorrowResponse :
type V5RenewFixedBorrowResponse struct {
	CommonV5Response `json:",inline"`
	Result           string `json:"result"`
}

// RenewFixedBorrow : Renew Fixed-Rate Borrow
func (s *V5SpotMarginTradeService) RenewFixedBorrow(param V5RenewFixedBorrowParam) (*V5RenewFixedBorrowResponse, error) {
	var res V5RenewFixedBorrowResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/spot-margin-trade/fixedborrow-renew", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFixedAvailableInventoryParam :
type V5GetFixedAvailableInventoryParam struct {
	Currency   Coin   `url:"currency"`   // Coin name, uppercase only.
	Term       string `url:"term"`       // Fixed term in days: 7, 14, 30, 90, 180
	AnnualRate string `url:"annualRate"` // For example 0.02 means 2%
}

// V5GetFixedAvailableInventoryResponse :
type V5GetFixedAvailableInventoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFixedAvailableInventoryResult `json:"result"`
}

// V5GetFixedAvailableInventoryResult :
type V5GetFixedAvailableInventoryResult struct {
	Currency           Coin   `json:"currency"`
	Term               string `json:"term"`       // Fixed term in days: 7, 14, 30, 90, 180
	AnnualRate         string `json:"annualRate"` // For example 0.02 means 2%
	AvailableInventory string `json:"availableInventory"`
	UpdateTime         string `json:"updateTime"` // Timestamp in seconds
}

// GetFixedAvailableInventory : Get Fixed-Rate Available Inventory
func (s *V5SpotMarginTradeService) GetFixedAvailableInventory(param V5GetFixedAvailableInventoryParam) (*V5GetFixedAvailableInventoryResponse, error) {
	var res V5GetFixedAvailableInventoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/fixed-available-inventory", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFlexibleAvailableInventoryParam :
type V5GetFlexibleAvailableInventoryParam struct {
	Currency Coin `url:"currency"` // Coin name, uppercase only.
}

// V5GetFlexibleAvailableInventoryResponse :
type V5GetFlexibleAvailableInventoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFlexibleAvailableInventoryResult `json:"result"`
}

// V5GetFlexibleAvailableInventoryResult :
type V5GetFlexibleAvailableInventoryResult struct {
	Currency           Coin   `json:"currency"`
	AvailableInventory string `json:"availableInventory"`
	UpdateTime         string `json:"updateTime"` // Timestamp (ms)
}

// GetFlexibleAvailableInventory : Get Flexible Available Inventory
func (s *V5SpotMarginTradeService) GetFlexibleAvailableInventory(param V5GetFlexibleAvailableInventoryParam) (*V5GetFlexibleAvailableInventoryResponse, error) {
	var res V5GetFlexibleAvailableInventoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/spot-margin-trade/flexible-available-inventory", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
