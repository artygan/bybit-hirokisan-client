//go:build integrationtestv5order

package integrationtestv5order

import (
	"testing"

	"github.com/hirokisan/bybit/v2"
	"github.com/hirokisan/bybit/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestCreateOrder(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	price := "10000.0"
	res, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
		Category:  bybit.CategoryV5Spot,
		Symbol:    bybit.SymbolV5BTCUSDT,
		Side:      bybit.SideBuy,
		OrderType: bybit.OrderTypeLimit,
		Qty:       "0.01",
		Price:     &price,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-create-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestAmendOrder(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()

	category := bybit.CategoryV5Linear
	symbol := bybit.SymbolV5BTCUSDT
	var orderID string
	{
		{
			price := "10000.0"
			res, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
				Category:  category,
				Symbol:    symbol,
				Side:      bybit.SideBuy,
				OrderType: bybit.OrderTypeLimit,
				Qty:       "0.01",
				Price:     &price,
			})
			require.NoError(t, err)
			orderID = res.Result.OrderID
		}
	}

	var amendedOrderID string
	{
		price := "9000.0"
		res, err := client.V5().Order().AmendOrder(bybit.V5AmendOrderParam{
			Category: category,
			Symbol:   symbol,
			OrderID:  &orderID,
			Price:    &price,
		})
		require.NoError(t, err)
		{
			goldenFilename := "./testdata/v5-amend-order.json"
			testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
			testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		}
		amendedOrderID = res.Result.OrderID
	}

	{
		_, err := client.V5().Order().CancelOrder(bybit.V5CancelOrderParam{
			Category: category,
			Symbol:   symbol,
			OrderID:  &amendedOrderID,
		})
		require.NoError(t, err)
	}
}

func TestCancelOrder(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	var orderID string
	category := bybit.CategoryV5Spot
	symbol := bybit.SymbolV5BTCUSDT
	{
		price := "10000.0"
		res, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
			Category:  category,
			Symbol:    symbol,
			Side:      bybit.SideBuy,
			OrderType: bybit.OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		})
		require.NoError(t, err)
		orderID = res.Result.OrderID
	}

	res, err := client.V5().Order().CancelOrder(bybit.V5CancelOrderParam{
		Category: category,
		Symbol:   symbol,
		OrderID:  &orderID,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-cancel-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetOpenOrders(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	var orderID string
	category := bybit.CategoryV5Spot
	symbol := bybit.SymbolV5BTCUSDT
	{
		price := "10000.0"
		res, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
			Category:  category,
			Symbol:    symbol,
			Side:      bybit.SideBuy,
			OrderType: bybit.OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		})
		require.NoError(t, err)
		orderID = res.Result.OrderID
	}

	res, err := client.V5().Order().GetOpenOrders(bybit.V5GetOpenOrdersParam{
		Category: category,
		Symbol:   &symbol,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-get-open-orders.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}

	{
		_, err := client.V5().Order().CancelOrder(bybit.V5CancelOrderParam{
			Category: category,
			Symbol:   symbol,
			OrderID:  &orderID,
		})
		require.NoError(t, err)
	}
}

func TestGetHistoryOrders(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	var orderID string
	category := bybit.CategoryV5Spot
	symbol := bybit.SymbolV5BTCUSDT
	{
		price := "10000.0"
		res, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
			Category:  category,
			Symbol:    symbol,
			Side:      bybit.SideBuy,
			OrderType: bybit.OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		})
		require.NoError(t, err)
		orderID = res.Result.OrderID
	}

	res, err := client.V5().Order().GetHistoryOrders(bybit.V5GetHistoryOrdersParam{
		Category: category,
		Symbol:   &symbol,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-get-history-orders.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}

	{
		_, err := client.V5().Order().CancelOrder(bybit.V5CancelOrderParam{
			Category: category,
			Symbol:   symbol,
			OrderID:  &orderID,
		})
		require.NoError(t, err)
	}
}

func TestCancelAllOrders(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	category := bybit.CategoryV5Spot
	symbol := bybit.SymbolV5BTCUSDT
	{
		price := "10000.0"
		_, err := client.V5().Order().CreateOrder(bybit.V5CreateOrderParam{
			Category:  category,
			Symbol:    symbol,
			Side:      bybit.SideBuy,
			OrderType: bybit.OrderTypeLimit,
			Qty:       "0.01",
			Price:     &price,
		})
		require.NoError(t, err)
	}

	res, err := client.V5().Order().CancelAllOrders(bybit.V5CancelAllOrdersParam{
		Category: category,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-cancel-all-orders.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestBatchOrders(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	category := bybit.CategoryV5Linear
	symbol := bybit.SymbolV5BTCUSDT

	created, err := client.V5().Order().BatchCreateOrder(bybit.V5BatchCreateOrderParam{
		Category: category,
		Request: []bybit.V5BatchCreateOrderItem{
			{Symbol: symbol, Side: bybit.SideBuy, OrderType: bybit.OrderTypeLimit, Qty: "0.01", Price: testhelper.Ptr("10000")},
			{Symbol: symbol, Side: bybit.SideBuy, OrderType: bybit.OrderTypeLimit, Qty: "0.01", Price: testhelper.Ptr("9000")},
		},
	})
	require.NoError(t, err)
	require.NoError(t, created.RetExtInfo.Err())
	require.Len(t, created.Result.List, 2)
	{
		goldenFilename := "./testdata/v5-batch-create-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(created.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(created.Result))
	}

	amended, err := client.V5().Order().BatchAmendOrder(bybit.V5BatchAmendOrderParam{
		Category: category,
		Request: []bybit.V5BatchAmendOrderItem{
			{Symbol: symbol, OrderID: &created.Result.List[0].OrderID, Price: testhelper.Ptr("8000")},
			{Symbol: symbol, OrderID: &created.Result.List[1].OrderID, Price: testhelper.Ptr("7000")},
		},
	})
	require.NoError(t, err)
	require.NoError(t, amended.RetExtInfo.Err())
	{
		goldenFilename := "./testdata/v5-batch-amend-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(amended.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(amended.Result))
	}

	cancelled, err := client.V5().Order().BatchCancelOrder(bybit.V5BatchCancelOrderParam{
		Category: category,
		Request: []bybit.V5BatchCancelOrderItem{
			{Symbol: symbol, OrderID: &created.Result.List[0].OrderID},
			{Symbol: symbol, OrderID: &created.Result.List[1].OrderID},
		},
	})
	require.NoError(t, err)
	require.NoError(t, cancelled.RetExtInfo.Err())
	{
		goldenFilename := "./testdata/v5-batch-cancel-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(cancelled.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(cancelled.Result))
	}
}

func TestPreCheckOrder(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Order().PreCheckOrder(bybit.V5CreateOrderParam{
		Category:  bybit.CategoryV5Linear,
		Symbol:    bybit.SymbolV5BTCUSDT,
		Side:      bybit.SideBuy,
		OrderType: bybit.OrderTypeLimit,
		Qty:       "0.01",
		Price:     testhelper.Ptr("10000"),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-pre-check-order.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSpotBorrowQuota(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().Order().GetSpotBorrowQuota(bybit.V5GetSpotBorrowQuotaParam{
		Category: bybit.CategoryV5Spot,
		Symbol:   bybit.SymbolV5BTCUSDT,
		Side:     bybit.SideBuy,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-get-spot-borrow-quota.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
