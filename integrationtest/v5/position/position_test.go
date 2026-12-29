//go:build integrationtest

package integrationtestv5position

import (
	"testing"
	"time"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPositionInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	symbol := bybit.SymbolV5BTCUSDT
	res, err := client.V5().Position().GetPositionInfo(bybit.V5GetPositionInfoParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   &symbol,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-get-position-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetLeverage(t *testing.T) {
	client := testhelper.NewClient(t)
	symbol := bybit.SymbolV5BTCUSDT

	position, err := client.V5().Position().GetPositionInfo(bybit.V5GetPositionInfoParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   &symbol,
	})
	require.NoError(t, err)
	require.NotEmpty(t, position.Result.List)

	// Bybit refuses to set the leverage that is already set.
	before, leverage := position.Result.List[0].Leverage, "1"
	if before == leverage {
		leverage = "2"
	}

	param := bybit.V5SetLeverageParam{
		Category:     bybit.CategoryV5Linear,
		Symbol:       symbol,
		BuyLeverage:  leverage,
		SellLeverage: leverage,
	}
	res, err := client.V5().Position().SetLeverage(param)
	require.NoError(t, err)

	t.Cleanup(func() {
		param.BuyLeverage, param.SellLeverage = before, before
		_, err := client.V5().Position().SetLeverage(param)
		assert.NoError(t, err)
	})
	{
		goldenFilename := "./testdata/v5-position-set-leverage.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetTradingStop_Partial(t *testing.T) {
	client := testhelper.NewClient(t)
	category := bybit.CategoryV5Linear
	symbol := bybit.SymbolV5BTCUSDT
	qty := "0.01"
	testhelper.OpenPosition(t, client, qty)

	res, err := client.V5().Position().SetTradingStop(bybit.V5SetTradingStopParam{
		Category:    category,
		Symbol:      symbol,
		PositionIdx: bybit.PositionIdxOneWay,
		TpslMode:    bybit.TpSlModePartial,
		TakeProfit:  new("1000000"), // far above the market, so that it is valid and does not trigger
		TpSize:      &qty,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-set-trading-stop-partial.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetTradingStop(t *testing.T) {
	client := testhelper.NewClient(t)
	category := bybit.CategoryV5Linear
	symbol := bybit.SymbolV5BTCUSDT
	qty := "0.01"
	testhelper.OpenPosition(t, client, qty)

	price := "1000000" // far above the market, so that it is valid and does not trigger
	res, err := client.V5().Position().SetTradingStop(bybit.V5SetTradingStopParam{
		Category:    category,
		Symbol:      symbol,
		PositionIdx: bybit.PositionIdxOneWay,
		TpslMode:    bybit.TpSlModeFull,
		TakeProfit:  &price,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-set-trading-stop.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSwitchPositionMode(t *testing.T) {
	client := testhelper.NewClient(t)

	coin := bybit.CoinBTC
	res, err := client.V5().Position().SwitchPositionMode(bybit.V5SwitchPositionModeParam{
		Category: bybit.CategoryV5Inverse,
		Mode:     bybit.PositionModeBothSides,
		Coin:     &coin,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-switch-position-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetClosedPnL(t *testing.T) {
	client := testhelper.NewClient(t)
	limit := 1
	res, err := client.V5().Position().GetClosedPnL(bybit.V5GetClosedPnLParam{
		Category: bybit.CategoryV5Linear,
		Limit:    &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-get-closed-pnl.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetClosedPositions(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Position().GetClosedPositions(bybit.V5GetClosedPositionsParam{
		Category: bybit.CategoryV5Option,
		Limit:    new(10),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-get-closed-positions.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMoveHistory(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Position().GetMoveHistory(bybit.V5GetMoveHistoryParam{
		Limit: new(10),
	})
	testhelper.SkipNotInDemo(t, err)
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-get-move-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSymbolInfo(t *testing.T) {
	client := testhelper.NewClient(t)
	res, err := client.V5().Position().GetSymbolInfo(bybit.V5GetSymbolInfoParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   new(bybit.SymbolV5BTCUSDT),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-get-symbol-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetTpSlMode(t *testing.T) {
	client := testhelper.NewClient(t)
	param := bybit.V5SetTpSlModeParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		TpSlMode: bybit.TpSlModePartial,
	}
	res, err := client.V5().Position().SetTpSlMode(param) //nolint:staticcheck // deprecated, but Bybit still serves it
	require.NoError(t, err)

	t.Cleanup(func() {
		param.TpSlMode = bybit.TpSlModeFull                 // the default one
		_, err := client.V5().Position().SetTpSlMode(param) //nolint:staticcheck // deprecated, but Bybit still serves it
		assert.NoError(t, err)
	})
	{
		goldenFilename := "./testdata/v5-position-set-tp-sl-mode.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetRiskLimit(t *testing.T) {
	client := testhelper.NewClient(t)
	param := bybit.V5SetRiskLimitParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		RiskID:   2,
	}
	res, err := client.V5().Position().SetRiskLimit(param) //nolint:staticcheck // deprecated, but Bybit still serves it
	require.NoError(t, err)

	t.Cleanup(func() {
		param.RiskID = 1                                     // the default one
		_, err := client.V5().Position().SetRiskLimit(param) //nolint:staticcheck // deprecated, but Bybit still serves it
		assert.NoError(t, err)
	})
	{
		goldenFilename := "./testdata/v5-position-set-risk-limit.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

// openIsolatedPosition opens a position in the isolated margin mode. At the end of the test the position is closed and
// the margin mode of the account is restored.
func openIsolatedPosition(t *testing.T, client *bybit.Client) {
	t.Helper()

	info, err := client.V5().Account().GetAccountInfo()
	require.NoError(t, err)

	setMode := func(mode bybit.MarginMode) error {
		_, err := client.V5().Account().SetMarginMode(bybit.V5SetMarginModeParam{MarginMode: mode})
		return err
	}

	require.NoError(t, setMode(bybit.MarginModeIsolated))
	t.Cleanup(func() {
		// Bybit needs a moment after the position is closed.
		assert.Eventually(t, func() bool { return setMode(info.Result.MarginMode) == nil }, 5*time.Second, 500*time.Millisecond)
	})

	testhelper.OpenPosition(t, client, "0.01")
}

func TestAddMargin(t *testing.T) {
	client := testhelper.NewClient(t)
	openIsolatedPosition(t, client)

	res, err := client.V5().Position().AddMargin(bybit.V5AddMarginParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Margin:   "10",
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-position-add-margin.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestSetAutoAddMargin(t *testing.T) {
	client := testhelper.NewClient(t)
	openIsolatedPosition(t, client)

	param := bybit.V5SetAutoAddMarginParam{
		Category:      bybit.CategoryV5Linear,
		Symbol:        bybit.SymbolV5BTCUSDT,
		AutoAddMargin: 1,
	}
	res, err := client.V5().Position().SetAutoAddMargin(param)
	require.NoError(t, err)

	t.Cleanup(func() {
		param.AutoAddMargin = 0
		_, err := client.V5().Position().SetAutoAddMargin(param)
		assert.NoError(t, err)
	})
	{
		goldenFilename := "./testdata/v5-position-set-auto-add-margin.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestConfirmPendingMmr(t *testing.T) {
	client := testhelper.NewClient(t)
	_, err := client.V5().Position().ConfirmPendingMmr(bybit.V5ConfirmPendingMmrParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
	})

	// Bybit accepts the request only when it restricted the position, a test can not get to this state.
	var errResp *bybit.ErrorResponse
	require.ErrorAs(t, err, &errResp)
	assert.Equal(t, 110082, errResp.RetCode)
}
