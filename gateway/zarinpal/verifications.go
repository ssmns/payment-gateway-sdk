package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

// Verify confirms a completed payment.
func (g *Gateway) Verify(in gateway.VerifyInput) (*gateway.VerifyResult, error) {
	if err := validateAmount(in.Amount); err != nil {
		return nil, err
	}
	if err := validateAuthority(in.Authority); err != nil {
		return nil, err
	}

	resp, err := g.doREST("POST", "/pg/v4/payment/verify.json", map[string]any{
		"amount":    in.Amount,
		"authority": in.Authority,
	})
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	refID, _ := d["ref_id"].(float64)

	return &gateway.VerifyResult{
		RefID:       int64(refID),
		CardHash:    fmt.Sprint(d["card_hash"]),
		CardPan:     fmt.Sprint(d["card_pan"]),
		GatewayData: resp,
	}, nil
}
