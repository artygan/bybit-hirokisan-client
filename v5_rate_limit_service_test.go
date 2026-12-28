package bybit

import (
	"net/http"
	"testing"
)

func TestV5RateLimit_SetRateLimit(t *testing.T) {
	v5EndpointTest{
		method:   http.MethodPost,
		path:     "/v5/apilimit/set",
		wantBody: `{"list": [{"uids": "106293838", "bizType": "DERIVATIVES", "rate": 50}]}`,
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"result": [
					{
						"uids": "290118",
						"bizType": "SPOT",
						"rate": 600,
						"success": true,
						"msg": "API limit updated successfully"
					}
				]
			},
			"retExtInfo": {},
			"time": 1754894296913
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.RateLimit().SetRateLimit(V5SetRateLimitParam{
				List: []V5SetRateLimitItem{
					{
						UIDs:    "106293838",
						BizType: RateLimitBizTypeV5Derivatives,
						Rate:    50,
					},
				},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5RateLimit_GetRateLimit(t *testing.T) {
	v5EndpointTest{
		method:    http.MethodGet,
		path:      "/v5/apilimit/query",
		wantQuery: map[string]string{"uids": "290118"},
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"uids": "290118",
						"bizType": "SPOT",
						"rate": 600
					},
					{
						"uids": "290118",
						"bizType": "DERIVATIVES",
						"rate": 400
					}
				]
			},
			"retExtInfo": {},
			"time": 1754894341984
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.RateLimit().GetRateLimit(V5GetRateLimitParam{
				UIDs: []string{"290118"},
			})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5RateLimit_GetAllRateLimits(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/apilimit/query-all",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"uids": "104270393,1674166,1190923,101446030",
						"bizType": "SPOT",
						"rate": 223
					},
					{
						"uids": "104074050,104394193,104126066",
						"bizType": "OPTIONS",
						"rate": 223
					}
				],
				"nextPageCursor": ""
			},
			"retExtInfo": {},
			"time": 1758857701702
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.RateLimit().GetAllRateLimits(V5GetAllRateLimitsParam{})
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}

func TestV5RateLimit_GetRateLimitCap(t *testing.T) {
	v5EndpointTest{
		method: http.MethodGet,
		path:   "/v5/apilimit/query-cap",
		respBody: `{
			"retCode": 0,
			"retMsg": "success",
			"result": {
				"list": [
					{
						"insCap": "30000",
						"uidCap": "600",
						"totalRate": "29882",
						"bizType": "SPOT"
					},
					{
						"insCap": "30000",
						"uidCap": "600",
						"totalRate": "29882",
						"bizType": "OPTIONS"
					}
				]
			},
			"retExtInfo": {},
			"time": 1758857589872
		}`,
		call: func(s V5ServiceI) (interface{}, error) {
			res, err := s.RateLimit().GetRateLimitCap()
			if err != nil {
				return nil, err
			}
			return res.Result, nil
		},
	}.run(t)
}
