package valueobjects

import (
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain"
)

type FXRate struct {
	base        CurrencyCode
	quote       CurrencyCode
	buyRate     float64
	sellRate    float64
	midRate     float64
	source      string
	effectiveAt time.Time
	expiresAt   *time.Time
}

func NewFXRate(
	base, quote CurrencyCode,
	buy, sell, mid float64,
	source string,
	effectiveAt time.Time,
) (FXRate, error) {
	if base == quote {
		return FXRate{}, domain.ErrFXSameCurrency
	}
	if buy <= 0 || sell <= 0 || mid <= 0 {
		return FXRate{}, domain.ErrFXNonPositiveRate
	}
	return FXRate{base: base, quote: quote,
		buyRate: buy, sellRate: sell, midRate: mid,
		source: source, effectiveAt: effectiveAt}, nil
}

func (f FXRate) Base() CurrencyCode            { return f.base }
func (f FXRate) Quote() CurrencyCode           { return f.quote }
func (f FXRate) BuyRate() float64              { return f.buyRate }
func (f FXRate) SellRate() float64             { return f.sellRate }
func (f FXRate) MidRate() float64              { return f.midRate }
func (f FXRate) Source() string                { return f.source }
func (f FXRate) EffectiveAt() time.Time        { return f.effectiveAt }
func (f FXRate) ExpiresAt() *time.Time         { return f.expiresAt }
func (f FXRate) WithExpiry(t time.Time) FXRate { f.expiresAt = &t; return f }

func (f FXRate) IsExpired() bool {
	return f.expiresAt != nil && time.Now().UTC().After(*f.expiresAt)
}

func (f FXRate) Convert(amount Money) (Money, error) {
	if amount.Currency() != f.base {
		return Money{}, fmt.Errorf("cannot convert %s using %s/%s rate",
			amount.Currency(), f.base, f.quote)
	}
	return NewMoneyFromMinor(int64(float64(amount.MinorUnits())*f.midRate), f.quote)
}
