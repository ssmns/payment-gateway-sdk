// Example: adding a new gateway (e.g. Mellat).
//
// To add a new payment gateway:
//   1. Create a new package under gateway/ (e.g. gateway/mellat/)
//   2. Implement the gateway.Gateway interface (Name, Create, Verify, Inquire)
//   3. Optionally implement Refunder, FeeCalculator, TransactionLister, etc.
//   4. That's it — your gateway works everywhere the SDK is used.
package main

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

// --- MellatGateway is a mock implementation for demonstration ---

type MellatConfig struct {
	TerminalID string
	UserName   string
	Password   string
}

type MellatGateway struct {
	config MellatConfig
}

func NewMellat(cfg MellatConfig) *MellatGateway {
	return &MellatGateway{config: cfg}
}

func (m *MellatGateway) Name() string { return "mellat" }

func (m *MellatGateway) Create(in gateway.CreateInput) (*gateway.CreateResult, error) {
	// Call Mellat's API here...
	return &gateway.CreateResult{
		Authority:  "mellat-refid-123",
		PaymentURL: "https://bpm.shaparak.ir/pgwchannel/startpay.mellat?RefId=mellat-refid-123",
	}, nil
}

func (m *MellatGateway) Verify(in gateway.VerifyInput) (*gateway.VerifyResult, error) {
	return &gateway.VerifyResult{RefID: 9999}, nil
}

func (m *MellatGateway) Inquire(in gateway.InquireInput) (*gateway.InquireResult, error) {
	return &gateway.InquireResult{Status: "PAID", Amount: 50000}, nil
}

// --- main shows that the same code works with any gateway ---

func main() {
	// این تابع فقط از gateway.Gateway استفاده می‌کنه
	// و با هر درگاهی کار می‌کنه
	gateways := []gateway.Gateway{
		// zarinpal.New(zarinpal.Config{Sandbox: true, MerchantID: "..."}),
		NewMellat(MellatConfig{TerminalID: "123"}),
	}

	for _, gw := range gateways {
		result, err := gw.Create(gateway.CreateInput{
			Amount:      50000,
			CallbackURL: "https://example.com/callback",
			Description: "test",
		})
		if err != nil {
			fmt.Printf("[%s] خطا: %v\n", gw.Name(), err)
			continue
		}
		fmt.Printf("[%s] لینک پرداخت: %s\n", gw.Name(), result.PaymentURL)
	}
}
