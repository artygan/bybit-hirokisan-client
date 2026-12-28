package bybit

// SpotWebsocketService :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
type SpotWebsocketService struct {
	client *WebSocketClient
}

// V1 :
func (s *SpotWebsocketService) V1() *SpotWebsocketV1Service {
	return &SpotWebsocketV1Service{s.client}
}

// Spot :
//
// Deprecated: this is a previous generation of the API. Use the services of V5().
func (c *WebSocketClient) Spot() *SpotWebsocketService {
	return &SpotWebsocketService{c}
}
