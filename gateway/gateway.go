// Package gateway defines the core interfaces and types for a multi-gateway
// payment SDK. Each payment provider (ZarinPal, Mellat, Saman, etc.) lives
// in its own sub-package and implements the Gateway interface.
package gateway

import "errors"

// Sentinel errors shared across all gateway implementations.
var (
	ErrMissingField  = errors.New("gateway: missing required field")
	ErrInvalidField  = errors.New("gateway: invalid field value")
	ErrRequestFailed = errors.New("gateway: request failed")
)

// ErrResponse wraps an HTTP error from the gateway.
type ErrResponse struct {
	StatusCode int
	Body       string
}

func (e *ErrResponse) Error() string {
	return "gateway: HTTP " + string(rune(e.StatusCode/100+'0')) +
		string(rune(e.StatusCode%100/10+'0')) +
		string(rune(e.StatusCode%10+'0')) + " — " + e.Body
}

// --- Input / Output types ---

// CreateInput holds the parameters for creating a new payment.
type CreateInput struct {
	Amount      int64  // Amount in the smallest currency unit (e.g. IRR).
	CallbackURL string // URL to redirect the user after payment.
	Description string // Human-readable description.
	Mobile      string // Optional: user's mobile number.
	Email       string // Optional: user's email address.
}

// CreateResult is returned after a successful payment creation.
type CreateResult struct {
	Authority   string         // Unique code assigned by the gateway.
	PaymentURL  string         // Full URL to redirect the user to.
	GatewayData map[string]any // Raw JSON response from the gateway.
}

// VerifyInput holds the parameters for verifying a completed payment.
type VerifyInput struct {
	Amount    int64  // The amount that was expected.
	Authority string // Authority code returned during creation.
}

// VerifyResult is returned after a successful payment verification.
type VerifyResult struct {
	RefID       int64          // Gateway-assigned reference ID.
	CardHash    string         // Hashed card number.
	CardPan     string         // Masked card number.
	GatewayData map[string]any // Raw JSON response.
}

// InquireInput holds the parameters for a payment inquiry.
type InquireInput struct {
	Authority string
}

// InquireResult is returned after a payment inquiry.
type InquireResult struct {
	Status      string
	Amount      int64
	GatewayData map[string]any
}

// RefundInput holds the parameters for refunding a payment.
type RefundInput struct {
	SessionID   string // Payment session ID.
	Amount      int64  // Amount to refund.
	Description string // Reason description.
	Method      string // Payout method: "CARD" or "PAYA".
	Reason      string // One of: "CUSTOMER_REQUEST", "DUPLICATE_TRANSACTION", "SUSPICIOUS_TRANSACTION", "OTHER".
}

// RefundResult is returned after a successful refund.
type RefundResult struct {
	RefundID    string
	TerminalID  string
	Amount      int64
	GatewayData map[string]any
}

// ListTransactionsInput holds the parameters for listing transactions.
type ListTransactionsInput struct {
	TerminalID string
	Filter     string // "PAID", "VERIFIED", "TRASH", "ACTIVE", "REFUNDED".
	Limit      int
	Offset     int
}

// Transaction represents a single transaction record.
type Transaction struct {
	ID          string
	Status      string
	Amount      int64
	Description string
	CreatedAt   string
}

// FeeInput holds the parameters for fee calculation.
type FeeInput struct {
	Amount   int64
	Currency string // "IRR" or "IRT".
}

// FeeResult is returned after a fee calculation.
type FeeResult struct {
	Amount          int64
	Fee             int64
	SuggestedAmount int64
	GatewayData     map[string]any
}

// ReverseInput holds the parameters for reversing a payment.
type ReverseInput struct {
	Authority string
}

// --- Core interface ---

// Gateway is the base interface that every payment gateway must implement.
//
// All gateways support creating, verifying, and inquiring about payments.
// Optional capabilities (refunds, fee calculation, etc.) are expressed as
// separate interfaces. Use type assertions to discover what a gateway
// supports at runtime:
//
//	if refunder, ok := gw.(gateway.Refunder); ok {
//	    result, err := refunder.Refund(input)
//	}
type Gateway interface {
	// Name returns the gateway identifier (e.g. "zarinpal", "mellat").
	Name() string

	// Create initiates a new payment.
	Create(input CreateInput) (*CreateResult, error)

	// Verify confirms a completed payment. Call this in your callback handler.
	Verify(input VerifyInput) (*VerifyResult, error)

	// Inquire checks the current status of a payment.
	Inquire(input InquireInput) (*InquireResult, error)
}

// --- Optional capability interfaces ---

// Refunder is implemented by gateways that support refunding payments.
type Refunder interface {
	Refund(input RefundInput) (*RefundResult, error)
}

// TransactionLister is implemented by gateways that support listing transactions.
type TransactionLister interface {
	ListTransactions(input ListTransactionsInput) ([]Transaction, error)
}

// FeeCalculator is implemented by gateways that support fee calculation.
type FeeCalculator interface {
	CalculateFee(input FeeInput) (*FeeResult, error)
}

// Reverser is implemented by gateways that support reversing payments.
type Reverser interface {
	Reverse(input ReverseInput) error
}

// UnverifiedLister is implemented by gateways that can list unverified payments.
type UnverifiedLister interface {
	ListUnverified() ([]Transaction, error)
}
