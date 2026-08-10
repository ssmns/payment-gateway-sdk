package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

// Inquire checks the status of a payment.
func (g *Gateway) Inquire(in gateway.InquireInput) (*gateway.InquireResult, error) {
	if err := requireField("authority", in.Authority); err != nil {
		return nil, err
	}
	if err := validateAuthority(in.Authority); err != nil {
		return nil, err
	}

	resp, err := g.doREST("POST", "/pg/v4/payment/inquiry.json", map[string]any{
		"authority": in.Authority,
	})
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	amount, _ := d["amount"].(float64)

	return &gateway.InquireResult{
		Status:      fmt.Sprint(d["status"]),
		Amount:      int64(amount),
		GatewayData: resp,
	}, nil
}
