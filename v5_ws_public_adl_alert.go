package bybit

import (
	"encoding/json"
	"strings"
)

// SubscribeAdlAlert : ADL alerts and insurance pool information of the contracts of one group, pushed every second
func (s *V5WebsocketPublicService) SubscribeAdlAlert(
	key V5WebsocketPublicAdlAlertParamKey,
	f func(V5WebsocketPublicAdlAlertResponse) error,
) (func() error, error) {
	return subscribeV5Topic(s.paramAdlAlertMap, key, f, key.Topic(), s.sendTopicCommand)
}

// V5WebsocketPublicAdlAlertParamKey :
type V5WebsocketPublicAdlAlertParamKey struct {
	ContractGroup ContractGroupV5
}

// Topic :
func (k *V5WebsocketPublicAdlAlertParamKey) Topic() string {
	return V5WebsocketPublicTopicAdlAlert.String() + "." + string(k.ContractGroup)
}

// V5WebsocketPublicAdlAlertResponse :
type V5WebsocketPublicAdlAlertResponse struct {
	Topic     string                          `json:"topic"`
	Type      string                          `json:"type"`
	TimeStamp int64                           `json:"ts"`
	Data      []V5WebsocketPublicAdlAlertData `json:"data"`
}

// V5WebsocketPublicAdlAlertData :
type V5WebsocketPublicAdlAlertData struct {
	Coin                Coin     `json:"c"`      // Token of the insurance pool
	Symbol              SymbolV5 `json:"s"`      // Trading pair name
	Balance             string   `json:"b"`      // Balance of the insurance fund. A shared pool is updated daily at 00:00 UTC
	MaxBalance          string   `json:"mb"`     // Deprecated by Bybit
	InsurancePnlRatio   string   `json:"i_pr"`   // PnL ratio threshold for triggering contract PnL drawdown ADL
	PnlRatio            string   `json:"pr"`     // Symbol's PnL drawdown ratio in the last 8 hours
	AdlTriggerThreshold string   `json:"adl_tt"` // Trigger threshold for contract PnL drawdown ADL
	AdlStopRatio        string   `json:"adl_sr"` // Stop ratio threshold for contract PnL drawdown ADL
}

// UnmarshalJSON : the documentation describes the values as strings, but its example has numbers. Both are accepted.
func (d *V5WebsocketPublicAdlAlertData) UnmarshalJSON(data []byte) error {
	var parsedData struct {
		Coin                Coin            `json:"c"`
		Symbol              SymbolV5        `json:"s"`
		Balance             json.RawMessage `json:"b"`
		MaxBalance          json.RawMessage `json:"mb"`
		InsurancePnlRatio   json.RawMessage `json:"i_pr"`
		PnlRatio            json.RawMessage `json:"pr"`
		AdlTriggerThreshold json.RawMessage `json:"adl_tt"`
		AdlStopRatio        json.RawMessage `json:"adl_sr"`
	}
	if err := json.Unmarshal(data, &parsedData); err != nil {
		return err
	}

	number := func(raw json.RawMessage) string {
		if string(raw) == "null" {
			return ""
		}

		return strings.Trim(string(raw), `"`)
	}
	*d = V5WebsocketPublicAdlAlertData{
		Coin:                parsedData.Coin,
		Symbol:              parsedData.Symbol,
		Balance:             number(parsedData.Balance),
		MaxBalance:          number(parsedData.MaxBalance),
		InsurancePnlRatio:   number(parsedData.InsurancePnlRatio),
		PnlRatio:            number(parsedData.PnlRatio),
		AdlTriggerThreshold: number(parsedData.AdlTriggerThreshold),
		AdlStopRatio:        number(parsedData.AdlStopRatio),
	}

	return nil
}

// Key :
func (r *V5WebsocketPublicAdlAlertResponse) Key() V5WebsocketPublicAdlAlertParamKey {
	return V5WebsocketPublicAdlAlertParamKey{
		ContractGroup: ContractGroupV5(v5TopicFilter(r.Topic, V5WebsocketPublicTopicAdlAlert.String())),
	}
}
