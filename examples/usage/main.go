// Example: how to use the SDK and how to add a new gateway.
package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/ssmns/payment-gateway-sdk/gateway"
	"github.com/ssmns/payment-gateway-sdk/gateway/zarinpal"
)

func main() {
	// 1. ساخت کلاینت زرین‌پال
	gw := zarinpal.New(zarinpal.Config{
		Sandbox:    true,
		MerchantID: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
	})

	// 2. استفاده عمومی — فقط از اینترفیس gateway.Gateway
	processPayment(gw)
}

// processPayment هیچ وابستگی به زرین‌پال نداره.
// هر درگاه جدیدی که gateway.Gateway رو پیاده کنه اینجا کار می‌کنه.
func processPayment(gw gateway.Gateway) {
	fmt.Printf("درگاه: %s\n\n", gw.Name())

	// ایجاد پرداخت
	result, err := gw.Create(gateway.CreateInput{
		Amount:      50000,
		CallbackURL: "https://example.com/callback",
		Description: "سفارش #1234",
		Mobile:      "09123456789",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("لینک پرداخت:", result.PaymentURL)

	// تایید (در callback handler استفاده می‌شود)
	verifyResult, err := gw.Verify(gateway.VerifyInput{
		Amount:    50000,
		Authority: result.Authority,
	})
	if err != nil {
		// ممکنه در sandbox خطا بده — ولی error handling درسته
		var apiErr *gateway.ErrResponse
		if errors.As(err, &apiErr) {
			fmt.Printf("خطای API: %d\n", apiErr.StatusCode)
		}
	} else {
		fmt.Println("شماره پیگیری:", verifyResult.RefID)
	}

	// استعلام
	inq, err := gw.Inquire(gateway.InquireInput{Authority: result.Authority})
	if err != nil {
		fmt.Println("خطای استعلام:", err)
	} else {
		fmt.Printf("وضعیت: %s, مبلغ: %d\n", inq.Status, inq.Amount)
	}

	// قابلیت‌های اختیاری — type assertion
	fmt.Println("\n--- قابلیت‌های اختیاری ---")

	if refunder, ok := gw.(gateway.Refunder); ok {
		_, _ = refunder.Refund(gateway.RefundInput{
			SessionID: "s1", Amount: 10000, Reason: "CUSTOMER_REQUEST",
		})
		fmt.Println("✓ بازگشت وجه")
	}

	if calc, ok := gw.(gateway.FeeCalculator); ok {
		fee, _ := calc.CalculateFee(gateway.FeeInput{Amount: 50000, Currency: "IRR"})
		if fee != nil {
			fmt.Printf("✓ کارمزد: %d\n", fee.Fee)
		}
	}

	if lister, ok := gw.(gateway.TransactionLister); ok {
		_, _ = lister.ListTransactions(gateway.ListTransactionsInput{TerminalID: "t1"})
		fmt.Println("✓ لیست تراکنش‌ها")
	}

	if reverser, ok := gw.(gateway.Reverser); ok {
		_ = reverser.Reverse(gateway.ReverseInput{Authority: "x"})
		fmt.Println("✓ برگشت تراکنش")
	}

	if uv, ok := gw.(gateway.UnverifiedLister); ok {
		_, _ = uv.ListUnverified()
		fmt.Println("✓ پرداخت‌های تایید نشده")
	}
}
