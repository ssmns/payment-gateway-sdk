package zarinpal

import (
	"fmt"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

const refundMutation = `
mutation AddRefund($session_id: ID!, $amount: BigInteger!, $description: String, $method: InstantPayoutActionTypeEnum, $reason: RefundReasonEnum){
    resource: AddRefund(
        session_id: $session_id, amount: $amount,
        description: $description, method: $method, reason: $reason
    ) {
        terminal_id, id, amount,
        timeline { refund_amount, refund_time, refund_status }
    }
}`

// Refund creates a refund request via GraphQL.
func (g *Gateway) Refund(in gateway.RefundInput) (*gateway.RefundResult, error) {
	if err := requireField("session_id", in.SessionID); err != nil {
		return nil, err
	}
	if err := validateAmount(in.Amount); err != nil {
		return nil, err
	}
	if err := validateMethod(in.Method); err != nil {
		return nil, err
	}
	if err := validateReason(in.Reason); err != nil {
		return nil, err
	}

	vars := map[string]any{"session_id": in.SessionID, "amount": in.Amount}
	if in.Description != "" {
		vars["description"] = in.Description
	}
	if in.Method != "" {
		vars["method"] = in.Method
	}
	if in.Reason != "" {
		vars["reason"] = in.Reason
	}

	resp, err := g.doGraphQL(refundMutation, vars)
	if err != nil {
		return nil, err
	}

	d, _ := resp["data"].(map[string]any)
	r, _ := d["resource"].(map[string]any)
	amt, _ := r["amount"].(float64)

	return &gateway.RefundResult{
		RefundID:    fmt.Sprint(r["id"]),
		TerminalID:  fmt.Sprint(r["terminal_id"]),
		Amount:      int64(amt),
		GatewayData: resp,
	}, nil
}
