# ZarinPal Gateway

Implementation of `gateway.Gateway` for [ZarinPal](https://www.zarinpal.com/) payment gateway.

## Installation

```bash
go get github.com/ssmns/payment-gateway-sdk/gateway/zarinpal
```

## Configuration

```go
type Config struct {
    Sandbox     bool   // Use sandbox environment for testing
    MerchantID  string // Your merchant UUID
    AccessToken string // Access token for GraphQL APIs (transactions, refunds)
}
```

## Supported Operations

| Operation | Method | API Type | Description |
|-----------|--------|----------|-------------|
| Create Payment | `Create` | REST | Create a new payment request |
| Verify Payment | `Verify` | REST | Verify a completed payment |
| Inquire | `Inquire` | REST | Check payment status |
| Refund | `Refund` | GraphQL | Process a refund |
| List Transactions | `ListTransactions` | GraphQL | List transactions with filters |
| Reverse | `Reverse` | REST | Reverse a payment |
| List Unverified | `ListUnverified` | REST | List unverified payments |
| Calculate Fee | `CalculateFee` | REST | Calculate transaction fee |

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/ssmns/payment-gateway-sdk/gateway"
    "github.com/ssmns/payment-gateway-sdk/gateway/zarinpal"
)

func main() {
    gw := zarinpal.New(zarinpal.Config{
        Sandbox:    true,
        MerchantID: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    })

    // 1. Create payment
    result, err := gw.Create(gateway.CreateInput{
        Amount:      50000,
        CallbackURL: "https://yoursite.com/callback",
        Description: "Order #1234",
        Mobile:      "09123456789",
        Email:       "user@example.com",
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("Authority:", result.Authority)
    fmt.Println("Payment URL:", result.PaymentURL)
    // Redirect user to result.PaymentURL

    // 2. Verify payment (in your callback handler)
    verify, err := gw.Verify(gateway.VerifyInput{
        Amount:    50000,
        Authority: result.Authority, // from query string
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Reference ID:", verify.RefID)
    fmt.Println("Card PAN:", verify.CardPan)
}
```

## Sandbox vs Production

```go
// Sandbox (testing)
gw := zarinpal.New(zarinpal.Config{
    Sandbox:    true,
    MerchantID: "your-sandbox-merchant-id",
})

// Production
gw := zarinpal.New(zarinpal.Config{
    Sandbox:    false,
    MerchantID: "your-merchant-id",
})
```

## Refund (requires Access Token)

```go
gw := zarinpal.New(zarinpal.Config{
    MerchantID:  "your-merchant-id",
    AccessToken: "your-access-token",
})

result, err := gw.Refund(gateway.RefundInput{
    SessionID:   "session-id-from-transaction",
    Amount:      25000,
    Description: "Partial refund",
    Method:      "CARD",
    Reason:      "CUSTOMER_REQUEST",
})
```

## List Transactions (requires Access Token)

```go
transactions, err := gw.ListTransactions(gateway.ListTransactionsInput{
    TerminalID: "your-terminal-id",
    Filter:     "PAID",     // PAID, VERIFIED, TRASH, ACTIVE, REFUNDED
    Limit:      10,
    Offset:     0,
})

for _, tx := range transactions {
    fmt.Printf("ID: %s | Amount: %d | Status: %s\n", tx.ID, tx.Amount, tx.Status)
}
```

## Calculate Fee

```go
fee, err := gw.CalculateFee(gateway.FeeInput{
    Amount:   50000,
    Currency: "IRR", // or "IRT"
})
fmt.Printf("Fee: %d | Suggested: %d\n", fee.Fee, fee.SuggestedAmount)
```

## Reverse Payment

```go
err := gw.Reverse(gateway.ReverseInput{
    Authority: "A0000000000000000000000000006qpmlj8d",
})
```

## Validation Rules

| Field | Rule |
|-------|------|
| Amount | Minimum 1,000 IRR |
| Authority | Starts with `A` or `S` + 35 alphanumeric chars |
| CallbackURL | Must start with `http://` or `https://` |
| Mobile | Iranian format: `09XXXXXXXXX` |
| Email | Standard email format |
| Currency | `IRR` or `IRT` |
| Method | `CARD` or `PAYA` |
| Reason | `CUSTOMER_REQUEST`, `DUPLICATE_TRANSACTION`, `SUSPICIOUS_TRANSACTION`, `OTHER` |

## Testing

```bash
go test -v ./gateway/zarinpal/
```

## API Reference

- Sandbox: `https://sandbox.zarinpal.com`
- Production: `https://payment.zarinpal.com`
- GraphQL: `https://next.zarinpal.com/api/v4/graphql/`
- [ZarinPal Documentation](https://docs.zarinpal.com/)
