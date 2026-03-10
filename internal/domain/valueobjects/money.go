package valueobjects

import (
	"fmt"

	"github.com/victorotene80/core_banking/internal/domain"
)

type Money struct {
	minorUnits int64
	currency   CurrencyCode
}

func NewMoney(major float64, currency CurrencyCode) (Money, error) {
	if major < 0 {
		return Money{}, domain.ErrNegativeMoney
	}
	return Money{minorUnits: int64(major * 100), currency: currency}, nil
}

func NewMoneyFromMinor(minor int64, currency CurrencyCode) (Money, error) {
	if minor < 0 {
		return Money{}, domain.ErrNegativeMoney
	}
	return Money{minorUnits: minor, currency: currency}, nil
}

func ZeroMoney(currency CurrencyCode) Money {
	return Money{minorUnits: 0, currency: currency}
}

func (m Money) MinorUnits() int64      { return m.minorUnits }
func (m Money) MajorUnits() float64    { return float64(m.minorUnits) / 100 }
func (m Money) Currency() CurrencyCode { return m.currency }
func (m Money) IsZero() bool           { return m.minorUnits == 0 }

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, fmt.Errorf("%w: %s vs %s", domain.ErrCurrencyMismatch, m.currency, o.currency)
	}
	return Money{minorUnits: m.minorUnits + o.minorUnits, currency: m.currency}, nil
}

func (m Money) Subtract(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, fmt.Errorf("%w: %s vs %s", domain.ErrCurrencyMismatch, m.currency, o.currency)
	}
	if m.minorUnits < o.minorUnits {
		return Money{}, fmt.Errorf("%w: have %s, need %s", domain.ErrInsufficientFunds, m, o)
	}
	return Money{minorUnits: m.minorUnits - o.minorUnits, currency: m.currency}, nil
}

func (m Money) Equals(o Money) bool { return m.minorUnits == o.minorUnits && m.currency == o.currency }
func (m Money) GreaterThan(o Money) bool {
	return m.currency == o.currency && m.minorUnits > o.minorUnits
}
func (m Money) LessThan(o Money) bool { return m.currency == o.currency && m.minorUnits < o.minorUnits }
func (m Money) String() string        { return fmt.Sprintf("%s %.2f", m.currency, m.MajorUnits()) }
