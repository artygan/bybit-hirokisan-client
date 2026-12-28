//go:build integrationtestv5asset

package integrationtestv5asset

import (
	"testing"

	"github.com/hirokisan/bybit/v2"
	"github.com/hirokisan/bybit/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestCreateInternalTransfer(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().CreateInternalTransfer(bybit.V5CreateInternalTransferParam{
		TransferID:      "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
		Coin:            bybit.CoinBTC,
		Amount:          "0.05",
		FromAccountType: bybit.AccountTypeV5UNIFIED,
		ToAccountType:   bybit.AccountTypeV5CONTRACT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-create-internal-transfer.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInternalTransferRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	limit := 1
	res, err := client.V5().Asset().GetInternalTransferRecords(bybit.V5GetInternalTransferRecordsParam{
		Limit: &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-internal-transfer-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetDepositRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	limit := 1
	res, err := client.V5().Asset().GetDepositRecords(bybit.V5GetDepositRecordsParam{
		Limit: &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-deposit-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSubDepositRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	limit := 1
	res, err := client.V5().Asset().GetSubDepositRecords(bybit.V5GetSubDepositRecordsParam{
		SubMemberID: "1462488",
		Limit:       &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-sub-deposit-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInternalDepositRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	limit := 1
	res, err := client.V5().Asset().GetInternalDepositRecords(bybit.V5GetInternalDepositRecordsParam{
		Limit: &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-internal-deposit-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetWithdrawalRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	limit := 1
	typ := bybit.WithdrawTypeAll
	res, err := client.V5().Asset().GetWithdrawalRecords(bybit.V5GetWithdrawalRecordsParam{
		Limit:        &limit,
		WithdrawType: &typ,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-withdrawal-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCoinInfo(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	coin := bybit.CoinBTC
	res, err := client.V5().Asset().GetCoinInfo(bybit.V5GetCoinInfoParam{
		Coin: &coin,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-coin-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAllCoinsBalance(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetAllCoinsBalance(bybit.V5GetAllCoinsBalanceParam{
		AccountType: bybit.AccountTypeV5UNIFIED,
		Coins:       []bybit.Coin{bybit.CoinBTC},
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-all-coins-balance.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMasterDepositAddress(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	chainType := "ETH"
	res, err := client.V5().Asset().GetMasterDepositAddress(bybit.V5GetMasterDepositAddressParam{
		Coin:      bybit.CoinUSDT,
		ChainType: &chainType,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-master-deposit-address.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAssetOverview(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetAssetOverview(bybit.V5GetAssetOverviewParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-asset-overview.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTotalMembersAssets(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetTotalMembersAssets(bybit.V5GetTotalMembersAssetsParam{
		Coin: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-total-members-assets.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPortfolioMarginInfo(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetPortfolioMarginInfo(bybit.V5GetPortfolioMarginInfoParam{
		BaseCoin: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-portfolio-margin-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCoinGreeks(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetCoinGreeks(bybit.V5GetCoinGreeksParam{
		BaseCoin: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-coin-greeks.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFundingAccountHistory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetFundingAccountHistory(bybit.V5GetFundingAccountHistoryParam{
		Limit: testhelper.Ptr(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-funding-account-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetDeliveryRecord(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetDeliveryRecord(bybit.V5GetDeliveryRecordParam{
		Category: bybit.CategoryV5Option,
		ExpDate:  testhelper.Ptr("29DEC22"),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-delivery-record.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSettlementRecord(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetSettlementRecord(bybit.V5GetSettlementRecordParam{
		Category: bybit.CategoryV5Linear,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-settlement-record.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAccountCoinBalance(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetAccountCoinBalance(bybit.V5GetAccountCoinBalanceParam{
		AccountType: bybit.AccountTypeV5UNIFIED,
		Coin:        bybit.CoinUSDT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-account-coin-balance.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSubMemberIDs(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetSubMemberIDs()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-sub-member-ids.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTransferableCoins(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetTransferableCoins(bybit.V5GetTransferableCoinsParam{
		FromAccountType: bybit.AccountTypeV5UNIFIED,
		ToAccountType:   bybit.AccountTypeV5FUND,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-transferable-coins.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetWithdrawalAddresses(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetWithdrawalAddresses(bybit.V5GetWithdrawalAddressesParam{
		Limit: testhelper.Ptr(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-withdrawal-addresses.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetVASPs(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetVASPs()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-vasps.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetWithdrawableAmount(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetWithdrawableAmount(bybit.V5GetWithdrawableAmountParam{
		Coin: bybit.CoinUSDT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-withdrawable-amount.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetConvertCoins(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetConvertCoins(bybit.V5GetConvertCoinsParam{
		AccountType: bybit.ConvertAccountTypeV5Funding,
		Side:        testhelper.Ptr(0),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-convert-coins.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetConvertHistory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetConvertHistory(bybit.V5GetConvertHistoryParam{
		Limit: testhelper.Ptr(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-convert-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCoinExchangeRecords(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetCoinExchangeRecords(bybit.V5GetCoinExchangeRecordsParam{
		Limit: testhelper.Ptr(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-coin-exchange-records.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSmallBalanceCoins(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetSmallBalanceCoins(bybit.V5GetSmallBalanceCoinsParam{
		AccountType: bybit.ConvertAccountTypeV5Unified,
		FromCoin:    testhelper.Ptr(bybit.CoinXRP),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-small-balance-coins.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSmallBalanceHistory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Asset().GetSmallBalanceHistory(bybit.V5GetSmallBalanceHistoryParam{
		Size: testhelper.Ptr(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-asset-get-small-balance-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
