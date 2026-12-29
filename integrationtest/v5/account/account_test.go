//go:build integrationtest

package integrationtestv5account

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetWalletBalance(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetWalletBalance(bybit.AccountTypeV5UNIFIED, nil)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-wallet-balance.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAccountInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetAccountInfo()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-account-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTransactionLog(t *testing.T) {
	client := testhelper.NewClient(t)
	limit := 1
	res, err := client.V5().Account().GetTransactionLog(bybit.V5GetTransactionLogParam{
		Limit: &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-transaction-log.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCollateralInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	currency := "BTC"
	res, err := client.V5().Account().GetCollateralInfo(bybit.V5GetCollateralInfoParam{
		Currency: &currency,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-collateral-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetCollateralCoin(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().SetCollateralCoin(bybit.V5SetCollateralCoinParam{
		Coin:             bybit.CoinBTC,
		CollateralSwitch: bybit.CollateralSwitchV5On,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-collateral-coin.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestBatchSetCollateralCoin(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().BatchSetCollateralCoin(bybit.V5BatchSetCollateralCoinParam{
		Request: []bybit.V5BatchSetCollateralCoinListItem{
			{Coin: bybit.CoinMATIC, CollateralSwitch: bybit.CollateralSwitchV5Off},
			{Coin: bybit.CoinBTC, CollateralSwitch: bybit.CollateralSwitchV5Off},
			{Coin: bybit.CoinETH, CollateralSwitch: bybit.CollateralSwitchV5Off},
			{Coin: bybit.CoinSOL, CollateralSwitch: bybit.CollateralSwitchV5Off},
		},
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-collateral-coin-batch.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetMarginMode(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().SetMarginMode(bybit.V5SetMarginModeParam{
		MarginMode: bybit.MarginModeRegular, // the default one, the mode applies to the whole account
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-margin-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTradeBehaviour(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetTradeBehaviour()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-trade-behaviour.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetBorrowHistory(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetBorrowHistory(bybit.V5GetBorrowHistoryParam{
		Currency: new(bybit.CoinBTC),
		Limit:    new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-borrow-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMMPState(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetMMPState(bybit.V5GetMMPStateParam{
		BaseCoin: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-mmp-state.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetDCPInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetDCPInfo()
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-dcp-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSMPGroup(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetSMPGroup()
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-smp-group.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetOptionAssetInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetOptionAssetInfo()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-option-asset-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPayInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetPayInfo(bybit.V5GetPayInfoParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-pay-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTradeInfoForAnalysis(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetTradeInfoForAnalysis(bybit.V5GetTradeInfoForAnalysisParam{
		Symbol: bybit.SymbolV5BTCUSDT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-trade-info-for-analysis.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTransferableAmount(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetTransferableAmount(bybit.V5GetTransferableAmountParam{
		Coins: []bybit.Coin{bybit.CoinBTC, bybit.CoinSOL, bybit.CoinETH, bybit.CoinXRP},
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-transferable-amount.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInstrumentsInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetInstrumentsInfo(bybit.V5GetAccountInstrumentsInfoParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   new(bybit.SymbolV5BTCUSDT),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-instruments-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFeeRate(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().GetFeeRate(bybit.V5GetFeeRateParam{
		Category: bybit.CategoryV5Spot, // demo trading answers 10001 for linear and inverse
		Symbol:   new(bybit.SymbolV5BTCUSDT),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-get-fee-rate.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetSpotHedging(t *testing.T) {
	client := testhelper.NewClient(t)

	info, err := client.V5().Account().GetAccountInfo()
	require.NoError(t, err)

	// The current mode is set again, so that the test does not change the account.
	res, err := client.V5().Account().SetSpotHedging(bybit.V5SetSpotHedgingParam{
		HedgingMode: info.Result.SpotHedgingStatus,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-spot-hedging.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetDeltaNeutralMode(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().SetDeltaNeutralMode(bybit.V5SetDeltaNeutralModeParam{
		DeltaEnable: "0", // the default one, it is turned on only for VIP accounts
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-delta-neutral-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetPriceLimitBehaviour(t *testing.T) {
	client := testhelper.NewClient(t)

	behaviour, err := client.V5().Account().GetTradeBehaviour()
	require.NoError(t, err)

	// The current value is set again, so that the test does not change the account.
	res, err := client.V5().Account().SetPriceLimitBehaviour(bybit.V5SetPriceLimitBehaviourParam{
		Category:     bybit.CategoryV5Spot,
		ModifyEnable: behaviour.Result.LpaSpot,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-set-price-limit-behaviour.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestRequestDemoFunds(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Account().RequestDemoFunds(bybit.V5RequestDemoFundsParam{
		UtaDemoApplyMoney: []bybit.V5RequestDemoFundsItem{{Coin: bybit.CoinUSDT, AmountStr: "1"}},
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-account-request-demo-funds.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
