//go:build integrationtest

package integrationtestv5spotmargintrade

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetState(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetState()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-state.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetVIPMarginData(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().SpotMarginTrade().GetVIPMarginData(bybit.V5GetVIPMarginDataParam{
		VipLevel: new("No VIP"),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-vip-margin-data.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCurrencyData(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetCurrencyData(bybit.V5GetSpotMarginCurrencyDataParam{
		Currency: new(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-currency-data.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCoinState(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetCoinState(bybit.V5GetSpotMarginCoinStateParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-coin-state.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTieredCollateralRatio(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().SpotMarginTrade().GetTieredCollateralRatio(bybit.V5GetTieredCollateralRatioParam{
		Currency: new(bybit.CoinBTC),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-tiered-collateral-ratio.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPositionTiers(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetPositionTiers(bybit.V5GetSpotMarginPositionTiersParam{
		Currency: new(bybit.CoinBTC),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-position-tiers.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetHistoricalInterestRate(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetHistoricalInterestRate(bybit.V5GetHistoricalInterestRateParam{
		Currency:  bybit.Coin("USDC"),
		VipLevel:  new("No VIP"),
		StartTime: new(int64(1721458800000)),
		EndTime:   new(int64(1721469600000)),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-historical-interest-rate.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetLiability(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetLiability(bybit.V5GetSpotMarginLiabilityParam{
		Currency: bybit.CoinBTC,
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-liability.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMaxBorrowable(t *testing.T) {
	client := testhelper.NewClient(t)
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
	client := testhelper.NewClient(t)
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
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetAutoRepayMode(bybit.V5GetAutoRepayModeParam{
		Currency: new(bybit.CoinETH),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-auto-repay-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTradeAutoRepay(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetTradeAutoRepay()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-trade-auto-repay.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowContracts(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowContracts(bybit.V5GetFixedBorrowContractsParam{
		OrderCurrency: new(bybit.CoinUSDT),
		Limit:         new(10),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-contracts.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowPenaltyInterest(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowPenaltyInterest(bybit.V5GetFixedBorrowPenaltyInterestParam{
		OrderCurrency: new(bybit.CoinUSDT),
		Limit:         new(10),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-penalty-interest.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowOrders(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowOrders(bybit.V5GetFixedBorrowOrdersParam{
		OrderCurrency: new(bybit.CoinETH),
		Limit:         new(10),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-orders.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedBorrowQuotes(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetFixedBorrowQuotes(bybit.V5GetFixedBorrowQuotesParam{
		OrderCurrency: bybit.CoinETH,
		OrderBy:       new("apy"),
		Limit:         new(10),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-borrow-quotes.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFixedAvailableInventory(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().SpotMarginTrade().GetFixedAvailableInventory(bybit.V5GetFixedAvailableInventoryParam{
		Currency:   bybit.CoinUSDT,
		Term:       "7",
		AnnualRate: "0.02",
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-get-fixed-available-inventory.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFlexibleAvailableInventory(t *testing.T) {
	client := testhelper.NewClient(t)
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

func TestSwitchMode(t *testing.T) {
	client := testhelper.NewClient(t)

	state, err := client.V5().SpotMarginTrade().GetState()
	require.NoError(t, err)

	// The current mode is set again, so that the test does not change the account.
	res, err := client.V5().SpotMarginTrade().SwitchMode(bybit.V5SwitchSpotMarginModeParam{
		SpotMarginMode: state.Result.SpotMarginMode,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-switch-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetLeverage(t *testing.T) {
	client := testhelper.NewClient(t)

	state, err := client.V5().SpotMarginTrade().GetState()
	require.NoError(t, err)

	if state.Result.SpotLeverage == "" {
		t.Skip("the spot margin trade is turned off")
	}

	// The current leverage is set again, so that the test does not change the account.
	res, err := client.V5().SpotMarginTrade().SetLeverage(bybit.V5SetSpotMarginLeverageParam{
		Leverage: state.Result.SpotLeverage,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-spotmargintrade-set-leverage.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
