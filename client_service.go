package bybit

// SpotServiceI :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type SpotServiceI interface {
	V1() SpotV1ServiceI
	V3() *SpotV3Service
}

// SpotService :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type SpotService struct {
	client *Client
}

// V1 :
func (s *SpotService) V1() SpotV1ServiceI {
	return &SpotV1Service{s.client}
}

// V3 :
func (s *SpotService) V3() *SpotV3Service {
	return &SpotV3Service{s.client}
}

// Spot :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
func (c *Client) Spot() SpotServiceI {
	return &SpotService{c}
}

// NewTimeService :
func (c *Client) NewTimeService() TimeServiceI {
	return &TimeService{c.withCheckResponseBody(checkV5ResponseBody)}
}

// FutureServiceI :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type FutureServiceI interface {
	InversePerpetual() FutureInversePerpetualServiceI
	USDTPerpetual() FutureUSDTPerpetualServiceI
	InverseFuture() FutureInverseFutureServiceI
}

// FutureService :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type FutureService struct {
	client *Client
}

// InversePerpetual :
func (s *FutureService) InversePerpetual() FutureInversePerpetualServiceI {
	return &FutureInversePerpetualService{
		client:              s.client,
		FutureCommonService: &FutureCommonService{s.client},
	}
}

// USDTPerpetual :
func (s *FutureService) USDTPerpetual() FutureUSDTPerpetualServiceI {
	return &FutureUSDTPerpetualService{
		client:              s.client,
		FutureCommonService: &FutureCommonService{s.client},
	}
}

// InverseFuture :
func (s *FutureService) InverseFuture() FutureInverseFutureServiceI {
	return &FutureInverseFutureService{
		client:              s.client,
		FutureCommonService: &FutureCommonService{s.client},
	}
}

// Future :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
func (c *Client) Future() FutureServiceI {
	return &FutureService{c}
}

// DerivativeServiceI :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type DerivativeServiceI interface {
	UnifiedMargin() DerivativeUnifiedMarginServiceI
	Contract() DerivativeContractServiceI
}

// DerivativeService :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type DerivativeService struct {
	client *Client
}

// UnifiedMargin :
func (s *DerivativeService) UnifiedMargin() DerivativeUnifiedMarginServiceI {
	return &DerivativeUnifiedMarginService{
		client:                  s.client,
		DerivativeCommonService: &DerivativeCommonService{s.client},
	}
}

// Contract :
func (s *DerivativeService) Contract() DerivativeContractServiceI {
	return &DerivativeContractService{
		client:                  s.client,
		DerivativeCommonService: &DerivativeCommonService{s.client},
	}
}

// Derivative :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
func (c *Client) Derivative() DerivativeServiceI {
	return &DerivativeService{c.withCheckResponseBody(checkV3ResponseBody)}
}

// AccountAsset :
func (c *Client) AccountAsset() *AccountAssetService {
	return &AccountAssetService{c}
}

// CopyTrading :
func (c *Client) CopyTrading() *CopyTradingService {
	return &CopyTradingService{c}
}

// USDCContractServiceI :
type USDCContractServiceI interface {
	Option() *USDCContractOptionService
	Perpetual() *USDCContractPerpetualService
}

// USDCContractService :
type USDCContractService struct {
	client *Client
}

// Option :
func (s *USDCContractService) Option() *USDCContractOptionService {
	return &USDCContractOptionService{s.client}
}

// Perpetual :
func (s *USDCContractService) Perpetual() *USDCContractPerpetualService {
	return &USDCContractPerpetualService{s.client}
}

// USDCContract :
func (c *Client) USDCContract() USDCContractServiceI {
	return &USDCContractService{c}
}
