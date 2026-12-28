package bybit

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/hirokisan/bybit/v2/testhelper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV5User_CreateSubUID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/user/create-sub-member"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"uid":        "53888000",
				"username":   "test0001",
				"memberType": 1,
				"status":     1,
				"remark":     "test account",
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

		password := "Password123"
		switchVal := 1
		note := "test account"
		param := V5CreateSubUIDParam{
			Username:   "test0001",
			MemberType: 1,
			Password:   &password,
			Switch:     &switchVal,
			Note:       &note,
		}

		resp, err := client.V5().User().CreateSubUID(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5User_GetSubUIDList(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/user/query-sub-members"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"subMembers": []map[string]interface{}{
					{
						"uid":         "53888000",
						"username":    "test0001",
						"memberType":  1,
						"status":      1,
						"accountMode": 3,
						"remark":      "test account",
					},
					{
						"uid":         "53888001",
						"username":    "test0002",
						"memberType":  1,
						"status":      1,
						"accountMode": 3,
						"remark":      "",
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

		resp, err := client.V5().User().GetSubUIDList()
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5User_CreateSubUIDAPIKey(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/user/create-sub-api"
		method := http.MethodPost
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"id":       "16651283",
				"note":     "test api key",
				"apiKey":   "XXXXXXXXXX",
				"readOnly": 1,
				"secret":   "YYYYYYYYYY",
				"permissions": map[string]interface{}{
					"ContractTrade":     []interface{}{"Order", "Position"},
					"Spot":              []interface{}{"SpotTrade"},
					"Wallet":            []interface{}{"AccountTransfer"},
					"Options":           []interface{}{},
					"Derivatives":       []interface{}{},
					"CopyTrading":       []interface{}{},
					"BlockTrade":        []interface{}{},
					"Exchange":          []interface{}{},
					"NFT":               []interface{}{},
					"Earn":              []string{"Earn"},
					"Affiliate":         []string{},
					"FiatP2P":           []string{},
					"FiatBitPay":        []string{},
					"FiatConvertBroker": []string{},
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

		note := "test api key"
		ips := "192.168.0.1,192.168.0.2"
		param := V5CreateSubUIDAPIKeyParam{
			Subuid:   53888000,
			ReadOnly: 1,
			Note:     &note,
			Ips:      &ips,
			Permissions: V5APIKeyPermissionsParam{
				ContractTrade: []string{"Order", "Position"},
				Spot:          []string{"SpotTrade"},
				Wallet:        []string{"AccountTransfer"},
			},
		}

		resp, err := client.V5().User().CreateSubUIDAPIKey(param)
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5User_GetAPIKey(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		path := "/v5/user/query-api"
		method := http.MethodGet
		status := http.StatusOK
		respBody := map[string]interface{}{
			"result": map[string]interface{}{
				"id":       "16651472",
				"note":     "testxxx",
				"apiKey":   "opjSlSOzqIeXROT5rq",
				"readOnly": 0,
				"secret":   "",
				"permissions": map[string]interface{}{
					"ContractTrade": []interface{}{},
					"Spot":          []interface{}{},
					"Wallet": []interface{}{
						"AccountTransfer",
					},
					"Options":           []interface{}{},
					"Derivatives":       []interface{}{},
					"CopyTrading":       []interface{}{},
					"BlockTrade":        []interface{}{},
					"Exchange":          []interface{}{},
					"NFT":               []interface{}{},
					"Earn":              []string{"Earn"},
					"Affiliate":         []string{},
					"FiatP2P":           []string{},
					"FiatBitPay":        []string{},
					"FiatConvertBroker": []string{},
					"BitCard":           []string{},
					"ByXPost":           []string{},
					"Compliance":        []string{},
					"FiatGlobalPay":     []string{},
				},
				"ips":           []interface{}{"*"},
				"type":          1,
				"deadlineDay":   88,
				"expiredAt":     "2023-05-15T03:13:24Z",
				"createdAt":     "2023-02-15T03:13:24Z",
				"unified":       0,
				"uta":           0,
				"userID":        53888001,
				"inviterID":     0,
				"vipLevel":      "No VIP",
				"rsaPublicKey":  "",
				"isFixApi":      false,
				"isMaster":      true,
				"parentUid":     "0",
				"kycLevel":      "LEVEL_1",
				"kycRegion":     "MYS",
				"mktMakerLevel": "0",
				"affiliateID":   0,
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

		resp, err := client.V5().User().GetAPIKey()
		require.NoError(t, err)

		require.NotNil(t, resp)
		testhelper.Compare(t, respBody["result"], resp.Result)
	})
}

func TestV5User_UpdateAPIKey(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/update-api",
		wantBody: `{"readOnly": 0, "permissions": {"ContractTrade": ["Order", "Position"], "Spot": ["SpotTrade"], "Compliance": []}}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"id": "13770661",
				"note": "xxxxx",
				"apiKey": "xxxxx",
				"readOnly": 0,
				"secret": "",
				"permissions": {
					"ContractTrade": [
						"Order",
						"Position"
					],
					"Spot": [
						"SpotTrade"
					],
					"Wallet": [
						"AccountTransfer",
						"SubMemberTransfer"
					],
					"Options": [
						"OptionsTrade"
					],
					"Derivatives": [
						"DerivativesTrade"
					],
					"CopyTrading": [],
					"BlockTrade": [],
					"Exchange": [
						"ExchangeHistory"
					],
					"NFT": [],
					"Earn": [],
					"Affiliate": [],
					"FiatP2P": [],
					"FiatBitPay": [],
					"FiatConvertBroker": [],
					"Compliance": [
						"ComplianceAppeal"
					]
				},
				"ips": [
					"*"
				]
			},
			"retExtInfo": {},
			"time": 1676431795752
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().UpdateAPIKey(V5UpdateAPIKeyParam{
				ReadOnly: testhelper.Ptr(0),
				Permissions: &V5APIKeyPermissionsParam{
					ContractTrade: []string{"Order", "Position"},
					Spot:          []string{"SpotTrade"},
					Compliance:    []string{},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_UpdateSubUIDAPIKey(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/update-sub-api",
		wantBody: `{"apikey": "xxxxxx", "readOnly": 1, "permissions": {"Spot": ["SpotTrade"], "FiatBitPay": []}}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"id": "16651472",
				"note": "Updated Bybit Pay Orders key",
				"apiKey": "xxxxxx",
				"readOnly": 1,
				"secret": "",
				"permissions": {
					"ContractTrade": [],
					"Spot": [
						"SpotTrade"
					],
					"Wallet": [],
					"Options": [],
					"Derivatives": [],
					"CopyTrading": [],
					"BlockTrade": [],
					"Exchange": [],
					"NFT": [],
					"Earn": [],
					"Affiliate": [],
					"FiatP2P": [],
					"FiatBitPay": [],
					"FiatConvertBroker": []
				},
				"ips": [
					"*"
				]
			},
			"retExtInfo": {},
			"time": 1676431795752
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().UpdateSubUIDAPIKey(V5UpdateSubUIDAPIKeyParam{
				APIKey:   testhelper.Ptr("xxxxxx"),
				ReadOnly: testhelper.Ptr(1),
				Permissions: &V5APIKeyPermissionsParam{
					Spot:       []string{"SpotTrade"},
					FiatBitPay: []string{},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_DeleteAPIKey(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/delete-api",
		wantBody: `{}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {},
			"retExtInfo": {},
			"time": 1676431577675
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().DeleteAPIKey()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_DeleteSubUIDAPIKey(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/delete-sub-api",
		wantBody: `{"apikey": "xxxxxx"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {},
			"retExtInfo": {},
			"time": 1676431924719
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().DeleteSubUIDAPIKey(V5DeleteSubUIDAPIKeyParam{
				APIKey: testhelper.Ptr("xxxxxx"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetSubUIDAPIKeys(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/sub-apikeys",
		wantQuery: map[string]string{"subMemberId": "100400345"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"result": [
					{
						"id": "24828209",
						"ips": [
							"*"
						],
						"apiKey": "XXXXXX",
						"note": "UTA",
						"status": 3,
						"expiredAt": "2023-12-01T02:36:06Z",
						"createdAt": "2023-08-25T06:42:39Z",
						"type": 1,
						"permissions": {
							"ContractTrade": [
								"Order",
								"Position"
							],
							"Spot": [
								"SpotTrade"
							],
							"Wallet": [],
							"Options": [],
							"Derivatives": [],
							"CopyTrading": [],
							"BlockTrade": [],
							"Exchange": [],
							"NFT": [],
							"Earn": [],
							"Affiliate": [],
							"FiatP2P": [],
							"FiatBitPay": [
								"FaitPayOrder"
							],
							"FiatConvertBroker": []
						},
						"secret": "******",
						"readOnly": true,
						"deadlineDay": 21,
						"flag": "hmac"
					}
				],
				"nextPageCursor": ""
			},
			"retExtInfo": {},
			"time": 1676431795752
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetSubUIDAPIKeys(V5GetSubUIDAPIKeysParam{
				SubMemberID: "100400345",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetSubMembers(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/submembers",
		wantQuery: map[string]string{"pageSize": "1"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"subMembers": [
					{
						"uid": "106314365",
						"username": "xxxx02",
						"memberType": 1,
						"status": 1,
						"remark": "",
						"accountMode": 5
					},
					{
						"uid": "106279879",
						"username": "xxxx01",
						"memberType": 1,
						"status": 1,
						"remark": "",
						"accountMode": 6
					}
				],
				"nextCursor": "0"
			},
			"retExtInfo": {},
			"time": 1760388041006
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetSubMembers(V5GetSubMembersParam{
				PageSize: testhelper.Ptr(1),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetEscrowSubMembers(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/escrow_sub_members",
		wantQuery: map[string]string{"pageSize": "2"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"subMembers": [
					{
						"uid": "104274894",
						"username": "Private_Wealth_Management",
						"memberType": 12,
						"status": 1,
						"remark": "earn fund",
						"accountMode": 3
					},
					{
						"uid": "104274884",
						"username": "Private_Wealth_Management",
						"memberType": 12,
						"status": 1,
						"remark": "earn fund",
						"accountMode": 3
					}
				],
				"nextCursor": "344"
			},
			"retExtInfo": {},
			"time": 1739763788699
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetEscrowSubMembers(V5GetEscrowSubMembersParam{
				PageSize: testhelper.Ptr(2),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_DeleteSubUID(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/del-submember",
		wantBody: `{"subMemberId": "112725187"}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {},
			"retExtInfo": {},
			"time": 1698907012962
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().DeleteSubUID(V5DeleteSubUIDParam{
				SubMemberID: "112725187",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_FreezeSubUID(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/frozen-sub-member",
		wantBody: `{"subuid": 53888001, "frozen": 1}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {},
			"retExtInfo": {},
			"time": 1676430697553
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().FreezeSubUID(V5FreezeSubUIDParam{
				Subuid: 53888001,
				Frozen: 1,
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetMemberType(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/get-member-type",
		wantQuery: map[string]string{"memberIds": "533285,533286"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"accounts": [
					{
						"uid": "533285",
						"accountType": [
							"UNIFIED",
							"FUND"
						]
					}
				]
			},
			"retExtInfo": {},
			"time": 1686884974151
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetMemberType(V5GetMemberTypeParam{
				MemberIDs: []string{"533285", "533286"},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_SignAgreement(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/agreement",
		wantBody: `{"agree": true, "categoryV2": 2}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {},
			"retExtInfo": {},
			"time": 1772695037330
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().SignAgreement(V5SignAgreementParam{
				Agree:      true,
				CategoryV2: testhelper.Ptr(2),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetReferralCodes(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/user/invitation/code",
		respBody: `{
			"retCode": 0,
			"retMsg": "OK",
			"result": {
				"referralCodes": [
					{
						"referralCode": "AFFIL001",
						"referralLink": "https://www.bybit.com/en/invite/?ref=AFFIL001",
						"scene": 1
					},
					{
						"referralCode": "FRIEND01",
						"referralLink": "https://www.bybit.com/ru-RU/invite/?ref=FRIEND01",
						"scene": 2
					}
				]
			},
			"retExtInfo": {},
			"time": 1753286400000
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetReferralCodes()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetFriendReferrals(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/invitation/referrals",
		wantQuery: map[string]string{"status": "0", "size": "5", "cursor": "6867"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"nextCursor": "",
				"records": [
					{
						"id": "6866",
						"inviteeUid": "1447787",
						"status": 0,
						"createdAt": "1681206247",
						"updatedAt": "1681206247"
					},
					{
						"id": "6863",
						"inviteeUid": "1447350",
						"status": 0,
						"createdAt": "1681192249",
						"updatedAt": "1681192248"
					}
				]
			},
			"retExtInfo": {},
			"time": 1772095760428
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetFriendReferrals(V5GetFriendReferralsParam{
				Status: testhelper.Ptr(0),
				Size:   testhelper.Ptr(5),
				Cursor: testhelper.Ptr("6867"),
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_GetAffiliateUserInfo(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/user/aff-customer-info",
		wantQuery: map[string]string{"uid": "1513500"},
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {
				"uid": "1087997",
				"takerVol30Day": "17061.64983",
				"makerVol30Day": "10756.454142",
				"tradeVol30Day": "27818.103972",
				"depositAmount30Day": "0",
				"takerVol365Day": "1183752.53919162",
				"makerVol365Day": "44349.42819772",
				"tradeVol365Day": "1228101.96738934",
				"depositAmount365Day": "0",
				"totalWalletBalance": "4",
				"depositUpdateTime": "2026-02-04 00:00:00",
				"vipLevel": "5",
				"volUpdateTime": "2026-02-04 00:00:00",
				"KycLevel": 0,
				"tradfiTradeVol30Day": "1828890.6352",
				"tradfiTradeVol365Day": "1828890.6352",
				"commissions30Day": {
					"BTC": "",
					"ETH": "",
					"MNT": "2.14012088",
					"USDC": "",
					"USDT": "17.0461748"
				},
				"commissions365Day": {
					"BTC": "0.00012928",
					"ETH": "0.00099384",
					"MNT": "95.72886531",
					"USDC": "2.81382591",
					"USDT": "130.48078429"
				},
				"paySendAmount30Day": "1000.00",
				"payFtt": "100.00",
				"cardFtt": "50.00"
			},
			"retExtInfo": {},
			"time": 1770197061282
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().GetAffiliateUserInfo(V5GetAffiliateUserInfoParam{
				UID: "1513500",
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5User_CreateDemoMember(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/user/create-demo-member",
		wantBody: `{}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "",
			"result": {"subMemberId": "592334"},
			"retExtInfo": {},
			"time": 1728460942776
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.User().CreateDemoMember()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5APIKeyPermissionsParam_MarshalJSON(t *testing.T) {
	// The value has to work both directly and behind the pointer of the update params.
	permissions := V5APIKeyPermissionsParam{Spot: []string{"SpotTrade"}, FiatBitPay: []string{}}
	want := `{"Spot": ["SpotTrade"], "FiatBitPay": []}`

	for _, v := range []interface{}{permissions, &permissions} {
		got, err := json.Marshal(v)
		require.NoError(t, err)
		assert.JSONEq(t, want, string(got))
	}

	// Every field has to be sent under its own tag.
	full, params := map[string]interface{}{}, reflect.New(reflect.TypeOf(permissions)).Elem()
	for i := 0; i < params.NumField(); i++ {
		tag := params.Type().Field(i).Tag.Get("json")
		params.Field(i).Set(reflect.ValueOf([]string{tag}))
		full[tag] = []string{tag}
	}
	testhelper.Compare(t, full, params.Interface())
}

func TestV5SignAgreementParam_validate(t *testing.T) {
	assert.NoError(t, V5SignAgreementParam{Agree: true, Category: testhelper.Ptr(2)}.validate())
	assert.NoError(t, V5SignAgreementParam{Agree: true, CategoryV2: testhelper.Ptr(1)}.validate())
	assert.Error(t, V5SignAgreementParam{Agree: true}.validate())
}
