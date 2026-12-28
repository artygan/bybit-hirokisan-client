package bybit

// TimeService :
type TimeService struct {
	client *Client
}

// TimeServiceI :
type TimeServiceI interface {
	GetServerTime() (*GetServerTimeResponse, error)
}

// GetServerTimeResponse :
type GetServerTimeResponse struct {
	CommonV5Response `json:",inline"`
	Result           GetServerTimeResult `json:"result"`
}

// GetServerTimeResult :
type GetServerTimeResult struct {
	TimeSecond string `json:"timeSecond"`
	TimeNano   string `json:"timeNano"`
	TimeMicro  string `json:"timeMicro"`
}

// GetServerTime :
func (s *TimeService) GetServerTime() (*GetServerTimeResponse, error) {
	var res GetServerTimeResponse

	if err := s.client.getPublicly("/v5/market/time", nil, &res); err != nil {
		return nil, err
	}

	return &res, nil
}

// NewTimeService :
func (c *Client) NewTimeService() TimeServiceI {
	return &TimeService{c}
}
