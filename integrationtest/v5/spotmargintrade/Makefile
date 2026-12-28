BYBIT_TEST_UPDATED=false

test:
	BYBIT_TEST_UPDATED=${BYBIT_TEST_UPDATED} BYBIT_TEST_KEY=${BYBIT_TEST_KEY} BYBIT_TEST_SECRET=${BYBIT_TEST_SECRET} go test github.com/artygan/bybit-hirokisan-client/v2/integrationtest/v5/spotmargintrade -v -tags=integrationtestv5spotmargintrade

test-spec:
	BYBIT_TEST_UPDATED=${BYBIT_TEST_UPDATED} BYBIT_TEST_KEY=${BYBIT_TEST_KEY} BYBIT_TEST_SECRET=${BYBIT_TEST_SECRET} go test github.com/artygan/bybit-hirokisan-client/v2/integrationtest/v5/spotmargintrade -v -tags=integrationtestv5spotmargintrade -run ${BYBIT_TEST_METHOD}

