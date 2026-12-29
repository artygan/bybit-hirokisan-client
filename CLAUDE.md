# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Go client library for the Bybit V5 REST and WebSocket APIs. This is a fork of `hirokisan/bybit` with its own module path, `github.com/artygan/bybit-hirokisan-client/v2`; the package name is still `bybit`.

## Commands

```bash
make test                                            # go test ./... (offline, httptest-based)
go test -run 'TestV5Order_CreateOrder/success$' .    # single test / subtest
make lint                                            # golangci-lint run
```

`.golangci.yml` is in v2 format and CI pins golangci-lint v2.16 with Go 1.27. A v1 binary can not read the config, and a binary built with an older Go refuses the module. Without a suitable local binary:

```bash
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run
```

### Bybit API docs

The official docs are a git submodule in `docs/bybit` (upstream `bybit-exchange/docs`, shallow). Check endpoint params, responses and enums there first: V5 pages are in `docs/bybit/docs/v5/<group>/*.mdx`, enums in `docs/bybit/docs/v5/enum.mdx`, the changelog in `docs/bybit/docs/changelog/v5.mdx`. Do not edit files inside the submodule.

```bash
git submodule update --init    # after a fresh clone: fetch the pinned version
make docs-update               # move to the latest upstream commit, then commit docs/bybit
```

### Integration tests

`integrationtest/` (REST) and `integrationtest-ws/` (WebSocket) hit Bybit **demo trading** (`DemoBaseURL`, virtual funds) and create real demo orders and positions; public WebSocket topics come from mainnet. The key must be created in the demo trading mode of mainnet. Clients come from the `testhelper` packages, not from `NewTestClient()`, which is still testnet. In a test of an endpoint that is not in `docs/bybit/docs/v5/demo.mdx` call `testhelper.SkipNotInDemo(t, err)` before the error check. `testhelper.Compare` goes right after the request it checks: it compares the structure with the golden file and the raw response with the decoded one, so a field unknown to the client fails the test. All of them have the build tag `integrationtest`, so `make test` never compiles them. They share one account: to run several directories at once use `go test -p 1`. Run from the directory:

```bash
cd integrationtest/v5/market
export BYBIT_TEST_KEY=xxx BYBIT_TEST_SECRET=xxx
make test
make test-spec BYBIT_TEST_METHOD=TestGetKline
make test BYBIT_TEST_UPDATED=true                    # record testdata/*.json: the structure, not the values
```

After changing exported names, compile-check them without network access: `go vet -tags=integrationtest ./...`. `make lint` covers them too, a new directory included: start its test files with `//go:build integrationtest`.

## Architecture

Everything public lives in the single root package `bybit`; file name prefixes do the job of subpackages.

- `v5_<group>_service.go` for REST, `v5_ws_{public,private,trade}*.go` for WebSocket, `v5_enum.go` for enums.
- `client.go`, `client_web_socket.go`, `response.go`, `enum.go` — transport, envelope and enums without the `V5` suffix that V5 uses too.
- The previous API generations (`Future()`, `Derivative()`, `Spot()`) are removed.
- `V5().SpotLeverageToken()` is an empty deprecated placeholder.

### REST

`Client` (`client.go`) → `client.V5()` → service (`.Order()`) → method. Each service is an exported `V5XxxServiceI` interface plus a struct holding `*Client`.

- Transport helpers: `getPublicly`, `getV5Privately`, `postV5JSON`. Private ones sign with the `X-BAPI-*` headers.
- `Client.Request` checks the envelope with `checkV5ResponseBody`: rate-limit errors come back as `*RateLimitV5Error`, other API errors as `*ErrorResponse`, which also keeps the raw `Result` and `RetExtInfo`.
- Batch endpoints answer `retCode: 0` even when orders are rejected: the statuses are in `RetExtInfo` (`V5BatchRetExtInfo.Err()`).
- `V5()` returns a service over a **copy** of the client. Later changes to the original client (`SyncServerTime`, `With*`) do not reach services obtained earlier.
- `WithContext` also returns a **copy** (the other `With*` change the client itself); the transport helpers take the context from `requestContext()`. The default `http.Client` has a 30 s timeout.
- RSA auth (`WithAuthRSA`) works for REST and for WebSocket auth.

### WebSocket

`NewWebsocketClient().V5().Public(category)` / `.Private()` / `.Trade()` dial immediately and return a service bound to one connection.

- Each topic has its own file with `SubscribeXxx` (returns an unsubscribe func), response types and a param key of a `paramXxxMap` of callbacks. `Run()` reads one message, `judgeTopic` picks the topic, and the callback is looked up by `resp.Key()`. New topics use the generic `subscribeV5Topic` and `callV5TopicFunc` from `v5_ws_topic.go`; older public topics and wallet still have their own add/remove/retrieve functions.
- `judgeTopic` compares topics by prefix in the order of `v5WebsocketPublicTopics` / `v5WebsocketPrivateTopics`, so a longer name goes first (`orderbook.full` before `orderbook`). A rejected subscription or auth is an error from `Run()`.
- `order`, `position`, `execution` and `execution.fast` also have topics per category (`SubscribeXxxByCategory`). The docs do not say which topic name their messages carry: demo trading sends the name with the category, and a message with the general name falls back to the category callback.
- Any error from `Run()` ends the `Start` loop and closes the connection — including an error returned by a user callback, or `ErrFuncNotFound` for a message arriving after unsubscribe. There is no reconnect; callers handle it through `ErrHandler`.
- `mu` guards connection writes only, not the callback maps, so subscribe before `Start`.
- Private needs `Subscribe()` (auth) before any `SubscribeXxx`; Trade needs `Login()`. Trade methods only send a request; results come to the func set with `HandleResponse` before `Start`, and a rejected order does not end `Run()`.
- Services have their own `Start(ctx, errHandler)`. Several can also be run together with `wsClient.Start(ctx, []WebsocketExecutor)`, which reads them in turn in one goroutine and only logs errors.

## Conventions

- Request params: required fields are values, optional fields are pointers with `omitempty`. Tags are `url:"…"` for GET (encoded with `go-querystring`) and `json:"…"` for POST. Cross-field checks go in the method or in a `validate()` on the param.
- Prices, quantities and most timestamps stay `string`, as Bybit sends them.
- Results whose shape depends on category (`GetInstrumentsInfo`, `GetTickers`, WS tickers) have `LinearInverse` / `Option` / `Spot` pointers filled by a custom `UnmarshalJSON`; only the matching one is non-nil. Array-shaped payloads (klines, order books) also use a custom `UnmarshalJSON`.
- Unit tests serve a canned body from `testhelper.NewServer` / `NewWebsocketServer` and compare `resp.Result` with it through `testhelper.Compare`, which is strict JSON equality: adding a field to a response struct means adding it to the test body too. Private endpoints also get an `authentication required` subtest.
- `TestV5DocsExamples` decodes the response examples of `docs/bybit` into the response types and fails on lost fields. Add a row for every new endpoint and topic.
- `NewTestClient()` has no logger, so `WithDebug(true)` on it panics; use `WithLogger`.

### Adding a V5 endpoint

1. Add the method to the service interface, with `V5XxxParam`, `V5XxxResponse` (embeds `CommonV5Response`) and `V5XxxResult` next to it in `v5_<group>_service.go`; enums go in `v5_enum.go`.
2. Add the unit test, and an integration test with a golden file if demo trading can serve it.
3. Add the endpoint to the "Implemented" list in `README.md` and the change to `CHANGELOG.md`.

A new WebSocket topic additionally touches the service interface, struct map, topic constant, ordered topic list and `Run` in `v5_ws_public.go` / `v5_ws_private.go`, and the map initialisation in `v5_client_web_socket_service.go`.
