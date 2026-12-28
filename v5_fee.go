package bybit

import (
	"bytes"
	"encoding/json"
)

// V5CumFeeDetail : Cumulative trading fee by coin, e.g. {"MNT": "0.0024"}
type V5CumFeeDetail map[string]string

// V5ExtraFee : Extra trading fee, such as a tax
type V5ExtraFee struct {
	FeeCoin    Coin              `json:"feeCoin"`
	FeeType    ExtraFeeTypeV5    `json:"feeType"`
	SubFeeType ExtraFeeSubTypeV5 `json:"subFeeType"`
	FeeRate    string            `json:"feeRate"`
	Fee        string            `json:"fee"`
}

// V5ExtraFees : Extra trading fees. Bybit sends an empty string instead of a list when there are none
type V5ExtraFees []V5ExtraFee

// UnmarshalJSON :
func (f *V5ExtraFees) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte(`""`)) || bytes.Equal(data, []byte("null")) {
		*f = nil
		return nil
	}

	var fees []V5ExtraFee
	if err := json.Unmarshal(data, &fees); err != nil {
		return err
	}

	*f = fees

	return nil
}
