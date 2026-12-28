package bybit

import (
	"encoding/json"
	"errors"
	"fmt"
)

func checkV5ResponseBody(body []byte) error {
	var commonResponse struct {
		CommonV5Response `json:",inline"`
		Result           json.RawMessage `json:"result"`
		RetExtInfo       json.RawMessage `json:"retExtInfo"`
	}
	if err := json.Unmarshal(body, &commonResponse); err != nil {
		return err
	}

	switch {
	case commonResponse.RetCode == RetCodeV5TooManyVisits, commonResponse.RetCode == RetCodeV5IPRateLimit:
		rateLimitError := &RateLimitV5Error{}
		if err := json.Unmarshal(body, rateLimitError); err != nil {
			return err
		}
		return rateLimitError

	case commonResponse.RetCode != 0:
		return &ErrorResponse{
			RetCode:    commonResponse.RetCode,
			RetMsg:     commonResponse.RetMsg,
			Result:     commonResponse.Result,
			RetExtInfo: commonResponse.RetExtInfo,
		}
	default:
		return nil
	}
}

// CommonV5Response :
type CommonV5Response struct {
	RetCode    int         `json:"retCode"`
	RetMsg     string      `json:"retMsg"`
	RetExtInfo interface{} `json:"retExtInfo"`
	Time       int         `json:"time"`
}

// ErrorResponse :
type ErrorResponse struct {
	RetCode int    `json:"ret_code"`
	RetMsg  string `json:"ret_msg"`

	// Raw parts of the response: some endpoints explain there why the request was refused,
	// for example SetMarginMode in Result and PreCheckOrder in RetExtInfo.
	Result     json.RawMessage `json:"-"`
	RetExtInfo json.RawMessage `json:"-"`
}

// Error :
func (r *ErrorResponse) Error() string {
	return fmt.Sprintf("%d, %s", r.RetCode, r.RetMsg)
}

// RateLimitV5Error :
type RateLimitV5Error struct {
	*CommonV5Response `json:",inline"`
}

func (r *RateLimitV5Error) Error() string {
	return r.RetMsg
}

var (
	// ErrBadRequest :
	// Need to send the request with GET / POST (must be capitalized)
	ErrBadRequest = errors.New("bad request")
	// ErrInvalidRequest :
	// 1. Need to use the correct key to access;
	// 2. Need to put authentication params in the request header
	ErrInvalidRequest = errors.New("authentication failed")
	// ErrForbiddenRequest :
	// Possible causes:
	// 1. IP rate limit breached;
	// 2. You send GET request with an empty json body;
	// 3. You are using U.S IP
	ErrForbiddenRequest = errors.New("access denied")
	// ErrPathNotFound :
	// Possible causes:
	// 1. Wrong path;
	// 2. Category value does not match account mode
	ErrPathNotFound = errors.New("path not found")
)
