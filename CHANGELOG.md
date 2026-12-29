# Changelog

## Unreleased

- `DemoBaseURL` and `DemoWebsocketBaseURL`: the hosts of demo trading.
- `V5GetExecutionListItem`: `MarketUnit`.
- `V5GetOrder`: `ActivationPrice`, `TrailingValue` and `TrailingPercentage`, which Bybit sends for open orders.
- The integration tests run against demo trading instead of testnet. They check the structure of the responses instead of the values and cover 12 more endpoints and 10 more WebSocket subscriptions.

## v2.41.0

### Breaking changes

The module path is `github.com/artygan/bybit-hirokisan-client/v2` instead of `github.com/hirokisan/bybit/v2`. Change it in your imports and in `go.mod`, and remove the `replace` directive if you have one. The package name is still `bybit`.

## v2.40.0

This release brings the V5 API in line with the Bybit documentation of December 2026. It has breaking changes: read the next section before the update.

### Breaking changes

The module requires Go 1.27 or later.

Removed, use `V5()` instead:

- All previous generations of the REST API with their types and enums: `Future()`, `Derivative()` and `Spot()` of `Client`.
- The empty services `AccountAsset()`, `CopyTrading()` and `USDCContract()`.
- The spot v1 WebSocket: `Spot()` of `WebSocketClient`. Bybit does not serve it any more.
- `CommonResponse`, `CommonV3Response` and `RateLimitError`. V5 returns `CommonV5Response` and `RateLimitV5Error`.
- The enums `ExecType`, `Direction` and `Order`, which V5 does not use. For executions there is `ExecTypeV5`.

Types:

- `V5WithdrawParam`: `AccountType` is required and has the type `WithdrawAccountTypeV5`; `ForceChain` is `*int`.
- `V5SetTradingStopParam`: `TpslMode` is required and is not a pointer any more.
- `V5GetInternalDepositRecordsRow`: `Type` is `int`. The old type could not decode the response.
- `V5GetAllCoinsBalanceParam`: `WithBonus` is `int`.
- `V5WebsocketPrivateExecutionData`: `StopOrderType` is `string`.
- `V5ApiKeyResult`: `Permissions` has more fields, which changes its anonymous struct type.
- `GetServerTimeResponse` embeds `CommonV5Response` instead of `CommonResponse`, because the time comes from `/v5/market/time` now.
- `ErrorResponse` has the new fields `Result` and `RetExtInfo`, so its values can not be compared with `==`. Compare `RetCode`.
- `V5WebsocketServiceI`: `Public`, `Private` and `Trade` return interfaces, as `V5WebsocketService` does.
- `CreateOrder` and `CancelOrder` of the WebSocket trade service accept options. Calls stay the same, but the type of the methods is different.

Interfaces:

- The `V5…ServiceI` interfaces have many new methods. Your own implementations of them, such as mocks, do not compile until you add the methods. Embed the interface in the mock to avoid this in future.

Behaviour:

- A REST request times out after 30 seconds. Before, there was no limit. Pass your own `http.Client` to `WithHTTPClient` to change that.
- 13 methods of the order, position and asset services return a nil response with an error, as the other methods do. Before, it was a pointer to an empty response. Check the error before you use the response.
- `Client.Request` checks the V5 envelope (`retCode`) and not the one of the previous generations (`ret_code`).
- WebSocket trade: `CreateOrder` and `CancelOrder` return an error unless they get exactly one order, because Bybit accepts only one. Use `BatchCreateOrder` and `BatchCancelOrder`.
- WebSocket trade: a rejected login is returned by `Run` as an error, so `Start` ends and calls the error handler. Before, it was ignored.
- WebSocket public: a rejected subscription is returned by `Run` as an error, so `Start` ends and calls the error handler. Before, it was ignored.
- WebSocket private: the error of a rejected subscription begins with `subscribe failed:` and not with `auth failed:`.
- `SetTradingStop` and `CancelAllOrders` check the parameters by category, see "Fixed".

### Added

REST:

- Market: full order book, new delivery price, long/short ratio, index price components, order price limit, ADL alert, fee group, instrument summary, corporate actions, option base coins and server time.
- Order: batch create, amend and cancel, pre-check, spot borrow quota, disconnect cancel all.
- Position: auto add margin, add or reduce margin, confirm new risk limit, closed option positions, move positions and their history, symbol info.
- Account: borrow and repay, borrow history, transferable amount, margin mode, spot hedging, delta neutral mode, price limit behaviour, DCP info, MMP, SMP group, option asset info, pay info, trade info, instruments, demo funds, upgrade to UTA Pro.
- Asset: delivery and settlement records, coin exchange, conversion, small balance conversion, withdrawable amount, withdrawal cancellation, address book, VASP list, travel rule information, sub deposit addresses, account balances and other endpoints.
- Spot margin trade: the whole group.
- User: sub accounts, their API keys, API key changes, referrals, affiliate data and agreements.
- New groups: `V5().RateLimit()`, `V5().Announcement()` and `V5().PreUpgrade()`.
- Request parameters, response fields and enum values that Bybit has added since the methods were written.
- Constants for the error codes of V5 (`RetCodeV5…`).
- `ErrAuthRequired`, `ErrAlreadyRegistered` and `ErrFuncNotFound` for `errors.Is`.
- `Client.WithContext` sets the context of the requests, see "Cancellation and timeouts" in the README.

WebSocket:

- Public topics: full order book, ADL alert, insurance pool and order price limit.
- Private topics: fast execution, greeks, DCP, strategy, and the order, position and execution topics of one category.
- Trade: `AmendOrder`, `BatchCreateOrder`, `BatchAmendOrder` and `BatchCancelOrder`.
- Trade: `HandleResponse` sets the function that receives the result of every order request. `V5WebsocketTradeResponse.Err` tells what Bybit has rejected.
- Trade: `WithReqID` sets the ID of a request.
- `WebSocketClient`: `WithReferer`, `WithRecvWindow` and `WithMaxActiveTime`.

Hosts:

- Constants for the hosts of the regional sites, see "Hosts" in the README.

### Fixed

- `SetTradingStop` accepts option and a request with only a trailing stop.
- `CancelAllOrders` accepts `orderFilter` for every category.
- `GetMarkPriceKline` accepts option.
- `GetHistoryOrders` accepts several statuses. Since December 3, 2026 Bybit does not return cancelled, rejected and deactivated orders unless they are requested, see the comment of `V5GetHistoryOrdersParam`.
- HTTP errors include the response body, and a 400 response matches `ErrBadRequest` with `errors.Is`.
- `SyncServerTime` uses `/v5/market/time`.
- Public WebSocket topics are matched by prefix and not by substring.
- `GetKline`, `GetMarkPriceKline`, `GetIndexPriceKline` and `GetPremiumIndexPriceKline` return an error instead of a panic when an item has a value that is not a string.

### Deprecated

- `SubscribeLiquidation`: use `SubscribeAllLiquidation`.
- `SetTpSlMode`: set `TpslMode` in `SetTradingStop`.
- `SwitchPositionMarginMode`: use `SetMarginMode` of the account service.
- `SetRiskLimit`: Bybit adjusts the risk limit automatically.
- `V5().SpotLeverageToken()`: Bybit has removed leveraged tokens.
- Account types other than `UNIFIED` and `FUND`, instrument statuses that V5 does not return, and symbols of expired contracts.

## v2.39.1

### Fixed

- `CreateOrder` of V5 sends `reduceOnly`, as V5 expects, instead of `reduce_only`.
- WebSocket authentication works with `WithAuthRSA`.
