//go:build integrationtestv5spotmargintrade

package integrationtestv5spotmargintrade

import (
	"testing"

	"github.com/hirokisan/bybit/v2"
	"github.com/hirokisan/bybit/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetState(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetState()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-state.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetVIPMarginData(t *testing.T) {
	client := bybit.NewTestClient()
	res, err := client.V5().SpotMarginTrade().GetVIPMarginData(bybit.V5GetVIPMarginDataParam{
		VipLevel: testhelper.Ptr("No VIP"),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-vip-margin-data.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCurrencyData(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetCurrencyData(bybit.V5GetSpotMarginCurrencyDataParam{
		Currency: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-currency-data.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCoinState(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetCoinState(bybit.V5GetSpotMarginCoinStateParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-coin-state.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTieredCollateralRatio(t *testing.T) {
	client := bybit.NewTestClient()
	res, err := client.V5().SpotMarginTrade().GetTieredCollateralRatio(bybit.V5GetTieredCollateralRatioParam{
		Currency: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-tiered-collateral-ratio.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPositionTiers(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetPositionTiers(bybit.V5GetSpotMarginPositionTiersParam{
		Currency: testhelper.Ptr(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-position-tiers.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetHistoricalInterestRate(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetHistoricalInterestRate(bybit.V5GetHistoricalInterestRateParam{
		Currency:  bybit.Coin("USDC"),
		VipLevel:  testhelper.Ptr("No VIP"),
		StartTime: testhelper.Ptr(int64(1721458800000)),
		EndTime:   testhelper.Ptr(int64(1721469600000)),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-historical-interest-rate.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetLiability(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetLiability(bybit.V5GetSpotMarginLiabilityParam{
		Currency: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-liability.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMaxBorrowable(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetMaxBorrowable(bybit.V5GetMaxBorrowableParam{
		Currency: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-max-borrowable.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetRepaymentAvailableAmount(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetRepaymentAvailableAmount(bybit.V5GetRepaymentAvailableAmountParam{
		Currency: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-repayment-available-amount.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAutoRepayMode(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetAutoRepayMode(bybit.V5GetAutoRepayModeParam{
		Currency: testhelper.Ptr(bybit.CoinETH),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-auto-repay-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTradeAutoRepay(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetTradeAutoRepay()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-trade-auto-repay.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowContracts(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowContracts(bybit.V5GetFixedBorrowContractsParam{
		OrderCurrency: testhelper.Ptr(bybit.CoinUSDT),
		Limit:         testhelper.Ptr(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-contracts.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowPenaltyInterest(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowPenaltyInterest(bybit.V5GetFixedBorrowPenaltyInterestParam{
		OrderCurrency: testhelper.Ptr(bybit.CoinUSDT),
		Limit:         testhelper.Ptr(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-penalty-interest.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowOrders(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowOrders(bybit.V5GetFixedBorrowOrdersParam{
		OrderCurrency: testhelper.Ptr(bybit.CoinETH),
		Limit:         testhelper.Ptr(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-orders.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowQuotes(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowQuotes(bybit.V5GetFixedBorrowQuotesParam{
		OrderCurrency: bybit.CoinETH,
		OrderBy:       testhelper.Ptr("apy"),
		Limit:         testhelper.Ptr(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-quotes.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedAvailableInventory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFixedAvailableInventory(bybit.V5GetFixedAvailableInventoryParam{
		Currency:   bybit.CoinUSDT,
		Term:       "7",
		AnnualRate: "0.02",
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-available-inventory.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFlexibleAvailableInventory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().SpotMarginTrade().GetFlexibleAvailableInventory(bybit.V5GetFlexibleAvailableInventoryParam{
		Currency: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-flexible-available-inventory.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
