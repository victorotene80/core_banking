package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type InterestAccrual struct {
	id            string
	walletID      *string // XOR with goalID
	goalID        *string
	accrualDate   time.Time
	balanceUsed   vo.Money
	annualRate    float64
	dailyRate     float64
	accruedAmount vo.Money
	isCapitalised bool
	capitalisedAt *time.Time
	journalID     *string
	createdAt     time.Time
}

func NewWalletInterestAccrual(
	id, walletID string,
	date time.Time,
	balance vo.Money,
	annualRate, dailyRate float64,
	accrued vo.Money,
) *InterestAccrual {
	return &InterestAccrual{
		id: id, walletID: &walletID,
		accrualDate: date, balanceUsed: balance,
		annualRate: annualRate, dailyRate: dailyRate,
		accruedAmount: accrued, createdAt: time.Now().UTC(),
	}
}

func NewGoalInterestAccrual(
	id, goalID string,
	date time.Time,
	balance vo.Money,
	annualRate, dailyRate float64,
	accrued vo.Money,
) *InterestAccrual {
	return &InterestAccrual{
		id: id, goalID: &goalID,
		accrualDate: date, balanceUsed: balance,
		annualRate: annualRate, dailyRate: dailyRate,
		accruedAmount: accrued, createdAt: time.Now().UTC(),
	}
}

func (a *InterestAccrual) ID() string              { return a.id }
func (a *InterestAccrual) WalletID() *string       { return a.walletID }
func (a *InterestAccrual) GoalID() *string         { return a.goalID }
func (a *InterestAccrual) AccrualDate() time.Time  { return a.accrualDate }
func (a *InterestAccrual) AccruedAmount() vo.Money { return a.accruedAmount }
func (a *InterestAccrual) IsCapitalised() bool     { return a.isCapitalised }
func (a *InterestAccrual) JournalID() *string      { return a.journalID }

func (a *InterestAccrual) Capitalise(journalID string) {
	now := time.Now().UTC()
	a.isCapitalised = true
	a.capitalisedAt = &now
	a.journalID = &journalID
}
