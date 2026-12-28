[![Go Report Card](https://goreportcard.com/badge/github.com/hirokisan/bybit)](https://goreportcard.com/report/github.com/hirokisan/bybit)
[![golangci-lint](https://github.com/hirokisan/bybit/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/hirokisan/bybit/actions/workflows/golangci-lint.yml)
[![test](https://github.com/hirokisan/bybit/actions/workflows/test.yml/badge.svg)](https://github.com/hirokisan/bybit/actions/workflows/test.yml)

# bybit

bybit is a bybit client for the Go programming language.

## Usage

### REST API

```golang
import "github.com/hirokisan/bybit/v2"

client := bybit.NewClient().WithAuth("your api key", "your api secret")
res, err := client.Future().InversePerpetual().Balance(bybit.CoinBTC)
// do as you want
```

V5 usage
```golang
import "github.com/hirokisan/bybit/v2"

client := bybit.NewClient().WithAuth("your api key", "your api secret")
res, err := client.V5().Account().GetWalletBalance(bybit.AccountTypeV5UNIFIED, nil)
// do as you want
```

### Hosts

By default the clients use the mainnet hosts `api.bybit.com` and `stream.bybit.com`. An account of a regional site works only with the hosts of that site. Select them with `WithBaseURL`:

```golang
import "github.com/hirokisan/bybit/v2"

client := bybit.NewClient().WithBaseURL(bybit.KazakhstanBaseURL).WithAuth("your api key", "your api secret")
wsClient := bybit.NewWebsocketClient().WithBaseURL(bybit.KazakhstanWebsocketBaseURL).WithAuth("your api key", "your api secret")
```

| Site | REST | WebSocket |
| --- | --- | --- |
| Mainnet, also Brazil and Argentina | `MainNetBaseURL`, `MainNetBaseURL2` | `WebsocketBaseURL`, `WebsocketBaseURL2` |
| Testnet | `TestNetBaseURL` | `TestWebsocketBaseURL` |
| Turkey | `TurkeyBaseURL` | `TurkeyWebsocketBaseURL` |
| Kazakhstan | `KazakhstanBaseURL` | `KazakhstanWebsocketBaseURL` |
| EU | `EUBaseURL` | `EUWebsocketBaseURL` |
| Georgia | `GeorgiaBaseURL` | `GeorgiaWebsocketBaseURL` |
| Indonesia | `IndonesiaBaseURL` | `IndonesiaWebsocketBaseURL` |
| United Arab Emirates | `UAEBaseURL` | not documented by Bybit |
| Japan | `JapanBaseURL` | `JapanWebsocketBaseURL` |
| Spark Fintech (Hong Kong) | `SparkFintechBaseURL` | `SparkFintechWebsocketBaseURL` |

### WebSocket API

for single use
```golang
import "github.com/hirokisan/bybit/v2"

wsClient := bybit.NewWebsocketClient()
svc, err := wsClient.Spot().V1().PublicV1()
if err != nil {
	return err
}
_, err = svc.SubscribeTrade(bybit.SymbolSpotBTCUSDT, func(response bybit.SpotWebsocketV1PublicV1TradeResponse) error {
	// do as you want
})
if err != nil {
	return err
}
svc.Start(context.Background())
```

for multiple use
```golang
import "github.com/hirokisan/bybit/v2"

wsClient := bybit.NewWebsocketClient()

executors := []bybit.WebsocketExecutor{}

svcRoot := wsClient.Spot().V1()
{
	svc, err := svcRoot.PublicV1()
	if err != nil {
		return err
	}
	_, err = svc.SubscribeTrade(bybit.SymbolSpotBTCUSDT, func(response bybit.SpotWebsocketV1PublicV1TradeResponse) error {
		// do as you want
	})
	if err != nil {
		return err
	}
	executors = append(executors, svc)
}
{
	svc, err := svcRoot.PublicV2()
	if err != nil {
		return err
	}
	_, err = svc.SubscribeTrade(bybit.SymbolSpotBTCUSDT, func(response bybit.SpotWebsocketV1PublicV2TradeResponse) error {
		// do as you want
	})
	if err != nil {
		return err
	}
	executors = append(executors, svc)
}

wsClient.Start(context.Background(), executors)
```

V5 usage
```golang
import "github.com/hirokisan/bybit/v2"

wsClient := bybit.NewWebsocketClient().WithBaseURL(bybit.TestWebsocketBaseURL).WithAuth("key", "secret")
svc, err := wsClient.V5().Private()
if err != nil {
	// handle dialing error
}

err = svc.Subscribe()
if err != nil {
	// handle subscription error
}

_, err = svc.SubscribePosition(func(position bybit.V5WebsocketPrivatePositionResponse) error {
	// handle new position information
})
if err != nil {
	// handle registration error
}

errHandler := func(isWebsocketClosed bool, err error) {
	// Connection issue (timeout, etc.).

	// At this point, the connection is dead and you must handle the reconnection yourself
}

err = svc.Start(context.Background(), errHandler)
if err != nil {
	// handle reconnection (ping issue, etc.). Probably can be ignored as the errHandler would be notified too
}
```

V5 order entry
```golang
import "github.com/hirokisan/bybit/v2"

wsClient := bybit.NewWebsocketClient().WithAuth("key", "secret")
svc, err := wsClient.V5().Trade()
if err != nil {
	// handle dialing error
}

// The methods below only send a request. Its result comes here.
svc.HandleResponse(func(resp bybit.V5WebsocketTradeResponse) error {
	if err := resp.Err(); err != nil {
		// Bybit has rejected the request with the ID resp.ReqID, or some orders of a batch
	}
	return nil // an error closes the connection
})

if err := svc.Login(); err != nil {
	// handle sending error
}

go svc.Start(context.Background(), errHandler)

err = svc.CreateOrder([]*bybit.V5CreateOrderParam{{
	Category:  bybit.CategoryV5Linear,
	Symbol:    bybit.SymbolV5BTCUSDT,
	Side:      bybit.SideBuy,
	OrderType: bybit.OrderTypeMarket,
	Qty:       "0.001",
}}, bybit.WithReqID("my-request-1"))
if err != nil {
	// the request is not sent
}
```

## Implemented

The following API endpoints have been implemented

### REST API V5

#### Market

- [`/v5/market/kline` Get Kline](https://bybit-exchange.github.io/docs/v5/market/kline)
- [`/v5/market/mark-price-kline` Get Mark Price Kline](https://bybit-exchange.github.io/docs/v5/market/mark-kline)
- [`/v5/market/index-price-kline` Get Index Price Kline](https://bybit-exchange.github.io/docs/v5/market/index-kline)
- [`/v5/market/premium-index-price-kline` Get Premium Index Price Kline](https://bybit-exchange.github.io/docs/v5/market/preimum-index-kline)
- [`/v5/market/instruments-info` Get Instruments Info](https://bybit-exchange.github.io/docs/v5/market/instrument)
- [`/v5/market/orderbook` Get Orderbook](https://bybit-exchange.github.io/docs/v5/market/orderbook)
- [`/v5/market/tickers` Get Tickers](https://bybit-exchange.github.io/docs/v5/market/tickers)
- [`/v5/market/funding/history` Get Funding Rate History](https://bybit-exchange.github.io/docs/v5/market/history-fund-rate)
- [`/v5/market/recent-trade` Get Public Trading History](https://bybit-exchange.github.io/docs/v5/market/recent-trade)
- [`/v5/market/open-interest` Get Open Interest](https://bybit-exchange.github.io/docs/v5/market/open-interest)
- [`/v5/market/historical-volatility` Get Historical Volatility](https://bybit-exchange.github.io/docs/v5/market/iv)
- [`/v5/market/insurance` Get Insurance](https://bybit-exchange.github.io/docs/v5/market/insurance)
- [`/v5/market/risk-limit` Get Risk Limit](https://bybit-exchange.github.io/docs/v5/market/risk-limit)
- [`/v5/market/time` Get Bybit Server Time](https://bybit-exchange.github.io/docs/v5/market/time)
- [`/v5/market/new-delivery-price` Get New Delivery Price](https://bybit-exchange.github.io/docs/v5/market/new-delivery-price)
- [`/v5/market/account-ratio` Get Long Short Ratio](https://bybit-exchange.github.io/docs/v5/market/long-short-ratio)
- [`/v5/market/adlAlert` Get ADL Alert](https://bybit-exchange.github.io/docs/v5/market/adl-alert)
- [`/v5/market/corporate-action` Query Corporate Action](https://bybit-exchange.github.io/docs/v5/market/corporate-action)
- [`/v5/market/fee-group-info` Get Fee Group Structure](https://bybit-exchange.github.io/docs/v5/market/fee-group-info)
- [`/v5/market/full_orderbook` Get Full Depth Orderbook](https://bybit-exchange.github.io/docs/v5/market/full-ob)
- [`/v5/market/index-price-components` Get Index Price Components](https://bybit-exchange.github.io/docs/v5/market/index-components)
- [`/v5/market/instrument-summary` Get Instrument Summary](https://bybit-exchange.github.io/docs/v5/market/instrument-summary)
- [`/v5/market/option-base-coins` Get Option Base Coins](https://bybit-exchange.github.io/docs/v5/market/option-base-coins)
- [`/v5/market/price-limit` Get Order Price Limit](https://bybit-exchange.github.io/docs/v5/market/order-price-limit)

#### Position

- [`/v5/position/list` Get Position Info](https://bybit-exchange.github.io/docs/v5/position)
- [`/v5/position/set-leverage` Set Leverage](https://bybit-exchange.github.io/docs/v5/position/leverage)
- [`/v5/position/switch-isolated` Switch Cross/Isolated Margin (Deprecated)](https://bybit-exchange.github.io/docs/v5/abandon/cross-isolate)
- [`/v5/position/trading-stop` Set Trading Stop](https://bybit-exchange.github.io/docs/v5/position/trading-stop)
- [`/v5/position/switch-mode` Switch Position Mode](https://bybit-exchange.github.io/docs/v5/position/position-mode)
- [`/v5/position/set-tpsl-mode` Set TP/SL Mode (Deprecated)](https://bybit-exchange.github.io/docs/v5/abandon/tpsl-mode)
- [`/v5/position/closed-pnl` Get Closed PnL](https://bybit-exchange.github.io/docs/v5/position/close-pnl)
- [`/v5/position/set-risk-limit` Set Risk Limit (Deprecated)](https://bybit-exchange.github.io/docs/v5/abandon/set-risk-limit)
- [`/v5/execution/list` Get Execution](https://bybit-exchange.github.io/docs/v5/position/execution)
- [`/v5/position/add-margin` Add Or Reduce Margin](https://bybit-exchange.github.io/docs/v5/position/manual-add-margin)
- [`/v5/position/set-auto-add-margin` Set Auto Add Margin](https://bybit-exchange.github.io/docs/v5/position/auto-add-margin)
- [`/v5/position/confirm-pending-mmr` Confirm New Risk Limit](https://bybit-exchange.github.io/docs/v5/position/confirm-mmr)
- [`/v5/position/get-closed-positions` Get Closed Options Positions](https://bybit-exchange.github.io/docs/v5/position/close-position)
- [`/v5/position/move-positions` Move Position](https://bybit-exchange.github.io/docs/v5/position/move-position)
- [`/v5/position/move-history` Get Move Position History](https://bybit-exchange.github.io/docs/v5/position/move-position-history)
- [`/v5/position/symbol-info` Get Futures Leverage](https://bybit-exchange.github.io/docs/v5/position/batch-lvg)

#### Order

- [`/v5/order/create` Place Order](https://bybit-exchange.github.io/docs/v5/order/create-order)
- [`/v5/order/amend` Amend Order](https://bybit-exchange.github.io/docs/v5/order/amend-order)
- [`/v5/order/cancel` Cancel Order](https://bybit-exchange.github.io/docs/v5/order/cancel-order)
- [`/v5/order/realtime` Get Open Orders](https://bybit-exchange.github.io/docs/v5/order/open-order)
- [`/v5/order/cancel-all` Cancel All Orders](https://bybit-exchange.github.io/docs/v5/order/cancel-all)
- [`/v5/order/history` Get Order History](https://bybit-exchange.github.io/docs/v5/order/order-list)
- [`/v5/order/create-batch` Batch Place Order](https://bybit-exchange.github.io/docs/v5/order/batch-place)
- [`/v5/order/amend-batch` Batch Amend Order](https://bybit-exchange.github.io/docs/v5/order/batch-amend)
- [`/v5/order/cancel-batch` Batch Cancel Order](https://bybit-exchange.github.io/docs/v5/order/batch-cancel)
- [`/v5/order/pre-check` Pre Check Order](https://bybit-exchange.github.io/docs/v5/order/pre-check-order)
- [`/v5/order/spot-borrow-check` Get Borrow Quota (Spot)](https://bybit-exchange.github.io/docs/v5/order/spot-borrow-quota)
- [`/v5/order/disconnected-cancel-all` Set Disconnect Cancel All](https://bybit-exchange.github.io/docs/v5/order/dcp)

#### Account

- [`/v5/account/wallet-balance` Get Wallet Balance](https://bybit-exchange.github.io/docs/v5/account/wallet-balance)
- [`/v5/account/account-info` Get Account Info](https://bybit-exchange.github.io/docs/v5/account/account-info)
- [`/v5/account/transaction-log` Get Transaction Log](https://bybit-exchange.github.io/docs/v5/account/transaction-log)
- [`/v5/account/collateral-info` Get Collateral Info](https://bybit-exchange.github.io/docs/v5/account/collateral-info)
- [`/v5/account/set-collateral-switch` Set Collateral Coin](https://bybit-exchange.github.io/docs/v5/account/set-collateral)
- [`/v5/account/set-collateral-switch-batch` Batch Set Collateral Coin](https://bybit-exchange.github.io/docs/v5/account/batch-set-collateral)
- [`/v5/account/fee-rate` Get Fee Rate](https://bybit-exchange.github.io/docs/v5/account/fee-rate)
- [`/v5/account/set-margin-mode` Set Margin Mode](https://bybit-exchange.github.io/docs/v5/account/set-margin-mode)
- [`/v5/account/set-hedging-mode` Set Spot Hedging](https://bybit-exchange.github.io/docs/v5/account/set-spot-hedge)
- [`/v5/account/set-delta-mode` Set Delta Neutral Mode](https://bybit-exchange.github.io/docs/v5/account/set-delta-mode)
- [`/v5/account/set-limit-px-action` Set Price Limit Behaviour](https://bybit-exchange.github.io/docs/v5/account/set-price-limit)
- [`/v5/account/user-setting-config` Get Trade Behaviour Config](https://bybit-exchange.github.io/docs/v5/account/get-user-setting-config)
- [`/v5/account/upgrade-to-uta` Upgrade to Unified Account Pro](https://bybit-exchange.github.io/docs/v5/account/upgrade-unified-account)
- [`/v5/account/borrow` Manual Borrow](https://bybit-exchange.github.io/docs/v5/account/borrow)
- [`/v5/account/borrow-history` Get Borrow History](https://bybit-exchange.github.io/docs/v5/account/borrow-history)
- [`/v5/account/repay` Manual Repay](https://bybit-exchange.github.io/docs/v5/account/repay)
- [`/v5/account/quick-repayment` Repay Liability](https://bybit-exchange.github.io/docs/v5/account/repay-liability)
- [`/v5/account/no-convert-repay` Manual Repay Without Asset Conversion](https://bybit-exchange.github.io/docs/v5/account/no-convert-repay)
- [`/v5/account/mmp-modify` Set MMP](https://bybit-exchange.github.io/docs/v5/account/set-mmp)
- [`/v5/account/mmp-reset` Reset MMP](https://bybit-exchange.github.io/docs/v5/account/reset-mmp)
- [`/v5/account/mmp-state` Get MMP State](https://bybit-exchange.github.io/docs/v5/account/get-mmp-state)
- [`/v5/account/query-dcp-info` Get DCP Info](https://bybit-exchange.github.io/docs/v5/account/dcp-info)
- [`/v5/account/smp-group` Get SMP Group ID](https://bybit-exchange.github.io/docs/v5/account/smp-group)
- [`/v5/account/option-asset-info` Get Option Asset Info](https://bybit-exchange.github.io/docs/v5/account/option-asset-info)
- [`/v5/account/pay-info` Get Pay Info](https://bybit-exchange.github.io/docs/v5/account/pay-info)
- [`/v5/account/trade-info-for-analysis` Get Trade Info For Analysis](https://bybit-exchange.github.io/docs/v5/account/trade-info-for-analysis)
- [`/v5/account/withdrawal` Get Transferable Amount (Unified)](https://bybit-exchange.github.io/docs/v5/account/unified-trans-amnt)
- [`/v5/account/instruments-info` Get Account Instruments Info](https://bybit-exchange.github.io/docs/v5/account/instrument)
- [`/v5/account/demo-apply-money` Request Demo Trading Funds](https://bybit-exchange.github.io/docs/v5/demo#request-demo-trading-funds)

#### Asset

- [`/v5/asset/transfer/inter-transfer` Create Internal Transfer](https://bybit-exchange.github.io/docs/v5/asset/create-inter-transfer)
- [`/v5/asset/transfer/query-inter-transfer-list` Get Internal Transfer Records](https://bybit-exchange.github.io/docs/v5/asset/inter-transfer-list)
- [`/v5/asset/transfer/query-account-coins-balance` Get All Coins Balance](https://bybit-exchange.github.io/docs/v5/asset/all-balance)
- [`/v5/asset/deposit/query-record` Get Deposit Records](https://bybit-exchange.github.io/docs/v5/asset/deposit-record)
- [`/v5/asset/deposit/query-sub-member-record` Get Sub Deposit Records](https://bybit-exchange.github.io/docs/v5/asset/sub-deposit-record)
- [`/v5/asset/deposit/query-internal-record` Get Internal Deposit Records](https://bybit-exchange.github.io/docs/v5/asset/internal-deposit-record)
- [`/v5/asset/deposit/query-address` Get Master Deposit Address](https://bybit-exchange.github.io/docs/v5/asset/master-deposit-addr)
- [`/v5/asset/withdraw/query-record` Get Withdrawal Records](https://bybit-exchange.github.io/docs/v5/asset/withdraw-record)
- [`/v5/asset/coin/query-info` Get Coin Info](https://bybit-exchange.github.io/docs/v5/asset/coin-info)
- [`/v5/asset/withdraw/create` Withdraw](https://bybit-exchange.github.io/docs/v5/asset/withdraw)
- [`/v5/asset/transfer/universal-transfer` Create Universal Transfer](https://bybit-exchange.github.io/docs/v5/asset/unitransfer)
- [`/v5/asset/transfer/query-universal-transfer-list` Get Universal Transfer Records](https://bybit-exchange.github.io/docs/v5/asset/unitransfer-list)
- [`/v5/asset/travel-rule/deposit/submit` Submit Deposit Originator Info](https://bybit-exchange.github.io/docs/v5/asset/deposit/submit-info)
- [`/v5/asset/asset-overview` Asset Overview](https://bybit-exchange.github.io/docs/v5/asset/balance/asset-overview)
- [`/v5/asset/total-members-assets` Get Total Members Assets](https://bybit-exchange.github.io/docs/v5/asset/total-members-assets)
- [`/v5/asset/portfolio-margin` Get Portfolio Margin Info](https://bybit-exchange.github.io/docs/v5/asset/portfolio-margin)
- [`/v5/asset/coin-greeks` Get Coin Greeks](https://bybit-exchange.github.io/docs/v5/account/coin-greeks)
- [`/v5/asset/fundinghistory` Funding Account Transaction History](https://bybit-exchange.github.io/docs/v5/asset/fund-history)
- [`/v5/asset/delivery-record` Get Delivery Record](https://bybit-exchange.github.io/docs/v5/asset/delivery)
- [`/v5/asset/settlement-record` Get USDC Session Settlement](https://bybit-exchange.github.io/docs/v5/asset/settlement)
- [`/v5/asset/deposit/deposit-to-account` Set Deposit Account](https://bybit-exchange.github.io/docs/v5/asset/deposit/set-deposit-acct)
- [`/v5/asset/deposit/query-sub-member-address` Get Sub Deposit Address](https://bybit-exchange.github.io/docs/v5/asset/deposit/sub-deposit-addr)
- [`/v5/asset/transfer/query-account-coin-balance` Get Single Coin Balance](https://bybit-exchange.github.io/docs/v5/asset/balance/account-coin-balance)
- [`/v5/asset/transfer/query-sub-member-list` Get Sub UID](https://bybit-exchange.github.io/docs/v5/asset/sub-uid-list)
- [`/v5/asset/transfer/query-transfer-coin-list` Get Transferable Coin](https://bybit-exchange.github.io/docs/v5/asset/transfer/transferable-coin)
- [`/v5/asset/withdraw/cancel` Cancel Withdrawal](https://bybit-exchange.github.io/docs/v5/asset/withdraw/cancel-withdraw)
- [`/v5/asset/withdraw/query-address` Get Withdrawal Address List](https://bybit-exchange.github.io/docs/v5/asset/withdraw/withdraw-address)
- [`/v5/asset/withdraw/vasp/list` Get available VASPs](https://bybit-exchange.github.io/docs/v5/asset/withdraw/vasp-list)
- [`/v5/asset/withdraw/withdrawable-amount` Get Withdrawable Amount](https://bybit-exchange.github.io/docs/v5/asset/balance/delay-amount)
- [`/v5/asset/exchange/query-coin-list` Get Convert Coin List](https://bybit-exchange.github.io/docs/v5/asset/convert/convert-coin-list)
- [`/v5/asset/exchange/quote-apply` Request a Quote](https://bybit-exchange.github.io/docs/v5/asset/convert/apply-quote)
- [`/v5/asset/exchange/convert-execute` Confirm a Quote](https://bybit-exchange.github.io/docs/v5/asset/convert/confirm-quote)
- [`/v5/asset/exchange/convert-result-query` Get Convert Status](https://bybit-exchange.github.io/docs/v5/asset/convert/get-convert-result)
- [`/v5/asset/exchange/query-convert-history` Get Convert History](https://bybit-exchange.github.io/docs/v5/asset/convert/get-convert-history)
- [`/v5/asset/exchange/order-record` Get Coin Exchange Records](https://bybit-exchange.github.io/docs/v5/asset/exchange)
- [`/v5/asset/covert/small-balance-list` Get Small Balance Coins](https://bybit-exchange.github.io/docs/v5/asset/convert-small-balance/small-balanc-coins)
- [`/v5/asset/covert/get-quote` Request a Quote](https://bybit-exchange.github.io/docs/v5/asset/convert-small-balance/request-quote)
- [`/v5/asset/covert/small-balance-execute` Confirm a Quote](https://bybit-exchange.github.io/docs/v5/asset/convert-small-balance/confirm-quote)
- [`/v5/asset/covert/small-balance-history` Get Exchange History](https://bybit-exchange.github.io/docs/v5/asset/convert-small-balance/exchange-history)

#### User

- [`/v5/user/query-api` Get API Key Information](https://bybit-exchange.github.io/docs/v5/user/apikey-info)
- [`/v5/user/create-sub-member` Create Sub UID](https://bybit-exchange.github.io/docs/v5/user/create-subuid)
- [`/v5/user/create-sub-api` Create Sub UID API Key](https://bybit-exchange.github.io/docs/v5/user/create-subuid-apikey)
- [`/v5/user/query-sub-members` Get Sub UID List (Limited Quantity)](https://bybit-exchange.github.io/docs/v5/user/subuid-list)
- [`/v5/user/update-api` Modify Master API Key](https://bybit-exchange.github.io/docs/v5/user/modify-master-apikey)
- [`/v5/user/update-sub-api` Modify Sub API Key](https://bybit-exchange.github.io/docs/v5/user/modify-sub-apikey)
- [`/v5/user/delete-api` Delete Master API Key](https://bybit-exchange.github.io/docs/v5/user/rm-master-apikey)
- [`/v5/user/delete-sub-api` Delete Sub API Key](https://bybit-exchange.github.io/docs/v5/user/rm-sub-apikey)
- [`/v5/user/sub-apikeys` Get Sub Account All API Keys](https://bybit-exchange.github.io/docs/v5/user/list-sub-apikeys)
- [`/v5/user/submembers` Get Sub UID List (Unlimited)](https://bybit-exchange.github.io/docs/v5/user/page-subuid)
- [`/v5/user/escrow_sub_members` Get Fund Custodial Sub Acct](https://bybit-exchange.github.io/docs/v5/user/fund-subuid-list)
- [`/v5/user/del-submember` Delete Sub UID](https://bybit-exchange.github.io/docs/v5/user/rm-subuid)
- [`/v5/user/frozen-sub-member` Freeze Sub UID](https://bybit-exchange.github.io/docs/v5/user/froze-subuid)
- [`/v5/user/create-demo-member` Create Demo Account](https://bybit-exchange.github.io/docs/v5/demo#create-demo-account)
- [`/v5/user/get-member-type` Get UID Wallet Type](https://bybit-exchange.github.io/docs/v5/user/wallet-type)
- [`/v5/user/agreement` Sign Agreement](https://bybit-exchange.github.io/docs/v5/user/sign-agreement)
- [`/v5/user/invitation/code` Get Referral Code](https://bybit-exchange.github.io/docs/v5/user/referral-code)
- [`/v5/user/invitation/referrals` Get Friend Referrals](https://bybit-exchange.github.io/docs/v5/user/friend-referral)
- [`/v5/user/aff-customer-info` Get Affiliate User Info](https://bybit-exchange.github.io/docs/v5/affiliate/affiliate-info)

#### Spot Margin Trade

- [`/v5/spot-margin-trade/state` Get Status And Leverage](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/status)
- [`/v5/spot-margin-trade/switch-mode` Toggle Margin Trade](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/switch-mode)
- [`/v5/spot-margin-trade/set-leverage` Set Leverage](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/set-leverage)
- [`/v5/spot-margin-trade/data` Get VIP Margin Data](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/vip-margin)
- [`/v5/spot-margin-trade/currency-data` Get Currency Data](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/currency-data)
- [`/v5/spot-margin-trade/coinstate` Get Coin State](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/coinstate)
- [`/v5/spot-margin-trade/collateral` Get Tiered Collateral Ratio](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/tier-collateral-ratio)
- [`/v5/spot-margin-trade/position-tiers` Get Position Tiers](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/position-tiers)
- [`/v5/spot-margin-trade/interest-rate-history` Get Historical Interest Rate](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/historical-interest)
- [`/v5/spot-margin-trade/liability` Get Liability Info](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/liability)
- [`/v5/spot-margin-trade/max-borrowable` Get Max Borrowable Amount](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/max-borrowable)
- [`/v5/spot-margin-trade/repayment-available-amount` Get Available Amount to Repay](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/repayment-available-amount)
- [`/v5/spot-margin-trade/get-auto-repay-mode` Get Auto Repay Mode](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/get-auto-repay-mode)
- [`/v5/spot-margin-trade/set-auto-repay-mode` Set Auto Repay Mode](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/set-auto-repay-mode)
- [`/v5/spot-margin-trade/get-trade-auto-repay` Get Trade Auto Repay](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/get-trade-auto-repay)
- [`/v5/spot-margin-trade/set-trade-auto-repay` Set Trade Auto Repay](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/set-trade-auto-repay)
- [`/v5/spot-margin-trade/fixedborrow` Fixed-Rate Borrow](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow)
- [`/v5/spot-margin-trade/fixedborrow-contract-info` Get Fixed-Rate Borrow Contract Info](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-contract-info)
- [`/v5/spot-margin-trade/fixedborrow-interest-accrued` Query Fixed-Rate Borrow Penalty Interest](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-interest-accrued)
- [`/v5/spot-margin-trade/fixedborrow-order-cancel` Cancel Fixed-Rate Borrow Order](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-order-cancel)
- [`/v5/spot-margin-trade/fixedborrow-order-info` Get Fixed-Rate Borrow Order Info](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-order-info)
- [`/v5/spot-margin-trade/fixedborrow-order-quote` Get Fixed-Rate Borrow Order Quote](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-order-quote)
- [`/v5/spot-margin-trade/fixedborrow-renew` Renew Fixed-Rate Borrow](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixedborrow-renew)
- [`/v5/spot-margin-trade/fixed-available-inventory` Get Fixed-Rate Available Inventory](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/fixed-available-inventory)
- [`/v5/spot-margin-trade/flexible-available-inventory` Get Flexible Available Inventory](https://bybit-exchange.github.io/docs/v5/spot-margin-uta/flexible-available-inventory)

#### Rate Limit

- [`/v5/apilimit/set` Set Rate Limit](https://bybit-exchange.github.io/docs/v5/rate-limit/rules-for-pros/apilimit-set)
- [`/v5/apilimit/query` Get Rate Limit](https://bybit-exchange.github.io/docs/v5/rate-limit/rules-for-pros/apilimit-query)
- [`/v5/apilimit/query-all` Get All Rate Limits](https://bybit-exchange.github.io/docs/v5/rate-limit/rules-for-pros/apilimit-query-all)
- [`/v5/apilimit/query-cap` Get Rate Limit Cap](https://bybit-exchange.github.io/docs/v5/rate-limit/rules-for-pros/apilimit-query-cap)

#### Announcement

- [`/v5/announcements/index` Get Announcement](https://bybit-exchange.github.io/docs/v5/announcement)

#### Pre-upgrade

- [`/v5/pre-upgrade/order/history` Get Pre-upgrade Order History](https://bybit-exchange.github.io/docs/v5/pre-upgrade/order-list)
- [`/v5/pre-upgrade/execution/list` Get Pre-upgrade Trade History](https://bybit-exchange.github.io/docs/v5/pre-upgrade/execution)
- [`/v5/pre-upgrade/position/closed-pnl` Get Pre-upgrade Closed PnL](https://bybit-exchange.github.io/docs/v5/pre-upgrade/close-pnl)
- [`/v5/pre-upgrade/account/transaction-log` Get Pre-upgrade Transaction Log](https://bybit-exchange.github.io/docs/v5/pre-upgrade/transaction-log)
- [`/v5/pre-upgrade/asset/delivery-record` Get Pre-upgrade Delivery Record](https://bybit-exchange.github.io/docs/v5/pre-upgrade/delivery)
- [`/v5/pre-upgrade/asset/settlement-record` Get Pre-upgrade USDC Session Settlement](https://bybit-exchange.github.io/docs/v5/pre-upgrade/settlement)

### [deprecated] REST API

#### [Derivatives Unified Margin](https://bybit-exchange.github.io/docs/derivativesV3/unified_margin)

##### Market Data Endpoints

- `/derivatives/v3/public/order-book/L2` Get Order Book
- `/derivatives/v3/public/kline` Get Kline
- `/derivatives/v3/public/tickers` Get Latest Information For Symbol
- `/derivatives/v3/public/instruments-info` Get Instrument Info
- `/derivatives/v3/public/mark-price-kline` Get Mark Price Kline
- `/derivatives/v3/public/index-price-kline` Get Index Price Kline

#### [Derivatives Contract](https://bybit-exchange.github.io/docs/derivativesV3/contract)

##### Market Data Endpoints

- `/derivatives/v3/public/order-book/L2` Get Order Book
- `/derivatives/v3/public/kline` Get Kline
- `/derivatives/v3/public/tickers` Get Latest Information For Symbol
- `/derivatives/v3/public/instruments-info` Get Instrument Info
- `/derivatives/v3/public/mark-price-kline` Get Mark Price Kline
- `/derivatives/v3/public/index-price-kline` Get Index Price Kline

#### [Inverse Perpetual](https://bybit-exchange.github.io/docs/futuresV2/inverse)

##### Market Data Endpoints

- `/v2/public/orderBook/L2` Order Book
- `/v2/public/kline/list` Query Kline
- `/v2/public/tickers` Latest Information for Symbol
- `/v2/public/trading-records` Public Trading Records
- `/v2/public/symbols` Query Symbol
- `/v2/public/mark-price-kline` Query Mark Price Kline
- `/v2/public/index-price-kline` Query Index Price Kline
- `/v2/public/premium-index-kline` Query Premium Index Kline
- `/v2/public/open-interest` Open Interest
- `/v2/public/big-deal` Latest Big Deal
- `/v2/public/account-ratio` Long-Short Ratio

##### Account Data Endpoints

- `/v2/private/order/create` Place Active Order
- `/v2/private/order/list` Get Active Order
- `/v2/private/order/cancel` Cancel Active Order
- `/v2/private/order/cancelAll` Cancel All Active Orders
- `/v2/private/order` Query Active Order (real-time)
- `/v2/private/stop-order/create` Place Conditional Order
- `/v2/private/stop-order/list` Get Conditional Order
- `/v2/private/stop-order/cancel` Cancel Conditional Order
- `/v2/private/stop-order/cancelAll` Cancel All Conditional Orders
- `/v2/private/stop-order` Query Conditional Order (real-time)
- `/v2/private/position/list` My Position
- `/v2/private/position/trading-stop` Set Trading-Stop
- `/v2/private/position/leverage/save` Set Leverage
- `/v2/private/account/api-key` API Key info

##### Wallet Data Endpoints

- `/v2/private/wallet/balance` Get Wallet Balance

#### [USDT Perpetual](https://bybit-exchange.github.io/docs/futuresV2/linear)

##### Market Data Endpoints

- `/v2/public/orderBook/L2` Order Book
- `/public/linear/kline` Query Kline
- `/v2/public/tickers` Latest Information for Symbol
- `/v2/public/symbols` Query Symbol
- `/v2/public/open-interest` Open Interest
- `/v2/public/big-deal` Latest Big Deal
- `/v2/public/account-ratio` Long-Short Ratio

##### Account Data Endpoints

- `/private/linear/order/create` Place Active Order
- `/private/linear/order/list` Get Active Order
- `/private/linear/order/cancel` Cancel Active Order
- `/private/linear/order/cancel-all` Cancel All Active Orders
- `/private/linear/order/replace` Replace Active Order
- `/private/linear/order/search` Query Active Order (real-time)
- `/private/linear/stop-order/create` Place Conditional Order
- `/private/linear/stop-order/list` Get Conditional Order
- `/private/linear/stop-order/cancel` Cancel Conditional Order
- `/private/linear/stop-order/cancel-all` Cancel All Conditional Orders
- `/private/linear/stop-order/search` Query Conditional Order (real-time)
- `/private/linear/position/list` My Position
- `/private/linear/position/set-leverage` Set Leverage
- `/private/linear/position/trading-stop` Set Trading-Stop
- `/private/linear/trade/execution/list` User Trade Records
- `/v2/private/account/api-key` API Key info

##### Wallet Data Endpoints

- `/v2/private/wallet/balance` Get Wallet Balance

#### [Inverse Future](https://bybit-exchange.github.io/docs/futuresV2/inverse_futures)

##### Market Data Endpoints

- `/v2/public/orderBook/L2` Order Book
- `/v2/public/kline/list` Query Kline
- `/v2/public/tickers` Latest Information for Symbol
- `/v2/public/trading-records` Public Trading Records
- `/v2/public/symbols` Query Symbol
- `/v2/public/mark-price-kline` Query Index Price Kline
- `/v2/public/index-price-kline` Query Index Price Kline
- `/v2/public/open-interest` Open Interest
- `/v2/public/big-deal` Latest Big Deal
- `/v2/public/account-ratio` Long-Short Ratio

##### Account Data Endpoints

- `/futures/private/order/create` Place Active Order
- `/futures/private/order/list` Get Active Order
- `/futures/private/order/cancel` Cancel Active Order
- `/futures/private/order/cancelAll` Cancel All Active Orders
- `/futures/private/order` Query Active Order (real-time)
- `/futures/private/stop-order/create` Place Conditional Order
- `/futures/private/stop-order/list` Get Conditional Order
- `/futures/private/stop-order/cancel` Cancel Conditional Order
- `/futures/private/stop-order/cancelAll` Cancel All Conditional Orders
- `/futures/private/stop-order` Query Conditional Order (real-time)
- `/futures/private/position/list` My Position
- `/futures/private/position/trading-stop` Set Trading-Stop
- `/futures/private/position/leverage/save` Set Leverage
- `/v2/private/account/api-key` API Key info

##### Wallet Data Endpoints

- `/v2/private/wallet/balance` Get Wallet Balance

#### [Spot v1](https://bybit-exchange.github.io/docs/spot/v1)

##### Market Data Endpoints

- `/spot/v1/symbols` Query Symbol
- `/spot/quote/v1/depth` Order Book
- `/spot/quote/v1/depth/merged` Merged Order Book
- `/spot/quote/v1/trades` Public Trading Records
- `/spot/quote/v1/kline` Query Kline
- `/spot/quote/v1/ticker/24hr` Latest Information for Symbol
- `/spot/quote/v1/ticker/price` Last Traded Price
- `/spot/quote/v1/ticker/book_ticker` Best Bid/Ask Price

##### Account Data Endpoints

- `/spot/v1/order`
  - Place Active Order
  - Get Active Order
  - Cancel Active Order
  - Fast Cancel Active Order
- `/spot/v1/order/fast` Fast Cancel Active Order
- `/spot/order/batch-cancel` Batch Cancel Active Order
- `/spot/order/batch-fast-cancel` Batch Fast Cancel Active Order
- `/spot/order/batch-cancel-by-ids` Batch Cancel Active Order By IDs
- `/spot/v1/open-orders` Open Orders

##### Wallet Data Endpoints

- `/spot/v1/account` Get Wallet Balance

### WebSocket API

#### Public Topics V5

- [Orderbook](https://bybit-exchange.github.io/docs/v5/websocket/public/orderbook)
- [Kline](https://bybit-exchange.github.io/docs/v5/websocket/public/kline)
- [Ticker](https://bybit-exchange.github.io/docs/v5/websocket/public/ticker)
- [Trade](https://bybit-exchange.github.io/docs/v5/websocket/public/trade)
- [Liquidation (Deprecated)](https://bybit-exchange.github.io/docs/v5/websocket/public/liquidation)
- [AllLiquidation](https://bybit-exchange.github.io/docs/v5/websocket/public/all-liquidation)
- [Full Orderbook](https://bybit-exchange.github.io/docs/v5/websocket/public/full-ob)
- [ADL Alert](https://bybit-exchange.github.io/docs/v5/websocket/public/adl-alert)
- [Insurance Pool](https://bybit-exchange.github.io/docs/v5/websocket/public/insurance-pool)
- [Order Price Limit](https://bybit-exchange.github.io/docs/v5/websocket/public/order-price-limit)

#### Private Topics V5

- [Position](https://bybit-exchange.github.io/docs/v5/websocket/private/position)
- [Order](https://bybit-exchange.github.io/docs/v5/websocket/private/order)
- [Wallet](https://bybit-exchange.github.io/docs/v5/websocket/private/wallet)
- [Execution](https://bybit-exchange.github.io/docs/v5/websocket/private/execution)
- [Fast Execution](https://bybit-exchange.github.io/docs/v5/websocket/private/fast-execution)
- [Greeks](https://bybit-exchange.github.io/docs/v5/websocket/private/greek)
- [DCP](https://bybit-exchange.github.io/docs/v5/websocket/private/dcp)
- [Strategy](https://bybit-exchange.github.io/docs/v5/websocket/private/strategy)

Position, Order, Execution and Fast Execution also have topics of one category, for example `SubscribeOrderByCategory`.

#### [Trade V5](https://bybit-exchange.github.io/docs/v5/websocket/trade/guideline)

- Create
- Amend
- Cancel
- Batch Create
- Batch Amend
- Batch Cancel

#### [deprecated] [Spot v1](https://bybit-exchange.github.io/docs/spot/v1/#t-websocket)

##### Public Topics

- trade

##### Public Topics V2

- trade

##### Private Topics

- outboundAccountInfo

## Integration Tests

There are tests so that we can get to know the changes of bybit api response.

See below

- [REST API Integration Test](./integrationtest/README.md)
- [Websocket API Integration Test](./integrationtest-ws/README.md)

## Contributing

I would like to cover Bybit API and contributions are always welcome. The calling pattern is established, so adding new methods is relatively straightforward. See some PRs like https://github.com/hirokisan/bybit/pull/44.

To submit issues, PRs, and every other help is welcome.
