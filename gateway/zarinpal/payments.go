package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

func fieldErr(msg string) error {
	return fmt.Errorf("%w: %s", gateway.ErrMissingField, msg)
}

// Create initiates a new payment request.
func (g *Gateway) Create(in gateway.CreateInput) (*gateway.CreateResult, error) {
	if in.Amount == 0 || in.CallbackURL == "" {
		return nil, fieldErr("amount and callback_url are required")
	}
	if err := validateAmount(in.Amount); err != nil {
		return nil, err
	}
	if err := validateCallbackURL(in.CallbackURL); err != nil {
		return nil, err
	}
	if err := validateMobile(in.Mobile); err != nil {
		return nil, err
	}
	if err := validateEmail(in.Email); err != nil {
		return nil, err
	}

	data := map[string]any{
		"amount":       in.Amount,
		"callback_url": in.CallbackURL,
	}
	if in.Description != "" {
		data["description"] = in.Description
	}
	if in.Mobile != "" {
		data["mobile"] = in.Mobile
	}
	if in.Email != "" {
		data["email"] = in.Email
	}

	resp, err := g.doREST("POST", "/pg/v4/payment/request.json", data)
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	authority, _ := d["authority"].(string)

	return &gateway.CreateResult{
		Authority:   authority,
		PaymentURL:  g.baseURL + "/pg/StartPay/" + authority,
		GatewayData: resp,
	}, nil
}
