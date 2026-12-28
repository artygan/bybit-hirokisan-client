package bybit

// SubscribeInsurance : balances of the isolated insurance pools of one group of contracts, pushed every second
//
// Nothing is pushed while the balances do not change. Shared pools are not pushed at all: V5MarketService.GetInsurance
// tells which symbols belong to them.
func (s *V5WebsocketPublicService) SubscribeInsurance(
	key V5WebsocketPublicInsuranceParamKey,
	f func(V5WebsocketPublicInsuranceResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramInsuranceMap, key, f, key.Topic(), s.sendTopicCommand)
}

// V5WebsocketPublicInsuranceParamKey :
type V5WebsocketPublicInsuranceParamKey struct {
	ContractGroup ContractGroupV5
}

// Topic :
func (k *V5WebsocketPublicInsuranceParamKey) Topic() string {
	return V5WebsocketPublicTopicInsurance.String() + "." + string(k.ContractGroup)
}

// V5WebsocketPublicInsuranceResponse :
type V5WebsocketPublicInsuranceResponse struct {
	Topic     string                           `json:"topic"`
	Type      string                           `json:"type"` // snapshot or delta
	TimeStamp int64                            `json:"ts"`
	Data      []V5WebsocketPublicInsuranceData `json:"data"`
}

// V5WebsocketPublicInsuranceData :
type V5WebsocketPublicInsuranceData struct {
	Coin       Coin   `json:"coin"`
	Symbols    string `json:"symbols"`
	Balance    string `json:"balance"`
	UpdateTime string `json:"updateTime"` // Data updated timestamp (ms)
}

// Key :
func (r *V5WebsocketPublicInsuranceResponse) Key() V5WebsocketPublicInsuranceParamKey {
	return V5WebsocketPublicInsuranceParamKey{
		ContractGroup: ContractGroupV5(v5TopicFilter(r.Topic, V5WebsocketPublicTopicInsurance.String())),
	}
}
