//go:build integrationtest

package integrationtestv5market

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetKline(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetKline(bybit.V5GetKlineParam{
		Category: bybit.CategoryV5Spot,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Interval: bybit.IntervalD,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-kline.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetMarkPriceKline(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetMarkPriceKline(bybit.V5GetMarkPriceKlineParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Interval: bybit.IntervalD,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-mark-price-kline.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetIndexPriceKline(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetIndexPriceKline(bybit.V5GetIndexPriceKlineParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Interval: bybit.IntervalD,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-index-price-kline.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPremiumIndexPriceKline(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetPremiumIndexPriceKline(bybit.V5GetPremiumIndexPriceKlineParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Interval: bybit.IntervalD,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-premium-index-price-kline.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInstrumentsInfo(t *testing.T) {
	client := testhelper.NewPublicClient()
	{
		res, err := client.V5().Market().GetInstrumentsInfo(bybit.V5GetInstrumentsInfoParam{
			Category: bybit.CategoryV5Linear,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-instruments-info-inverse.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
	{
		res, err := client.V5().Market().GetInstrumentsInfo(bybit.V5GetInstrumentsInfoParam{
			Category: bybit.CategoryV5Option,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-instruments-info-option.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
	{
		res, err := client.V5().Market().GetInstrumentsInfo(bybit.V5GetInstrumentsInfoParam{
			Category: bybit.CategoryV5Spot,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-instruments-info-spot.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
}

func TestGetOrderbook(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetOrderbook(bybit.V5GetOrderbookParam{
		Category: bybit.CategoryV5Spot,
		Symbol:   bybit.SymbolV5BTCUSDT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-orderbook.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTickers(t *testing.T) {
	client := testhelper.NewPublicClient()
	{
		res, err := client.V5().Market().GetTickers(bybit.V5GetTickersParam{
			Category: bybit.CategoryV5Linear,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-tickers-inverse.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
	{
		coin := bybit.CoinBTC
		res, err := client.V5().Market().GetTickers(bybit.V5GetTickersParam{
			Category: bybit.CategoryV5Option,
			BaseCoin: &coin,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-tickers-option.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
	{
		res, err := client.V5().Market().GetTickers(bybit.V5GetTickersParam{
			Category: bybit.CategoryV5Spot,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-market-get-tickers-spot.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
	}
}

func TestGetFundingRateHistory(t *testing.T) {
	client := testhelper.NewPublicClient()
	limit := 5
	res, err := client.V5().Market().GetFundingRateHistory(bybit.V5GetFundingRateHistoryParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Limit:    &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-funding-rate-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetPublicTradingHistory(t *testing.T) {
	client := testhelper.NewPublicClient()
	limit := 5
	res, err := client.V5().Market().GetPublicTradingHistory(bybit.V5GetPublicTradingHistoryParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Limit:    &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-public-trading-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetOpenInterest(t *testing.T) {
	client := testhelper.NewPublicClient()
	limit := 5
	res, err := client.V5().Market().GetOpenInterest(bybit.V5GetOpenInterestParam{
		Category:     bybit.CategoryV5Linear,
		Symbol:       bybit.SymbolV5BTCUSDT,
		IntervalTime: bybit.Period1h,
		Limit:        &limit,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-open-interest.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetHistoricalVolatility(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetHistoricalVolatility(bybit.V5GetHistoricalVolatilityParam{
		Category:  bybit.CategoryV5Option,
		QuoteCoin: new(bybit.CoinUSDT), // there is no data for the default USD
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-historical-volatility.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInsurance(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetInsurance(bybit.V5GetInsuranceParam{})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-insurance.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetRiskLimit(t *testing.T) {
	client := testhelper.NewPublicClient()
	symbol := bybit.SymbolV5BTCUSDT
	res, err := client.V5().Market().GetRiskLimit(bybit.V5GetRiskLimitParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   &symbol,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-risk-limit.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetServerTime(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetServerTime()
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-server-time.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetNewDeliveryPrice(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetNewDeliveryPrice(bybit.V5GetNewDeliveryPriceParam{
		Category: bybit.CategoryV5Option,
		BaseCoin: bybit.CoinBTC,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-new-delivery-price.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetLongShortRatio(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetLongShortRatio(bybit.V5GetLongShortRatioParam{
		Category:  bybit.CategoryV5Linear,
		Symbol:    bybit.SymbolV5BTCUSDT,
		Period:    bybit.Period1h,
		StartTime: new(int64(1696089600000)),
		EndTime:   new(int64(1696262400000)),
		Limit:     new(2),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-long-short-ratio.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetAdlAlert(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetAdlAlert(bybit.V5GetAdlAlertParam{
		Symbol: new(bybit.SymbolV5BTCUSDT),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-adl-alert.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetCorporateAction(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetCorporateAction(bybit.V5GetCorporateActionParam{
		Category: new(bybit.CategoryV5Linear),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-corporate-action.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFeeGroupInfo(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetFeeGroupInfo(bybit.V5GetFeeGroupInfoParam{
		ProductType: "contract",
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-fee-group-info.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetIndexPriceComponents(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetIndexPriceComponents(bybit.V5GetIndexPriceComponentsParam{
		IndexName: "1000BTTUSDT",
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-index-price-components.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetInstrumentSummary(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetInstrumentSummary(bybit.V5GetInstrumentSummaryParam{
		Category: bybit.CategoryV5Linear,
		Limit:    new(2),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-instrument-summary.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetOptionBaseCoins(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetOptionBaseCoins(bybit.V5GetOptionBaseCoinsParam{
		UnderlyingType: []int{0, 2},
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-option-base-coins.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetOrderPriceLimit(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetOrderPriceLimit(bybit.V5GetOrderPriceLimitParam{
		Symbol:   bybit.SymbolV5BTCUSDT,
		Category: new(bybit.CategoryV5Linear),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-market-get-order-price-limit.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetFullOrderbook(t *testing.T) {
	client := testhelper.NewPublicClient()
	res, err := client.V5().Market().GetFullOrderbook(bybit.V5GetFullOrderbookParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
	})
	require.NoError(t, err)
	require.NotEmpty(t, res.Result.Bids)
	require.NotEmpty(t, res.Result.Asks)
}
