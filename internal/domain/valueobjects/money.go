package valueobjects

import (
	"fmt"
	"math"

	"github.com/victorotene80/core_banking/internal/domain"
)

type Money struct {
	minorUnits int64
	currency   CurrencyCode
}

var currencyDecimalPlaces = map[CurrencyCode]int{
	NGN: 2, // kobo
	GHS: 2, // pesewa
	USD: 2, // cents
}

func scaleFactor(c CurrencyCode) int64 {
	dp, ok := currencyDecimalPlaces[c]
	if !ok {
		panic(fmt.Sprintf(
			"valueobjects: no decimal-places entry for currency %q — "+
				"add it to currencyDecimalPlaces before use", c,
		))
	}
	s := int64(1)
	for i := 0; i < dp; i++ {
		s *= 10
	}
	return s
}

// NewMoneyFromMinor is the canonical constructor.
//
// Use this everywhere amounts originate as integers:
//   - reading from the database (NUMERIC columns via PgNumericToMoney)
//   - fee computation results
//   - internal transfer amounts
//   - any arithmetic that produces a minor-unit result
func NewMoneyFromMinor(minor int64, currency CurrencyCode) (Money, error) {
	if minor < 0 {
		return Money{}, domain.ErrNegativeMoney
	}
	_ = scaleFactor(currency)
	return Money{minorUnits: minor, currency: currency}, nil
}

// NewMoney converts a major-unit decimal to a Money value by rounding to
// the nearest minor unit.
//
// Use ONLY for:
//   - parsing human-typed API input  (e.g. {"amount": 1500.00})
//   - test fixtures
//   - config/seed data
//
// Never use for arithmetic — floating-point multiplication is not exact.
// 1500.00 * 100 is safe; 0.1 + 0.2 is not. Prefer NewMoneyFromMinor
// for any value that was already computed in minor units.
func NewMoney(major float64, currency CurrencyCode) (Money, error) {
	if major < 0 {
		return Money{}, domain.ErrNegativeMoney
	}
	scale := scaleFactor(currency)
	return Money{
		minorUnits: int64(math.Round(major * float64(scale))),
		currency:   currency,
	}, nil
}

// ZeroMoney returns a Money with zero value for the given currency.
// Use as the starting point for accumulators (e.g. totalFee := ZeroMoney(NGN)).
func ZeroMoney(currency CurrencyCode) Money {
	_ = scaleFactor(currency) // validate currency at construction time
	return Money{minorUnits: 0, currency: currency}
}

func (m Money) MinorUnits() int64      { return m.minorUnits }
func (m Money) Currency() CurrencyCode { return m.currency }
func (m Money) IsZero() bool           { return m.minorUnits == 0 }

// MajorUnits converts minor units to a decimal for display and serialisation.
//
// Do NOT use the result in further arithmetic — convert back to minor units
// with NewMoneyFromMinor if you need to pass the value onward.
func (m Money) MajorUnits() float64 {
	return float64(m.minorUnits) / float64(scaleFactor(m.currency))
}

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, fmt.Errorf("%w: %s vs %s",
			domain.ErrCurrencyMismatch, m.currency, o.currency)
	}
	return Money{minorUnits: m.minorUnits + o.minorUnits, currency: m.currency}, nil
}

func (m Money) Subtract(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, fmt.Errorf("%w: %s vs %s",
			domain.ErrCurrencyMismatch, m.currency, o.currency)
	}
	if m.minorUnits < o.minorUnits {
		return Money{}, fmt.Errorf("%w: have %s, need %s",
			domain.ErrInsufficientFunds, m, o)
	}
	return Money{minorUnits: m.minorUnits - o.minorUnits, currency: m.currency}, nil
}

func (m Money) Equals(o Money) bool {
	return m.minorUnits == o.minorUnits && m.currency == o.currency
}

// GreaterThan returns false (not an error) when currencies differ.
// The caller is responsible for ensuring currencies match before comparing.
// Use this only after a currency check — e.g. inside GuardDebit/GuardCredit.
func (m Money) GreaterThan(o Money) bool {
	return m.currency == o.currency && m.minorUnits > o.minorUnits
}

func (m Money) LessThan(o Money) bool {
	return m.currency == o.currency && m.minorUnits < o.minorUnits
}
// String formats the amount for human display: "NGN 1500.00", "GHS 45.50".
// The number of decimal places matches the currency's ISO 4217 scale.
func (m Money) String() string {
	dp := currencyDecimalPlaces[m.currency] 
	format := fmt.Sprintf("%s %%.%df", m.currency, dp)
	return fmt.Sprintf(format, m.MajorUnits())
}

// ValidateCurrencyRegistry checks that every CurrencyCode constant declared
// in this package has a corresponding entry in currencyDecimalPlaces.
//
// Call this in main() before serving requests, and in TestMain before
// running any test suite that constructs Money values.
//
//	if err := vo.ValidateCurrencyRegistry(); err != nil {
//	    log.Fatalf("currency registry: %v", err)
//	}
func ValidateCurrencyRegistry() error {
	required := []CurrencyCode{NGN, GHS, USD}
	for _, c := range required {
		if _, ok := currencyDecimalPlaces[c]; !ok {
			return fmt.Errorf(
				"currency %s has no decimal-places entry — add it to currencyDecimalPlaces",
				c,
			)
		}
	}
	return nil
}