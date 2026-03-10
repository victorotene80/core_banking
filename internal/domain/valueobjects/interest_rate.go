package valueobjects

import "github.com/victorotene80/core_banking/internal/domain"

type InterestRate struct {
	annual float64 // e.g. 0.12 = 12% p.a.
}

func NewInterestRate(annual float64) (InterestRate, error) {
	if annual < 0 {
		return InterestRate{}, domain.ErrNegativeRate
	}
	return InterestRate{annual: annual}, nil
}

func (r InterestRate) Annual() float64 { return r.annual }
func (r InterestRate) Daily() float64  { return r.annual / 365 }
func (r InterestRate) IsZero() bool    { return r.annual == 0 }

// DailyAccrual returns the interest earned on a given balance over one day.
func (r InterestRate) DailyAccrual(balance Money) (Money, error) {
	if r.IsZero() {
		return ZeroMoney(balance.Currency()), nil
	}
	minor := int64(float64(balance.MinorUnits()) * r.Daily())
	return NewMoneyFromMinor(minor, balance.Currency())
}
