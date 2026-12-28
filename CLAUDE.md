# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Go client library for the Bybit REST and WebSocket APIs. This checkout is a fork (`artygan/bybit-hirokisan-client`), but the module path is still `github.com/hirokisan/bybit/v2` — keep it in imports.

## Commands

```bash
make test                                            # go test ./... (offline, httptest-based)
go test -run 'TestV5Order_CreateOrder/success$' .    # single test / subtest
make lint                                            # golangci-lint run
```

`.golangci.yml` is in v1 format and CI pins golangci-lint v1.61 with Go 1.23. A v2 binary fails with `unsupported version of the configuration`; use v1.61 instead of migrating the config:

```bash
GOTOOLCHAIN=go1.23.12 go run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.61.0 run
```

### Bybit API docs

The official docs are a git submodule in `docs/bybit` (upstream `bybit-exchange/docs`, shallow). Check endpoint params, responses and enums there first: V5 pages are in `docs/bybit/docs/v5/<group>/*.mdx`, enums in `docs/bybit/docs/v5/enum.mdx`, the changelog in `docs/bybit/docs/changelog/v5.mdx`. Do not edit files inside the submodule.

```bash
git submodule update --init    # after a fresh clone: fetch the pinned version
make docs-update               # move to the latest upstream commit, then commit docs/bybit
```

### Integration tests

`integrationtest/` (REST) and `integrationtest-ws/` (WebSocket) hit the real Bybit **testnet** and create/cancel real testnet orders. Each directory has its own build tag, so `make test` never compiles them. Run from the directory:

```bash
cd integrationtest/v5/market
export BYBIT_TEST_KEY=xxx BYBIT_TEST_SECRET=xxx
make test
make test-spec BYBIT_TEST_METHOD=TestGetKline
make test BYBIT_TEST_UPDATED=true                    # rewrite testdata/*.json golden files
```

After changing exported names, compile-check them without network access: `go vet -tags=integrationtestv5market ./...` (the tag is in the first line of each test file).

## Architecture

Everything public lives in the single root package `bybit`; file name prefixes do the job of subpackages.

- `v5_*` — the current API, where new work goes. `v5_<group>_service.go` for REST, `v5_ws_{public,private,trade}*.go` for WebSocket, `v5_enum.go` for enums.
- `future_*`, `derivative_*`, `spot_v1.go`, `ws_spot_v1*` — deprecated API generations. Endpoints shared by several products sit in `FutureCommonService` / `DerivativeCommonService`, which the product services embed.
- `CopyTrading`, `AccountAsset`, `USDCContract`, `Spot().V3()`, `V5().SpotLeverageToken()` are empty placeholders.

### REST

`Client` (`client.go`) → accessor (`client.V5()`, `client.Future()`, …) → service (`.Order()`) → method. Each service is an exported `XxxServiceI` interface plus a struct holding `*Client`.

Bybit generations differ in both signing and response envelope, so the transport helper and the body checker must match the generation:

| | V5 | Legacy |
|---|---|---|
| Private helpers | `getV5Privately`, `postV5JSON` | `getPrivately`, `postJSON`, `postForm`, `deletePrivately` |
| Signature | `X-BAPI-*` headers | `api_key`/`timestamp`/`sign` in query or body |
| Envelope | `CommonV5Response` (`retCode`) | `CommonResponse` (`ret_code`); Derivative uses `CommonV3Response` |
| Rate-limit error | `RateLimitV5Error` | `RateLimitError` (none for Derivative) |

Public endpoints of every generation use `getPublicly`. Other API errors come back as `*ErrorResponse`; for V5 it also keeps the raw `Result` and `RetExtInfo`. Batch endpoints answer `retCode: 0` even when orders are rejected: the statuses are in `RetExtInfo` (`V5BatchRetExtInfo.Err()`).

- `V5()` and `Derivative()` return a service over a **copy** of the client with a different `checkResponseBody`. Later changes to the original client (`SyncServerTime`, `With*`) do not reach services obtained earlier.
- RSA auth (`WithAuthRSA`) works for V5 REST and for WebSocket auth. Legacy REST helpers ignore it and would sign with an empty HMAC secret.

### WebSocket

`NewWebsocketClient().V5().Public(category)` / `.Private()` / `.Trade()` dial immediately and return a service bound to one connection.

- Each topic has its own file with `SubscribeXxx` (returns an unsubscribe func), response types and a param key of a `paramXxxMap` of callbacks. `Run()` reads one message, `judgeTopic` picks the topic, and the callback is looked up by `resp.Key()`. New topics use the generic `subscribeV5Topic` and `callV5TopicFunc` from `v5_ws_topic.go`; older public topics and wallet still have their own add/remove/retrieve functions.
- `judgeTopic` compares topics by prefix in the order of `v5WebsocketPublicTopics` / `v5WebsocketPrivateTopics`, so a longer name goes first (`orderbook.full` before `orderbook`). A rejected subscription or auth is an error from `Run()`.
- `order`, `position`, `execution` and `execution.fast` also have topics per category (`SubscribeXxxByCategory`). The docs do not say which topic name their messages carry, so a message with the general name falls back to the category callback.
- Any error from `Run()` ends the `Start` loop and closes the connection — including an error returned by a user callback, or `func not found` for a message arriving after unsubscribe. There is no reconnect; callers handle it through `ErrHandler`.
- `mu` guards connection writes only, not the callback maps, so subscribe before `Start`.
- Private needs `Subscribe()` (auth) before any `SubscribeXxx`; Trade needs `Login()`. Trade methods only send a request; results come to the func set with `HandleResponse` before `Start`, and a rejected order does not end `Run()`.
- V5 services have their own `Start(ctx, errHandler)`. Legacy spot services can also be run together with `wsClient.Start(ctx, []WebsocketExecutor)`.

## Conventions

- Request params: required fields are values, optional fields are pointers with `omitempty`. Tags are `url:"…"` for GET (encoded with `go-querystring`) and `json:"…"` for POST. Cross-field checks go in the method or in a `validate()` on the param.
- Prices, quantities and most timestamps stay `string`, as Bybit sends them.
- Results whose shape depends on category (`GetInstrumentsInfo`, `GetTickers`, WS tickers) have `LinearInverse` / `Option` / `Spot` pointers filled by a custom `UnmarshalJSON`; only the matching one is non-nil. Array-shaped payloads (klines, order books) also use a custom `UnmarshalJSON`.
- Unit tests serve a canned body from `testhelper.NewServer` / `NewWebsocketServer` and compare `resp.Result` with it through `testhelper.Compare`, which is strict JSON equality: adding a field to a response struct means adding it to the test body too. Private endpoints also get an `authentication required` subtest.
- `TestV5DocsExamples` decodes the response examples of `docs/bybit` into the response types and fails on lost fields. Add a row for every new endpoint and topic.
- `NewTestClient()` has no logger, so `WithDebug(true)` on it panics; use `WithLogger`.

### Adding a V5 endpoint

1. Add the method to the service interface, with `V5XxxParam`, `V5XxxResponse` (embeds `CommonV5Response`) and `V5XxxResult` next to it in `v5_<group>_service.go`; enums go in `v5_enum.go`.
2. Add the unit test, and an integration test with a golden file if testnet can serve it.
3. Add the endpoint to the "Implemented" list in `README.md` and the change to `CHANGELOG.md`.

A new WebSocket topic additionally touches the service interface, struct map, topic constant, ordered topic list and `Run` in `v5_ws_public.go` / `v5_ws_private.go`, and the map initialisation in `v5_client_web_socket_service.go`.
