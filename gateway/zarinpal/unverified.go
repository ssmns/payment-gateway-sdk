package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

// ListUnverified returns payments that have not been verified.
func (g *Gateway) ListUnverified() ([]gateway.Transaction, error) {
	resp, err := g.doREST("POST", "/pg/v4/payment/unVerified.json", map[string]any{})
	if err != nil {
		return nil, err
	}

	items, _ := resp["data"].([]any)
	var out []gateway.Transaction
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		amt, _ := m["amount"].(float64)
		out = append(out, gateway.Transaction{
			ID:     fmt.Sprint(m["authority"]),
			Amount: int64(amt),
		})
	}
	return out, nil
}
