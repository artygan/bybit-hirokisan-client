//go:build integrationtest

package integrationtestwsv5

import (
	"testing"

	"github.com/artygan/bybit-hirokisan-client/v2"
	"github.com/artygan/bybit-hirokisan-client/v2/integrationtest-ws/testhelper"
	resthelper "github.com/artygan/bybit-hirokisan-client/v2/integrationtest/testhelper"
	"github.com/stretchr/testify/require"
)

func newPrivateService(t *testing.T) bybit.V5WebsocketPrivateServiceI {
	t.Helper()

	svc, err := testhelper.NewPrivateClient(t).V5().Private()
	require.NoError(t, err)
	require.NoError(t, svc.Subscribe())

	return svc
}

// trade opens a position: the private topics have messages only after a change.
func trade(t *testing.T) func() {
	t.Helper()

	return func() { resthelper.OpenPosition(t, resthelper.NewClient(t), "0.01") }
}

func TestV5Private_Order(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-order.json", svc.SubscribeOrder, trade(t))
}

func TestV5Private_OrderByCategory(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-order-linear.json",
		func(f func(bybit.V5WebsocketPrivateOrderResponse) error) (func() error, error) {
			return svc.SubscribeOrderByCategory(bybit.CategoryV5Linear, f)
		}, trade(t))
}

func TestV5Private_Position(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-position.json", svc.SubscribePosition, trade(t))
}

func TestV5Private_PositionByCategory(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-position-linear.json",
		func(f func(bybit.V5WebsocketPrivatePositionResponse) error) (func() error, error) {
			return svc.SubscribePositionByCategory(bybit.CategoryV5Linear, f)
		}, trade(t))
}

func TestV5Private_Execution(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-execution.json", svc.SubscribeExecution, trade(t))
}

func TestV5Private_ExecutionByCategory(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-execution-linear.json",
		func(f func(bybit.V5WebsocketPrivateExecutionResponse) error) (func() error, error) {
			return svc.SubscribeExecutionByCategory(bybit.CategoryV5Linear, f)
		}, trade(t))
}

func TestV5Private_Wallet(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-wallet.json", svc.SubscribeWallet, trade(t))
}

func TestV5Private_Greeks(t *testing.T) {
	svc := newPrivateService(t)
	testhelper.TestTopic(t, svc, "./testdata/private-v5-greeks.json", svc.SubscribeGreeks, func() {
		resthelper.OpenOptionPosition(t, resthelper.NewClient(t))
	})
}

// The topic has messages only for strategy orders, which the client can not create: only the subscription is tested.
func TestV5Private_Strategy(t *testing.T) {
	svc := newPrivateService(t)

	_, err := svc.SubscribeStrategy(func(bybit.V5WebsocketPrivateStrategyResponse) error { return nil })
	require.NoError(t, err)

	// The answers to the auth and to the subscription.
	for range 2 {
		require.NoError(t, svc.Run())
	}
}
