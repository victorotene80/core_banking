package valueobjects

import (
	"strings"
	"unicode"

	"github.com/victorotene80/core_banking/internal/domain"
)

type CurrencyCode string

const (
	NGN CurrencyCode = "NGN"
	USD CurrencyCode = "USD"
	GBP CurrencyCode = "GBP"
	EUR CurrencyCode = "EUR"
	GHS CurrencyCode = "GHS"
)

func NewCurrencyCode(s string) (CurrencyCode, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 3 {
		return "", domain.ErrInvalidCurrency
	}

	for _, r := range s {
		if !unicode.IsLetter(r) {
			return "", domain.ErrInvalidCurrency
		}
	}

	return CurrencyCode(s), nil
}

func (c CurrencyCode) String() string {
	return string(c)
}