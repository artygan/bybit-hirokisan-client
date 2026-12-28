package bybit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/go-querystring/query"
	"github.com/google/uuid"
)

// V5AssetServiceI :
type V5AssetServiceI interface {
	CreateInternalTransfer(V5CreateInternalTransferParam) (*V5CreateInternalTransferResponse, error)
	GetInternalTransferRecords(V5GetInternalTransferRecordsParam) (*V5GetInternalTransferRecordsResponse, error)
	CreateUniversalTransfer(V5CreateUniversalTransferParam) (*V5CreateUniversalTransferResponse, error)
	GetUniversalTransferRecords(V5GetUniversalTransferRecordsParam) (*V5GetUniversalTransferRecordsResponse, error)
	GetDepositRecords(V5GetDepositRecordsParam) (*V5GetDepositRecordsResponse, error)
	GetSubDepositRecords(V5GetSubDepositRecordsParam) (*V5GetSubDepositRecordsResponse, error)
	GetInternalDepositRecords(V5GetInternalDepositRecordsParam) (*V5GetInternalDepositRecordsResponse, error)
	GetMasterDepositAddress(V5GetMasterDepositAddressParam) (*V5GetMasterDepositAddressResponse, error)
	GetWithdrawalRecords(V5GetWithdrawalRecordsParam) (*V5GetWithdrawalRecordsResponse, error)
	GetCoinInfo(V5GetCoinInfoParam) (*V5GetCoinInfoResponse, error)
	GetAllCoinsBalance(V5GetAllCoinsBalanceParam) (*V5GetAllCoinsBalanceResponse, error)
	Withdraw(param V5WithdrawParam) (*V5WithdrawResponse, error)
	SubmitDepositOriginatorInfo(V5SubmitDepositOriginatorInfoParam) (*V5SubmitDepositOriginatorInfoResponse, error)
	GetAssetOverview(V5GetAssetOverviewParam) (*V5GetAssetOverviewResponse, error)
	GetTotalMembersAssets(V5GetTotalMembersAssetsParam) (*V5GetTotalMembersAssetsResponse, error)
	GetPortfolioMarginInfo(V5GetPortfolioMarginInfoParam) (*V5GetPortfolioMarginInfoResponse, error)
	GetCoinGreeks(V5GetCoinGreeksParam) (*V5GetCoinGreeksResponse, error)
	GetFundingAccountHistory(V5GetFundingAccountHistoryParam) (*V5GetFundingAccountHistoryResponse, error)
	GetDeliveryRecord(V5GetDeliveryRecordParam) (*V5GetDeliveryRecordResponse, error)
	GetSettlementRecord(V5GetSettlementRecordParam) (*V5GetSettlementRecordResponse, error)
	SetDepositAccount(V5SetDepositAccountParam) (*V5SetDepositAccountResponse, error)
	GetSubDepositAddress(V5GetSubDepositAddressParam) (*V5GetSubDepositAddressResponse, error)
	GetAccountCoinBalance(V5GetAccountCoinBalanceParam) (*V5GetAccountCoinBalanceResponse, error)
	GetSubMemberIDs() (*V5GetSubMemberIDsResponse, error)
	GetTransferableCoins(V5GetTransferableCoinsParam) (*V5GetTransferableCoinsResponse, error)
	CancelWithdrawal(V5CancelWithdrawalParam) (*V5CancelWithdrawalResponse, error)
	GetWithdrawalAddresses(V5GetWithdrawalAddressesParam) (*V5GetWithdrawalAddressesResponse, error)
	GetVASPs() (*V5GetVASPsResponse, error)
	GetWithdrawableAmount(V5GetWithdrawableAmountParam) (*V5GetWithdrawableAmountResponse, error)
	GetConvertCoins(V5GetConvertCoinsParam) (*V5GetConvertCoinsResponse, error)
	RequestConvertQuote(V5RequestConvertQuoteParam) (*V5RequestConvertQuoteResponse, error)
	ConfirmConvertQuote(V5ConfirmConvertQuoteParam) (*V5ConfirmConvertQuoteResponse, error)
	GetConvertStatus(V5GetConvertStatusParam) (*V5GetConvertStatusResponse, error)
	GetConvertHistory(V5GetConvertHistoryParam) (*V5GetConvertHistoryResponse, error)
	GetCoinExchangeRecords(V5GetCoinExchangeRecordsParam) (*V5GetCoinExchangeRecordsResponse, error)
	GetSmallBalanceCoins(V5GetSmallBalanceCoinsParam) (*V5GetSmallBalanceCoinsResponse, error)
	RequestSmallBalanceQuote(V5RequestSmallBalanceQuoteParam) (*V5RequestSmallBalanceQuoteResponse, error)
	ConfirmSmallBalanceQuote(V5ConfirmSmallBalanceQuoteParam) (*V5ConfirmSmallBalanceQuoteResponse, error)
	GetSmallBalanceHistory(V5GetSmallBalanceHistoryParam) (*V5GetSmallBalanceHistoryResponse, error)
}

// V5AssetService :
type V5AssetService struct {
	client *Client
}

// V5CreateInternalTransferParam :
type V5CreateInternalTransferParam struct {
	TransferID      string        `json:"transferId"`
	Coin            Coin          `json:"coin"`
	Amount          string        `json:"amount"`
	FromAccountType AccountTypeV5 `json:"fromAccountType"`
	ToAccountType   AccountTypeV5 `json:"toAccountType"`
}

func (p V5CreateInternalTransferParam) validate() error {
	if _, err := uuid.Parse(p.TransferID); err != nil {
		return fmt.Errorf("%w: transferId must be a valid UUID", err)
	}
	amount, err := strconv.ParseFloat(p.Amount, 64)
	if err != nil {
		return fmt.Errorf("%w: parse amount", err)
	}
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if p.Coin == "" || p.FromAccountType == "" || p.ToAccountType == "" {
		return fmt.Errorf("coin, fromAccountType and toAccountType needed")
	}
	if p.FromAccountType == p.ToAccountType {
		return fmt.Errorf("toAccountType and fromAccountType must differ")
	}
	return nil
}

// V5CreateInternalTransferResponse :
type V5CreateInternalTransferResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateInternalTransferResult `json:"result"`
}

// V5CreateInternalTransferResult :
type V5CreateInternalTransferResult struct {
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
}

// CreateInternalTransfer :
func (s *V5AssetService) CreateInternalTransfer(param V5CreateInternalTransferParam) (*V5CreateInternalTransferResponse, error) {
	var res V5CreateInternalTransferResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/transfer/inter-transfer", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5GetInternalTransferRecordsParam :
type V5GetInternalTransferRecordsParam struct {
	TransferID *string           `url:"transferId,omitempty"`
	Coin       *Coin             `url:"coin,omitempty"`
	Status     *TransferStatusV5 `url:"status,omitempty"`
	StartTime  *int64            `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime    *int64            `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit      *int              `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor     *string           `url:"cursor,omitempty"`
}

// V5GetInternalTransferRecordsResponse :
type V5GetInternalTransferRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetInternalTransferRecordsResult `json:"result"`
}

// V5GetInternalTransferRecordsResult :
type V5GetInternalTransferRecordsResult struct {
	List           V5GetInternalTransferRecordsList `json:"list"`
	NextPageCursor string                           `json:"nextPageCursor"`
}

// V5GetInternalTransferRecordsList :
type V5GetInternalTransferRecordsList []V5GetInternalTransferRecordsItem

// V5GetInternalTransferRecordsItem :
type V5GetInternalTransferRecordsItem struct {
	TransferID      string           `json:"transferId"`
	Coin            Coin             `json:"coin"`
	Amount          string           `json:"amount"`
	FromAccountType AccountTypeV5    `json:"fromAccountType"`
	ToAccountType   AccountTypeV5    `json:"toAccountType"`
	Timestamp       string           `json:"timestamp"`
	Status          TransferStatusV5 `json:"status"`
}

// GetInternalTransferRecords :
func (s *V5AssetService) GetInternalTransferRecords(param V5GetInternalTransferRecordsParam) (*V5GetInternalTransferRecordsResponse, error) {
	var res V5GetInternalTransferRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/transfer/query-inter-transfer-list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

type V5CreateUniversalTransferParam struct {
	TransferID      string        `json:"transferId"`
	Coin            Coin          `json:"coin"`
	Amount          string        `json:"amount"`
	FromAccountType AccountTypeV5 `json:"fromAccountType"`
	ToAccountType   AccountTypeV5 `json:"toAccountType"`
	FromMemberID    int           `json:"fromMemberId"`
	ToMemberID      int           `json:"toMemberId"`
}

func (p V5CreateUniversalTransferParam) validate() error {
	if _, err := uuid.Parse(p.TransferID); err != nil {
		return fmt.Errorf("%w: transferId must be a valid UUID", err)
	}
	amount, err := strconv.ParseFloat(p.Amount, 64)
	if err != nil {
		return fmt.Errorf("%w: parse amount", err)
	}
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if p.Coin == "" || p.FromAccountType == "" || p.ToAccountType == "" {
		return fmt.Errorf("coin, fromAccountType and toAccountType needed")
	}
	return nil
}

type V5CreateUniversalTransferResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CreateInternalTransferResult `json:"result"`
}

type V5CreateUniversalTransferResult struct {
	TransferID string `json:"transferId"`
}

func (s *V5AssetService) CreateUniversalTransfer(param V5CreateUniversalTransferParam) (*V5CreateUniversalTransferResponse, error) {
	var res V5CreateUniversalTransferResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/transfer/universal-transfer", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

type V5GetUniversalTransferRecordsParam struct {
	TransferID   *string           `url:"transferId,omitempty"`
	Coin         *Coin             `url:"coin,omitempty"`
	Status       *TransferStatusV5 `url:"status,omitempty"`
	StartTime    *int64            `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime      *int64            `url:"endTime,omitempty"`   // The start timestamp (ms)
	FromMemberID *string           `url:"fromMemberId,omitempty"`
	ToMemberID   *string           `url:"toMemberId,omitempty"`
	Limit        *int              `url:"limit,omitempty"` // Limit for data size per page. [1, 50]. Default: 20
	Cursor       *string           `url:"cursor,omitempty"`
}

type V5GetUniversalTransferRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetUniversalTransferRecordsResult `json:"result"`
}

type V5GetUniversalTransferRecordsResult struct {
	List           V5GetUniversalTransferRecordsList `json:"list"`
	NextPageCursor string                            `json:"nextPageCursor"`
}

type V5GetUniversalTransferRecordsList []V5GetUniversalTransferRecordsItem

type V5GetUniversalTransferRecordsItem struct {
	TransferID      string           `json:"transferId"`
	Coin            Coin             `json:"coin"`
	Amount          string           `json:"amount"`
	FromMemberID    string           `json:"fromMemberId"`
	ToMemberID      string           `json:"toMemberId"`
	FromAccountType AccountTypeV5    `json:"fromAccountType"`
	ToAccountType   AccountTypeV5    `json:"toAccountType"`
	Timestamp       string           `json:"timestamp"`
	Status          TransferStatusV5 `json:"status"`
	WithdrawReqID   string           `json:"withdrawReqId"`
	DepositReqID    string           `json:"depositReqId"`
}

func (s *V5AssetService) GetUniversalTransferRecords(param V5GetUniversalTransferRecordsParam) (*V5GetUniversalTransferRecordsResponse, error) {
	var res V5GetUniversalTransferRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/transfer/query-universal-transfer-list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetDepositRecordsParam :
type V5GetDepositRecordsParam struct {
	Coin      *Coin   `url:"coin,omitempty"`
	StartTime *int64  `url:"startTime,omitempty"` // Start time (ms). Default value: 30 days before the current time
	EndTime   *int64  `url:"endTime,omitempty"`   // End time (ms). Default value: current time
	Limit     *int    `url:"limit,omitempty"`     // Number of items per page, [1, 50]. Default value: 50
	Cursor    *string `url:"cursor,omitempty"`
	ID        *string `url:"id,omitempty"` // Internal ID, takes the highest priority
	TxID      *string `url:"txID,omitempty"`
}

// V5GetDepositRecordsResponse :
type V5GetDepositRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetDepositRecordsResult `json:"result"`
}

// V5GetDepositRecordsResult :
type V5GetDepositRecordsResult struct {
	Rows           V5GetDepositRecordsRows `json:"rows"`
	NextPageCursor string                  `json:"nextPageCursor"`
}

// V5GetDepositRecordsRows :
type V5GetDepositRecordsRows []V5GetDepositRecordsRow

// V5GetDepositRecordsRow :
type V5GetDepositRecordsRow struct {
	Coin                Coin            `json:"coin"`
	Chain               string          `json:"chain"`
	Amount              string          `json:"amount"`
	TxID                string          `json:"txID"`
	Status              DepositStatusV5 `json:"status"`
	ToAddress           string          `json:"toAddress"`
	Tag                 string          `json:"tag"`
	DepositFee          string          `json:"depositFee"`
	SuccessAt           string          `json:"successAt"`
	Confirmations       string          `json:"confirmations"`
	TxIndex             string          `json:"txIndex"`
	BlockHash           string          `json:"blockHash"`
	ID                  string          `json:"id"`
	RequestID           string          `json:"requestId"`
	BatchReleaseLimit   string          `json:"batchReleaseLimit"` // "-1" means no limit
	DepositType         string          `json:"depositType"`
	FromAddress         string          `json:"fromAddress"`
	TaxDepositRecordsID string          `json:"taxDepositRecordsId"`
	TaxStatus           int             `json:"taxStatus"`
	TravelRuleStatus    int             `json:"travelRuleStatus"`
}

// GetDepositRecords :
func (s *V5AssetService) GetDepositRecords(param V5GetDepositRecordsParam) (*V5GetDepositRecordsResponse, error) {
	var res V5GetDepositRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/deposit/query-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSubDepositRecordsParam :
type V5GetSubDepositRecordsParam struct {
	SubMemberID string `url:"subMemberId"`

	Coin      *Coin   `url:"coin,omitempty"`
	StartTime *int64  `url:"startTime,omitempty"` // Start time (ms). Default value: 30 days before the current time
	EndTime   *int64  `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit     *int    `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 50
	Cursor    *string `url:"cursor,omitempty"`
	ID        *string `url:"id,omitempty"` // Internal ID, takes the highest priority
	TxID      *string `url:"txID,omitempty"`
}

// V5GetSubDepositRecordsResponse :
type V5GetSubDepositRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubDepositRecordsResult `json:"result"`
}

// V5GetSubDepositRecordsResult :
type V5GetSubDepositRecordsResult struct {
	Rows           V5GetSubDepositRecordsRows `json:"rows"`
	NextPageCursor string                     `json:"nextPageCursor"`
}

// V5GetSubDepositRecordsRows :
type V5GetSubDepositRecordsRows []V5GetSubDepositRecordsRow

// V5GetSubDepositRecordsRow :
type V5GetSubDepositRecordsRow struct {
	Coin                Coin            `json:"coin"`
	Chain               string          `json:"chain"`
	Amount              string          `json:"amount"`
	TxID                string          `json:"txID"`
	Status              DepositStatusV5 `json:"status"`
	ToAddress           string          `json:"toAddress"`
	Tag                 string          `json:"tag"`
	DepositFee          string          `json:"depositFee"`
	SuccessAt           string          `json:"successAt"`
	Confirmations       string          `json:"confirmations"`
	TxIndex             string          `json:"txIndex"`
	BlockHash           string          `json:"blockHash"`
	ID                  string          `json:"id"`
	RequestID           string          `json:"requestId"`
	BatchReleaseLimit   string          `json:"batchReleaseLimit"` // "-1" means no limit
	DepositType         string          `json:"depositType"`
	FromAddress         string          `json:"fromAddress"`
	TaxDepositRecordsID string          `json:"taxDepositRecordsId"`
	TaxStatus           int             `json:"taxStatus"`
	TravelRuleStatus    int             `json:"travelRuleStatus"`
}

// GetSubDepositRecords :
func (s *V5AssetService) GetSubDepositRecords(param V5GetSubDepositRecordsParam) (*V5GetSubDepositRecordsResponse, error) {
	var res V5GetSubDepositRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/deposit/query-sub-member-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetInternalDepositRecordsParam :
type V5GetInternalDepositRecordsParam struct {
	StartTime *int64  `url:"startTime,omitempty"` // Start time (ms). Default value: 30 days before the current time
	EndTime   *int64  `url:"endTime,omitempty"`   // End time (ms). Default value: current time
	Coin      *Coin   `url:"coin,omitempty"`
	Cursor    *string `url:"cursor,omitempty"`
	Limit     *int    `url:"limit,omitempty"` // Number of items per page, [1, 50]. Default value: 50
	TxID      *string `url:"txID,omitempty"`
}

// V5GetInternalDepositRecordsResponse :
type V5GetInternalDepositRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetInternalDepositRecordsResult `json:"result"`
}

// V5GetInternalDepositRecordsResult :
type V5GetInternalDepositRecordsResult struct {
	Rows           V5GetInternalDepositRecordsRows `json:"rows"`
	NextPageCursor string                          `json:"nextPageCursor"`
}

// V5GetInternalDepositRecordsRows :
type V5GetInternalDepositRecordsRows []V5GetInternalDepositRecordsRow

// V5GetInternalDepositRecordsRow :
type V5GetInternalDepositRecordsRow struct {
	ID                  string                  `json:"id"`
	Type                int                     `json:"type"` // 1: Internal deposit
	Coin                Coin                    `json:"coin"`
	Amount              string                  `json:"amount"`
	Status              InternalDepositStatusV5 `json:"status"`
	Address             string                  `json:"address"` // Email address or phone number
	CreatedTime         string                  `json:"createdTime"`
	FromMemberID        string                  `json:"fromMemberId"`
	TxID                string                  `json:"txID"`
	ComplianceStatus    int                     `json:"complianceStatus"`
	TaxDepositRecordsID string                  `json:"taxDepositRecordsId"`
	TaxStatus           int                     `json:"taxStatus"`
}

// GetInternalDepositRecords :
func (s *V5AssetService) GetInternalDepositRecords(param V5GetInternalDepositRecordsParam) (*V5GetInternalDepositRecordsResponse, error) {
	var res V5GetInternalDepositRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/deposit/query-internal-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

type V5GetMasterDepositAddressParam struct {
	Coin      Coin    `url:"coin"`
	ChainType *string `url:"chainType,omitempty"`
}

// "coin": "USDT",
//        "chains": [
//            {
//                "chainType": "ERC20",
//                "addressDeposit": "0xd9e1cd77afa0e50b452a62fbb68a3340602286c3",
//                "tagDeposit": "",
//                "chain": "ETH",
//                "batchReleaseLimit": "-1"
//            }
//        ]

type V5GetMasterDepositAddressChain struct {
	ChainType         string `json:"chainType"`
	AddressDeposit    string `json:"addressDeposit"`
	TagDeposit        string `json:"tagDeposit"`
	Chain             string `json:"chain"`
	BatchReleaseLimit string `json:"batchReleaseLimit"`
	ContractAddress   string `json:"contractAddress"` // The last 6 characters
}

type V5GetMasterDepositAddressResult struct {
	Coin   Coin                             `json:"coin"`
	Chains []V5GetMasterDepositAddressChain `json:"chains"`
}

type V5GetMasterDepositAddressResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetMasterDepositAddressResult `json:"result"`
}

func (s *V5AssetService) GetMasterDepositAddress(param V5GetMasterDepositAddressParam) (*V5GetMasterDepositAddressResponse, error) {
	var res V5GetMasterDepositAddressResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/deposit/query-address", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetWithdrawalRecordsParam :
type V5GetWithdrawalRecordsParam struct {
	WithdrawID   *string         `url:"withdrawID,omitempty"`
	TxID         *string         `url:"txID,omitempty"`
	Coin         *Coin           `url:"coin,omitempty"`
	WithdrawType *WithdrawTypeV5 `url:"withdrawType,omitempty"`
	StartTime    *int64          `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime      *int64          `url:"endTime,omitempty"`   // The start timestamp (ms)
	Limit        *int            `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 50
	Cursor       *string         `url:"cursor,omitempty"`
}

// V5GetWithdrawalRecordsResponse :
type V5GetWithdrawalRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetWithdrawalRecordsResult `json:"result"`
}

// V5GetWithdrawalRecordsResult :
type V5GetWithdrawalRecordsResult struct {
	Rows           V5GetWithdrawalRecordsRows `json:"rows"`
	NextPageCursor string                     `json:"nextPageCursor"`
}

// V5GetWithdrawalRecordsRows :
type V5GetWithdrawalRecordsRows []V5GetWithdrawalRecordsRow

// V5GetWithdrawalRecordsRow :
type V5GetWithdrawalRecordsRow struct {
	WithdrawID   string           `json:"withdrawId"`
	TxID         string           `json:"txID"`
	WithdrawType WithdrawTypeV5   `json:"withdrawType"`
	Coin         Coin             `json:"coin"`
	Chain        string           `json:"chain"`
	Amount       string           `json:"amount"`
	WithdrawFee  string           `json:"withdrawFee"`
	Status       WithdrawStatusV5 `json:"status"`
	ToAddress    string           `json:"toAddress"`
	Tag          string           `json:"tag"`
	CreatedTime  string           `json:"createTime"`
	UpdatedTime  string           `json:"updateTime"`
	Tax          string           `json:"tax"`
	TaxRate      string           `json:"taxRate"`
	TaxType      string           `json:"taxType"`
}

// GetWithdrawalRecords :
func (s *V5AssetService) GetWithdrawalRecords(param V5GetWithdrawalRecordsParam) (*V5GetWithdrawalRecordsResponse, error) {
	var res V5GetWithdrawalRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/withdraw/query-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetCoinInfoParam :
type V5GetCoinInfoParam struct {
	Coin *Coin `url:"coin,omitempty"`
}

// V5GetCoinInfoResponse :
type V5GetCoinInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetCoinInfoResult `json:"result"`
}

// V5GetCoinInfoResult :
type V5GetCoinInfoResult struct {
	Rows V5GetCoinInfoRows `json:"rows"`
}

// V5GetCoinInfoRows :
type V5GetCoinInfoRows []V5GetCoinInfoRow

// V5GetCoinInfoRow :
type V5GetCoinInfoRow struct {
	Name         string              `json:"name"`
	Coin         Coin                `json:"coin"`
	RemainAmount string              `json:"remainAmount"`
	Chains       V5GetCoinInfoChains `json:"chains"`
}

// V5GetCoinInfoChains :
type V5GetCoinInfoChains []V5GetCoinInfoChain

// V5GetCoinInfoChain :
type V5GetCoinInfoChain struct {
	Chain                 string `json:"chain"`
	ChainType             string `json:"chainType"`
	Confirmation          string `json:"confirmation"`
	WithdrawFee           string `json:"withdrawFee"`
	DepositMin            string `json:"depositMin"`
	WithdrawMin           string `json:"withdrawMin"`
	MinAccuracy           string `json:"minAccuracy"`
	ChainDeposit          string `json:"chainDeposit"`
	ChainWithdraw         string `json:"chainWithdraw"`
	WithdrawPercentageFee string `json:"withdrawPercentageFee"`
	ContractAddress       string `json:"contractAddress"`
	SafeConfirmNumber     string `json:"safeConfirmNumber"`
	WithdrawMax           string `json:"withdrawMax"` // "-1" means no limit
}

// GetCoinInfo :
func (s *V5AssetService) GetCoinInfo(param V5GetCoinInfoParam) (*V5GetCoinInfoResponse, error) {
	var res V5GetCoinInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/coin/query-info", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAllCoinsBalanceParam :
type V5GetAllCoinsBalanceParam struct {
	AccountType AccountTypeV5 `url:"accountType"`
	MemberID    string        `url:"memberId,omitempty"`
	WithBonus   int           `url:"withBonus,omitempty"` // 0 (default): without bonus, 1: with bonus
	Coins       []Coin
}

// V5GetAllCoinsBalanceResponse :
type V5GetAllCoinsBalanceResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAllCoinsBalanceResult `json:"result"`
}

// V5GetAllCoinsBalanceResult :
type V5GetAllCoinsBalanceResult struct {
	MemberID    string                         `json:"memberId"`
	AccountType AccountTypeV5                  `json:"accountType"`
	Balance     []*V5GetAllCoinsBalanceBalance `json:"balance"`
}

// V5GetAllCoinsBalanceBalance :
type V5GetAllCoinsBalanceBalance struct {
	Coin            Coin   `json:"coin"`
	TransferBalance string `json:"transferBalance"`
	WalletBalance   string `json:"walletBalance"`
	Bonus           string `json:"bonus"`
}

// GetAllCoinsBalance :
// https://bybit-exchange.github.io/docs/v5/asset/all-balance
func (s *V5AssetService) GetAllCoinsBalance(param V5GetAllCoinsBalanceParam) (*V5GetAllCoinsBalanceResponse, error) {
	var res V5GetAllCoinsBalanceResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if len(param.Coins) > 0 {
		var coinsToQuery []string
		for _, coin := range param.Coins {
			coinsToQuery = append(coinsToQuery, string(coin))
		}
		queryString.Set("coin", strings.Join(coinsToQuery, ","))
	}

	if err := s.client.getV5Privately("/v5/asset/transfer/query-account-coins-balance", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

type V5WithdrawResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5WithdrawResult `json:"result"`
}

type V5WithdrawResult struct {
	ID string `json:"id"`
}

// V5WithdrawParam :
type V5WithdrawParam struct {
	Coin        Coin                  `json:"coin"`
	Address     string                `json:"address"` // Wallet address, or Bybit UID when forceChain is 2
	Amount      string                `json:"amount"`
	Timestamp   int64                 `json:"timestamp"`
	AccountType WithdrawAccountTypeV5 `json:"accountType"`

	Chain         *string `json:"chain,omitempty"` // Required when forceChain is 0 or 1
	Tag           *string `json:"tag,omitempty"`
	ForceChain    *int    `json:"forceChain,omitempty"` // 0 (default): internal transfer if the address is internal, 1: always on-chain, 2: withdraw by UID
	FeeType       *int    `json:"feeType,omitempty"`    // 0 (default): amount is what is received, 1: the fee is deducted from amount
	RequestID     *string `json:"requestId,omitempty"`
	Questionnaire *string `json:"questionnaire,omitempty"` // Travel Rule info as a JSON string
}

func (p V5WithdrawParam) validate() error {
	if p.AccountType == "" {
		return fmt.Errorf("accountType is required")
	}
	return nil
}

// Withdraw :
func (s *V5AssetService) Withdraw(param V5WithdrawParam) (*V5WithdrawResponse, error) {
	var res V5WithdrawResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	body, err := json.Marshal(param)
	if err != nil {
		return &res, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/withdraw/create", body, &res); err != nil {
		return &res, err
	}

	return &res, nil
}

// V5SubmitDepositOriginatorInfoParam :
type V5SubmitDepositOriginatorInfoParam struct {
	Questionnaire string `json:"questionnaire"` // JSON string with the Travel Rule questionnaire, up to 16384 bytes
	DepositID     int64  `json:"deposit_id"`    // ID of the deposit record

	SubAccountID *int64 `json:"sub_account_id,omitempty"` // Sub account UID, for brokers. The current account by default
}

// V5SubmitDepositOriginatorInfoResponse :
type V5SubmitDepositOriginatorInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SubmitDepositOriginatorInfoResult `json:"result"`
}

// V5SubmitDepositOriginatorInfoResult :
type V5SubmitDepositOriginatorInfoResult struct {
	TravelRuleStatus *int `json:"travel_rule_status"` // 0: approved, 1: more info is required, 2: pending, 3: rejected. nil if the response has no status
}

// UnmarshalJSON :
// Bybit documents travelRuleStatus, but its example has travel_rule_status, so both are accepted.
func (r *V5SubmitDepositOriginatorInfoResult) UnmarshalJSON(data []byte) error {
	var result struct {
		SnakeCase *int `json:"travel_rule_status"`
		CamelCase *int `json:"travelRuleStatus"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}
	r.TravelRuleStatus = result.SnakeCase
	if r.TravelRuleStatus == nil {
		r.TravelRuleStatus = result.CamelCase
	}
	return nil
}

// SubmitDepositOriginatorInfo : Submit Deposit Originator Info
// Call it when the TravelRuleStatus of a deposit record is 1.
func (s *V5AssetService) SubmitDepositOriginatorInfo(param V5SubmitDepositOriginatorInfoParam) (*V5SubmitDepositOriginatorInfoResponse, error) {
	var res V5SubmitDepositOriginatorInfoResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/travel-rule/deposit/submit", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAssetOverviewParam :
type V5GetAssetOverviewParam struct {
	MemberID          *string             `url:"memberId,omitempty"`          // Required to query a sub account with the master API key
	ValuationCurrency *string             `url:"valuationCurrency,omitempty"` // Fiat currency. Default: USD
	AccountType       *AssetAccountTypeV5 `url:"accountType,omitempty"`
}

// V5GetAssetOverviewResponse :
type V5GetAssetOverviewResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAssetOverviewResult `json:"result"`
}

// V5GetAssetOverviewResult :
type V5GetAssetOverviewResult struct {
	TotalEquity string                   `json:"totalEquity"` // Total equity across all accounts, valued in the user's valuation currency
	List        []V5GetAssetOverviewItem `json:"list"`        // Account holdings list
}

// V5GetAssetOverviewItem :
type V5GetAssetOverviewItem struct {
	AccountType       AssetAccountTypeV5        `json:"accountType"`
	TotalEquity       string                    `json:"totalEquity"` // Total equity of this account
	ValuationCurrency string                    `json:"valuationCurrency"`
	SnapshotTime      string                    `json:"snapshotTime"` // Timestamp (ms)
	CoinDetail        []V5AssetOverviewCoin     `json:"coinDetail,omitempty"`
	Categories        []V5AssetOverviewCategory `json:"categories,omitempty"` // Only for accounts with product sub-categories
}

// V5AssetOverviewCoin :
type V5AssetOverviewCoin struct {
	Coin   Coin   `json:"coin"`
	Equity string `json:"equity"` // Coin equity amount
}

// V5AssetOverviewCategory :
type V5AssetOverviewCategory struct {
	Category   string                        `json:"category"` // Sub-category name
	Equity     string                        `json:"equity"`   // Total equity of this sub-category
	CoinDetail []V5AssetOverviewCategoryCoin `json:"coinDetail,omitempty"`
}

// V5AssetOverviewCategoryCoin :
type V5AssetOverviewCategoryCoin struct {
	Coin   Coin                       `json:"coin"`
	Equity string                     `json:"equity"`           // Coin equity amount
	ExtMap *V5AssetOverviewCoinExtMap `json:"extMap,omitempty"` // Only for accountType Alpha and category farm
}

// V5AssetOverviewCoinExtMap :
type V5AssetOverviewCoinExtMap struct {
	PriceUpper string `json:"priceUpper"` // Upper price of the liquidity position range
	PriceLower string `json:"priceLower"` // Lower price of the liquidity position range
	EquityUnit string `json:"equityUnit"` // Unit of the equity value, for example USD
}

// GetAssetOverview : Asset Overview
// It covers the master account or one sub account. Regional accounts are not supported.
func (s *V5AssetService) GetAssetOverview(param V5GetAssetOverviewParam) (*V5GetAssetOverviewResponse, error) {
	var res V5GetAssetOverviewResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/asset-overview", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTotalMembersAssetsParam :
type V5GetTotalMembersAssetsParam struct {
	Coin *Coin `url:"coin,omitempty"` // Coin of the quoted values. Default: BTC
}

// V5GetTotalMembersAssetsResponse :
type V5GetTotalMembersAssetsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTotalMembersAssetsResult `json:"result"`
}

// V5GetTotalMembersAssetsResult :
type V5GetTotalMembersAssetsResult struct {
	Total      string                        `json:"total"`      // In USD
	QuoteTotal string                        `json:"quoteTotal"` // In the requested coin
	Stat       int                           `json:"stat"`       // 0: normal, otherwise some data was not received
	List       []V5GetTotalMembersAssetsItem `json:"list"`       // Account asset list
}

// V5GetTotalMembersAssetsItem :
type V5GetTotalMembersAssetsItem struct {
	UID             int64                            `json:"uid"`            // User ID
	IsMaster        bool                             `json:"isM,omitempty"`  // Only for the master account
	Type            int                              `json:"type,omitempty"` // Sub-account type
	Stat            int                              `json:"stat"`           // 0: normal, otherwise some data was not received
	OriginalBalance string                           `json:"origb"`          // In USD
	QuoteBalance    string                           `json:"quoteb"`         // In the requested coin
	Items           []V5GetTotalMembersAssetsAccount `json:"items"`          // Sub-account type breakdown
}

// V5GetTotalMembersAssetsAccount :
type V5GetTotalMembersAssetsAccount struct {
	Type            string `json:"type,omitempty"` // Account type
	OriginalBalance string `json:"origb"`          // In USD
	QuoteBalance    string `json:"quoteb"`         // In the requested coin
	Stat            int    `json:"stat"`           // 0: normal, otherwise some data was not received
}

// GetTotalMembersAssets : Get Total Members Assets
func (s *V5AssetService) GetTotalMembersAssets(param V5GetTotalMembersAssetsParam) (*V5GetTotalMembersAssetsResponse, error) {
	var res V5GetTotalMembersAssetsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/total-members-assets", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetPortfolioMarginInfoParam :
type V5GetPortfolioMarginInfoParam struct {
	BaseCoin *Coin `url:"baseCoin,omitempty"`
}

// V5GetPortfolioMarginInfoResponse :
type V5GetPortfolioMarginInfoResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetPortfolioMarginInfoResult `json:"result"`
}

// V5GetPortfolioMarginInfoResult :
type V5GetPortfolioMarginInfoResult struct {
	Wallet        V5PortfolioMarginWallet  `json:"wallet"`
	AssetPnlRange []V5PortfolioMarginAsset `json:"assetPnlRange"`
}

// V5PortfolioMarginWallet :
type V5PortfolioMarginWallet struct {
	Equity           string `json:"equity"`
	CashBalance      string `json:"cashBalance"`
	MarginBalance    string `json:"marginBalance"`
	AvailableBalance string `json:"availableBalance"`
	AccountIM        string `json:"accountIM"`     // Initial margin
	AccountMM        string `json:"accountMM"`     // Maintenance margin
	AccountMMRate    string `json:"accountMMRate"` // Account maintenance margin rate
	AccountIMRate    string `json:"accountIMRate"` // Account initial margin rate
}

// V5PortfolioMarginAsset :
type V5PortfolioMarginAsset struct {
	BaseCoin                  Coin                                 `json:"baseCoin"`
	TotalPnlRanges            V5PortfolioMarginTotalPnlRanges      `json:"totalPnlRanges"`
	PerpPositionPnlRanges     []V5PortfolioMarginPerpetualPosition `json:"perpPositionPnlRanges"`
	OptionExpiryDatePnlRanges []V5PortfolioMarginOptionExpiry      `json:"optionExpiryDatePnlRanges"`
	Contingency               V5PortfolioMarginContingency         `json:"contingency"`
	Asset                     V5PortfolioMarginAssetMargin         `json:"asset"`
	MaxLossPriceMove          string                               `json:"maxLossPriceMove"`
	MaxLossIVShock            string                               `json:"maxLossIvShock"`
	TotalClosePzFee           string                               `json:"totalClosePzFee"` // Total close position fee
	SpotHedgeInfo             V5PortfolioMarginSpotHedge           `json:"spotHedgeInfo"`
	MaxLossIVShockList        []string                             `json:"maxLossIvShockList"` // IV shock for each price scale
}

// V5PortfolioMarginTotalPnlRanges :
type V5PortfolioMarginTotalPnlRanges struct {
	All       V5PortfolioMarginPnlRanges `json:"ALL"`
	Perpetual V5PortfolioMarginPnlRanges `json:"PERPETUAL"`
	Option    V5PortfolioMarginPnlRanges `json:"OPTION"`
}

// V5PortfolioMarginPnlRanges :
type V5PortfolioMarginPnlRanges struct {
	PnlRanges []V5PortfolioMarginPnlRange `json:"pnlRanges"`
}

// V5PortfolioMarginPnlRange :
type V5PortfolioMarginPnlRange struct {
	PriceScale string   `json:"priceScale"` // Price change, for example -0.1 means -10%
	Pnls       []string `json:"pnls"`       // One value, or one for each IV shock scenario for options
}

// V5PortfolioMarginPerpetualPosition :
type V5PortfolioMarginPerpetualPosition struct {
	SymbolName      string                      `json:"symbolName"`
	Position        string                      `json:"position"` // Position size
	PnlRanges       []V5PortfolioMarginPnlRange `json:"pnlRanges"`
	SessionAvgPrice string                      `json:"sessionAvgPrice"`
	MarkPrice       string                      `json:"markPrice"`
	OrderSize       string                      `json:"orderSize"` // Open order size
	ContractType    int                         `json:"contractType"`
	SettleCoin      Coin                        `json:"settleCoin"` // Settlement coin
	SymbolAlias     string                      `json:"symbolAlias"`
}

// V5PortfolioMarginOptionExpiry :
type V5PortfolioMarginOptionExpiry struct {
	ExpiryDateRepresentation string                            `json:"expiryDateRepresentation"` // For example 25SEP26
	PnlRanges                []V5PortfolioMarginPnlRange       `json:"pnlRanges"`
	OptionPositionPnlRanges  []V5PortfolioMarginOptionPosition `json:"optionPositionPnlRanges"`
}

// V5PortfolioMarginOptionPosition :
type V5PortfolioMarginOptionPosition struct {
	SymbolName      string                      `json:"symbolName"`
	Position        string                      `json:"position"` // Position size
	PnlRanges       []V5PortfolioMarginPnlRange `json:"pnlRanges"`
	SessionAvgPrice string                      `json:"sessionAvgPrice"`
	MarkPrice       string                      `json:"markPrice"`
	OrderSize       string                      `json:"orderSize"` // Open order size
	ContractType    int                         `json:"contractType"`
	SettleCoin      Coin                        `json:"settleCoin"` // Settlement coin
}

// V5PortfolioMarginContingency :
type V5PortfolioMarginContingency struct {
	OptionContingency      string `json:"optionContingency"`
	FutureDeltaContingency string `json:"futureDeltaContingency"`
	OptionVegaContingency  string `json:"optionVegaContingency"`
	ContingencyComponents  string `json:"contingencyComponents"` // Total contingency components
	UsdtUsdcContingency    string `json:"usdtUsdcContingency"`
	FutureContingency      string `json:"futureContingency"`
}

// V5PortfolioMarginAssetMargin :
type V5PortfolioMarginAssetMargin struct {
	Coin    Coin   `json:"coin"`
	AssetIM string `json:"assetIM"` // Initial margin
	AssetMM string `json:"assetMM"` // Maintenance margin
}

// V5PortfolioMarginSpotHedge :
type V5PortfolioMarginSpotHedge struct {
	HedgeSpotSize string                      `json:"hedgeSpotSize"`
	WalletBalance string                      `json:"walletBalance"` // Spot wallet balance
	USDIndexPrice string                      `json:"usdIndexPrice"`
	PnlRanges     []V5PortfolioMarginPnlRange `json:"pnlRanges"`
}

// GetPortfolioMarginInfo : Get Portfolio Margin Info
func (s *V5AssetService) GetPortfolioMarginInfo(param V5GetPortfolioMarginInfoParam) (*V5GetPortfolioMarginInfoResponse, error) {
	var res V5GetPortfolioMarginInfoResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/portfolio-margin", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetCoinGreeksParam :
type V5GetCoinGreeksParam struct {
	BaseCoin *Coin `url:"baseCoin,omitempty"`
}

// V5GetCoinGreeksResponse :
type V5GetCoinGreeksResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetCoinGreeksResult `json:"result"`
}

// V5GetCoinGreeksResult :
type V5GetCoinGreeksResult struct {
	List []V5GetCoinGreeksItem `json:"list"`
}

// V5GetCoinGreeksItem :
type V5GetCoinGreeksItem struct {
	BaseCoin   Coin   `json:"baseCoin"`
	TotalDelta string `json:"totalDelta"` // Delta value
	TotalGamma string `json:"totalGamma"` // Gamma value
	TotalVega  string `json:"totalVega"`  // Vega value
	TotalTheta string `json:"totalTheta"` // Theta value
}

// GetCoinGreeks : Get Coin Greeks
func (s *V5AssetService) GetCoinGreeks(param V5GetCoinGreeksParam) (*V5GetCoinGreeksResponse, error) {
	var res V5GetCoinGreeksResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/coin-greeks", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetFundingAccountHistoryParam :
type V5GetFundingAccountHistoryParam struct {
	CreateTimeFrom *int64  `url:"createTimeFrom,omitempty"` // Timestamp in seconds. The last 7 days by default, up to 7 days between CreateTimeFrom and CreateTimeTo
	CreateTimeTo   *int64  `url:"createTimeTo,omitempty"`   // Timestamp in seconds
	Limit          *int    `url:"limit,omitempty"`          // Limit for data size per page. [1, 100]. Default: 10
	Cursor         *string `url:"cursor,omitempty"`         // Cursor, used for pagination
}

func (p V5GetFundingAccountHistoryParam) validate() error {
	if (p.CreateTimeFrom == nil) != (p.CreateTimeTo == nil) {
		return errors.New("createTimeFrom and createTimeTo must be passed together")
	}
	return nil
}

// V5GetFundingAccountHistoryResponse :
type V5GetFundingAccountHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetFundingAccountHistoryResult `json:"result"`
}

// V5GetFundingAccountHistoryResult :
type V5GetFundingAccountHistoryResult struct {
	NextPageCursor string                           `json:"nextPageCursor"` // Cursor for next page
	List           []V5GetFundingAccountHistoryItem `json:"list"`           // Transaction list
}

// V5GetFundingAccountHistoryItem :
type V5GetFundingAccountHistoryItem struct {
	MemberID       string `json:"memberId"`
	Currency       Coin   `json:"currency"`       // Coin symbol
	IoDirection    string `json:"ioDirection"`    // I: in, O: out
	TxnAmt         string `json:"txnAmt"`         // Transaction amount
	AfterAmt       string `json:"afterAmt"`       // Balance after transaction
	CreateTime     string `json:"createTime"`     // Timestamp in seconds
	ShowBusiType   string `json:"showBusiType"`   // Business type (localized key)
	ShowBusiTypeEn string `json:"showBusiTypeEn"` // Business type in English
	Description    string `json:"description"`    // Description (localized key)
	DescriptionEn  string `json:"descriptionEn"`  // Description in English
	CurrcCursor    string `json:"currcCursor"`    // Unique ID of the record
}

// GetFundingAccountHistory : Funding Account Transaction History
// It returns the transactions of the funding account.
func (s *V5AssetService) GetFundingAccountHistory(param V5GetFundingAccountHistoryParam) (*V5GetFundingAccountHistoryResponse, error) {
	var res V5GetFundingAccountHistoryResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/fundinghistory", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetDeliveryRecordParam :
type V5GetDeliveryRecordParam struct {
	Category CategoryV5 `url:"category"` // inverse, linear, option

	Symbol    *SymbolV5 `url:"symbol,omitempty"`    // Symbol name, like BTCUSDT, uppercase only
	StartTime *int64    `url:"startTime,omitempty"` // Timestamp (ms). The last 30 days by default, up to 30 days between StartTime and EndTime
	EndTime   *int64    `url:"endTime,omitempty"`   // Timestamp (ms)
	ExpDate   *string   `url:"expDate,omitempty"`   // For example 25MAR22
	Limit     *int      `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor    *string   `url:"cursor,omitempty"`
}

// V5GetDeliveryRecordResponse :
type V5GetDeliveryRecordResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetDeliveryRecordResult `json:"result"`
}

// V5GetDeliveryRecordResult :
type V5GetDeliveryRecordResult struct {
	Category       CategoryV5                `json:"category"` // inverse, linear, option
	List           []V5GetDeliveryRecordItem `json:"list"`
	NextPageCursor string                    `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetDeliveryRecordItem :
type V5GetDeliveryRecordItem struct {
	DeliveryTime  int64    `json:"deliveryTime"` // Timestamp (ms)
	Symbol        SymbolV5 `json:"symbol"`
	Side          Side     `json:"side"`
	Position      string   `json:"position"`             // Executed size
	EntryPrice    string   `json:"entryPrice,omitempty"` // Avg entry price
	DeliveryPrice string   `json:"deliveryPrice"`
	Strike        string   `json:"strike"`      // Exercise price
	Fee           string   `json:"fee"`         // Trading fee
	DeliveryRpl   string   `json:"deliveryRpl"` // Realized PnL of the delivery
}

// GetDeliveryRecord : Get Delivery Record
func (s *V5AssetService) GetDeliveryRecord(param V5GetDeliveryRecordParam) (*V5GetDeliveryRecordResponse, error) {
	var res V5GetDeliveryRecordResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/delivery-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSettlementRecordParam :
type V5GetSettlementRecordParam struct {
	Category CategoryV5 `url:"category"` // linear (USDC contracts)

	Symbol    *SymbolV5 `url:"symbol,omitempty"`    // Symbol name, like BTCPERP, uppercase only
	StartTime *int64    `url:"startTime,omitempty"` // Timestamp (ms). The last 30 days by default, up to 30 days between StartTime and EndTime
	EndTime   *int64    `url:"endTime,omitempty"`   // Timestamp (ms)
	Limit     *int      `url:"limit,omitempty"`     // Limit for data size per page. [1, 50]. Default: 20
	Cursor    *string   `url:"cursor,omitempty"`
}

// V5GetSettlementRecordResponse :
type V5GetSettlementRecordResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSettlementRecordResult `json:"result"`
}

// V5GetSettlementRecordResult :
type V5GetSettlementRecordResult struct {
	Category       CategoryV5                  `json:"category"` // linear (USDC contracts)
	List           []V5GetSettlementRecordItem `json:"list"`
	NextPageCursor string                      `json:"nextPageCursor"` // Refer to the cursor request parameter
}

// V5GetSettlementRecordItem :
type V5GetSettlementRecordItem struct {
	Symbol          SymbolV5 `json:"symbol"`
	Side            Side     `json:"side"`
	Size            string   `json:"size"`            // Position size
	SessionAvgPrice string   `json:"sessionAvgPrice"` // Settlement price
	MarkPrice       string   `json:"markPrice"`
	RealisedPnl     string   `json:"realisedPnl"`
	CreatedTime     string   `json:"createdTime"` // Timestamp (ms)
}

// GetSettlementRecord : Get USDC Session Settlement
func (s *V5AssetService) GetSettlementRecord(param V5GetSettlementRecordParam) (*V5GetSettlementRecordResponse, error) {
	var res V5GetSettlementRecordResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/settlement-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5SetDepositAccountParam :
type V5SetDepositAccountParam struct {
	AccountType AccountTypeV5 `json:"accountType"` // UNIFIED, FUND, EARN
}

// V5SetDepositAccountResponse :
type V5SetDepositAccountResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetDepositAccountResult `json:"result"`
}

// V5SetDepositAccountResult :
type V5SetDepositAccountResult struct {
	Status int `json:"status"` // 1: success, 0: fail
}

// SetDepositAccount : Set Deposit Account
// It sets the account that receives deposits. Only the main UID can use it.
func (s *V5AssetService) SetDepositAccount(param V5SetDepositAccountParam) (*V5SetDepositAccountResponse, error) {
	var res V5SetDepositAccountResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/deposit/deposit-to-account", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSubDepositAddressParam :
type V5GetSubDepositAddressParam struct {
	Coin        Coin   `url:"coin"`
	ChainType   string `url:"chainType"`   // Chain of GetCoinInfo
	SubMemberID string `url:"subMemberId"` // Sub user ID
}

// V5GetSubDepositAddressResponse :
type V5GetSubDepositAddressResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubDepositAddressResult `json:"result"`
}

// V5GetSubDepositAddressResult :
type V5GetSubDepositAddressResult struct {
	Coin   Coin                      `json:"coin"`
	Chains V5SubDepositAddressChains `json:"chains"`
}

// V5SubDepositAddressChains :
type V5SubDepositAddressChains []V5GetMasterDepositAddressChain

// UnmarshalJSON :
// The documentation of Bybit describes an array, but shows a single object.
func (c *V5SubDepositAddressChains) UnmarshalJSON(data []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return json.Unmarshal(data, (*[]V5GetMasterDepositAddressChain)(c))
	}
	var chain V5GetMasterDepositAddressChain
	if err := json.Unmarshal(data, &chain); err != nil {
		return err
	}
	*c = V5SubDepositAddressChains{chain}
	return nil
}

// GetSubDepositAddress : Get Sub Deposit Address
// It works with the API key of the master UID only.
func (s *V5AssetService) GetSubDepositAddress(param V5GetSubDepositAddressParam) (*V5GetSubDepositAddressResponse, error) {
	var res V5GetSubDepositAddressResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/deposit/query-sub-member-address", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAccountCoinBalanceParam :
type V5GetAccountCoinBalanceParam struct {
	AccountType AccountTypeV5 `url:"accountType"`
	Coin        Coin          `url:"coin"`

	MemberID                  *string        `url:"memberId,omitempty"`                  // Required to query a sub UID with the master API key
	ToMemberID                *string        `url:"toMemberId,omitempty"`                // Required to query the transferable balance between different UIDs
	ToAccountType             *AccountTypeV5 `url:"toAccountType,omitempty"`             // Required to query the transferable balance between different account types
	WithBonus                 *int           `url:"withBonus,omitempty"`                 // 0 (default): without bonus, 1: with bonus
	WithTransferSafeAmount    *int           `url:"withTransferSafeAmount,omitempty"`    // 1: with the amount that can be transferred without a delay. Default: 0
	WithLTVTransferSafeAmount *int           `url:"withLtvTransferSafeAmount,omitempty"` // 1: with the transferable amount under the risk level, for institutional loans. Default: 0. It requires ToAccountType
}

func (p V5GetAccountCoinBalanceParam) validate() error {
	if p.WithLTVTransferSafeAmount != nil && *p.WithLTVTransferSafeAmount == 1 && p.ToAccountType == nil {
		return errors.New("toAccountType is required with withLtvTransferSafeAmount")
	}
	return nil
}

// V5GetAccountCoinBalanceResponse :
type V5GetAccountCoinBalanceResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAccountCoinBalanceResult `json:"result"`
}

// V5GetAccountCoinBalanceResult :
type V5GetAccountCoinBalanceResult struct {
	AccountType AccountTypeV5                  `json:"accountType"`
	BizType     int                            `json:"bizType"`
	AccountID   string                         `json:"accountId"`
	MemberID    string                         `json:"memberId"`
	Balance     V5GetAccountCoinBalanceBalance `json:"balance"`
}

// V5GetAccountCoinBalanceBalance :
type V5GetAccountCoinBalanceBalance struct {
	Coin                  Coin   `json:"coin"`
	WalletBalance         string `json:"walletBalance"`
	TransferBalance       string `json:"transferBalance"`
	Bonus                 string `json:"bonus"`
	TransferSafeAmount    string `json:"transferSafeAmount"`    // Empty if not requested
	LTVTransferSafeAmount string `json:"ltvTransferSafeAmount"` // Empty if not requested
}

// GetAccountCoinBalance : Get Single Coin Balance
func (s *V5AssetService) GetAccountCoinBalance(param V5GetAccountCoinBalanceParam) (*V5GetAccountCoinBalanceResponse, error) {
	var res V5GetAccountCoinBalanceResponse

	if err := param.validate(); err != nil {
		return nil, fmt.Errorf("validate param: %w", err)
	}

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/transfer/query-account-coin-balance", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSubMemberIDsResponse :
type V5GetSubMemberIDsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSubMemberIDsResult `json:"result"`
}

// V5GetSubMemberIDsResult :
type V5GetSubMemberIDsResult struct {
	SubMemberIDs             []string `json:"subMemberIds"`             // All sub UIDs under the main UID
	TransferableSubMemberIDs []string `json:"transferableSubMemberIds"` // All sub UIDs that have universal transfer enabled
}

// GetSubMemberIDs : Get Sub UID
// It works with the API key of the master UID only and returns up to 2000 sub accounts.
func (s *V5AssetService) GetSubMemberIDs() (*V5GetSubMemberIDsResponse, error) {
	var res V5GetSubMemberIDsResponse

	if err := s.client.getV5Privately("/v5/asset/transfer/query-sub-member-list", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetTransferableCoinsParam :
type V5GetTransferableCoinsParam struct {
	FromAccountType AccountTypeV5 `url:"fromAccountType"`
	ToAccountType   AccountTypeV5 `url:"toAccountType"`
}

// V5GetTransferableCoinsResponse :
type V5GetTransferableCoinsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetTransferableCoinsResult `json:"result"`
}

// V5GetTransferableCoinsResult :
type V5GetTransferableCoinsResult struct {
	List []Coin `json:"list"`
}

// GetTransferableCoins : Get Transferable Coin
func (s *V5AssetService) GetTransferableCoins(param V5GetTransferableCoinsParam) (*V5GetTransferableCoinsResponse, error) {
	var res V5GetTransferableCoinsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/transfer/query-transfer-coin-list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5CancelWithdrawalParam :
type V5CancelWithdrawalParam struct {
	ID string `json:"id"` // WithdrawID of Withdraw or GetWithdrawalRecords
}

// V5CancelWithdrawalResponse :
type V5CancelWithdrawalResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5CancelWithdrawalResult `json:"result"`
}

// V5CancelWithdrawalResult :
type V5CancelWithdrawalResult struct {
	Status int `json:"status"` // 1: success, 0: fail
}

// CancelWithdrawal : Cancel Withdrawal
func (s *V5AssetService) CancelWithdrawal(param V5CancelWithdrawalParam) (*V5CancelWithdrawalResponse, error) {
	var res V5CancelWithdrawalResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/withdraw/cancel", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetWithdrawalAddressesParam :
type V5GetWithdrawalAddressesParam struct {
	Coin        *string `url:"coin,omitempty"` // "baseCoin" means a universal address
	Chain       *string `url:"chain,omitempty"`
	AddressType *int    `url:"addressType,omitempty"` // 0: on-chain, 1: internal transfer, 2: both
	Limit       *int    `url:"limit,omitempty"`       // Limit for data size per page. [1, 50]. Default: 50
	Cursor      *string `url:"cursor,omitempty"`
}

// V5GetWithdrawalAddressesResponse :
type V5GetWithdrawalAddressesResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetWithdrawalAddressesResult `json:"result"`
}

// V5GetWithdrawalAddressesResult :
type V5GetWithdrawalAddressesResult struct {
	Rows           []V5GetWithdrawalAddressesRow `json:"rows"`
	NextPageCursor string                        `json:"nextPageCursor"`
}

// V5GetWithdrawalAddressesRow :
type V5GetWithdrawalAddressesRow struct {
	Coin        string `json:"coin"` // "baseCoin" means a universal address
	Chain       string `json:"chain"`
	Address     string `json:"address"`
	Tag         string `json:"tag"` // Address tag
	Remark      string `json:"remark"`
	Status      int    `json:"status"`      // 0: normal, 1: a new address, withdrawals are prohibited for 24 hours
	AddressType int    `json:"addressType"` // 0: on-chain, 1: internal transfer, 2: both
	Verified    int    `json:"verified"`    // 0: unverified, 1: verified
	CreatedAt   string `json:"createdAt"`   // Timestamp in seconds
}

// GetWithdrawalAddresses : Get Withdrawal Address List
// The API key must have the withdrawal permission.
func (s *V5AssetService) GetWithdrawalAddresses(param V5GetWithdrawalAddressesParam) (*V5GetWithdrawalAddressesResponse, error) {
	var res V5GetWithdrawalAddressesResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/withdraw/query-address", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetVASPsResponse :
type V5GetVASPsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetVASPsResult `json:"result"`
}

// V5GetVASPsResult :
type V5GetVASPsResult struct {
	VASPs []V5VASP `json:"vasp"` // Exchange entity info
}

// V5VASP :
type V5VASP struct {
	VASPEntityID string `json:"vaspEntityId"` // Receiver platform ID. Use "others" for the exchanges out of the list
	VASPName     string `json:"vaspName"`     // Receiver platform name
}

// GetVASPs : Get available VASPs
func (s *V5AssetService) GetVASPs() (*V5GetVASPsResponse, error) {
	var res V5GetVASPsResponse

	if err := s.client.getV5Privately("/v5/asset/withdraw/vasp/list", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetWithdrawableAmountParam :
type V5GetWithdrawableAmountParam struct {
	Coin Coin `url:"coin"`
}

// V5GetWithdrawableAmountResponse :
type V5GetWithdrawableAmountResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetWithdrawableAmountResult `json:"result"`
}

// V5GetWithdrawableAmountResult :
type V5GetWithdrawableAmountResult struct {
	LimitAmountUSD     string                `json:"limitAmountUsd"` // Frozen amount in USD, because of the withdrawal risk control
	WithdrawableAmount V5WithdrawableAmounts `json:"withdrawableAmount"`
}

// V5WithdrawableAmounts :
type V5WithdrawableAmounts struct {
	Spot *V5WithdrawableAmount `json:"SPOT,omitempty"` // nil if there is no spot wallet
	Fund *V5WithdrawableAmount `json:"FUND,omitempty"` // Funding wallet
	UTA  *V5WithdrawableAmount `json:"UTA,omitempty"`  // Unified wallet
	Earn *V5WithdrawableAmount `json:"EARN,omitempty"` // nil if the coin cannot be withdrawn from the earn account
}

// V5WithdrawableAmount :
type V5WithdrawableAmount struct {
	Coin               Coin   `json:"coin"`
	WithdrawableAmount string `json:"withdrawableAmount"` // Amount that can be withdrawn right now
	AvailableBalance   string `json:"availableBalance"`
}

// GetWithdrawableAmount : Get Withdrawable Amount
func (s *V5AssetService) GetWithdrawableAmount(param V5GetWithdrawableAmountParam) (*V5GetWithdrawableAmountResponse, error) {
	var res V5GetWithdrawableAmountResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/withdraw/withdrawable-amount", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetConvertCoinsParam :
type V5GetConvertCoinsParam struct {
	AccountType ConvertAccountTypeV5 `url:"accountType"`

	Coin *Coin `url:"coin,omitempty"` // Coin to sell, for side 1 only
	Side *int  `url:"side,omitempty"` // 0: coins to sell, 1: coins to buy
}

// V5GetConvertCoinsResponse :
type V5GetConvertCoinsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetConvertCoinsResult `json:"result"`
}

// V5GetConvertCoinsResult :
type V5GetConvertCoinsResult struct {
	Coins []V5GetConvertCoinsItem `json:"coins"` // Coin spec
}

// V5GetConvertCoinsItem :
type V5GetConvertCoinsItem struct {
	Coin               Coin   `json:"coin"`
	FullName           string `json:"fullName"`
	Icon               string `json:"icon"`               // URL
	IconNight          string `json:"iconNight"`          // URL
	AccuracyLength     int    `json:"accuracyLength"`     // Coin precision
	CoinType           string `json:"coinType"`           // crypto
	Balance            string `json:"balance"`            // For the exact amount that can be converted set side 1 and coin
	UBalance           string `json:"uBalance"`           // Balance in USDT
	SingleFromMinLimit string `json:"singleFromMinLimit"` // Minimum amount to sell in one conversion
	SingleFromMaxLimit string `json:"singleFromMaxLimit"` // Maximum amount to sell in one conversion
	DisableFrom        bool   `json:"disableFrom"`        // true: the coin cannot be sold
	DisableTo          bool   `json:"disableTo"`          // true: the coin cannot be bought
	TimePeriod         int    `json:"timePeriod"`         // Reserved field
	SingleToMinLimit   string `json:"singleToMinLimit"`   // Reserved field
	SingleToMaxLimit   string `json:"singleToMaxLimit"`   // Reserved field
	DailyFromMinLimit  string `json:"dailyFromMinLimit"`  // Reserved field
	DailyFromMaxLimit  string `json:"dailyFromMaxLimit"`  // Reserved field
	DailyToMinLimit    string `json:"dailyToMinLimit"`    // Reserved field
	DailyToMaxLimit    string `json:"dailyToMaxLimit"`    // Reserved field
}

// GetConvertCoins : Get Convert Coin List
func (s *V5AssetService) GetConvertCoins(param V5GetConvertCoinsParam) (*V5GetConvertCoinsResponse, error) {
	var res V5GetConvertCoinsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/exchange/query-coin-list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RequestConvertQuoteParam :
type V5RequestConvertQuoteParam struct {
	AccountType   ConvertAccountTypeV5 `json:"accountType"`
	FromCoin      Coin                 `json:"fromCoin"`      // Coin to sell
	ToCoin        Coin                 `json:"toCoin"`        // Coin to buy
	RequestCoin   Coin                 `json:"requestCoin"`   // Same as FromCoin
	RequestAmount string               `json:"requestAmount"` // Amount to sell

	FromCoinType *string `json:"fromCoinType,omitempty"` // crypto
	ToCoinType   *string `json:"toCoinType,omitempty"`   // crypto
	ParamType    *string `json:"paramType,omitempty"`    // opFrom, for API brokers
	ParamValue   *string `json:"paramValue,omitempty"`   // Broker ID, for API brokers
	RequestID    *string `json:"requestId,omitempty"`    // Customised ID, up to 36 characters
}

// V5RequestConvertQuoteResponse :
type V5RequestConvertQuoteResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5RequestConvertQuoteResult `json:"result"`
}

// V5RequestConvertQuoteResult :
type V5RequestConvertQuoteResult struct {
	QuoteTxID    string        `json:"quoteTxId"`
	ExchangeRate string        `json:"exchangeRate"`
	FromCoin     Coin          `json:"fromCoin"`     // Coin to sell
	FromCoinType string        `json:"fromCoinType"` // crypto
	ToCoin       Coin          `json:"toCoin"`       // Coin to buy
	ToCoinType   string        `json:"toCoinType"`   // crypto
	FromAmount   string        `json:"fromAmount"`   // Amount to sell
	ToAmount     string        `json:"toAmount"`     // Amount to buy
	ExpiredTime  string        `json:"expiredTime"`  // Timestamp (ms). A quote lives for 15 seconds
	RequestID    string        `json:"requestId"`    // Customised ID, up to 36 characters
	ExtTaxAndFee []interface{} `json:"extTaxAndFee"` // Reserved field
}

// RequestConvertQuote : Request a Quote
func (s *V5AssetService) RequestConvertQuote(param V5RequestConvertQuoteParam) (*V5RequestConvertQuoteResponse, error) {
	var res V5RequestConvertQuoteResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/exchange/quote-apply", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5ConfirmConvertQuoteParam :
type V5ConfirmConvertQuoteParam struct {
	QuoteTxID string `json:"quoteTxId"`
}

// V5ConfirmConvertQuoteResponse :
type V5ConfirmConvertQuoteResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5ConfirmConvertQuoteResult `json:"result"`
}

// V5ConfirmConvertQuoteResult :
type V5ConfirmConvertQuoteResult struct {
	QuoteTxID      string          `json:"quoteTxId"`
	ExchangeStatus ConvertStatusV5 `json:"exchangeStatus"`
}

// ConfirmConvertQuote : Confirm a Quote
// The conversion is asynchronous, check the final status with GetConvertStatus.
func (s *V5AssetService) ConfirmConvertQuote(param V5ConfirmConvertQuoteParam) (*V5ConfirmConvertQuoteResponse, error) {
	var res V5ConfirmConvertQuoteResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/exchange/convert-execute", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetConvertStatusParam :
type V5GetConvertStatusParam struct {
	QuoteTxID   string               `url:"quoteTxId"`
	AccountType ConvertAccountTypeV5 `url:"accountType"`
}

// V5GetConvertStatusResponse :
type V5GetConvertStatusResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetConvertStatusResult `json:"result"`
}

// V5GetConvertStatusResult :
type V5GetConvertStatusResult struct {
	Result V5ConvertRecord `json:"result"`
}

// V5ConvertRecord :
type V5ConvertRecord struct {
	AccountType    ConvertAccountTypeV5 `json:"accountType"`
	ExchangeTxID   string               `json:"exchangeTxId"` // Same as quoteTxId
	UserID         string               `json:"userId"`
	FromCoin       Coin                 `json:"fromCoin"`
	FromCoinType   string               `json:"fromCoinType"` // crypto
	ToCoin         Coin                 `json:"toCoin"`
	ToCoinType     string               `json:"toCoinType"` // crypto
	FromAmount     string               `json:"fromAmount"` // Sold amount
	ToAmount       string               `json:"toAmount"`   // Bought amount
	ExchangeStatus ConvertStatusV5      `json:"exchangeStatus"`
	ExtInfo        interface{}          `json:"extInfo"`
	ConvertRate    string               `json:"convertRate"` // Exchange rate
	CreatedAt      string               `json:"createdAt"`   // Timestamp (ms)
}

// GetConvertStatus : Get Convert Status
func (s *V5AssetService) GetConvertStatus(param V5GetConvertStatusParam) (*V5GetConvertStatusResponse, error) {
	var res V5GetConvertStatusResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/exchange/convert-result-query", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetConvertHistoryParam :
type V5GetConvertHistoryParam struct {
	AccountType []ConvertAccountTypeV5 `url:"accountType,comma,omitempty"`
	Index       *int                   `url:"index,omitempty"` // Page number, from 1
	Limit       *int                   `url:"limit,omitempty"` // Up to 100. Default: 20
}

// V5GetConvertHistoryResponse :
type V5GetConvertHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetConvertHistoryResult `json:"result"`
}

// V5GetConvertHistoryResult :
type V5GetConvertHistoryResult struct {
	List []V5ConvertRecord `json:"list"` // Array of quotes
}

// GetConvertHistory : Get Convert History
func (s *V5AssetService) GetConvertHistory(param V5GetConvertHistoryParam) (*V5GetConvertHistoryResponse, error) {
	var res V5GetConvertHistoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/exchange/query-convert-history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetCoinExchangeRecordsParam :
type V5GetCoinExchangeRecordsParam struct {
	FromCoin *Coin   `url:"fromCoin,omitempty"`
	ToCoin   *Coin   `url:"toCoin,omitempty"`
	Limit    *int    `url:"limit,omitempty"` // Limit for data size per page. [1, 50]. Default: 10
	Cursor   *string `url:"cursor,omitempty"`
}

// V5GetCoinExchangeRecordsResponse :
type V5GetCoinExchangeRecordsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetCoinExchangeRecordsResult `json:"result"`
}

// V5GetCoinExchangeRecordsResult :
type V5GetCoinExchangeRecordsResult struct {
	NextPageCursor string                         `json:"nextPageCursor"` // Refer to the cursor request parameter
	OrderBody      []V5GetCoinExchangeRecordsItem `json:"orderBody"`
}

// V5GetCoinExchangeRecordsItem :
type V5GetCoinExchangeRecordsItem struct {
	FromCoin     Coin   `json:"fromCoin"`
	FromAmount   string `json:"fromAmount"`
	ToCoin       Coin   `json:"toCoin"`
	ToAmount     string `json:"toAmount"`
	ExchangeRate string `json:"exchangeRate"`
	CreatedTime  string `json:"createdTime"`  // Timestamp in seconds
	ExchangeTxID string `json:"exchangeTxId"` // Exchange transaction ID
}

// GetCoinExchangeRecords : Get Coin Exchange Records
func (s *V5AssetService) GetCoinExchangeRecords(param V5GetCoinExchangeRecordsParam) (*V5GetCoinExchangeRecordsResponse, error) {
	var res V5GetCoinExchangeRecordsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/exchange/order-record", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSmallBalanceCoinsParam :
type V5GetSmallBalanceCoinsParam struct {
	AccountType ConvertAccountTypeV5 `url:"accountType"` // eb_convert_uta only

	FromCoin *Coin `url:"fromCoin,omitempty"`
}

// V5GetSmallBalanceCoinsResponse :
type V5GetSmallBalanceCoinsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSmallBalanceCoinsResult `json:"result"`
}

// V5GetSmallBalanceCoinsResult :
type V5GetSmallBalanceCoinsResult struct {
	SmallAssetCoins []V5SmallBalanceCoin `json:"smallAssetCoins"` // Small balance info
	SupportToCoins  []Coin               `json:"supportToCoins"`
}

// V5SmallBalanceCoin :
type V5SmallBalanceCoin struct {
	FromCoin         Coin                  `json:"fromCoin"`
	SupportConvert   int                   `json:"supportConvert"` // 1: supported, 2: not supported
	AvailableBalance string                `json:"availableBalance"`
	BaseValue        string                `json:"baseValue"`    // Value in USDT
	ToAmount         string                `json:"toAmount"`     // Empty in GetSmallBalanceCoins
	ExchangeRate     string                `json:"exchangeRate"` // Empty in GetSmallBalanceCoins
	FeeInfo          *V5SmallBalanceFee    `json:"feeInfo"`      // nil in GetSmallBalanceCoins
	TaxFeeInfo       *V5SmallBalanceTaxFee `json:"taxFeeInfo"`   // nil in GetSmallBalanceCoins
	ToCoin           Coin                  `json:"toCoin"`
}

// GetSmallBalanceCoins : Get Small Balance Coins
// It returns the coins with a value of less than 10 USDT. The API key must have the convert permission.
func (s *V5AssetService) GetSmallBalanceCoins(param V5GetSmallBalanceCoinsParam) (*V5GetSmallBalanceCoinsResponse, error) {
	var res V5GetSmallBalanceCoinsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/covert/small-balance-list", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5RequestSmallBalanceQuoteParam :
type V5RequestSmallBalanceQuoteParam struct {
	AccountType  ConvertAccountTypeV5 `json:"accountType"`  // eb_convert_uta only
	FromCoinList []Coin               `json:"fromCoinList"` // Up to 20 coins
	ToCoin       Coin                 `json:"toCoin"`       // MNT, USDT, USDC
}

// V5RequestSmallBalanceQuoteResponse :
type V5RequestSmallBalanceQuoteResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5RequestSmallBalanceQuoteResult `json:"result"`
}

// V5RequestSmallBalanceQuoteResult :
type V5RequestSmallBalanceQuoteResult struct {
	QuoteID string                           `json:"quoteId"`
	Detail  V5RequestSmallBalanceQuoteDetail `json:"result"`
}

// V5RequestSmallBalanceQuoteDetail :
type V5RequestSmallBalanceQuoteDetail struct {
	QuoteCreateTime string               `json:"quoteCreateTime"` // Timestamp (ms)
	QuoteExpireTime string               `json:"quoteExpireTime"` // Timestamp (ms). A quote lives for 30 seconds
	ExchangeCoins   []V5SmallBalanceCoin `json:"exchangeCoins"`   // Quote details
	TotalFeeInfo    V5SmallBalanceFee    `json:"totalFeeInfo"`    // Total exchange fee details
	TotalTaxFeeInfo V5SmallBalanceTaxFee `json:"totalTaxFeeInfo"`
}

// V5SmallBalanceFee :
type V5SmallBalanceFee struct {
	FeeCoin Coin   `json:"feeCoin"`
	Amount  string `json:"amount"`
	FeeRate string `json:"feeRate"`
}

// V5SmallBalanceTaxFee :
type V5SmallBalanceTaxFee struct {
	TotalAmount string        `json:"totalAmount"`
	FeeCoin     Coin          `json:"feeCoin"`
	TaxFeeItems []interface{} `json:"taxFeeItems"`
}

// RequestSmallBalanceQuote : Request a Quote
func (s *V5AssetService) RequestSmallBalanceQuote(param V5RequestSmallBalanceQuoteParam) (*V5RequestSmallBalanceQuoteResponse, error) {
	var res V5RequestSmallBalanceQuoteResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/covert/get-quote", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5ConfirmSmallBalanceQuoteParam :
type V5ConfirmSmallBalanceQuoteParam struct {
	QuoteID string `json:"quoteId"` // QuoteID of RequestSmallBalanceQuote
}

// V5ConfirmSmallBalanceQuoteResponse :
type V5ConfirmSmallBalanceQuoteResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5ConfirmSmallBalanceQuoteResult `json:"result"`
}

// V5ConfirmSmallBalanceQuoteResult :
type V5ConfirmSmallBalanceQuoteResult struct {
	QuoteID      string          `json:"quoteId"`      // QuoteID of RequestSmallBalanceQuote
	ExchangeTxID string          `json:"exchangeTxId"` // Same as quoteId
	SubmitTime   string          `json:"submitTime"`   // Timestamp (ms)
	Status       ConvertStatusV5 `json:"status"`
	Msg          string          `json:"msg"`
}

// ConfirmSmallBalanceQuote : Confirm a Quote
// The conversion is asynchronous, check the final status with GetSmallBalanceHistory.
func (s *V5AssetService) ConfirmSmallBalanceQuote(param V5ConfirmSmallBalanceQuoteParam) (*V5ConfirmSmallBalanceQuoteResponse, error) {
	var res V5ConfirmSmallBalanceQuoteResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/asset/covert/small-balance-execute", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetSmallBalanceHistoryParam :
type V5GetSmallBalanceHistoryParam struct {
	AccountType *ConvertAccountTypeV5 `url:"accountType,omitempty"`
	QuoteID     *string               `url:"quoteId,omitempty"`   // It has priority over the other parameters
	StartTime   *int64                `url:"startTime,omitempty"` // The start timestamp (ms)
	EndTime     *int64                `url:"endTime,omitempty"`   // The end timestamp (ms)
	Cursor      *int                  `url:"cursor,omitempty"`    // Page number
	Size        *int                  `url:"size,omitempty"`      // Page size. Up to 100. Default: 50
}

// V5GetSmallBalanceHistoryResponse :
type V5GetSmallBalanceHistoryResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetSmallBalanceHistoryResult `json:"result"`
}

// V5GetSmallBalanceHistoryResult :
type V5GetSmallBalanceHistoryResult struct {
	Cursor     string                         `json:"cursor"`     // Page number
	Size       string                         `json:"size"`       // Page size. Up to 100. Default: 50
	LastPage   string                         `json:"lastPage"`   // Last page number
	TotalCount string                         `json:"totalCount"` // Total number of records
	Records    []V5GetSmallBalanceHistoryItem `json:"records"`
}

// V5GetSmallBalanceHistoryItem :
type V5GetSmallBalanceHistoryItem struct {
	AccountType     ConvertAccountTypeV5              `json:"accountType"`
	ExchangeTxID    string                            `json:"exchangeTxId"` // Exchange transaction ID
	ToCoin          Coin                              `json:"toCoin"`
	ToAmount        string                            `json:"toAmount"` // Received amount
	SubRecords      []V5GetSmallBalanceHistorySubItem `json:"subRecords"`
	Status          ConvertStatusV5                   `json:"status"`
	CreatedAt       string                            `json:"createdAt"`      // Timestamp (ms)
	ExchangeSource  string                            `json:"exchangeSource"` // small_asset_uta, small_asset_funding
	FeeCoin         Coin                              `json:"feeCoin"`
	TotalFeeAmount  string                            `json:"totalFeeAmount"` // Total exchange fee amount
	TotalTaxFeeInfo V5SmallBalanceTaxFee              `json:"totalTaxFeeInfo"`
}

// V5GetSmallBalanceHistorySubItem :
type V5GetSmallBalanceHistorySubItem struct {
	FromCoin   Coin                 `json:"fromCoin"`
	FromAmount string               `json:"fromAmount"` // Source currency amount
	ToCoin     Coin                 `json:"toCoin"`
	ToAmount   string               `json:"toAmount"` // Received amount
	FeeCoin    Coin                 `json:"feeCoin"`
	FeeAmount  string               `json:"feeAmount"` // Exchange fee
	Status     ConvertStatusV5      `json:"status"`
	TaxFeeInfo V5SmallBalanceTaxFee `json:"taxFeeInfo"`
}

// GetSmallBalanceHistory : Get Exchange History
func (s *V5AssetService) GetSmallBalanceHistory(param V5GetSmallBalanceHistoryParam) (*V5GetSmallBalanceHistoryResponse, error) {
	var res V5GetSmallBalanceHistoryResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/asset/covert/small-balance-history", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
