package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v5DocsDir is a git submodule. The test is skipped when it is not checked out.
const v5DocsDir = "docs/bybit/docs/v5"

// v5DocExamples lists the pages of the official documentation whose response examples are decoded into the types of
// this package. A field that is in an example but not in the type fails the test.
var v5DocExamples = []struct {
	page string
	resp interface{}
	// reshaped is for types that turn arrays into objects, so that the decoded value cannot be compared with the example
	reshaped bool
	// ignore lists the fields that are left out on purpose, by their path without indexes
	ignore []string
}{
	{page: "market/kline", resp: V5GetKlineResponse{}, reshaped: true},
	{page: "market/mark-kline", resp: V5GetMarkPriceKlineResponse{}, reshaped: true},
	{page: "market/index-kline", resp: V5GetIndexPriceKlineResponse{}, reshaped: true},
	{page: "market/premium-index-kline", resp: V5GetPremiumIndexPriceKlineResponse{}, reshaped: true},
	{page: "market/instrument", resp: V5GetInstrumentsInfoResponse{}},
	{page: "market/orderbook", resp: V5GetOrderbookResponse{}, reshaped: true},
	{page: "market/tickers", resp: V5GetTickersResponse{}},
	{page: "market/history-fund-rate", resp: V5GetFundingRateHistoryResponse{}},
	{page: "market/recent-trade", resp: V5GetPublicTradingHistoryResponse{}},
	{page: "market/open-interest", resp: V5GetOpenInterestResponse{}},
	{page: "market/iv", resp: V5GetHistoricalVolatilityResponse{}, reshaped: true},
	{page: "market/insurance", resp: V5GetInsuranceResponse{}},
	{page: "market/risk-limit", resp: V5GetRiskLimitResponse{}},

	{page: "order/create-order", resp: V5CreateOrderResponse{}},
	{page: "order/amend-order", resp: V5AmendOrderResponse{}},
	{page: "order/cancel-order", resp: V5CancelOrderResponse{}},
	{page: "order/open-order", resp: V5GetOrdersResponse{}},
	{page: "order/order-list", resp: V5GetOrdersResponse{}},
	{page: "order/cancel-all", resp: V5CancelAllOrdersResponse{}},
	{page: "order/execution", resp: V5GetExecutionListResponse{}},

	// a typo in the example, the field is mmrSysUpdatedTime
	{page: "position/position", resp: V5GetPositionInfoResponse{}, ignore: []string{"result.list.mmrSysUpdateTime"}},
	{page: "position/leverage", resp: V5SetLeverageResponse{}},
	{page: "position/trading-stop", resp: V5SetTradingStopResponse{}},
	{page: "position/position-mode", resp: V5SwitchPositionModeResponse{}},
	{page: "position/close-pnl", resp: V5GetClosedPnLResponse{}},
	{page: "abandon/tpsl-mode", resp: V5SetTpSlModeResponse{}},
	{page: "abandon/cross-isolate", resp: V5SwitchPositionMarginModeResponse{}},
	{page: "abandon/set-risk-limit", resp: V5SetRiskLimitResponse{}},

	{page: "account/wallet-balance", resp: V5GetWalletBalanceResponse{}},
	{page: "account/set-collateral", resp: V5SetCollateralCoinResponse{}},
	{page: "account/batch-set-collateral", resp: V5BatchSetCollateralCoinResponse{}},
	{page: "account/collateral-info", resp: V5GetCollateralInfoResponse{}},
	{page: "account/account-info", resp: V5GetAccountInfoResponse{}},
	{page: "account/transaction-log", resp: V5GetTransactionLogResponse{}},
	{page: "account/fee-rate", resp: V5GetFeeRateResponse{}},

	{page: "asset/transfer/create-inter-transfer", resp: V5CreateInternalTransferResponse{}},
	{page: "asset/transfer/inter-transfer-list", resp: V5GetInternalTransferRecordsResponse{}},
	{page: "asset/transfer/unitransfer", resp: V5CreateUniversalTransferResponse{}},
	{page: "asset/transfer/unitransfer-list", resp: V5GetUniversalTransferRecordsResponse{}},
	{page: "asset/deposit/deposit-record", resp: V5GetDepositRecordsResponse{}},
	{page: "asset/deposit/sub-deposit-record", resp: V5GetSubDepositRecordsResponse{}},
	{page: "asset/deposit/internal-deposit-record", resp: V5GetInternalDepositRecordsResponse{}},
	{page: "asset/deposit/master-deposit-addr", resp: V5GetMasterDepositAddressResponse{}},
	// only in the example, the documented field is withdrawFee
	{page: "asset/withdraw/withdraw-record", resp: V5GetWithdrawalRecordsResponse{}, ignore: []string{"result.rows.fee"}},
	{page: "asset/withdraw/withdraw", resp: V5WithdrawResponse{}},
	{page: "asset/coin-info", resp: V5GetCoinInfoResponse{}},
	{page: "asset/balance/all-balance", resp: V5GetAllCoinsBalanceResponse{}},

	{page: "user/create-subuid", resp: V5CreateSubUIDResponse{}},
	{page: "user/subuid-list", resp: V5GetSubUIDListResponse{}},
	{page: "user/create-subuid-apikey", resp: V5CreateSubUIDAPIKeyResponse{}},
	// only in the example, not documented
	{page: "user/apikey-info", resp: V5APIKeyResponse{}, ignore: []string{"result.userIDInt64", "result.inviterIDInt64", "result.affiliateIDInt64"}},

	{page: "websocket/public/kline", resp: V5WebsocketPublicKlineResponse{}},
	{page: "websocket/public/orderbook", resp: V5WebsocketPublicOrderBookResponse{}, reshaped: true},
	{page: "websocket/public/ticker", resp: v5DocTicker{}},
	{page: "websocket/public/trade", resp: V5WebsocketPublicTradeResponse{}},
	{page: "websocket/private/order", resp: V5WebsocketPrivateOrderResponse{}},
	{page: "websocket/private/position", resp: V5WebsocketPrivatePositionResponse{}},
	{page: "websocket/private/execution", resp: V5WebsocketPrivateExecutionResponse{}},
	{page: "websocket/private/wallet", resp: V5WebsocketPrivateWalletResponse{}},
	{page: "websocket/public/full-ob", resp: V5WebsocketPublicFullOrderBookResponse{}, reshaped: true},
	{page: "websocket/public/all-liquidation", resp: V5WebsocketPublicAllLiquidationResponse{}},
	{page: "websocket/public/adl-alert", resp: V5WebsocketPublicAdlAlertResponse{}, reshaped: true},
	{page: "websocket/public/insurance-pool", resp: V5WebsocketPublicInsuranceResponse{}},
	{page: "websocket/public/order-price-limit", resp: V5WebsocketPublicPriceLimitResponse{}},
	{page: "websocket/private/fast-execution", resp: V5WebsocketPrivateFastExecutionResponse{}},
	{page: "websocket/private/greek", resp: V5WebsocketPrivateGreeksResponse{}},
	{page: "websocket/private/strategy", resp: V5WebsocketPrivateStrategyResponse{}},
	{page: "order/batch-place", resp: V5BatchCreateOrderResponse{}},
	{page: "order/batch-amend", resp: V5BatchAmendOrderResponse{}},
	{page: "order/batch-cancel", resp: V5BatchCancelOrderResponse{}},
	{page: "order/pre-check-order", resp: V5PreCheckOrderResponse{}},
	{page: "order/spot-borrow-quota", resp: V5GetSpotBorrowQuotaResponse{}},
	{page: "order/dcp", resp: V5SetDisconnectCancelAllResponse{}},
	{page: "position/manual-add-margin", resp: V5AddMarginResponse{}},
	{page: "position/auto-add-margin", resp: V5SetAutoAddMarginResponse{}},
	{page: "position/confirm-mmr", resp: V5ConfirmPendingMmrResponse{}},
	{page: "position/close-position", resp: V5GetClosedPositionsResponse{}},
	{page: "position/move-position", resp: V5MovePositionsResponse{}},
	{page: "position/move-position-history", resp: V5GetMoveHistoryResponse{}},
	{page: "position/batch-lvg", resp: V5GetSymbolInfoResponse{}},
	{page: "market/time", resp: V5GetServerTimeResponse{}},
	{page: "market/full-ob", resp: V5GetFullOrderbookResponse{}, reshaped: true},
	{page: "market/new-delivery-price", resp: V5GetNewDeliveryPriceResponse{}},
	{page: "market/long-short-ratio", resp: V5GetLongShortRatioResponse{}},
	{page: "market/adl-alert", resp: V5GetAdlAlertResponse{}},
	{page: "market/corporate-action", resp: V5GetCorporateActionResponse{}},
	{page: "market/fee-group-info", resp: V5GetFeeGroupInfoResponse{}},
	{page: "market/index-components", resp: V5GetIndexPriceComponentsResponse{}},
	{page: "market/instrument-summary", resp: V5GetInstrumentSummaryResponse{}},
	{page: "market/option-base-coins", resp: V5GetOptionBaseCoinsResponse{}},
	{page: "market/order-price-limit", resp: V5GetOrderPriceLimitResponse{}},
	{page: "account/set-margin-mode", resp: V5SetMarginModeResponse{}},
	{page: "account/set-spot-hedge", resp: V5SetSpotHedgingResponse{}},
	{page: "account/set-delta-mode", resp: V5SetDeltaNeutralModeResponse{}},
	{page: "account/set-price-limit", resp: V5SetPriceLimitBehaviourResponse{}},
	{page: "account/get-user-setting-config", resp: V5GetTradeBehaviourResponse{}},
	{page: "account/upgrade-unified-account", resp: V5UpgradeToUnifiedAccountProResponse{}},
	{page: "account/borrow", resp: V5BorrowResponse{}},
	{page: "account/borrow-history", resp: V5GetBorrowHistoryResponse{}},
	{page: "account/repay", resp: V5RepayResponse{}},
	{page: "account/repay-liability", resp: V5QuickRepaymentResponse{}},
	{page: "account/no-convert-repay", resp: V5RepayWithoutConversionResponse{}},
	{page: "account/set-mmp", resp: V5SetMMPResponse{}},
	{page: "account/reset-mmp", resp: V5ResetMMPResponse{}},
	{page: "account/get-mmp-state", resp: V5GetMMPStateResponse{}},
	{page: "account/dcp-info", resp: V5GetDCPInfoResponse{}},
	{page: "account/smp-group", resp: V5GetSMPGroupResponse{}},
	{page: "account/instrument", resp: V5GetAccountInstrumentsInfoResponse{}},
	{page: "account/option-asset-info", resp: V5GetOptionAssetInfoResponse{}},
	{page: "account/pay-info", resp: V5GetPayInfoResponse{}},
	{page: "account/trade-info-for-analysis", resp: V5GetTradeInfoForAnalysisResponse{}},
	{page: "account/unified-trans-amnt", resp: V5GetTransferableAmountResponse{}},
	{page: "spot-margin-uta/status", resp: V5GetSpotMarginStateResponse{}},
	{page: "spot-margin-uta/switch-mode", resp: V5SwitchSpotMarginModeResponse{}},
	{page: "spot-margin-uta/set-leverage", resp: V5SetSpotMarginLeverageResponse{}},
	{page: "spot-margin-uta/vip-margin", resp: V5GetVIPMarginDataResponse{}},
	{page: "spot-margin-uta/currency-data", resp: V5GetSpotMarginCurrencyDataResponse{}},
	{page: "spot-margin-uta/coinstate", resp: V5GetSpotMarginCoinStateResponse{}, reshaped: true},
	{page: "spot-margin-uta/tier-collateral-ratio", resp: V5GetTieredCollateralRatioResponse{}},
	{page: "spot-margin-uta/position-tiers", resp: V5GetSpotMarginPositionTiersResponse{}},
	{page: "spot-margin-uta/historical-interest", resp: V5GetHistoricalInterestRateResponse{}},
	{page: "spot-margin-uta/liability", resp: V5GetSpotMarginLiabilityResponse{}},
	{page: "spot-margin-uta/max-borrowable", resp: V5GetMaxBorrowableResponse{}},
	{page: "spot-margin-uta/repayment-available-amount", resp: V5GetRepaymentAvailableAmountResponse{}},
	{page: "spot-margin-uta/get-auto-repay-mode", resp: V5GetAutoRepayModeResponse{}},
	{page: "spot-margin-uta/set-auto-repay-mode", resp: V5SetAutoRepayModeResponse{}},
	{page: "spot-margin-uta/get-trade-auto-repay", resp: V5GetTradeAutoRepayResponse{}},
	{page: "spot-margin-uta/set-trade-auto-repay", resp: V5SetTradeAutoRepayResponse{}},
	{page: "spot-margin-uta/fixedborrow", resp: V5CreateFixedBorrowResponse{}},
	{page: "spot-margin-uta/fixedborrow-contract-info", resp: V5GetFixedBorrowContractsResponse{}},
	{page: "spot-margin-uta/fixedborrow-interest-accrued", resp: V5GetFixedBorrowPenaltyInterestResponse{}},
	{page: "spot-margin-uta/fixedborrow-order-cancel", resp: V5CancelFixedBorrowResponse{}},
	{page: "spot-margin-uta/fixedborrow-order-info", resp: V5GetFixedBorrowOrdersResponse{}},
	{page: "spot-margin-uta/fixedborrow-order-quote", resp: V5GetFixedBorrowQuotesResponse{}},
	{page: "spot-margin-uta/fixedborrow-renew", resp: V5RenewFixedBorrowResponse{}},
	{page: "spot-margin-uta/fixed-available-inventory", resp: V5GetFixedAvailableInventoryResponse{}},
	{page: "spot-margin-uta/flexible-available-inventory", resp: V5GetFlexibleAvailableInventoryResponse{}},
	{page: "asset/deposit/submit-info", resp: V5SubmitDepositOriginatorInfoResponse{}},
	{page: "asset/balance/asset-overview", resp: V5GetAssetOverviewResponse{}},
	{page: "asset/total-members-assets", resp: V5GetTotalMembersAssetsResponse{}},
	{page: "asset/portfolio-margin", resp: V5GetPortfolioMarginInfoResponse{}},
	{page: "account/coin-greeks", resp: V5GetCoinGreeksResponse{}},
	{page: "asset/fund-history", resp: V5GetFundingAccountHistoryResponse{}},
	{page: "asset/delivery", resp: V5GetDeliveryRecordResponse{}},
	{page: "asset/settlement", resp: V5GetSettlementRecordResponse{}},
	{page: "asset/deposit/set-deposit-acct", resp: V5SetDepositAccountResponse{}},
	{page: "asset/deposit/sub-deposit-addr", resp: V5GetSubDepositAddressResponse{}, reshaped: true},
	{page: "asset/balance/account-coin-balance", resp: V5GetAccountCoinBalanceResponse{}},
	{page: "asset/sub-uid-list", resp: V5GetSubMemberIDsResponse{}},
	{page: "asset/transfer/transferable-coin", resp: V5GetTransferableCoinsResponse{}},
	{page: "asset/withdraw/cancel-withdraw", resp: V5CancelWithdrawalResponse{}},
	{page: "asset/withdraw/withdraw-address", resp: V5GetWithdrawalAddressesResponse{}},
	{page: "asset/withdraw/vasp-list", resp: V5GetVASPsResponse{}},
	{page: "asset/balance/delay-amount", resp: V5GetWithdrawableAmountResponse{}},
	{page: "asset/convert/convert-coin-list", resp: V5GetConvertCoinsResponse{}},
	{page: "asset/convert/apply-quote", resp: V5RequestConvertQuoteResponse{}},
	{page: "asset/convert/confirm-quote", resp: V5ConfirmConvertQuoteResponse{}},
	{page: "asset/convert/get-convert-result", resp: V5GetConvertStatusResponse{}},
	{page: "asset/convert/get-convert-history", resp: V5GetConvertHistoryResponse{}},
	{page: "asset/exchange", resp: V5GetCoinExchangeRecordsResponse{}},
	{page: "asset/convert-small-balance/small-balanc-coins", resp: V5GetSmallBalanceCoinsResponse{}},
	{page: "asset/convert-small-balance/request-quote", resp: V5RequestSmallBalanceQuoteResponse{}},
	{page: "asset/convert-small-balance/confirm-quote", resp: V5ConfirmSmallBalanceQuoteResponse{}},
	{page: "asset/convert-small-balance/exchange-history", resp: V5GetSmallBalanceHistoryResponse{}},
	{page: "user/modify-master-apikey", resp: V5UpdateAPIKeyResponse{}},
	{page: "user/modify-sub-apikey", resp: V5UpdateSubUIDAPIKeyResponse{}},
	{page: "user/rm-master-apikey", resp: V5DeleteAPIKeyResponse{}},
	{page: "user/rm-sub-apikey", resp: V5DeleteSubUIDAPIKeyResponse{}},
	{page: "user/list-sub-apikeys", resp: V5GetSubUIDAPIKeysResponse{}},
	{page: "user/page-subuid", resp: V5GetSubMembersResponse{}},
	{page: "user/fund-subuid-list", resp: V5GetEscrowSubMembersResponse{}},
	{page: "user/rm-subuid", resp: V5DeleteSubUIDResponse{}},
	{page: "user/froze-subuid", resp: V5FreezeSubUIDResponse{}},
	{page: "user/wallet-type", resp: V5GetMemberTypeResponse{}},
	{page: "user/sign-agreement", resp: V5SignAgreementResponse{}},
	{page: "user/referral-code", resp: V5GetReferralCodesResponse{}},
	{page: "user/friend-referral", resp: V5GetFriendReferralsResponse{}},
	{page: "affiliate/affiliate-info", resp: V5GetAffiliateUserInfoResponse{}},
	{page: "rate-limit/rules-for-pros/apilimit-set", resp: V5SetRateLimitResponse{}},
	{page: "rate-limit/rules-for-pros/apilimit-query", resp: V5GetRateLimitResponse{}},
	{page: "rate-limit/rules-for-pros/apilimit-query-all", resp: V5GetAllRateLimitsResponse{}},
	{page: "rate-limit/rules-for-pros/apilimit-query-cap", resp: V5GetRateLimitCapResponse{}},
	{page: "announcement", resp: V5GetAnnouncementsResponse{}},
	{page: "pre-upgrade/order-list", resp: V5GetPreUpgradeOrderHistoryResponse{}},
	{page: "pre-upgrade/execution", resp: V5GetPreUpgradeExecutionListResponse{}},
	{page: "pre-upgrade/close-pnl", resp: V5GetPreUpgradeClosedPnLResponse{}},
	{page: "pre-upgrade/transaction-log", resp: V5GetPreUpgradeTransactionLogResponse{}},
	{page: "pre-upgrade/delivery", resp: V5GetPreUpgradeDeliveryRecordResponse{}},
	{page: "pre-upgrade/settlement", resp: V5GetPreUpgradeSettlementRecordResponse{}},
}

// v5DocTicker chooses the ticker type by the symbol of an example, as the messages have no category.
type v5DocTicker struct {
	Topic     string      `json:"topic"`
	Type      string      `json:"type"`
	TimeStamp int64       `json:"ts"`
	CrossSeq  int64       `json:"cs"`
	ID        string      `json:"id"`
	Data      interface{} `json:"data"`
}

func (r *v5DocTicker) UnmarshalJSON(data []byte) error {
	var resp V5WebsocketPublicTickerResponse
	var symbol struct {
		Topic string `json:"topic"`
		Data  struct {
			UsdIndexPrice *string `json:"usdIndexPrice"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &symbol); err != nil {
		return err
	}
	switch {
	case strings.Count(symbol.Topic, "-") > 1:
		resp.Data.category = CategoryV5Option
	case symbol.Data.UsdIndexPrice != nil:
		resp.Data.category = CategoryV5Spot
	default:
		resp.Data.category = CategoryV5Linear
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return err
	}
	*r = v5DocTicker{Topic: resp.Topic, Type: resp.Type, TimeStamp: resp.TimeStamp, CrossSeq: resp.CrossSeq, ID: resp.ID}
	switch resp.Data.category {
	case CategoryV5Option:
		r.Data = resp.Data.Option
	case CategoryV5Spot:
		r.Data = resp.Data.Spot
	default:
		r.Data = resp.Data.LinearInverse
	}
	return nil
}

func TestV5DocsExamples(t *testing.T) {
	if _, err := os.Stat(filepath.Join(v5DocsDir, "intro.mdx")); err != nil {
		t.Skip("the documentation submodule is not checked out, run: git submodule update --init")
	}

	for _, tt := range v5DocExamples {
		t.Run(tt.page, func(t *testing.T) {
			examples := readV5DocExamples(t, tt.page)
			require.NotEmpty(t, examples)

			for i, example := range examples {
				// The original example must decode as is.
				resp := reflect.New(reflect.TypeOf(tt.resp)).Interface()
				require.NoError(t, json.Unmarshal(marshalJSON(t, example), resp), "example %d", i)
				if tt.reshaped {
					continue
				}

				// Then the empty values are filled in: omitempty would drop them, and they would look like lost fields.
				filled := fillEmptyJSON(example)
				resp = reflect.New(reflect.TypeOf(tt.resp)).Interface()
				if err := json.Unmarshal(marshalJSON(t, filled), resp); err != nil {
					filled = example
					resp = reflect.New(reflect.TypeOf(tt.resp)).Interface()
					require.NoError(t, json.Unmarshal(marshalJSON(t, filled), resp))
				}

				var got interface{}
				require.NoError(t, json.Unmarshal(marshalJSON(t, flattenV5Result(t, resp)), &got))

				var lost []string
				diffJSON("", filled, got, &lost)
				lost = removeIgnored(lost, tt.ignore)
				assert.Empty(t, lost, "example %d", i)
			}
		})
	}
}

var (
	docSection     = regexp.MustCompile(`(?m)^#{2,4} `)
	docJSONFence   = regexp.MustCompile("(?s)```json[^\n]*\n(.*?)```")
	docLineComment = regexp.MustCompile(`(?m)(^|[\s,\[{])//.*$`)
	docLabel       = regexp.MustCompile(`(?m)^\s*[A-Za-z][A-Za-z ]*$`)
	docEllipsis    = regexp.MustCompile(`(?m)^\s*\.{3,},?\s*$|\.{3,}\s*$|(\],)\.{3}(\[)`)
	docLastComma   = regexp.MustCompile(`,(\s*[\]}])`)
)

// readV5DocExamples returns the JSON documents of the response examples of a page.
func readV5DocExamples(t *testing.T, page string) (examples []map[string]interface{}) {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(v5DocsDir, page+".mdx"))
	require.NoError(t, err)

	for _, section := range docSection.Split(string(content), -1) {
		title, body, _ := strings.Cut(section, "\n")
		if !strings.HasPrefix(title, "Response Example") && !strings.HasPrefix(title, "Stream Example") {
			continue
		}
		for _, fence := range docJSONFence.FindAllStringSubmatch(body, -1) {
			source := docLineComment.ReplaceAllString(fence[1], "$1")
			source = docLabel.ReplaceAllString(source, "")
			source = docEllipsis.ReplaceAllString(source, "$1$2")
			source = docLastComma.ReplaceAllString(source, "$1")
			source = strings.ReplaceAll(source, "，", ",") // full-width comma
			decoder := json.NewDecoder(strings.NewReader(source))
			for {
				var example map[string]interface{}
				if err := decoder.Decode(&example); errors.Is(err, io.EOF) {
					break
				} else {
					require.NoError(t, err, "invalid example in the documentation")
				}
				examples = append(examples, example)
			}
		}
	}
	return examples
}

// flattenV5Result merges the pointers of a result whose shape depends on the category, such as LinearInverse and Spot,
// back into one object.
func flattenV5Result(t *testing.T, resp interface{}) interface{} {
	t.Helper()

	field := reflect.ValueOf(resp).Elem().FieldByName("Result")
	if !field.IsValid() || field.Kind() != reflect.Struct || field.NumField() == 0 {
		return resp
	}
	merged := map[string]interface{}{}
	for i := 0; i < field.NumField(); i++ {
		if field.Field(i).Kind() != reflect.Pointer || field.Type().Field(i).Tag.Get("json") != "" {
			return resp
		}
		if !field.Field(i).IsNil() {
			require.NoError(t, json.Unmarshal(marshalJSON(t, field.Field(i).Interface()), &merged))
		}
	}
	return map[string]interface{}{"result": merged}
}

// fillEmptyJSON returns a copy of a JSON value without empty strings, zeros and false.
func fillEmptyJSON(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		filled := make(map[string]interface{}, len(v))
		for key, item := range v {
			filled[key] = fillEmptyJSON(item)
		}
		return filled
	case []interface{}:
		filled := make([]interface{}, len(v))
		for i, item := range v {
			filled[i] = fillEmptyJSON(item)
		}
		return filled
	case string:
		if v == "" {
			return "1"
		}
	case float64:
		if v == 0 {
			return float64(1)
		}
	case bool:
		return true
	}
	return value
}

// diffJSON collects the paths of the fields of want that are missing or different in got.
func diffJSON(path string, want, got interface{}, lost *[]string) {
	switch w := want.(type) {
	case map[string]interface{}:
		g, ok := got.(map[string]interface{})
		if !ok {
			if len(w) != 0 {
				*lost = append(*lost, path)
			}
			return
		}
		keys := make([]string, 0, len(w))
		for key := range w {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if path == "" && (key == "retCode" || key == "retMsg" || key == "retExtInfo" || key == "time") {
				continue
			}
			item, ok := g[key]
			if !ok {
				*lost = append(*lost, strings.TrimPrefix(path+"."+key, "."))
				continue
			}
			diffJSON(strings.TrimPrefix(path+"."+key, "."), w[key], item, lost)
		}
	case []interface{}:
		g, ok := got.([]interface{})
		if !ok || len(g) != len(w) {
			if len(w) != 0 {
				*lost = append(*lost, path)
			}
			return
		}
		for i := range w {
			diffJSON(path, w[i], g[i], lost)
		}
	case nil:
	default:
		if !reflect.DeepEqual(want, got) {
			*lost = append(*lost, fmt.Sprintf("%s (%v, got %v)", path, want, got))
		}
	}
}

func removeIgnored(paths, ignore []string) (rest []string) {
	seen := map[string]bool{}
	for _, path := range ignore {
		seen[path] = true
	}
	for _, path := range paths {
		if !seen[path] {
			seen[path] = true
			rest = append(rest, path)
		}
	}
	return rest
}

func marshalJSON(t *testing.T, value interface{}) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	require.NoError(t, err)
	return body
}
