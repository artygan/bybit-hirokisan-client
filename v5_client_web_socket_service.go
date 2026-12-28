package bybit

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

// V5WebsocketServiceI :
type V5WebsocketServiceI interface {
	Public(CategoryV5) (V5WebsocketPublicServiceI, error)
	Private() (V5WebsocketPrivateServiceI, error)
	Trade() (V5WebsocketTradeServiceI, error)
}

var _ V5WebsocketServiceI = (*V5WebsocketService)(nil)

// V5WebsocketService :
type V5WebsocketService struct {
	client *WebSocketClient
}

// Public :
func (s *V5WebsocketService) Public(category CategoryV5) (V5WebsocketPublicServiceI, error) {
	c, err := s.dial(V5WebsocketPublicPathFor(category))
	if err != nil {
		return nil, err
	}

	return &V5WebsocketPublicService{
		client:                 s.client,
		connection:             c,
		category:               category,
		paramOrderBookMap:      make(map[V5WebsocketPublicOrderBookParamKey]func(V5WebsocketPublicOrderBookResponse) error),
		paramKlineMap:          make(map[V5WebsocketPublicKlineParamKey]func(V5WebsocketPublicKlineResponse) error),
		paramTickerMap:         make(map[V5WebsocketPublicTickerParamKey]func(V5WebsocketPublicTickerResponse) error),
		paramTradeMap:          make(map[V5WebsocketPublicTradeParamKey]func(V5WebsocketPublicTradeResponse) error),
		paramLiquidationMap:    make(map[V5WebsocketPublicLiquidationParamKey]func(V5WebsocketPublicLiquidationResponse) error),
		paramAllLiquidationMap: make(map[V5WebsocketPublicAllLiquidationParamKey]func(V5WebsocketPublicAllLiquidationResponse) error),
		paramFullOrderBookMap:  make(map[V5WebsocketPublicFullOrderBookParamKey]func(V5WebsocketPublicFullOrderBookResponse) error),
		paramAdlAlertMap:       make(map[V5WebsocketPublicAdlAlertParamKey]func(V5WebsocketPublicAdlAlertResponse) error),
		paramInsuranceMap:      make(map[V5WebsocketPublicInsuranceParamKey]func(V5WebsocketPublicInsuranceResponse) error),
		paramPriceLimitMap:     make(map[V5WebsocketPublicPriceLimitParamKey]func(V5WebsocketPublicPriceLimitResponse) error),
	}, nil
}

// Private :
func (s *V5WebsocketService) Private() (V5WebsocketPrivateServiceI, error) {
	query, err := s.connectionQuery()
	if err != nil {
		return nil, err
	}

	c, err := s.dial(V5WebsocketPrivatePath + query)
	if err != nil {
		return nil, err
	}

	return &V5WebsocketPrivateService{
		client:                s.client,
		connection:            c,
		paramOrderMap:         make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateOrderResponse) error),
		paramPositionMap:      make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivatePositionResponse) error),
		paramExecutionMap:     make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateExecutionResponse) error),
		paramWalletMap:        make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateWalletResponse) error),
		paramFastExecutionMap: make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateFastExecutionResponse) error),
		paramGreeksMap:        make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateGreeksResponse) error),
		paramStrategyMap:      make(map[V5WebsocketPrivateParamKey]func(V5WebsocketPrivateStrategyResponse) error),
	}, nil
}

// Trade :
func (s *V5WebsocketService) Trade() (V5WebsocketTradeServiceI, error) {
	query, err := s.connectionQuery()
	if err != nil {
		return nil, err
	}

	c, err := s.dial(V5WebsocketTradePath + query)
	if err != nil {
		return nil, err
	}

	return &V5WebsocketTradeService{
		client:     s.client,
		connection: c,
	}, nil
}

func (s *V5WebsocketService) dial(path string) (*websocket.Conn, error) {
	dialer := s.client.dialer
	if dialer == nil {
		dialer = websocket.DefaultDialer
	}

	c, _, err := dialer.Dial(s.client.baseURL+path, nil)
	if err != nil {
		return nil, err
	}

	return c, nil
}

// Limits of WebSocketClient.WithMaxActiveTime
const (
	V5WebsocketMinActiveTime = 30 * time.Second
	V5WebsocketMaxActiveTime = 600 * time.Second
)

// connectionQuery returns the query of the private and trade channels, or an empty string when nothing is set.
func (s *V5WebsocketService) connectionQuery() (string, error) {
	activeTime := s.client.maxActiveTime
	if activeTime == 0 {
		return "", nil
	}

	if activeTime < V5WebsocketMinActiveTime || activeTime > V5WebsocketMaxActiveTime {
		return "", fmt.Errorf("max active time must be from %s to %s, got %s", V5WebsocketMinActiveTime, V5WebsocketMaxActiveTime, activeTime)
	}

	return fmt.Sprintf("?max_active_time=%ds", int(activeTime.Seconds())), nil
}

// V5 :
func (c *WebSocketClient) V5() *V5WebsocketService {
	return &V5WebsocketService{c}
}
