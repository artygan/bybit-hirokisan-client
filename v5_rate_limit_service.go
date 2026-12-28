package bybit

import (
	"encoding/json"
	"fmt"

	"github.com/google/go-querystring/query"
)

// V5RateLimitServiceI :
type V5RateLimitServiceI interface {
	SetRateLimit(V5SetRateLimitParam) (*V5SetRateLimitResponse, error)
	GetRateLimit(V5GetRateLimitParam) (*V5GetRateLimitResponse, error)
	GetAllRateLimits(V5GetAllRateLimitsParam) (*V5GetAllRateLimitsResponse, error)
	GetRateLimitCap() (*V5GetRateLimitCapResponse, error)
}

// V5RateLimitService :
type V5RateLimitService struct {
	client *Client
}

// V5SetRateLimitParam :
type V5SetRateLimitParam struct {
	List []V5SetRateLimitItem `json:"list"`
}

// V5SetRateLimitItem :
type V5SetRateLimitItem struct {
	UIDs    string             `json:"uids"` // Comma separated UIDs
	BizType RateLimitBizTypeV5 `json:"bizType"`
	Rate    int                `json:"rate"` // Requests per second
}

// V5SetRateLimitResponse :
type V5SetRateLimitResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5SetRateLimitResult `json:"result"`
}

// V5SetRateLimitResult :
type V5SetRateLimitResult struct {
	List []V5SetRateLimitResultItem `json:"result"`
}

// V5SetRateLimitResultItem :
type V5SetRateLimitResultItem struct {
	UIDs    string             `json:"uids"` // Comma separated UIDs
	BizType RateLimitBizTypeV5 `json:"bizType"`
	Rate    int                `json:"rate"`    // Requests per second
	Success bool               `json:"success"` // Check it for each item: a rejected item does not make the request fail
	Msg     string             `json:"msg"`
}

// SetRateLimit : Set Rate Limit
// The master account sets the limits of its sub accounts, a sub account sets only its own.
// It is for institutional (PRO) clients.
func (s *V5RateLimitService) SetRateLimit(param V5SetRateLimitParam) (*V5SetRateLimitResponse, error) {
	var res V5SetRateLimitResponse

	body, err := json.Marshal(param)
	if err != nil {
		return nil, fmt.Errorf("json marshal: %w", err)
	}

	if err := s.client.postV5JSON("/v5/apilimit/set", body, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetRateLimitParam :
type V5GetRateLimitParam struct {
	UIDs []string `url:"uids,comma"` // A sub account can only query itself
}

// V5GetRateLimitResponse :
type V5GetRateLimitResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetRateLimitResult `json:"result"`
}

// V5GetRateLimitResult :
type V5GetRateLimitResult struct {
	List []V5GetRateLimitItem `json:"list"`
}

// V5GetRateLimitItem :
type V5GetRateLimitItem struct {
	UIDs    string             `json:"uids"` // Comma separated UIDs
	BizType RateLimitBizTypeV5 `json:"bizType"`
	Rate    int                `json:"rate"` // Requests per second
}

// GetRateLimit : Get Rate Limit
// It is for institutional (PRO) clients.
func (s *V5RateLimitService) GetRateLimit(param V5GetRateLimitParam) (*V5GetRateLimitResponse, error) {
	var res V5GetRateLimitResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/apilimit/query", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetAllRateLimitsParam :
type V5GetAllRateLimitsParam struct {
	Limit  *int     `url:"limit,omitempty"` // Limit for data size per page. [1, 1000]. Default: 1000
	Cursor *string  `url:"cursor,omitempty"`
	UIDs   []string `url:"uids,comma,omitempty"` // All master and sub accounts by default
}

// V5GetAllRateLimitsResponse :
type V5GetAllRateLimitsResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetAllRateLimitsResult `json:"result"`
}

// V5GetAllRateLimitsResult :
type V5GetAllRateLimitsResult struct {
	NextPageCursor string                   `json:"nextPageCursor"` // Refer to the cursor request parameter
	List           []V5GetAllRateLimitsItem `json:"list"`
}

// V5GetAllRateLimitsItem :
type V5GetAllRateLimitsItem struct {
	UIDs    string             `json:"uids"` // Comma separated UIDs
	BizType RateLimitBizTypeV5 `json:"bizType"`
	Rate    int                `json:"rate"` // Requests per second
}

// GetAllRateLimits : Get All Rate Limits
// It is for institutional (PRO) clients.
func (s *V5RateLimitService) GetAllRateLimits(param V5GetAllRateLimitsParam) (*V5GetAllRateLimitsResponse, error) {
	var res V5GetAllRateLimitsResponse

	queryString, err := query.Values(param)
	if err != nil {
		return nil, err
	}

	if err := s.client.getV5Privately("/v5/apilimit/query-all", queryString, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// V5GetRateLimitCapResponse :
type V5GetRateLimitCapResponse struct {
	CommonV5Response `json:",inline"`
	Result           V5GetRateLimitCapResult `json:"result"`
}

// V5GetRateLimitCapResult :
type V5GetRateLimitCapResult struct {
	List []V5GetRateLimitCapItem `json:"list"`
}

// V5GetRateLimitCapItem :
type V5GetRateLimitCapItem struct {
	BizType   RateLimitBizTypeV5 `json:"bizType"`
	TotalRate string             `json:"totalRate"` // Requests per second used by all master and sub accounts
	InsCap    string             `json:"insCap"`    // Requests per second of the institution
	UIDCap    string             `json:"uidCap"`    // Requests per second of one UID
}

// GetRateLimitCap : Get Rate Limit Cap
// It is for institutional (PRO) clients.
func (s *V5RateLimitService) GetRateLimitCap() (*V5GetRateLimitCapResponse, error) {
	var res V5GetRateLimitCapResponse

	if err := s.client.getV5Privately("/v5/apilimit/query-cap", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}
