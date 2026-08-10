package zarinpal

import "github.com/ssmns/payment-gateway-sdk/gateway"

// CalculateFee calculates the transaction fee.
func (g *Gateway) CalculateFee(in gateway.FeeInput) (*gateway.FeeResult, error) {
	if in.Amount == 0 {
		return nil, fieldErr("amount is required")
	}
	if err := validateAmount(in.Amount); err != nil {
		return nil, err
	}
	if err := validateCurrency(in.Currency); err != nil {
		return nil, err
	}

	data := map[string]any{"amount": in.Amount}
	if in.Currency != "" {
		data["currency"] = in.Currency
	}

	resp, err := g.doREST("POST", "/pg/v4/payment/feeCalculation.json", data)
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	fee, _ := d["fee"].(float64)
	suggested, _ := d["suggested_amount"].(float64)

	return &gateway.FeeResult{
		Amount:          in.Amount,
		Fee:             int64(fee),
		SuggestedAmount: int64(suggested),
		GatewayData:     resp,
	}, nil
}
