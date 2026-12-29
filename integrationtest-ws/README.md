# bybit websocket client integration test

There are tests so that we can get to know the changes of bybit websocket response.

The private topics are tested on [demo trading](https://bybit-exchange.github.io/docs/v5/demo): the tests open and close a small position to get a message. The public topics come from mainnet, demo trading has no public stream.

Before run test, export api key and secret of demo trading
```console
$ export BYBIT_TEST_KEY=xxx
$ export BYBIT_TEST_SECRET=xxx
```

Also be sure to have USDT on the demo account

Test with updating golden file
```console
$ make test BYBIT_TEST_UPDATED=true
```

Test
```console
$ make test
```

Test specific method
```
$ make test-spec BYBIT_TEST_METHOD=TestV5Public_OrderBook
```
