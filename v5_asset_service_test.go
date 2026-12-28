package bybit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5Asset_CreateInternalTransfer(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5CreateInternalTransferParam{
			TransferID:      "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			Coin:            CoinBTC,
			Amount:          "0.05",
			FromAccountType: AccountTypeV5UNIFIED,
			ToAccountType:   AccountTypeV5CONTRACT,
		}

		path := "/v5/asset/transfer/inter-transfer"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"transferId": "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
				"status":     "SUCCESS",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().CreateInternalTransfer(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		fmt.Println(resp.Result, respBody["result"])
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5CreateInternalTransferParam{
			TransferID:      "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			Coin:            CoinBTC,
			Amount:          "0.05",
			FromAccountType: AccountTypeV5UNIFIED,
			ToAccountType:   AccountTypeV5CONTRACT,
		}

		path := "/v5/asset/transfer/inter-transfer"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"transferId": "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().CreateInternalTransfer(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetInternalTransferRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetInternalTransferRecordsParam{}

		path := "/v5/asset/transfer/query-inter-transfer-list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"transferId":      "selfTransfer_5ce5b8d9-8477-4bc6-91a4-9a98dad6dc65",
						"coin":            "BTC",
						"amount":          "0.1",
						"fromAccountType": "SPOT",
						"toAccountType":   "CONTRACT",
						"timestamp":       "1637939106000",
						"status":          "SUCCESS",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTYyMjgwLCJtYXhJRCI6MTYyMjgwfQ==",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetInternalTransferRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetInternalTransferRecordsParam{}

		path := "/v5/asset/transfer/query-inter-transfer-list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"transferId":      "selfTransfer_5ce5b8d9-8477-4bc6-91a4-9a98dad6dc65",
						"coin":            "BTC",
						"amount":          "0.1",
						"fromAccountType": "SPOT",
						"toAccountType":   "CONTRACT",
						"timestamp":       "1637939106000",
						"status":          "SUCCESS",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTYyMjgwLCJtYXhJRCI6MTYyMjgwfQ==",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetInternalTransferRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_CreateUniversalTransfer(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5CreateUniversalTransferParam{
			TransferID:      "be7a2462-1138-4e27-80b1-62653f24925e",
			Coin:            CoinETH,
			Amount:          "0.5",
			FromMemberID:    592334,
			ToMemberID:      691355,
			FromAccountType: AccountTypeV5CONTRACT,
			ToAccountType:   AccountTypeV5UNIFIED,
		}

		path := "/v5/asset/transfer/universal-transfer"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"transferId": "be7a2462-1138-4e27-80b1-62653f24925e",
				"status":     "SUCCESS",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().CreateUniversalTransfer(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		fmt.Println(resp.Result, respBody["result"])
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5CreateUniversalTransferParam{
			TransferID:      "be7a2462-1138-4e27-80b1-62653f24925e",
			Coin:            CoinETH,
			Amount:          "0.5",
			FromMemberID:    592334,
			ToMemberID:      691355,
			FromAccountType: AccountTypeV5CONTRACT,
			ToAccountType:   AccountTypeV5UNIFIED,
		}

		path := "/v5/asset/transfer/universal-transfer"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"transferId": "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().CreateUniversalTransfer(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetUniversalTransferRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetUniversalTransferRecordsParam{
			Limit:  testhelper.Ptr(1),
			Cursor: testhelper.Ptr("eyJtaW5JRCI6MTc5NjU3OCwibWF4SUQiOjE3OTY1Nzh9"),
		}

		path := "/v5/asset/transfer/query-universal-transfer-list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"transferId":      "universalTransfer_4c3cfe2f-85cb-11ed-ac09-9e37823c81cd_533285",
						"withdrawReqId":   "30effa41-501f-4020-acd8-e57d9f81e23d",
						"depositReqId":    "c1fb8ebe-e309-472c-8485-c1b78f2048bb",
						"coin":            "USDC",
						"amount":          "1000",
						"timestamp":       "1672134373000",
						"status":          "SUCCESS",
						"fromAccountType": "UNIFIED",
						"toAccountType":   "UNIFIED",
						"fromMemberId":    "533285",
						"toMemberId":      "592324",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTc4OTYwNSwibWF4SUQiOjE3ODk2MDV9",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetUniversalTransferRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetUniversalTransferRecordsParam{
			Limit:  testhelper.Ptr(1),
			Cursor: testhelper.Ptr("eyJtaW5JRCI6MTc5NjU3OCwibWF4SUQiOjE3OTY1Nzh9"),
		}

		path := "/v5/asset/transfer/query-universal-transfer-list"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"list": []map[string]interface{}{
					{
						"transferId":      "universalTransfer_4c3cfe2f-85cb-11ed-ac09-9e37823c81cd_533285",
						"coin":            "USDC",
						"amount":          "1000",
						"timestamp":       "1672134373000",
						"status":          "SUCCESS",
						"fromAccountType": "UNIFIED",
						"toAccountType":   "UNIFIED",
						"fromMemberId":    "533285",
						"toMemberId":      "592324",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTc4OTYwNSwibWF4SUQiOjE3ODk2MDV9",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetUniversalTransferRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetDepositRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetDepositRecordsParam{}

		path := "/v5/asset/deposit/query-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows": []map[string]interface{}{
					{
						"coin":                "USDT",
						"chain":               "ETH",
						"amount":              "10000",
						"txID":                "skip-notification-scene-test-amount-202304160106-146940-USDT",
						"id":                  "160237231",
						"requestId":           "d54a802dfc364921a68684389a2c72bd",
						"batchReleaseLimit":   "-1",
						"depositType":         "0",
						"fromAddress":         "TJ7hhYhVhaxNx6BPyq7yFpqZrQULL3JSdb",
						"taxDepositRecordsId": "0",
						"taxStatus":           0,
						"travelRuleStatus":    4,
						"status":              3,
						"toAddress":           "test-amount-address",
						"tag":                 "",
						"depositFee":          "",
						"successAt":           "1681607166000",
						"confirmations":       "10000",
						"txIndex":             "",
						"blockHash":           "",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTEzMzUzNSwibWF4SUQiOjExMzM1MzV9",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetDepositRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetDepositRecordsParam{}

		path := "/v5/asset/deposit/query-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows": []map[string]interface{}{
					{
						"coin":          "USDT",
						"chain":         "ETH",
						"amount":        "10000",
						"txID":          "skip-notification-scene-test-amount-202304160106-146940-USDT",
						"status":        3,
						"toAddress":     "test-amount-address",
						"tag":           "",
						"depositFee":    "",
						"successAt":     "1681607166000",
						"confirmations": "10000",
						"txIndex":       "",
						"blockHash":     "",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTEzMzUzNSwibWF4SUQiOjExMzM1MzV9",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetDepositRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetSubDepositRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetSubDepositRecordsParam{}

		path := "/v5/asset/deposit/query-sub-member-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows":           []map[string]interface{}{},
				"nextPageCursor": "",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetSubDepositRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetSubDepositRecordsParam{}

		path := "/v5/asset/deposit/query-sub-member-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows":           []map[string]interface{}{},
				"nextPageCursor": "",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetSubDepositRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetInternalDepositRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetInternalDepositRecordsParam{}

		path := "/v5/asset/deposit/query-internal-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows": []map[string]interface{}{
					{
						"id":                  "1103",
						"amount":              "0.1",
						"type":                1,
						"coin":                "ETH",
						"address":             "xxxx***@gmail.com",
						"fromMemberId":        "118027304",
						"txID":                "77c37e5c-d9fa-41e5-bd13-c9b59d95",
						"complianceStatus":    0,
						"taxDepositRecordsId": "0",
						"taxStatus":           0,
						"status":              2,
						"createdTime":         "1705393280",
					},
				},
				"nextPageCursor": "eyJtaW5JRCI6MTEwMywibWF4SUQiOjExMDN9",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetInternalDepositRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetInternalDepositRecordsParam{}

		path := "/v5/asset/deposit/query-internal-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows":           []map[string]interface{}{},
				"nextPageCursor": "",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetInternalDepositRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetMasterDepositAddress(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetMasterDepositAddressParam{}

		path := "/v5/asset/deposit/query-address"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"coin": "eth",
				"chains": []interface{}{
					map[string]interface{}{
						"chainType":         "ERC20",
						"contractAddress":   "831ec7",
						"addressDeposit":    "0xd9e1cd77afa0e50b452a62fbb68a3340602286c3",
						"tagDeposit":        "",
						"chain":             "ETH",
						"batchReleaseLimit": "-1",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetMasterDepositAddress(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetMasterDepositAddressParam{}

		path := "/v5/asset/deposit/query-address"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"coin": "eth",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetMasterDepositAddress(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetWithdrawalRecords(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetWithdrawalRecordsParam{}

		path := "/v5/asset/withdraw/query-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows":           []map[string]interface{}{},
				"nextPageCursor": "",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetWithdrawalRecords(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetWithdrawalRecordsParam{}

		path := "/v5/asset/withdraw/query-record"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows":           []map[string]interface{}{},
				"nextPageCursor": "",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetWithdrawalRecords(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetCoinInfo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetCoinInfoParam{}

		path := "/v5/asset/coin/query-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows": []map[string]interface{}{
					{
						"name":         "BTC",
						"coin":         "BTC",
						"remainAmount": "1500",
						"chains": []map[string]interface{}{
							{
								"chain":                 "BTC",
								"chainType":             "BTC",
								"safeConfirmNumber":     "65",
								"withdrawMax":           "10000000",
								"confirmation":          "1",
								"withdrawFee":           "0.0005",
								"depositMin":            "0.0005",
								"withdrawMin":           "0.001",
								"minAccuracy":           "8",
								"chainDeposit":          "1",
								"chainWithdraw":         "1",
								"withdrawPercentageFee": "0",
								"contractAddress":       "",
							},
						},
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetCoinInfo(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetCoinInfoParam{}

		path := "/v5/asset/coin/query-info"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"rows": []map[string]interface{}{
					{
						"name":         "BTC",
						"coin":         "BTC",
						"remainAmount": "1500",
						"chains": []map[string]interface{}{
							{
								"chain":                 "BTC",
								"chainType":             "BTC",
								"confirmation":          "1",
								"withdrawFee":           "0.0005",
								"depositMin":            "0.0005",
								"withdrawMin":           "0.001",
								"minAccuracy":           "8",
								"chainDeposit":          "1",
								"chainWithdraw":         "1",
								"withdrawPercentageFee": "0",
								"contractAddress":       "",
							},
						},
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetCoinInfo(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_GetAllCoinsBalance(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5GetAllCoinsBalanceParam{}

		path := "/v5/asset/transfer/query-account-coins-balance"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"memberId":    "XXXX",
				"accountType": "FUND",
				"balance": []map[string]interface{}{
					{
						"coin":            "USDC",
						"transferBalance": "0",
						"walletBalance":   "0",
						"bonus":           "",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().GetAllCoinsBalance(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5GetAllCoinsBalanceParam{}

		path := "/v5/asset/transfer/query-account-coins-balance"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"memberId":    "XXXX",
				"accountType": "FUND",
				"balance": []map[string]interface{}{
					{
						"coin":            "USDC",
						"transferBalance": "0",
						"walletBalance":   "0",
						"bonus":           "",
					},
				},
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().GetAllCoinsBalance(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_Withdraw(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		param := V5WithdrawParam{
			Coin:        CoinETH,
			Chain:       testhelper.Ptr("ETH"),
			Address:     "0x99ced129603abc771c0dabe935c326ff6c86645d",
			Tag:         nil,
			Amount:      "24",
			Timestamp:   1672196561407,
			ForceChain:  testhelper.Ptr(1),
			AccountType: WithdrawAccountTypeV5FUND,
			FeeType:     testhelper.Ptr(0),
		}

		path := "/v5/asset/withdraw/create"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"id": "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL).
			WithAuth("test", "test")

		resp, err := client.V5().Asset().Withdraw(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		fmt.Println(resp.Result, respBody["result"])
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
	t.Run("authentication required", func(t *testing.T) {
		param := V5WithdrawParam{
			Coin:        CoinETH,
			Chain:       testhelper.Ptr("ETH"),
			Address:     "0x99ced129603abc771c0dabe935c326ff6c86645d",
			Tag:         nil,
			Amount:      "24",
			Timestamp:   1672196561407,
			ForceChain:  testhelper.Ptr(1),
			AccountType: WithdrawAccountTypeV5FUND,
			FeeType:     testhelper.Ptr(0),
		}

		path := "/v5/asset/withdraw/create"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"transferId": "42c0cfb0-6bca-c242-bc76-4e6df6cbcb16",
			},
		}
		bytesBody, err := json.Marshal(respBody)
		require.NoError(t, err)

		server, teardown := testhelper.NewServer(
			testhelper.WithHandlerOption(path, method, status, bytesBody),
		)
		defer teardown()

		client := NewTestClient().
			WithBaseURL(server.URL)

		_, err = client.V5().Asset().Withdraw(param)
		assert.Error(t, err)
	})
}

func TestV5Asset_Withdraw_Request(t *testing.T) {
	param := V5WithdrawParam{
		Coin:          CoinETH,
		Chain:         testhelper.Ptr("ETH"),
		Address:       "0x99ced129603abc771c0dabe935c326ff6c86645d",
		Amount:        "24",
		Timestamp:     1672196561407,
		ForceChain:    testhelper.Ptr(0),
		AccountType:   WithdrawAccountTypeV5UTA,
		Questionnaire: testhelper.Ptr(`{"key":"value"}`),
	}

	url, got := newV5CaptureServer(t, "/v5/asset/withdraw/create", `{"result":{"id":"10195"}}`)
	client := NewTestClient().WithBaseURL(url).WithAuth("test", "test")

	_, err := client.V5().Asset().Withdraw(param)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"coin": "ETH",
		"chain": "ETH",
		"address": "0x99ced129603abc771c0dabe935c326ff6c86645d",
		"amount": "24",
		"timestamp": 1672196561407,
		"forceChain": 0,
		"accountType": "UTA",
		"questionnaire": "{\"key\":\"value\"}"
	}`, got.Body)

	param.AccountType = ""
	_, err = client.V5().Asset().Withdraw(param)
	assert.ErrorContains(t, err, "accountType")
}

func TestV5Asset_SubmitDepositOriginatorInfo(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/travel-rule/deposit/submit",
		wantBody: `{"deposit_id": 1234567890, "sub_account_id": 0, "questionnaire": "{\"walletType\":0,\"vaspCode\":\"BINANCEUS_VASP\",\"legalType\":\"individual\",\"firstName\":\"John\",\"lastName\":\"Smith\",\"transactionPurpose\":\"Personal investment in long-term holdings\"}"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"travel_rule_status": 2
			},
			"retExtInfo": {},
			"time": 1672197228408
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().SubmitDepositOriginatorInfo(V5SubmitDepositOriginatorInfoParam{
				Questionnaire: "{\"walletType\":0,\"vaspCode\":\"BINANCEUS_VASP\",\"legalType\":\"individual\",\"firstName\":\"John\",\"lastName\":\"Smith\",\"transactionPurpose\":\"Personal investment in long-term holdings\"}",
				DepositID:     1234567890,
				SubAccountID:  testhelper.Ptr(int64(0)),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetAssetOverview(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/asset/asset-overview",
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"totalEquity": "7457023",
				"list": [
					{
						"totalEquity": "20429.51",
						"valuationCurrency": "USD",
						"accountType": "CryptoLoans",
						"coinDetail": [
							{
								"equity": "-0.00100377",
								"coin": "BTC"
							},
							{
								"equity": "50",
								"coin": "MNT"
							}
						],
						"snapshotTime": "1772449024908"
					},
					{
						"totalEquity": "20888.1",
						"valuationCurrency": "USD",
						"accountType": "Earn",
						"snapshotTime": "1772449024908",
						"categories": [
							{
								"coinDetail": [
									{
										"equity": "0.3",
										"coin": "BTC"
									},
									{
										"equity": "100",
										"coin": "MNT"
									}
								],
								"category": "Easy Earn",
								"equity": "20888.1"
							}
						]
					}
				]
			},
			"retExtInfo": {},
			"time": 1772449025426
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetAssetOverview(V5GetAssetOverviewParam{})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetTotalMembersAssets(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/total-members-assets",
		wantQuery: map[string]string{"coin": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"total": "7369376.9136310276027477088095516543224115696",
				"stat": 0,
				"quoteTotal": "126.18796084984636306",
				"list": [
					{
						"origb": "7252396.5385745423203887154762334543224115696",
						"uid": 1001796602,
						"isM": true,
						"stat": 0,
						"items": [
							{
								"origb": "7180203.788461284230524983",
								"stat": 0,
								"type": "ACCOUNT_TYPE_FUND",
								"quoteb": "122.948695007898702577"
							},
							{
								"origb": "17.467024256661260423",
								"stat": 0,
								"type": "ACCOUNT_TYPE_UNIFIED",
								"quoteb": "0.000299092881107213"
							}
						],
						"quoteb": "1"
					}
				]
			},
			"retExtInfo": {},
			"time": 1773230927614
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetTotalMembersAssets(V5GetTotalMembersAssetsParam{
				Coin: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetPortfolioMarginInfo(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/portfolio-margin",
		wantQuery: map[string]string{"baseCoin": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "Success",
			"result": {
				"wallet": {
					"equity": "52197.86892104",
					"cashBalance": "45391.74423708",
					"marginBalance": "52145.70917115",
					"availableBalance": "50893.36062347",
					"accountIM": "1304.50829757",
					"accountMM": "1069.93399838",
					"accountMMRate": "0.0204",
					"accountIMRate": "0.0249"
				},
				"assetPnlRange": [
					{
						"baseCoin": "BTC",
						"totalPnlRanges": {
							"ALL": {
								"pnlRanges": [
									{
										"priceScale": "-0.1",
										"pnls": [
											"-1004.74710000"
										]
									},
									{
										"priceScale": "-0.08",
										"pnls": [
											"-807.88000000"
										]
									}
								]
							},
							"PERPETUAL": {
								"pnlRanges": [
									{
										"priceScale": "-0.1",
										"pnls": [
											"-972.14482880"
										]
									},
									{
										"priceScale": "-0.08",
										"pnls": [
											"-777.71586304"
										]
									}
								]
							},
							"OPTION": {
								"pnlRanges": [
									{
										"priceScale": "-0.1",
										"pnls": [
											"-39.65273684"
										]
									},
									{
										"priceScale": "-0.08",
										"pnls": [
											"-35.80450518"
										]
									}
								]
							}
						},
						"perpPositionPnlRanges": [
							{
								"symbolName": "BTCUSDT",
								"position": "0.038",
								"pnlRanges": [
									{
										"priceScale": "-0.1",
										"pnls": [
											"-972.14482880"
										]
									},
									{
										"priceScale": "-0.08",
										"pnls": [
											"-777.71586304"
										]
									}
								],
								"sessionAvgPrice": "75995.4295",
								"markPrice": "255902.31000000",
								"orderSize": "0.0",
								"contractType": 2,
								"settleCoin": "USDT",
								"symbolAlias": "BTCUSDT"
							}
						],
						"optionExpiryDatePnlRanges": [
							{
								"expiryDateRepresentation": "25SEP26",
								"pnlRanges": [
									{
										"priceScale": "-0.1",
										"pnls": [
											"-24.06747339",
											"-33.15841013",
											"-39.65273684"
										]
									},
									{
										"priceScale": "-0.08",
										"pnls": [
											"-18.12509537",
											"-28.31048642",
											"-35.80450518"
										]
									}
								],
								"optionPositionPnlRanges": [
									{
										"symbolName": "BTC-25SEP26-80000-C-USDT",
										"position": "0.02",
										"pnlRanges": [
											{
												"priceScale": "-0.1",
												"pnls": [
													"-24.06747339",
													"-33.15841013",
													"-39.65273684"
												]
											},
											{
												"priceScale": "-0.08",
												"pnls": [
													"-18.12509537",
													"-28.31048642",
													"-35.80450518"
												]
											}
										],
										"sessionAvgPrice": "0",
										"markPrice": "2608.56395729",
										"orderSize": "0.0",
										"contractType": 5,
										"settleCoin": "USDT"
									}
								]
							}
						],
						"contingency": {
							"optionContingency": "0.00000000",
							"futureDeltaContingency": "56.89174177",
							"optionVegaContingency": "0.00000000",
							"contingencyComponents": "57.69544638",
							"usdtUsdcContingency": "0.00000000",
							"futureContingency": "0.80370460"
						},
						"asset": {
							"coin": "BTC",
							"assetIM": "1274.8190514137673",
							"assetMM": "1062.3492095114727"
						},
						"maxLossPriceMove": "-0.1",
						"maxLossIvShock": "-0.2",
						"totalClosePzFee": "-0.2",
						"spotHedgeInfo": {
							"hedgeSpotSize": "-0.00100006",
							"walletBalance": "-0.00000007",
							"usdIndexPrice": "0",
							"pnlRanges": [
								{
									"priceScale": "-0.1",
									"pnls": [
										"7.05047869"
									]
								},
								{
									"priceScale": "-0.08",
									"pnls": [
										"5.64038295"
									]
								}
							]
						},
						"maxLossIvShockList": [
							"-0.2",
							"-0.2",
							"-0.2"
						]
					}
				]
			},
			"retExtInfo": {},
			"time": 1774319290506
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetPortfolioMarginInfo(V5GetPortfolioMarginInfoParam{
				BaseCoin: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetCoinGreeks(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/coin-greeks",
		wantQuery: map[string]string{"baseCoin": "BTC"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"list": [
					{
						"baseCoin": "BTC",
						"totalDelta": "0.00004001",
						"totalGamma": "-0.00000009",
						"totalVega": "-0.00039689",
						"totalTheta": "0.01243824"
					}
				]
			},
			"retExtInfo": {},
			"time": 1672287887942
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetCoinGreeks(V5GetCoinGreeksParam{
				BaseCoin: testhelper.Ptr(CoinBTC),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetFundingAccountHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/fundinghistory",
		wantQuery: map[string]string{"limit": "1", "cursor": "MTM3MTU3OTk="},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "MTM3MTU3OTk=",
				"list": [
					{
						"memberId": "290118",
						"currency": "BTC",
						"ioDirection": "I",
						"txnAmt": "0.00003561",
						"afterAmt": "7.5547230662687035",
						"createTime": "1772669763",
						"showBusiType": "fundingAccountRecordEarn",
						"showBusiTypeEn": "Earn",
						"description": "fundingAccountRecordFlexSavingInterestDistribution",
						"descriptionEn": "Easy Earn | Flexible Interest Distribution",
						"currcCursor": "NTg2MDQzMTI0OA=="
					}
				]
			},
			"retExtInfo": {},
			"time": 1772699449372
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetFundingAccountHistory(V5GetFundingAccountHistoryParam{
				Limit:  testhelper.Ptr(1),
				Cursor: testhelper.Ptr("MTM3MTU3OTk="),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetDeliveryRecord(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/delivery-record",
		wantQuery: map[string]string{"expDate": "29DEC22", "category": "option"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "132791%3A0%2C132791%3A0",
				"category": "option",
				"list": [
					{
						"symbol": "BTC-29DEC22-16000-P",
						"side": "Buy",
						"deliveryTime": 1672300800860,
						"strike": "16000",
						"fee": "0.00000000",
						"position": "0.01",
						"deliveryPrice": "16541.86369547",
						"deliveryRpl": "3.5"
					}
				]
			},
			"retExtInfo": {},
			"time": 1672362116184
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetDeliveryRecord(V5GetDeliveryRecordParam{
				Category: CategoryV5Option,
				ExpDate:  testhelper.Ptr("29DEC22"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetSettlementRecord(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/settlement-record",
		wantQuery: map[string]string{"category": "linear"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"nextPageCursor": "116952%3A1%2C116952%3A1",
				"category": "linear",
				"list": [
					{
						"realisedPnl": "-71.28",
						"symbol": "BTCPERP",
						"side": "Buy",
						"markPrice": "16620",
						"size": "1.5",
						"createdTime": "1672214400000",
						"sessionAvgPrice": "16620"
					}
				]
			},
			"retExtInfo": {},
			"time": 1672284884285
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetSettlementRecord(V5GetSettlementRecordParam{
				Category: CategoryV5Linear,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_SetDepositAccount(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/deposit/deposit-to-account",
		wantBody: `{"accountType": "UNIFIED"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"status": 1
			},
			"retExtInfo": {},
			"time": 1676887914363
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().SetDepositAccount(V5SetDepositAccountParam{
				AccountType: AccountTypeV5UNIFIED,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetSubDepositAddress(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/deposit/query-sub-member-address",
		wantQuery: map[string]string{"coin": "USDT", "chainType": "TRX", "subMemberId": "592334"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"coin": "USDT",
				"chains": [
					{
						"chainType": "TRC20",
						"addressDeposit": "XXXXXX",
						"tagDeposit": "",
						"chain": "TRX",
						"batchReleaseLimit": "-1",
						"contractAddress": "gjLj6t"
					}
				]
			},
			"retExtInfo": {},
			"time": 1736394845821
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetSubDepositAddress(V5GetSubDepositAddressParam{
				Coin:        CoinUSDT,
				ChainType:   "TRX",
				SubMemberID: "592334",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetAccountCoinBalance(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/transfer/query-account-coin-balance",
		wantQuery: map[string]string{"accountType": "UNIFIED", "coin": "USDT", "toAccountType": "FUND", "withLtvTransferSafeAmount": "1"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"accountType": "UNIFIED",
				"bizType": 1,
				"accountId": "1631385",
				"memberId": "1631373",
				"balance": {
					"coin": "USDT",
					"walletBalance": "11999",
					"transferBalance": "11999",
					"bonus": "0",
					"transferSafeAmount": "",
					"ltvTransferSafeAmount": "7602.4861"
				}
			},
			"retExtInfo": {},
			"time": 1690254521256
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetAccountCoinBalance(V5GetAccountCoinBalanceParam{
				AccountType:               AccountTypeV5UNIFIED,
				Coin:                      CoinUSDT,
				ToAccountType:             testhelper.Ptr(AccountTypeV5FUND),
				WithLTVTransferSafeAmount: testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetSubMemberIDs(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/asset/transfer/query-sub-member-list",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"subMemberIds": [
					"554117",
					"592324",
					"592334"
				],
				"transferableSubMemberIds": [
					"554117",
					"592324"
				]
			},
			"retExtInfo": {},
			"time": 1672147241320
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetSubMemberIDs()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetTransferableCoins(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/transfer/query-transfer-coin-list",
		wantQuery: map[string]string{"fromAccountType": "UNIFIED", "toAccountType": "FUND"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					"BTC",
					"ETH"
				]
			},
			"retExtInfo": {},
			"time": 1672144322954
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetTransferableCoins(V5GetTransferableCoinsParam{
				FromAccountType: AccountTypeV5UNIFIED,
				ToAccountType:   AccountTypeV5FUND,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_CancelWithdrawal(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/withdraw/cancel",
		wantBody: `{"id": "10197"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"status": 1
			},
			"retExtInfo": {},
			"time": 1672197228408
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().CancelWithdrawal(V5CancelWithdrawalParam{
				ID: "10197",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetWithdrawalAddresses(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/asset/withdraw/query-address",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"rows": [
					{
						"coin": "USDT",
						"chain": "ETH",
						"address": "0x48101adb67d426cb15e46be5f1d9f6ab25f311ea",
						"tag": "",
						"remark": "",
						"status": 0,
						"addressType": 0,
						"verified": 0,
						"createdAt": "1760951195"
					},
					{
						"coin": "baseCoin",
						"chain": "ETH",
						"address": "0x48101adb67d426cb15e46be5f1d9f6ab25f311ea",
						"tag": "",
						"remark": "Universal Address",
						"status": 0,
						"addressType": 0,
						"verified": 0,
						"createdAt": "1760951332"
					}
				],
				"nextPageCursor": "eyJtaW5JRCI6MTA1MDgsIm1heElEIjoxMDUwOX0="
			},
			"retExtInfo": {},
			"time": 1760960379395
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetWithdrawalAddresses(V5GetWithdrawalAddressesParam{})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetVASPs(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/asset/withdraw/vasp/list",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"vasp": [
					{
						"vaspEntityId": "basic-finance",
						"vaspName": "Basic-finance"
					},
					{
						"vaspEntityId": "beeblock",
						"vaspName": "Beeblock"
					}
				]
			},
			"retExtInfo": {},
			"time": 1715067106537
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetVASPs()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetWithdrawableAmount(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/withdraw/withdrawable-amount",
		wantQuery: map[string]string{"coin": "USDT"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"limitAmountUsd": "595051.7",
				"withdrawableAmount": {
					"FUND": {
						"coin": "USDT",
						"withdrawableAmount": "155805.847",
						"availableBalance": "155805.847"
					},
					"UTA": {
						"coin": "USDT",
						"withdrawableAmount": "498751.0882",
						"availableBalance": "498751.0882"
					}
				}
			},
			"retExtInfo": {},
			"time": 1754009688289
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetWithdrawableAmount(V5GetWithdrawableAmountParam{
				Coin: CoinUSDT,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetConvertCoins(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/exchange/query-coin-list",
		wantQuery: map[string]string{"side": "0", "accountType": "eb_convert_funding"},
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"coins": [
					{
						"coin": "BTC",
						"fullName": "BTC",
						"icon": "https://t1.bycsi.com/app/assets/token/0717b8c28c2373bf714c964195411d0f.svg",
						"iconNight": "https://t1.bycsi.com/app/assets/token/9504b4c841194cc38f04041003ffbfdb.svg",
						"accuracyLength": 8,
						"coinType": "crypto",
						"balance": "0",
						"uBalance": "0",
						"timePeriod": 0,
						"singleFromMinLimit": "0.001",
						"singleFromMaxLimit": "1",
						"singleToMinLimit": "0",
						"singleToMaxLimit": "0",
						"dailyFromMinLimit": "0",
						"dailyFromMaxLimit": "0",
						"dailyToMinLimit": "0",
						"dailyToMaxLimit": "0",
						"disableFrom": false,
						"disableTo": false
					},
					{
						"coin": "SOL",
						"fullName": "SOL",
						"icon": "https://t1.bycsi.com/app/assets/token/0717b8c28c2373bf714c964195411d0f.svg",
						"iconNight": "https://t1.bycsi.com/app/assets/token/9504b4c841194cc38f04041003ffbfdb.svg",
						"accuracyLength": 8,
						"coinType": "crypto",
						"balance": "18.05988133",
						"uBalance": "2458.46990211775033220586588327",
						"timePeriod": 0,
						"singleFromMinLimit": "0.001",
						"singleFromMaxLimit": "1",
						"singleToMinLimit": "0",
						"singleToMaxLimit": "0",
						"dailyFromMinLimit": "0",
						"dailyFromMaxLimit": "0",
						"dailyToMinLimit": "0",
						"dailyToMaxLimit": "0",
						"disableFrom": false,
						"disableTo": false
					}
				]
			},
			"retExtInfo": {},
			"time": 1720064061736
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetConvertCoins(V5GetConvertCoinsParam{
				AccountType: ConvertAccountTypeV5Funding,
				Side:        testhelper.Ptr(0),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_RequestConvertQuote(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/exchange/quote-apply",
		wantBody: `{"requestId": "test-00002", "fromCoin": "ETH", "toCoin": "BTC", "accountType": "eb_convert_funding", "requestCoin": "ETH", "requestAmount": "0.1", "paramType": "opFrom", "paramValue": "broker-id-001"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"quoteTxId": "10100108106409340067234418688",
				"exchangeRate": "0.053517914861880000",
				"fromCoin": "ETH",
				"fromCoinType": "crypto",
				"toCoin": "BTC",
				"toCoinType": "crypto",
				"fromAmount": "0.1",
				"toAmount": "0.005351791486188000",
				"expiredTime": "1720071092225",
				"requestId": "test-00002",
				"extTaxAndFee": []
			},
			"retExtInfo": {},
			"time": 1720071077265
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().RequestConvertQuote(V5RequestConvertQuoteParam{
				AccountType:   ConvertAccountTypeV5Funding,
				FromCoin:      CoinETH,
				ToCoin:        CoinBTC,
				RequestCoin:   CoinETH,
				RequestAmount: "0.1",
				ParamType:     testhelper.Ptr("opFrom"),
				ParamValue:    testhelper.Ptr("broker-id-001"),
				RequestID:     testhelper.Ptr("test-00002"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_ConfirmConvertQuote(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/exchange/convert-execute",
		wantBody: `{"quoteTxId": "10100108106409343501030232064"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"exchangeStatus": "processing",
				"quoteTxId": "10100108106409343501030232064"
			},
			"retExtInfo": {},
			"time": 1720071900529
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().ConfirmConvertQuote(V5ConfirmConvertQuoteParam{
				QuoteTxID: "10100108106409343501030232064",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetConvertStatus(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/exchange/convert-result-query",
		wantQuery: map[string]string{"quoteTxId": "10100108106409343501030232064", "accountType": "eb_convert_funding"},
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"result": {
					"accountType": "eb_convert_funding",
					"exchangeTxId": "10100108106409343501030232064",
					"userId": "XXXXX",
					"fromCoin": "ETH",
					"fromCoinType": "crypto",
					"fromAmount": "0.1",
					"toCoin": "BTC",
					"toCoinType": "crypto",
					"toAmount": "0.00534882723991",
					"exchangeStatus": "success",
					"extInfo": {},
					"convertRate": "0.0534882723991",
					"createdAt": "1720071899995"
				}
			},
			"retExtInfo": {},
			"time": 1720073660696
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetConvertStatus(V5GetConvertStatusParam{
				QuoteTxID:   "10100108106409343501030232064",
				AccountType: ConvertAccountTypeV5Funding,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetConvertHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/exchange/query-convert-history",
		wantQuery: map[string]string{"accountType": "eb_convert_uta,eb_convert_funding"},
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"list": [
					{
						"accountType": "eb_convert_funding",
						"exchangeTxId": "10100108106409343501030232064",
						"userId": "XXXXX",
						"fromCoin": "ETH",
						"fromCoinType": "crypto",
						"fromAmount": "0.1",
						"toCoin": "BTC",
						"toCoinType": "crypto",
						"toAmount": "0.00534882723991",
						"exchangeStatus": "success",
						"extInfo": {
							"paramType": "opFrom",
							"paramValue": "broker-id-001"
						},
						"convertRate": "0.0534882723991",
						"createdAt": "1720071899995"
					},
					{
						"accountType": "eb_convert_uta",
						"exchangeTxId": "23070eb_convert_uta408933875189391360",
						"userId": "XXXXX",
						"fromCoin": "BTC",
						"fromCoinType": "crypto",
						"fromAmount": "0.1",
						"toCoin": "ETH",
						"toCoinType": "crypto",
						"toAmount": "1.773938248611074",
						"exchangeStatus": "success",
						"extInfo": {},
						"convertRate": "17.73938248611074",
						"createdAt": "1719974243256"
					}
				]
			},
			"retExtInfo": {},
			"time": 1720074457715
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetConvertHistory(V5GetConvertHistoryParam{
				AccountType: []ConvertAccountTypeV5{ConvertAccountTypeV5Unified, ConvertAccountTypeV5Funding},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetCoinExchangeRecords(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/exchange/order-record",
		wantQuery: map[string]string{"limit": "10"},
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"orderBody": [
					{
						"fromCoin": "BTC",
						"fromAmount": "0.100000000000000000",
						"toCoin": "ETH",
						"toAmount": "1.385866230000000000",
						"exchangeRate": "13.858662380000000000",
						"createdTime": "1672197760",
						"exchangeTxId": "145102533285208544812654440448"
					}
				],
				"nextPageCursor": "173341:1672197760"
			},
			"retExtInfo": {},
			"time": 1672990464021
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetCoinExchangeRecords(V5GetCoinExchangeRecordsParam{
				Limit: testhelper.Ptr(10),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetSmallBalanceCoins(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/covert/small-balance-list",
		wantQuery: map[string]string{"fromCoin": "XRP", "accountType": "eb_convert_uta"},
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"smallAssetCoins": [
					{
						"fromCoin": "XRP",
						"supportConvert": 1,
						"availableBalance": "0.0002",
						"baseValue": "0.00036554008",
						"toCoin": "",
						"toAmount": "",
						"exchangeRate": "",
						"feeInfo": null,
						"taxFeeInfo": null
					}
				],
				"supportToCoins": [
					"MNT",
					"USDT",
					"USDC"
				]
			},
			"retExtInfo": {},
			"time": 1766125546274
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetSmallBalanceCoins(V5GetSmallBalanceCoinsParam{
				AccountType: ConvertAccountTypeV5Unified,
				FromCoin:    testhelper.Ptr(CoinXRP),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_RequestSmallBalanceQuote(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/covert/get-quote",
		wantBody: `{"accountType": "eb_convert_uta", "fromCoinList": ["XRP", "SOL"], "toCoin": "USDC"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"quoteId": "1010075157602510902217555968",
				"result": {
					"quoteCreateTime": "1766126593232",
					"quoteExpireTime": "1766126623231",
					"exchangeCoins": [
						{
							"fromCoin": "SOL",
							"supportConvert": 1,
							"availableBalance": "0.000003",
							"baseValue": "0.00036837",
							"toCoin": "USDC",
							"toAmount": "0.00035721396701649",
							"exchangeRate": "119.07132233883026",
							"feeInfo": {
								"feeCoin": "USDC",
								"amount": "0.00000729008095952",
								"feeRate": "0.02"
							},
							"taxFeeInfo": {
								"totalAmount": "0",
								"feeCoin": "",
								"taxFeeItems": []
							}
						},
						{
							"fromCoin": "XRP",
							"supportConvert": 1,
							"availableBalance": "0.0002",
							"baseValue": "0.00024536",
							"toCoin": "USDC",
							"toAmount": "0.000359866676661744",
							"exchangeRate": "1.79933338330872",
							"feeInfo": {
								"feeCoin": "USDC",
								"amount": "0.000007344217891056",
								"feeRate": "0.02"
							},
							"taxFeeInfo": {
								"totalAmount": "0",
								"feeCoin": "",
								"taxFeeItems": []
							}
						}
					],
					"totalFeeInfo": {
						"feeCoin": "USDC",
						"amount": "0.000014634298850576",
						"feeRate": "0.02"
					},
					"totalTaxFeeInfo": {
						"totalAmount": "0",
						"feeCoin": "",
						"taxFeeItems": []
					}
				}
			},
			"retExtInfo": {},
			"time": 1766126593232
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().RequestSmallBalanceQuote(V5RequestSmallBalanceQuoteParam{
				AccountType:  ConvertAccountTypeV5Unified,
				FromCoinList: []Coin{CoinXRP, CoinSOL},
				ToCoin:       Coin("USDC"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_ConfirmSmallBalanceQuote(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/asset/covert/small-balance-execute",
		wantBody: `{"quoteId": "1010075157602517596339322880"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"quoteId": "1010075157602517596339322880",
				"exchangeTxId": "1010075157602517596339322880",
				"submitTime": "1766128195512",
				"status": "processing",
				"msg": ""
			},
			"retExtInfo": {},
			"time": 1766128195512
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().ConfirmSmallBalanceQuote(V5ConfirmSmallBalanceQuoteParam{
				QuoteID: "1010075157602517596339322880",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_GetSmallBalanceHistory(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/asset/covert/small-balance-history",
		wantQuery: map[string]string{"quoteId": "1010075157602517596339322880", "accountType": "eb_convert_uta"},
		respBody: `{
			"retCode": 0,
			"retMsg": "ok",
			"result": {
				"cursor": "1",
				"size": "50",
				"lastPage": "1",
				"totalCount": "1",
				"records": [
					{
						"accountType": "eb_convert_uta",
						"exchangeTxId": "1010075157602517596339322880",
						"toCoin": "USDC",
						"toAmount": "0.000728325793503221",
						"subRecords": [
							{
								"fromCoin": "SOL",
								"fromAmount": "0.000003",
								"toCoin": "USDC",
								"toAmount": "0.000363439538230885",
								"feeCoin": "USDC",
								"feeAmount": "0.000007417133433283",
								"status": "success",
								"taxFeeInfo": {
									"totalAmount": "0",
									"feeCoin": "",
									"taxFeeItems": []
								}
							},
							{
								"fromCoin": "XRP",
								"fromAmount": "0.0002",
								"toCoin": "USDC",
								"toAmount": "0.000364886255272336",
								"feeCoin": "USDC",
								"feeAmount": "0.000007446658270864",
								"status": "success",
								"taxFeeInfo": {
									"totalAmount": "0",
									"feeCoin": "",
									"taxFeeItems": []
								}
							}
						],
						"status": "success",
						"createdAt": "1766128195000",
						"exchangeSource": "small_asset_uta",
						"feeCoin": "USDC",
						"totalFeeAmount": "0.000014863791704147",
						"totalTaxFeeInfo": {
							"totalAmount": "0",
							"feeCoin": "",
							"taxFeeItems": []
						}
					}
				]
			},
			"retExtInfo": {},
			"time": 1766129394948
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.Asset().GetSmallBalanceHistory(V5GetSmallBalanceHistoryParam{
				AccountType: testhelper.Ptr(ConvertAccountTypeV5Unified),
				QuoteID:     testhelper.Ptr("1010075157602517596339322880"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5Asset_SubmitDepositOriginatorInfo_status(t *testing.T) {
	// The table and the example of the documentation spell the field differently.
	for body, want := range map[string]*int{
		`{"travel_rule_status": 1}`: testhelper.Ptr(1),
		`{"travelRuleStatus": 3}`:   testhelper.Ptr(3),
		`{}`:                        nil,
	} {
		var got V5SubmitDepositOriginatorInfoResult
		require.NoError(t, json.Unmarshal([]byte(body), &got))
		assert.Equal(t, want, got.TravelRuleStatus, body)
	}
}

func TestV5SubDepositAddressChains_UnmarshalJSON(t *testing.T) {
	want := V5SubDepositAddressChains{{ChainType: "TRC20", AddressDeposit: "XXXXXX", Chain: "TRX"}}
	chain := `{"chainType": "TRC20", "addressDeposit": "XXXXXX", "chain": "TRX"}`

	for _, body := range []string{chain, "[" + chain + "]", " \n" + chain} {
		var got V5SubDepositAddressChains
		require.NoError(t, json.Unmarshal([]byte(body), &got))
		assert.Equal(t, want, got)
	}

	var got V5SubDepositAddressChains
	assert.Error(t, json.Unmarshal([]byte(`"TRX"`), &got))
}

func TestV5GetFundingAccountHistoryParam_validate(t *testing.T) {
	assert.NoError(t, V5GetFundingAccountHistoryParam{}.validate())
	assert.NoError(t, V5GetFundingAccountHistoryParam{
		CreateTimeFrom: testhelper.Ptr(int64(1)),
		CreateTimeTo:   testhelper.Ptr(int64(2)),
	}.validate())
	assert.Error(t, V5GetFundingAccountHistoryParam{CreateTimeFrom: testhelper.Ptr(int64(1))}.validate())
	assert.Error(t, V5GetFundingAccountHistoryParam{CreateTimeTo: testhelper.Ptr(int64(2))}.validate())
}

func TestV5GetAccountCoinBalanceParam_validate(t *testing.T) {
	assert.NoError(t, V5GetAccountCoinBalanceParam{WithLTVTransferSafeAmount: testhelper.Ptr(0)}.validate())
	assert.NoError(t, V5GetAccountCoinBalanceParam{
		WithLTVTransferSafeAmount: testhelper.Ptr(1),
		ToAccountType:             testhelper.Ptr(AccountTypeV5FUND),
	}.validate())
	assert.Error(t, V5GetAccountCoinBalanceParam{WithLTVTransferSafeAmount: testhelper.Ptr(1)}.validate())
}
