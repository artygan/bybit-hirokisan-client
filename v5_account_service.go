package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/google/go-querystring/query"
)

// V5AccountServiceI :
type V5AccountServiceI interface {
	GetWalletBalance(AccountTypeV5, []Coin) (*V5GetWalletBalanceResponse, error)
	SetCollateralCoin(V5SetCollateralCoinParam) (*V5SetCollateralCoinResponse, error)
	BatchSetCollateralCoin(V5BatchSetCollateralCoinParam) (*V5BatchSetCollateralCoinResponse, error)
	GetCollateralInfo(V5GetCollateralInfoParam) (*V5GetCollateralInfoResponse, error)
	GetAccountInfo() (*V5GetAccountInfoResponse, error)
	GetTransactionLog(V5GetTransactionLogParam) (*V5GetTransactionLogResponse, error)
	GetFeeRate(V5GetFeeRateParam) (*V5GetFeeRateResponse, error)
	SetMarginMode(V5SetMarginModeParam) (*V5SetMarginModeResponse, error)
	SetSpotHedging(V5SetSpotHedgingParam) (*V5SetSpotHedgingResponse, error)
	SetDeltaNeutralMode(V5SetDeltaNeutralModeParam) (*V5SetDeltaNeutralModeResponse, error)
	SetPriceLimitBehaviour(V5SetPriceLimitBehaviourParam) (*V5SetPriceLimitBehaviourResponse, error)
	GetTradeBehaviour() (*V5GetTradeBehaviourResponse, error)
	UpgradeToUnifiedAccountPro() (*V5UpgradeToUnifiedAccountProResponse, error)
	Borrow(V5BorrowParam) (*V5BorrowResponse, error)
	GetBorrowHistory(V5GetBorrowHistoryParam) (*V5GetBorrowHistoryResponse, error)
	Repay(V5RepayParam) (*V5RepayResponse, error)
	QuickRepayment(V5QuickRepaymentParam) (*V5QuickRepaymentResponse, error)
	RepayWithoutConversion(V5RepayWithoutConversionParam) (*V5RepayWithoutConversionResponse, error)
	SetMMP(V5SetMMPParam) (*V5SetMMPResponse, error)
	ResetMMP(V5ResetMMPParam) (*V5ResetMMPResponse, error)
	GetMMPState(V5GetMMPStateParam) (*V5GetMMPStateResponse, error)
	GetDCPInfo() (*V5GetDCPInfoResponse, error)
	GetSMPGroup() (*V5GetSMPGroupResponse, error)
	GetOptionAssetInfo() (*V5GetOptionAssetInfoResponse, error)
	GetPayInfo(V5GetPayInfoParam) (*V5GetPayInfoResponse, error)
	GetTradeInfoForAnalysis(V5GetTradeInfoForAnalysisParam) (*V5GetTradeInfoForAnalysisResponse, error)
	GetTransferableAmount(V5GetTransferableAmountParam) (*V5GetTransferableAmountResponse, error)
	GetInstrumentsInfo(V5GetAccountInstrumentsInfoParam) (*V5GetAccountInstrumentsInfoResponse, error)
	RequestDemoFunds(V5RequestDemoFundsParam) (*V5RequestDemoFundsResponse, error)
}

// V5AccountService :
type V5AccountService struct {
	client *Client
}

// V5GetWalletBalanceResponse :
type V5GetWalletBalanceResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5WalletBalanceResult `json:"result"`
}

// V5WalletBalanceResult :
type V5WalletBalanceResult struct {
	List []V5WalletBalanceList `json:"list"`
}

// V5WalletBalanceCoin :
type V5WalletBalanceCoin struct {
	Coin                Coin   `json:"coin"`
	Equity              string `json:"equity"`
	UsdValue            string `json:"usdValue"`
	WalletBalance       string `json:"walletBalance"`
	Free                string `json:"free"`
	Locked              string `json:"locked"`
	SpotHedgingQuantity string `json:"spotHedgingQty"`
	BorrowAmount        string `json:"borrowAmount"`
	AvailableToWithdraw string `json:"availableToWithdraw"`
	AccruedInterest     string `json:"accruedInterest"`
	TotalOrderIM        string `json:"totalOrderIM"`
	TotalPositionIM     string `json:"totalPositionIM"`
	TotalPositionMM     string `json:"totalPositionMM"`
	UnrealisedPnl       string `json:"unrealisedPnl"`
	CumRealisedPnl      string `json:"cumRealisedPnl"`
	Bonus               string `json:"bonus"`
	MarginCollateral    bool   `json:"marginCollateral"`
	CollateralSwitch    bool   `json:"collateralSwitch"`
	AvailableToBorrow   string `json:"availableToBorrow"`
	ColRes              string `json:"colRes"` // Platform level collateral restriction status
	SpotBorrow          string `json:"spotBorrow"`
}

// V5WalletBalanceList :
type V5WalletBalanceList struct {
	AccountType string `json:"accountType"`
	// Deprecated:
	AccountLTV                 string                `json:"accountLTV"`
	AccountIMRate              string                `json:"accountIMRate"`
	AccountMMRate              string                `json:"accountMMRate"`
	TotalEquity                string                `json:"totalEquity"`
	TotalWalletBalance         string                `json:"totalWalletBalance"`
	TotalMarginBalance         string                `json:"totalMarginBalance"`
	TotalAvailableBalance      string                `json:"totalAvailableBalance"`
	TotalPerpUPL               string                `json:"totalPerpUPL"`
	TotalInitialMargin         string                `json:"totalInitialMargin"`
	TotalMaintenanceMargin     string                `json:"totalMaintenanceMargin"`
	AccountIMRateByMp          string                `json:"accountIMRateByMp"`
	AccountMMRateByMp          string                `json:"accountMMRateByMp"`
	TotalInitialMarginByMp     string                `json:"totalInitialMarginByMp"`
	TotalMaintenanceMarginByMp string                `json:"totalMaintenanceMarginByMp"`
	Coin                       []V5WalletBalanceCoin `json:"coin"`
}

// GetWalletBalance :
//
// at: UNIFIED, CONTRACT, SPOT
//
// coin:
// If not passed, it returns non-zero asset info
// You can pass multiple coins to query, separated by comma. "USDT,USDC".
func (s *V5AccountService) GetWalletBalance(at AccountTypeV5, coins []Coin) (*V5GetWalletBalanceResponse, error) {
	switch at {
	case AccountTypeV5UNIFIED, AccountTypeV5CONTRACT, AccountTypeV5SPOT:
	default:
		return nil, fmt.Errorf("wrong account type")
	}
	var (
		res   V5GetWalletBalanceResponse
		query = make(url.Values)
	)

	query.Add("accountType", string(at))
	if len(coins) > 0 {
		var coinsStr []string
		for _, c := range coins {
			coinsStr = append(coinsStr, string(c))
		}
		query.Add("coin", strings.Join(coinsStr, ","))
	}

	if err := s.client.getV5Privately("/v5/account/wallet-balance", query, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetCollateralCoinParam :
type V5SetCollateralCoinParam struct {
	// Coin:
	// You cannot pass multiple coins to query
	// USDT,USDC cannot be switched off
	Coin Coin `json:"coin"`

	// CollateralSwitch: CollateralSwitchV5On or CollateralSwitchV5Off
	CollateralSwitch CollateralSwitchV5 `json:"collateralSwitch"`
}

// V5SetCollateralCoinResponse :
type V5SetCollateralCoinResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"`
}

// SetCollateralCoin :
func (s *V5AccountService) SetCollateralCoin(param V5SetCollateralCoinParam) (*V5SetCollateralCoinResponse, error) {
	var res V5SetCollateralCoinResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.postV5JSON("/v5/account/set-collateral-switch", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

type V5BatchSetCollateralCoinParam struct {
	Request []V5BatchSetCollateralCoinListItem `json:"request"`
}

type V5BatchSetCollateralCoinListItem struct {
	Coin             Coin               `json:"coin"`
	CollateralSwitch CollateralSwitchV5 `json:"collateralSwitch"`
}

type V5BatchSetCollateralCoinResponse struct {
	CommonV5Response `json:",inline"`
	Result           struct {
		List []V5BatchSetCollateralCoinListItem `json:"list"`
	} `json:"result"`
}

// BatchSetCollateralCoin :
func (s *V5AccountService) BatchSetCollateralCoin(param V5BatchSetCollateralCoinParam) (*V5BatchSetCollateralCoinResponse, error) {
	var res V5BatchSetCollateralCoinResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, err
	}

	if err = s.client.postV5JSON("/v5/account/set-collateral-switch-batch", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetCollateralInfoParam :
type V5GetCollateralInfoParam struct {
	Currency *string `url:"currency,omitempty"`
}

// V5GetCollateralInfoResponse :
type V5GetCollateralInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetCollateralInfoResult `json:"result"`
}

// V5GetCollateralInfoResult :
type V5GetCollateralInfoResult struct {
	List []V5GetCollateralInfoList `json:"list"`
}

// V5GetCollateralInfoList :
type V5GetCollateralInfoList struct {
	Currency            string `json:"currency"`
	HourlyBorrowRate    string `json:"hourlyBorrowRate"`
	MaxBorrowingAmount  string `json:"maxBorrowingAmount"`
	FreeBorrowingLimit  string `json:"freeBorrowingLimit"`
	FreeBorrowAmount    string `json:"freeBorrowAmount"`
	BorrowAmount        string `json:"borrowAmount"`
	OtherBorrowAmount   string `json:"otherBorrowAmount"`
	FreeBorrowingAmount string `json:"freeBorrowingAmount"`
	AvailableToBorrow   string `json:"availableToBorrow"`
	Borrowable          bool   `json:"borrowable"`
	BorrowUsageRate     string `json:"borrowUsageRate"`
	MarginCollateral    bool   `json:"marginCollateral"`
	CollateralSwitch    bool   `json:"collateralSwitch"`
	CollateralRatio     string `json:"collateralRatio"`
}

// GetCollateralInfo :
func (s *V5AccountService) GetCollateralInfo(param V5GetCollateralInfoParam) (*V5GetCollateralInfoResponse, error) {
	var res V5GetCollateralInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err = s.client.getV5Privately("/v5/account/collateral-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAccountInfoResponse :
type V5GetAccountInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5AccountInfoResult `json:"result"`
}

// V5AccountInfoResult :
type V5AccountInfoResult struct {
	MarginMode          MarginMode          `json:"marginMode"`
	UpdatedTime         string              `json:"updatedTime"`
	UnifiedMarginStatus UnifiedMarginStatus `json:"unifiedMarginStatus"`
	IsMasterTrader      bool                `json:"isMasterTrader"`
	SpotHedgingStatus   string              `json:"spotHedgingStatus"` // ON, OFF
	DcpStatus           string              `json:"dcpStatus"`         // Always OFF, use the DCP info endpoint
	TimeWindow          int                 `json:"timeWindow"`        // Always 0, use the DCP info endpoint
	SmpGroup            int                 `json:"smpGroup"`          // Always 0, use the SMP group endpoint
}

// GetAccountInfo :
func (s *V5AccountService) GetAccountInfo() (*V5GetAccountInfoResponse, error) {
	var (
		res   V5GetAccountInfoResponse
		query = make(url.Values)
	)

	if err := s.client.getV5Privately("/v5/account/info", query, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTransactionLogParam :
type V5GetTransactionLogParam struct {
	AccountType  *AccountTypeV5        `url:"accountType,omitempty"`
	Category     *CategoryV5           `url:"category,omitempty"`
	Currency     *string               `url:"currency,omitempty"`
	BaseCoin     *Coin                 `url:"baseCoin,omitempty"`
	Type         *TransactionLogTypeV5 `url:"type,omitempty"`
	TransSubType *string               `url:"transSubType,omitempty"` // movePosition
	StartTime    *int64                `url:"startTime,omitempty"`    // The start timestamp (ms)
	EndTime      *int64                `url:"endTime,omitempty"`      // The start timestamp (ms)
	Limit        *int                  `url:"limit,omitempty"`        // Limit for data size per page. [1, 50]. Default: 20
	Cursor       *string               `url:"cursor,omitempty"`
}

// V5GetTransactionLogResponse :
type V5GetTransactionLogResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTransactionLogResult `json:"result"`
}

// V5GetTransactionLogResult :
type V5GetTransactionLogResult struct {
	NextPageCursor string                  `json:"nextPageCursor"`
	List           V5GetTransactionLogList `json:"list"`
}

// V5GetTransactionLogList :
type V5GetTransactionLogList []V5GetTransactionLogItem

// V5GetTransactionLogItem :
type V5GetTransactionLogItem struct {
	Symbol          SymbolV5             `json:"symbol"`
	Category        CategoryV5           `json:"category"`
	Side            Side                 `json:"side"`
	TransactionTime string               `json:"transactionTime"`
	Type            TransactionLogTypeV5 `json:"type"`
	Qty             string               `json:"qty"`
	Size            string               `json:"size"`
	Currency        string               `json:"currency"`
	TradePrice      string               `json:"tradePrice"`
	Funding         string               `json:"funding"`
	Fee             string               `json:"fee"`
	CashFlow        string               `json:"cashFlow"`
	Change          string               `json:"change"`
	CashBalance     string               `json:"cashBalance"`
	FeeRate         string               `json:"feeRate"`
	BonusChange     string               `json:"bonusChange"`
	TradeID         string               `json:"tradeId"`
	OrderID         string               `json:"orderId"`
	OrderLinkID     string               `json:"orderLinkId"`
	ID              string               `json:"id"`
	TransSubType    string               `json:"transSubType"`
	ExtraFees       string               `json:"extraFees"`
	DisplayType     string               `json:"displayType"`
}

// GetTransactionLog :
func (s *V5AccountService) GetTransactionLog(param V5GetTransactionLogParam) (*V5GetTransactionLogResponse, error) {
	var res V5GetTransactionLogResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/transaction-log", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFeeRateParam :
type V5GetFeeRateParam struct {
	Category CategoryV5 `url:"category"`

	Symbol   *SymbolV5 `url:"symbol,omitempty"`
	BaseCoin *Coin     `url:"baseCoin,omitempty"`
}

// V5GetFeeRateResponse :
type V5GetFeeRateResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFeeRateResult `json:"result"`
}

// V5GetFeeRateResult :
type V5GetFeeRateResult struct {
	Category CategoryV5       `json:"category,omitempty"`
	List     V5GetFeeRateList `json:"list"`
}

// V5GetFeeRateList :
type V5GetFeeRateList []V5GetFeeRateItem

// V5GetFeeRateItem :
type V5GetFeeRateItem struct {
	Symbol          SymbolV5 `json:"symbol"`
	BaseCoin        Coin     `json:"baseCoin"`
	TakerFeeRate    string   `json:"takerFeeRate"`
	MakerFeeRate    string   `json:"makerFeeRate"`
	RpiMakerFeeRate string   `json:"rpiMakerFeeRate"`
}

// GetFeeRate :
func (s *V5AccountService) GetFeeRate(param V5GetFeeRateParam) (*V5GetFeeRateResponse, error) {
	var res V5GetFeeRateResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/fee-rate", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetMarginModeParam :
type V5SetMarginModeParam struct {
	MarginMode MarginMode `json:"setMarginMode"`
}

// V5SetMarginModeResponse :
type V5SetMarginModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetMarginModeResult `json:"result"`
}

// V5SetMarginModeResult :
type V5SetMarginModeResult struct {
	Reasons []V5SetMarginModeReason `json:"reasons"` // Empty on success
}

// V5SetMarginModeReason :
type V5SetMarginModeReason struct {
	ReasonCode string `json:"reasonCode"` // Fail reason code
	ReasonMsg  string `json:"reasonMsg"`  // Fail reason msg
}

// SetMarginMode : Set Margin Mode
// It applies to the whole account. When Bybit refuses, the reasons are in the Result field of *ErrorResponse.
func (s *V5AccountService) SetMarginMode(param V5SetMarginModeParam) (*V5SetMarginModeResponse, error) {
	var res V5SetMarginModeResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/set-margin-mode", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetSpotHedgingParam :
type V5SetSpotHedgingParam struct {
	HedgingMode string `json:"setHedgingMode"` // ON or OFF
}

// V5SetSpotHedgingResponse :
type V5SetSpotHedgingResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetSpotHedging : Set Spot Hedging
// For portfolio margin only.
func (s *V5AccountService) SetSpotHedging(param V5SetSpotHedgingParam) (*V5SetSpotHedgingResponse, error) {
	var res V5SetSpotHedgingResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/set-hedging-mode", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetDeltaNeutralModeParam :
type V5SetDeltaNeutralModeParam struct {
	DeltaEnable string `json:"deltaEnable"` // 1: enable, 0: disable
}

// V5SetDeltaNeutralModeResponse :
type V5SetDeltaNeutralModeResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetDeltaNeutralMode : Set Delta Neutral Mode
// Positions that meet the delta neutral criteria are ranked lower in the ADL queue. See DeltaEnable of GetTradeBehaviour for the current state.
func (s *V5AccountService) SetDeltaNeutralMode(param V5SetDeltaNeutralModeParam) (*V5SetDeltaNeutralModeResponse, error) {
	var res V5SetDeltaNeutralModeResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/set-delta-mode", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetPriceLimitBehaviourParam :
type V5SetPriceLimitBehaviourParam struct {
	Category     CategoryV5 `json:"category"`     // linear, inverse, spot. Linear and inverse share the setting
	ModifyEnable bool       `json:"modifyEnable"` // true: Bybit adjusts the order price to the limit, false: Bybit rejects the order
}

// V5SetPriceLimitBehaviourResponse :
type V5SetPriceLimitBehaviourResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetPriceLimitBehaviour : Set Price Limit Behaviour
// It sets what happens to a limit order whose price is outside the price limit.
func (s *V5AccountService) SetPriceLimitBehaviour(param V5SetPriceLimitBehaviourParam) (*V5SetPriceLimitBehaviourResponse, error) {
	var res V5SetPriceLimitBehaviourResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/set-limit-px-action", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTradeBehaviourResponse :
type V5GetTradeBehaviourResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTradeBehaviourResult `json:"result"`
}

// V5GetTradeBehaviourResult :
type V5GetTradeBehaviourResult struct {
	LpaSpot     bool `json:"lpaSpot"`     // true: the price outside the limit is adjusted, false: the order is rejected
	LpaPerp     bool `json:"lpaPerp"`     // true: the order outside the limit is rejected, false: the price is adjusted
	DeltaEnable bool `json:"deltaEnable"` // Whether the delta neutral mode is enabled
	Smsef       bool `json:"smsef"`       // Whether the spot fee deduction in MNT is enabled
	Fmsef       bool `json:"fmsef"`       // Whether the futures fee deduction in MNT is enabled
	SmpType     int  `json:"smpType"`     // 0: no self match prevention, 1: cancel taker, 2: cancel maker, 3: cancel both
}

// GetTradeBehaviour : Get Trade Behaviour Config
func (s *V5AccountService) GetTradeBehaviour() (*V5GetTradeBehaviourResponse, error) {
	var res V5GetTradeBehaviourResponse

	if err := s.client.getV5Privately("/v5/account/user-setting-config", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5UpgradeToUnifiedAccountProResponse :
type V5UpgradeToUnifiedAccountProResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5UpgradeToUnifiedAccountProResult `json:"result"`
}

// V5UpgradeToUnifiedAccountProResult :
type V5UpgradeToUnifiedAccountProResult struct {
	UnifiedUpdateStatus string                                       `json:"unifiedUpdateStatus"` // FAIL, PROCESS, SUCCESS
	UnifiedUpdateMsg    V5UpgradeToUnifiedAccountProUnifiedUpdateMsg `json:"unifiedUpdateMsg"`    // Filled for FAIL only
}

// V5UpgradeToUnifiedAccountProUnifiedUpdateMsg :
type V5UpgradeToUnifiedAccountProUnifiedUpdateMsg struct {
	Msg []string `json:"msg"`
}

// UpgradeToUnifiedAccountPro : Upgrade to Unified Account Pro
// Check UnifiedMarginStatus of GetAccountInfo first: 5 can be upgraded, 6 means that the upgrade is finished.
func (s *V5AccountService) UpgradeToUnifiedAccountPro() (*V5UpgradeToUnifiedAccountProResponse, error) {
	var res V5UpgradeToUnifiedAccountProResponse

	if err := s.client.postV5JSON("/v5/account/upgrade-to-uta", []byte("{}"), &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5BorrowParam :
type V5BorrowParam struct {
	Coin   Coin   `json:"coin"`   // Coin name, uppercase only
	Amount string `json:"amount"` // Borrow amount
}

// V5BorrowResponse :
type V5BorrowResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5BorrowResult `json:"result"`
}

// V5BorrowResult :
type V5BorrowResult struct {
	Coin   Coin   `json:"coin"`   // Coin name, uppercase only
	Amount string `json:"amount"` // Borrow amount
}

// Borrow : Manual Borrow
// It borrows at the variable rate only.
func (s *V5AccountService) Borrow(param V5BorrowParam) (*V5BorrowResponse, error) {
	var res V5BorrowResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/borrow", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetBorrowHistoryParam :
type V5GetBorrowHistoryParam struct {
	Currency  *Coin   `url:"currency,omitempty"`  // USDC,USDT,BTC,ETH etc, uppercase only
	StartTime *int64  `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime   *int64  `url:"endTime,omitempty"`   // The end time. timestamp (ms)
	Limit     *int    `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor    *string `url:"cursor,omitempty"`
}

// V5GetBorrowHistoryResponse :
type V5GetBorrowHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetBorrowHistoryResult `json:"result"`
}

// V5GetBorrowHistoryResult :
type V5GetBorrowHistoryResult struct {
	List           []V5GetBorrowHistoryItem `json:"list"`
	NextPageCursor string                   `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetBorrowHistoryItem :
type V5GetBorrowHistoryItem struct {
	Currency                  Coin   `json:"currency"`    // USDC,USDT,BTC,ETH
	CreatedTime               int64  `json:"createdTime"` // Created timestamp (ms)
	BorrowCost                string `json:"borrowCost"`  // Interest
	HourlyBorrowRate          string `json:"hourlyBorrowRate"`
	InterestBearingBorrowSize string `json:"InterestBearingBorrowSize"`
	CostExemption             string `json:"costExemption"`
	BorrowAmount              string `json:"borrowAmount"` // Total borrow amount
	UnrealisedLoss            string `json:"unrealisedLoss"`
	FreeBorrowedAmount        string `json:"freeBorrowedAmount"` // The borrowed amount for interest free
}

// GetBorrowHistory : Get Borrow History
func (s *V5AccountService) GetBorrowHistory(param V5GetBorrowHistoryParam) (*V5GetBorrowHistoryResponse, error) {
	var res V5GetBorrowHistoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/borrow-history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RepayParam :
type V5RepayParam struct {
	Coin          *Coin            `json:"coin,omitempty"`          // Coin name, uppercase only
	Amount        *string          `json:"amount,omitempty"`        // Requires Coin
	RepaymentType *RepaymentTypeV5 `json:"repaymentType,omitempty"` // Default: FLEXIBLE
}

func (p V5RepayParam) validate() error {
	if p.Coin == nil {
		if p.Amount != nil {
			return errors.New("amount needs coin")
		}
		if p.RepaymentType == nil || *p.RepaymentType != RepaymentTypeV5All {
			return errors.New("repaymentType must be ALL when coin is not given")
		}
	}
	return nil
}

// V5RepayResponse :
type V5RepayResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5RepayResult `json:"result"`
}

// V5RepayResult :
type V5RepayResult struct {
	ResultStatus string `json:"resultStatus"` // P: processing, SU: success, FA: failed
}

// Repay : Manual Repay
// It uses the available balance of the coin first, then converts other assets. Without Coin it repays all the liabilities.
func (s *V5AccountService) Repay(param V5RepayParam) (*V5RepayResponse, error) {
	var res V5RepayResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/repay", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5QuickRepaymentParam :
type V5QuickRepaymentParam struct {
	Coin *Coin `json:"coin,omitempty"`
}

// V5QuickRepaymentResponse :
type V5QuickRepaymentResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5QuickRepaymentResult `json:"result"`
}

// V5QuickRepaymentResult :
type V5QuickRepaymentResult struct {
	List []V5QuickRepaymentItem `json:"list"`
}

// V5QuickRepaymentItem :
type V5QuickRepaymentItem struct {
	Coin         Coin   `json:"coin"`
	RepaymentQty string `json:"repaymentQty"`
}

// QuickRepayment : Repay Liability
// It does not repay manual borrow liabilities, use Repay or RepayWithoutConversion for them.
func (s *V5AccountService) QuickRepayment(param V5QuickRepaymentParam) (*V5QuickRepaymentResponse, error) {
	var res V5QuickRepaymentResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/quick-repayment", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RepayWithoutConversionParam :
type V5RepayWithoutConversionParam struct {
	Coin Coin `json:"coin"` // Coin name, uppercase only

	Amount        *string          `json:"amount,omitempty"`
	RepaymentType *RepaymentTypeV5 `json:"repaymentType,omitempty"` // Default: FLEXIBLE
}

// V5RepayWithoutConversionResponse :
type V5RepayWithoutConversionResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5RepayWithoutConversionResult `json:"result"`
}

// V5RepayWithoutConversionResult :
type V5RepayWithoutConversionResult struct {
	ResultStatus string `json:"resultStatus"` // P: processing, SU: success, FA: failed
}

// RepayWithoutConversion : Manual Repay Without Asset Conversion
func (s *V5AccountService) RepayWithoutConversion(param V5RepayWithoutConversionParam) (*V5RepayWithoutConversionResponse, error) {
	var res V5RepayWithoutConversionResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/no-convert-repay", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetMMPParam :
type V5SetMMPParam struct {
	BaseCoin     Coin   `json:"baseCoin"`     // Base coin, uppercase only
	Window       string `json:"window"`       // Time window (ms)
	FrozenPeriod string `json:"frozenPeriod"` // Frozen period (ms). 0 means that trading stays frozen until ResetMMP
	QtyLimit     string `json:"qtyLimit"`     // Trade qty limit (positive and up to 2 decimal places)
	DeltaLimit   string `json:"deltaLimit"`   // Delta limit (positive and up to 2 decimal places)

	VegaLimit *string `json:"vegaLimit,omitempty"` // Vega limit (positive and up to 2 decimal places)
}

// V5SetMMPResponse :
type V5SetMMPResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// SetMMP : Set MMP
func (s *V5AccountService) SetMMP(param V5SetMMPParam) (*V5SetMMPResponse, error) {
	var res V5SetMMPResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/mmp-modify", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5ResetMMPParam :
type V5ResetMMPParam struct {
	BaseCoin Coin `json:"baseCoin"` // Base coin, uppercase only
}

// V5ResetMMPResponse :
type V5ResetMMPResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// ResetMMP : Reset MMP
// It unfreezes the account and sets the qty, delta and vega limits to 0.
func (s *V5AccountService) ResetMMP(param V5ResetMMPParam) (*V5ResetMMPResponse, error) {
	var res V5ResetMMPResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/mmp-reset", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetMMPStateParam :
type V5GetMMPStateParam struct {
	BaseCoin Coin `url:"baseCoin"` // Base coin, uppercase only
}

// V5GetMMPStateResponse :
type V5GetMMPStateResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMMPStateResult `json:"result"`
}

// V5GetMMPStateResult :
type V5GetMMPStateResult struct {
	List []V5GetMMPStateItem `json:"result"`
}

// V5GetMMPStateItem :
type V5GetMMPStateItem struct {
	BaseCoin       Coin   `json:"baseCoin"`
	MmpEnabled     bool   `json:"mmpEnabled"`   // Whether the account is enabled mmp
	Window         string `json:"window"`       // Time window (ms)
	FrozenPeriod   string `json:"frozenPeriod"` // Frozen period (ms)
	QtyLimit       string `json:"qtyLimit"`     // Trade qty limit
	DeltaLimit     string `json:"deltaLimit"`
	VegaLimit      string `json:"vegaLimit"`
	MmpFrozenUntil string `json:"mmpFrozenUntil"` // Unfreeze timestamp (ms). Valid when MmpFrozen is true
	MmpFrozen      bool   `json:"mmpFrozen"`
}

// GetMMPState : Get MMP State
func (s *V5AccountService) GetMMPState(param V5GetMMPStateParam) (*V5GetMMPStateResponse, error) {
	var res V5GetMMPStateResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/mmp-state", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetDCPInfoResponse :
type V5GetDCPInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetDCPInfoResult `json:"result"`
}

// V5GetDCPInfoResult :
type V5GetDCPInfoResult struct {
	DcpInfos []V5GetDCPInfoDcpInfo `json:"dcpInfos"` // DCP config for each product
}

// V5GetDCPInfoDcpInfo :
type V5GetDCPInfoDcpInfo struct {
	Product    DcpProductV5 `json:"product"`    // SPOT, DERIVATIVES, OPTIONS
	DcpStatus  string       `json:"dcpStatus"`  // Disconnected-CancelAll-Prevention status: ON
	TimeWindow string       `json:"timeWindow"` // In seconds
}

// GetDCPInfo : Get DCP Info
// The list is empty unless the DCP configuration was requested from the account manager.
func (s *V5AccountService) GetDCPInfo() (*V5GetDCPInfoResponse, error) {
	var res V5GetDCPInfoResponse

	if err := s.client.getV5Privately("/v5/account/query-dcp-info", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSMPGroupResponse :
type V5GetSMPGroupResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSMPGroupResult `json:"result"`
}

// V5GetSMPGroupResult :
type V5GetSMPGroupResult struct {
	SmpGroup int `json:"smpGroup"` // 0 if the account has no group
}

// GetSMPGroup : Get SMP Group ID
func (s *V5AccountService) GetSMPGroup() (*V5GetSMPGroupResponse, error) {
	var res V5GetSMPGroupResponse

	if err := s.client.getV5Privately("/v5/account/smp-group", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetOptionAssetInfoResponse :
type V5GetOptionAssetInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetOptionAssetInfoResult `json:"result"`
}

// V5GetOptionAssetInfoResult :
type V5GetOptionAssetInfoResult struct {
	List []V5GetOptionAssetInfoItem `json:"result"` // Asset P&L info list
}

// V5GetOptionAssetInfoItem :
type V5GetOptionAssetInfoItem struct {
	Coin       Coin   `json:"coin"`
	TotalDelta string `json:"totalDelta"` // Delta of option positions only
	TotalRPL   string `json:"totalRPL"`   // Total realised P&L
	TotalUPL   string `json:"totalUPL"`   // Total unrealised P&L
	AssetIM    string `json:"assetIM"`    // Asset initial margin
	AssetMM    string `json:"assetMM"`    // Asset maintenance margin
	SendTime   int64  `json:"sendTime"`   // Snapshot timestamp (ms)
}

// GetOptionAssetInfo : Get Option Asset Info
func (s *V5AccountService) GetOptionAssetInfo() (*V5GetOptionAssetInfoResponse, error) {
	var res V5GetOptionAssetInfoResponse

	if err := s.client.getV5Privately("/v5/account/option-asset-info", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPayInfoParam :
type V5GetPayInfoParam struct {
	Coin *Coin `url:"coin,omitempty"`
}

// V5GetPayInfoResponse :
type V5GetPayInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPayInfoResult `json:"result"`
}

// V5GetPayInfoResult :
type V5GetPayInfoResult struct {
	CollateralInfo V5GetPayInfoCollateralInfo `json:"collateralInfo"`
	BorrowInfo     V5GetPayInfoBorrowInfo     `json:"borrowInfo"` // The aggregated total across all coins when Coin is not given
}

// V5GetPayInfoCollateralInfo :
type V5GetPayInfoCollateralInfo struct {
	CollateralList []V5GetPayInfoCollateral `json:"collateralList"`
}

// V5GetPayInfoCollateral :
type V5GetPayInfoCollateral struct {
	Coin            Coin   `json:"coin"`
	AvailableSize   string `json:"availableSize"`
	AvailableValue  string `json:"availableValue"` // Available value (in USD)
	CoinScale       int    `json:"coinScale"`      // Coin precision
	BorrowSize      string `json:"borrowSize"`
	SpotHedgeAmount string `json:"spotHedgeAmount"`
	AssetFrozen     string `json:"assetFrozen"` // Frozen asset
}

// V5GetPayInfoBorrowInfo :
type V5GetPayInfoBorrowInfo struct {
	Coin             Coin   `json:"coin"`
	BorrowSize       string `json:"borrowSize"`
	BorrowValue      string `json:"borrowValue"` // Borrow value (in USD)
	AssetFrozen      string `json:"assetFrozen"` // Frozen asset
	AvailableBalance string `json:"availableBalance"`
}

// GetPayInfo : Get Pay Info
func (s *V5AccountService) GetPayInfo(param V5GetPayInfoParam) (*V5GetPayInfoResponse, error) {
	var res V5GetPayInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/pay-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTradeInfoForAnalysisParam :
type V5GetTradeInfoForAnalysisParam struct {
	Symbol SymbolV5 `url:"symbol"`

	StartTime *int64 `url:"startTime,omitempty"` // Query start time (ms)
	EndTime   *int64 `url:"endTime,omitempty"`   // Query end time (ms)
}

// V5GetTradeInfoForAnalysisResponse :
type V5GetTradeInfoForAnalysisResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTradeInfoForAnalysisResult `json:"result"`
}

// V5GetTradeInfoForAnalysisResult :
type V5GetTradeInfoForAnalysisResult struct {
	SymbolRnl        string                                  `json:"symbolRnl"`        // Symbol realised P&L
	NetExecQty       string                                  `json:"netExecQty"`       // Net execution quantity
	SumExecValue     string                                  `json:"sumExecValue"`     // Total execution value
	SumExecQty       string                                  `json:"sumExecQty"`       // Total execution quantity
	AvgBuyExecPrice  string                                  `json:"avgBuyExecPrice"`  // Average buy execution price
	SumBuyExecValue  string                                  `json:"sumBuyExecValue"`  // Total buy execution value
	SumBuyExecQty    string                                  `json:"sumBuyExecQty"`    // Total buy execution quantity
	SumBuyExecFee    string                                  `json:"sumBuyExecFee"`    // Total buy execution fee
	SumBuyOrderQty   string                                  `json:"sumBuyOrderQty"`   // Total buy order quantity
	AvgSellExecPrice string                                  `json:"avgSellExecPrice"` // Average sell execution price
	SumSellExecValue string                                  `json:"sumSellExecValue"` // Total sell execution value
	SumSellExecQty   string                                  `json:"sumSellExecQty"`   // Total sell execution quantity
	SumSellExecFee   string                                  `json:"sumSellExecFee"`   // Total sell execution fee
	SumSellOrderQty  string                                  `json:"sumSellOrderQty"`  // Total sell order quantity
	MaxMarginVersion int                                     `json:"maxMarginVersion"` // Max margin version number
	BaseCoin         Coin                                    `json:"baseCoin"`
	SettleCoin       Coin                                    `json:"settleCoin"`
	SumPriceList     []V5GetTradeInfoForAnalysisSumPriceList `json:"sumPriceList"` // Daily aggregated price list
}

// V5GetTradeInfoForAnalysisSumPriceList :
type V5GetTradeInfoForAnalysisSumPriceList struct {
	Day              string `json:"day"`              // Date
	SumBuyExecValue  string `json:"sumBuyExecValue"`  // Daily total buy execution value
	SumSellExecValue string `json:"sumSellExecValue"` // Daily total sell execution value
	SumExecValue     string `json:"sumExecValue"`     // Daily total execution value
}

// GetTradeInfoForAnalysis : Get Trade Info For Analysis
// It covers spot trades only.
func (s *V5AccountService) GetTradeInfoForAnalysis(param V5GetTradeInfoForAnalysisParam) (*V5GetTradeInfoForAnalysisResponse, error) {
	var res V5GetTradeInfoForAnalysisResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/trade-info-for-analysis", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTransferableAmountParam :
type V5GetTransferableAmountParam struct {
	Coins []Coin `url:"coinName,comma"` // Up to 20 coins
}

// V5GetTransferableAmountResponse :
type V5GetTransferableAmountResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTransferableAmountResult `json:"result"`
}

// V5GetTransferableAmountResult :
type V5GetTransferableAmountResult struct {
	AvailableWithdrawal    string          `json:"availableWithdrawal"`    // Amount of the first requested coin
	AvailableWithdrawalMap map[Coin]string `json:"availableWithdrawalMap"` // Amount of each requested coin
}

// GetTransferableAmount : Get Transferable Amount (Unified)
func (s *V5AccountService) GetTransferableAmount(param V5GetTransferableAmountParam) (*V5GetTransferableAmountResponse, error) {
	var res V5GetTransferableAmountResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/withdrawal", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAccountInstrumentsInfoParam :
type V5GetAccountInstrumentsInfoParam struct {
	Category CategoryV5 `url:"category"` // spot, linear, inverse

	Symbol *SymbolV5 `url:"symbol,omitempty"`
	Limit  *int      `url:"limit,omitempty"`  // Limit for data size per page. [1, 200]. Default: 200. Not for spot
	Cursor *string   `url:"cursor,omitempty"` // Not for spot
}

// V5GetAccountInstrumentsInfoResponse :
type V5GetAccountInstrumentsInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAccountInstrumentsInfoResult `json:"result"`
}

// V5GetAccountInstrumentsInfoResult :
// Responses are filled according to category.
type V5GetAccountInstrumentsInfoResult struct {
	LinearInverse *V5GetAccountInstrumentsInfoLinearInverseResult
	Spot          *V5GetAccountInstrumentsInfoSpotResult
}

// UnmarshalJSON :
func (r *V5GetAccountInstrumentsInfoResult) UnmarshalJSON(data []byte) error {
	var categoryJudge struct {
		Category CategoryV5 `json:"category"`
	}
	if err := json.Unmarshal(data, &categoryJudge); err != nil {
		return err
	}
	switch categoryJudge.Category {
	case CategoryV5Linear, CategoryV5Inverse:
		return json.Unmarshal(data, &r.LinearInverse)
	case CategoryV5Spot:
		return json.Unmarshal(data, &r.Spot)
	default:
		return fmt.Errorf("unexpected category %s given", categoryJudge.Category)
	}
}

// V5GetAccountInstrumentsInfoLinearInverseResult :
type V5GetAccountInstrumentsInfoLinearInverseResult struct {
	Category       CategoryV5                                     `json:"category"`
	NextPageCursor string                                         `json:"nextPageCursor"`
	List           []V5GetAccountInstrumentsInfoLinearInverseItem `json:"list"`
}

// V5GetAccountInstrumentsInfoLinearInverseItem :
type V5GetAccountInstrumentsInfoLinearInverseItem struct {
	V5GetInstrumentsInfoLinearInverseItem `json:",inline"`

	IsPublicRpi     bool `json:"isPublicRpi"`     // Whether RPI orders can be submitted
	MyRpiPermission bool `json:"myRpiPermission"` // Always equal to isPublicRpi
}

// V5GetAccountInstrumentsInfoSpotResult :
type V5GetAccountInstrumentsInfoSpotResult struct {
	Category CategoryV5                            `json:"category"`
	List     []V5GetAccountInstrumentsInfoSpotItem `json:"list"`
}

// V5GetAccountInstrumentsInfoSpotItem :
type V5GetAccountInstrumentsInfoSpotItem struct {
	V5GetInstrumentsInfoSpotItem `json:",inline"`

	IsPublicRpi     bool `json:"isPublicRpi"`     // Whether RPI orders can be submitted
	MyRpiPermission bool `json:"myRpiPermission"` // Always equal to isPublicRpi
}

// GetInstrumentsInfo : Get Account Instruments Info
// It returns the trading pairs that are available to the account.
func (s *V5AccountService) GetInstrumentsInfo(param V5GetAccountInstrumentsInfoParam) (*V5GetAccountInstrumentsInfoResponse, error) {
	var res V5GetAccountInstrumentsInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/account/instruments-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RequestDemoFundsParam :
type V5RequestDemoFundsParam struct {
	AdjustType        *int                     `json:"adjustType,omitempty"` // 0(default): add demo funds, 1: reduce demo funds
	UtaDemoApplyMoney []V5RequestDemoFundsItem `json:"utaDemoApplyMoney,omitempty"`
}

// V5RequestDemoFundsItem :
type V5RequestDemoFundsItem struct {
	Coin      Coin   `json:"coin"`      // BTC, ETH, USDT, USDC
	AmountStr string `json:"amountStr"` // Up to 15 BTC, 200 ETH, 100000 USDT, 100000 USDC in each request
}

// V5RequestDemoFundsResponse :
type V5RequestDemoFundsResponse struct {
	CommonV5Response `json:",inline"`
	Result           interface{} `json:"result"` // no content
}

// RequestDemoFunds : Request Demo Trading Funds
// It works on the demo trading host only.
func (s *V5AccountService) RequestDemoFunds(param V5RequestDemoFundsParam) (*V5RequestDemoFundsResponse, error) {
	var res V5RequestDemoFundsResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/account/demo-apply-money", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
