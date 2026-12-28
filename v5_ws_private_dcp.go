package bybit

// V5WebsocketPrivateDcpProduct : product type of the dcp topic
type V5WebsocketPrivateDcpProduct string

const (
	// V5WebsocketPrivateDcpProductFuture :
	V5WebsocketPrivateDcpProductFuture = V5WebsocketPrivateDcpProduct("future")
	// V5WebsocketPrivateDcpProductSpot :
	V5WebsocketPrivateDcpProductSpot = V5WebsocketPrivateDcpProduct("spot")
	// V5WebsocketPrivateDcpProductOption :
	V5WebsocketPrivateDcpProductOption = V5WebsocketPrivateDcpProduct("option")
)

// SubscribeDcp makes the disconnect cancel all function watch this connection. The topic sends no data.
//
// Bybit cancels the orders when all connections that are subscribed to the topic are dead for the time set with
// V5OrderService.SetDisconnectCancelAll.
func (s *V5WebsocketPrivateService) SubscribeDcp(product V5WebsocketPrivateDcpProduct) (func() error, error) {
	topic := string(V5WebsocketPrivateTopicDcp) + "." + string(product)
	if err := s.sendTopicCommand("subscribe", topic); err != nil {
		return nil, err
	}

	return func() error {
		return s.sendTopicCommand("unsubscribe", topic)
	}, nil
}
