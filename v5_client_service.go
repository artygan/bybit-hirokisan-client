package bybit

// V5ServiceI :
type V5ServiceI interface {
	Market() V5MarketServiceI
	Order() V5OrderServiceI
	Position() V5PositionServiceI
	Execution() V5ExecutionServiceI
	Account() V5AccountServiceI
	// Deprecated: Bybit removed leveraged tokens on 2025-07-04, there is no replacement.
	SpotLeverageToken() V5SpotLeverageTokenServiceI
	SpotMarginTrade() V5SpotMarginTradeServiceI
	Asset() V5AssetServiceI
	User() V5UserServiceI
	RateLimit() V5RateLimitServiceI
	Announcement() V5AnnouncementServiceI
	PreUpgrade() V5PreUpgradeServiceI
}

// V5Service :
type V5Service struct {
	client *Client
}

// Market :
func (s *V5Service) Market() V5MarketServiceI {
	return &V5MarketService{s.client}
}

// Order :
func (s *V5Service) Order() V5OrderServiceI {
	return &V5OrderService{s.client}
}

// Position :
func (s *V5Service) Position() V5PositionServiceI {
	return &V5PositionService{s.client}
}

// Execution :
func (s *V5Service) Execution() V5ExecutionServiceI {
	return &V5ExecutionService{s.client}
}

// Account :
func (s *V5Service) Account() V5AccountServiceI {
	return &V5AccountService{s.client}
}

// SpotLeverageToken :
//
// Deprecated: Bybit removed leveraged tokens on 2025-07-04, there is no replacement.
func (s *V5Service) SpotLeverageToken() V5SpotLeverageTokenServiceI {
	return &V5SpotLeverageTokenService{s.client}
}

// SpotMarginTrade :
func (s *V5Service) SpotMarginTrade() V5SpotMarginTradeServiceI {
	return &V5SpotMarginTradeService{s.client}
}

// Asset :
func (s *V5Service) Asset() V5AssetServiceI {
	return &V5AssetService{s.client}
}

// User :
func (s *V5Service) User() V5UserServiceI {
	return &V5UserService{s.client}
}

// RateLimit :
func (s *V5Service) RateLimit() V5RateLimitServiceI {
	return &V5RateLimitService{s.client}
}

// Announcement :
func (s *V5Service) Announcement() V5AnnouncementServiceI {
	return &V5AnnouncementService{s.client}
}

// PreUpgrade :
func (s *V5Service) PreUpgrade() V5PreUpgradeServiceI {
	return &V5PreUpgradeService{s.client}
}

// V5 returns the services over a copy of the client: later changes to the client do not reach them.
func (c *Client) V5() V5ServiceI {
	client := *c

	return &V5Service{&client}
}
