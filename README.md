# Payment Gateway SDK

A Go SDK for integrating with multiple bank payment gateways through a unified interface. Designed with the **Strategy Pattern** — each gateway is a separate package that implements a common `Gateway` interface.

**Zero external dependencies** — Go standard library only.

## Installation

```bash
go get github.com/ssmns/payment-gateway-sdk
```

Requires Go 1.22+.

## Architecture

```
gateway/
├── gateway.go              # Core interfaces and shared types
├── zarinpal/               # ZarinPal implementation  →  README
│   ├── zarinpal.go
│   ├── payments.go
│   ├── verifications.go
│   ├── inquiries.go
│   ├── refunds.go
│   ├── transactions.go
│   ├── reversals.go
│   ├── unverified.go
│   ├── fee.go
│   ├── validator.go
│   └── zarinpal_test.go
├── mellat/                 # (planned) Mellat gateway
├── saman/                  # (planned) Saman gateway
└── ...

examples/
├── usage/                  # Basic usage example
└── new_gateway/            # How to add a new gateway
```

## Supported Gateways

| Gateway | Package | Status | Docs |
|---------|---------|--------|------|
| ZarinPal | `gateway/zarinpal` | Stable | [README](gateway/zarinpal/README.md) |

> Want to add a gateway? See [Adding a New Gateway](#adding-a-new-gateway) below.

## Core Interfaces

Every gateway implements `Gateway`. Additional capabilities are optional — use type assertions at runtime.

| Interface | Methods | Required? | Description |
|-----------|---------|-----------|-------------|
| `Gateway` | `Name`, `Create`, `Verify`, `Inquire` | Yes | Base contract for all gateways |
| `Refunder` | `Refund` | No | Process refunds |
| `TransactionLister` | `ListTransactions` | No | List transactions with filters |
| `FeeCalculator` | `CalculateFee` | No | Calculate transaction fees |
| `Reverser` | `Reverse` | No | Reverse a payment |
| `UnverifiedLister` | `ListUnverified` | No | List unverified payments |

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

    // Create a payment
    result, err := gw.Create(gateway.CreateInput{
        Amount:      50000,
        CallbackURL: "https://yoursite.com/callback",
        Description: "Order #1234",
        Mobile:      "09123456789",
    })
    if err != nil {
        log.Fatal(err)
    }

    // Redirect user to this URL
    fmt.Println("Payment URL:", result.PaymentURL)

    // After user returns from gateway, verify the payment
    verify, err := gw.Verify(gateway.VerifyInput{
        Amount:    50000,
        Authority: result.Authority,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println("Reference ID:", verify.RefID)
}
```

## Optional Capabilities

Not all gateways support the same features. Use type assertions to check:

```go
// Refund
if refunder, ok := gw.(gateway.Refunder); ok {
    result, err := refunder.Refund(gateway.RefundInput{
        SessionID: "session-id",
        Amount:    10000,
        Reason:    "CUSTOMER_REQUEST",
    })
}

// Fee calculation
if calc, ok := gw.(gateway.FeeCalculator); ok {
    fee, err := calc.CalculateFee(gateway.FeeInput{
        Amount:   50000,
        Currency: "IRR",
    })
}

// List transactions
if lister, ok := gw.(gateway.TransactionLister); ok {
    txns, err := lister.ListTransactions(gateway.ListTransactionsInput{
        TerminalID: "your-terminal",
        Filter:     "PAID",
        Limit:      10,
    })
}
```

## Gateway-Agnostic Code

Write your business logic against the `Gateway` interface — it works with any gateway:

```go
func checkout(gw gateway.Gateway, amount int64) error {
    result, err := gw.Create(gateway.CreateInput{
        Amount:      amount,
        CallbackURL: "https://example.com/callback",
        Description: "Checkout",
    })
    if err != nil {
        return err
    }
    // redirect user to result.PaymentURL
    return nil
}

// Works with any gateway:
checkout(zarinpal.New(zarinpal.Config{...}))
// checkout(mellat.New(mellat.Config{...}))   // future
// checkout(saman.New(saman.Config{...}))     // future
```

## Adding a New Gateway

1. Create a new package under `gateway/` (e.g. `gateway/mellat/`)
2. Implement the `gateway.Gateway` interface
3. Optionally implement `Refunder`, `FeeCalculator`, etc.
4. Add compile-time check: `var _ gateway.Gateway = (*Gateway)(nil)`
5. Add tests
6. Add a `README.md` to your package

See the [full example](examples/new_gateway/main.go) for a working template.

## Error Handling

```go
result, err := gw.Create(input)
if err != nil {
    // Validation errors
    if errors.Is(err, gateway.ErrMissingField) { /* missing required field */ }
    if errors.Is(err, gateway.ErrInvalidField) { /* invalid field value */ }

    // HTTP errors from the gateway
    var apiErr *gateway.ErrResponse
    if errors.As(err, &apiErr) {
        fmt.Println("Status:", apiErr.StatusCode)
        fmt.Println("Body:", apiErr.Body)
    }
}
```

## Testing

```bash
go test -v ./...
```

## Examples

| Example | Description |
|---------|-------------|
| [examples/usage](examples/usage/main.go) | Basic payment flow |
| [examples/new_gateway](examples/new_gateway/main.go) | How to add a new gateway |

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add your gateway under `gateway/your_gateway/`
4. Include tests and a `README.md`
5. Submit a pull request

## License

[MIT](LICENSE)
