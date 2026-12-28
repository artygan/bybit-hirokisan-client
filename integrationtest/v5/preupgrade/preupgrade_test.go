//go:build integrationtestv5preupgrade

package integrationtestv5preupgrade

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func TestGetOrderHistory(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetOrderHistory(bybit.V5GetPreUpgradeOrderHistoryParam{
		Category:    bybit.CategoryV5Linear,
		OrderStatus: new(bybit.OrderStatusFilled),
		Limit:       new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-order-history.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetExecutionList(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetExecutionList(bybit.V5GetPreUpgradeExecutionListParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   new(bybit.SymbolV5BTCUSDT),
		ExecType: new(bybit.ExecTypeV5Funding),
		Limit:    new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-execution-list.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetClosedPnL(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetClosedPnL(bybit.V5GetPreUpgradeClosedPnLParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   bybit.SymbolV5BTCUSDT,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-closed-pn-l.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetTransactionLog(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetTransactionLog(bybit.V5GetPreUpgradeTransactionLogParam{
		Category: bybit.CategoryV5Option,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-transaction-log.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetDeliveryRecord(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetDeliveryRecord(bybit.V5GetPreUpgradeDeliveryRecordParam{
		Category: bybit.CategoryV5Option,
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-delivery-record.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}

func TestGetSettlementRecord(t *testing.T) {
	client := bybit.NewTestClient().WithAuthFromEnv()
	res, err := client.V5().PreUpgrade().GetSettlementRecord(bybit.V5GetPreUpgradeSettlementRecordParam{
		Category: bybit.CategoryV5Linear,
		Symbol:   new(bybit.SymbolV5ETHPERP),
		Limit:    new(1),
	})
	require.NoError(t, err)
	{
		goldenFilename := "./testdata/v5-preupgrade-get-settlement-record.json"
		testhelper.Compare(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
		testhelper.UpdateFile(t, goldenFilename, testhelper.ConvertToJSON(res.Result))
	}
}
