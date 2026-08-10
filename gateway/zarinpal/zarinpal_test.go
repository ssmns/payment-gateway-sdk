package zarinpal_test

import (
	"errors"
	"testing"

	"github.com/ssmns/payment-gateway-sdk/gateway"
	"github.com/ssmns/payment-gateway-sdk/gateway/zarinpal"
)

func newGW() *zarinpal.Gateway {
	return zarinpal.New(zarinpal.Config{Sandbox: true, MerchantID: "test"})
}

// --- compile-time checks ---

func TestImplementsAll(t *testing.T) {
	var _ gateway.Gateway = newGW()
	var _ gateway.Refunder = newGW()
	var _ gateway.TransactionLister = newGW()
	var _ gateway.FeeCalculator = newGW()
	var _ gateway.Reverser = newGW()
	var _ gateway.UnverifiedLister = newGW()
}

func TestName(t *testing.T) {
	if newGW().Name() != "zarinpal" {
		t.Fail()
	}
}

// --- Create validation ---

func TestCreate_MissingFields(t *testing.T) {
	_, err := newGW().Create(gateway.CreateInput{})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}

func TestCreate_LowAmount(t *testing.T) {
	_, err := newGW().Create(gateway.CreateInput{Amount: 100, CallbackURL: "https://x.com"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

func TestCreate_BadURL(t *testing.T) {
	_, err := newGW().Create(gateway.CreateInput{Amount: 10000, CallbackURL: "nope"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

func TestCreate_BadMobile(t *testing.T) {
	_, err := newGW().Create(gateway.CreateInput{Amount: 10000, CallbackURL: "https://x.com", Mobile: "123"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

func TestCreate_BadEmail(t *testing.T) {
	_, err := newGW().Create(gateway.CreateInput{Amount: 10000, CallbackURL: "https://x.com", Email: "bad"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Verify validation ---

func TestVerify_BadAuthority(t *testing.T) {
	_, err := newGW().Verify(gateway.VerifyInput{Amount: 10000, Authority: "x"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

func TestVerify_LowAmount(t *testing.T) {
	_, err := newGW().Verify(gateway.VerifyInput{Amount: 100, Authority: "A0000000000000000000000000006qpmlj8d"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Inquire validation ---

func TestInquire_MissingAuthority(t *testing.T) {
	_, err := newGW().Inquire(gateway.InquireInput{})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}

func TestInquire_BadAuthority(t *testing.T) {
	_, err := newGW().Inquire(gateway.InquireInput{Authority: "x"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Refund validation ---

func TestRefund_MissingSessionID(t *testing.T) {
	_, err := newGW().Refund(gateway.RefundInput{Amount: 10000})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}

func TestRefund_BadMethod(t *testing.T) {
	_, err := newGW().Refund(gateway.RefundInput{SessionID: "s", Amount: 10000, Method: "X"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

func TestRefund_BadReason(t *testing.T) {
	_, err := newGW().Refund(gateway.RefundInput{SessionID: "s", Amount: 10000, Reason: "X"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Reverse validation ---

func TestReverse_MissingAuthority(t *testing.T) {
	err := newGW().Reverse(gateway.ReverseInput{})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}

func TestReverse_BadAuthority(t *testing.T) {
	err := newGW().Reverse(gateway.ReverseInput{Authority: "x"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Fee validation ---

func TestFee_MissingAmount(t *testing.T) {
	_, err := newGW().CalculateFee(gateway.FeeInput{})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}

func TestFee_BadCurrency(t *testing.T) {
	_, err := newGW().CalculateFee(gateway.FeeInput{Amount: 10000, Currency: "USD"})
	if !errors.Is(err, gateway.ErrInvalidField) {
		t.Errorf("got %v", err)
	}
}

// --- Transactions validation ---

func TestListTransactions_MissingTerminalID(t *testing.T) {
	_, err := newGW().ListTransactions(gateway.ListTransactionsInput{})
	if !errors.Is(err, gateway.ErrMissingField) {
		t.Errorf("got %v", err)
	}
}
