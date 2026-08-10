package zarinpal

import "github.com/ssmns/payment-gateway-sdk/gateway"

// Reverse reverses a payment.
func (g *Gateway) Reverse(in gateway.ReverseInput) error {
	if err := requireField("authority", in.Authority); err != nil {
		return err
	}
	if err := validateAuthority(in.Authority); err != nil {
		return err
	}

	_, err := g.doREST("POST", "/pg/v4/payment/reverse.json", map[string]any{
		"authority": in.Authority,
	})
	return err
}
