# bybit client integration test

There are tests so that we can get to know the changes of bybit api response.

The tests run against [demo trading](https://bybit-exchange.github.io/docs/v5/demo): it has virtual funds, so they create real demo orders and positions. A test of an endpoint that demo trading does not serve is skipped.

The values of the responses are different each time, so the tests check only the structure:

- The golden files in `testdata` have the names of the types instead of the values, and one item for a list. A field that is lost, renamed, new or of another type fails the test. An empty list or a null matches everything.
- Everything that Bybit sends must be in the decoded result: a field that the client does not know or a value that it loses fails the test.

After an intended change of a response type record the golden files again and review the diff.

Before run test, export api key and secret of demo trading. Log in to mainnet, switch to "Demo Trading" and create the key there: keys of testnet and mainnet do not work
```console
$ export BYBIT_TEST_KEY=xxx
$ export BYBIT_TEST_SECRET=xxx
```

Also be sure to have USDT on the demo account. Run the packages one by one: `order`, `position`, `account` and `execution` share the state of the account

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
$ make test-spec BYBIT_TEST_METHOD=TestGetKline
```
