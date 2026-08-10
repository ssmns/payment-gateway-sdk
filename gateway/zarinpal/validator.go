package zarinpal

import (
	"fmt"
	"regexp"

	"github.com/ssmns/payment-gateway-sdk/gateway"
)

var (
	authorityRe   = regexp.MustCompile(`^[AS][0-9a-zA-Z]{35}$`)
	callbackURLRe = regexp.MustCompile(`^https?://.*$`)
	mobileRe      = regexp.MustCompile(`^09[0-9]{9}$`)
	emailRe       = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	ibanRe        = regexp.MustCompile(`^[A-Z]{2}[0-9]{2}[0-9A-Z]{1,30}$`)
)

func requireField(name, value string) error {
	if value == "" {
		return fmt.Errorf("%w: %s", gateway.ErrMissingField, name)
	}
	return nil
}

func validateAuthority(v string) error {
	if !authorityRe.MatchString(v) {
		return fmt.Errorf("%w: invalid authority", gateway.ErrInvalidField)
	}
	return nil
}

func validateAmount(v int64) error {
	if v < 1000 {
		return fmt.Errorf("%w: amount must be >= 1000", gateway.ErrInvalidField)
	}
	return nil
}

func validateCallbackURL(v string) error {
	if !callbackURLRe.MatchString(v) {
		return fmt.Errorf("%w: invalid callback URL", gateway.ErrInvalidField)
	}
	return nil
}

func validateMobile(v string) error {
	if v != "" && !mobileRe.MatchString(v) {
		return fmt.Errorf("%w: invalid mobile", gateway.ErrInvalidField)
	}
	return nil
}

func validateEmail(v string) error {
	if v != "" && !emailRe.MatchString(v) {
		return fmt.Errorf("%w: invalid email", gateway.ErrInvalidField)
	}
	return nil
}

func validateCurrency(v string) error {
	if v != "" && v != "IRR" && v != "IRT" {
		return fmt.Errorf("%w: currency must be IRR or IRT", gateway.ErrInvalidField)
	}
	return nil
}

func validateMethod(v string) error {
	if v != "" && v != "PAYA" && v != "CARD" {
		return fmt.Errorf("%w: method must be PAYA or CARD", gateway.ErrInvalidField)
	}
	return nil
}

func validateReason(v string) error {
	valid := map[string]bool{
		"CUSTOMER_REQUEST": true, "DUPLICATE_TRANSACTION": true,
		"SUSPICIOUS_TRANSACTION": true, "OTHER": true,
	}
	if v != "" && !valid[v] {
		return fmt.Errorf("%w: invalid refund reason", gateway.ErrInvalidField)
	}
	return nil
}

func validateIBAN(v string) error {
	if !ibanRe.MatchString(v) {
		return fmt.Errorf("%w: invalid IBAN", gateway.ErrInvalidField)
	}
	return nil
}
