package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type SettlementAccount struct {
	id              string
	providerID      string
	accountNumber   string
	accountName     string
	currency        vo.CurrencyCode
	providerBalance vo.Money // as reported by the partner
	balanceAsOf     *time.Time
	shadowBalance   vo.Money // sum of all wallet ledger balances
	glAccountID     *vo.GLCode
	isActive        bool
	createdAt       time.Time
	updatedAt       time.Time
}

func NewSettlementAccount(
	id, providerID, accountNumber, accountName string,
	currency vo.CurrencyCode,
	glAccountID *vo.GLCode,
) *SettlementAccount {
	now := time.Now().UTC()
	return &SettlementAccount{
		id: id, providerID: providerID,
		accountNumber: accountNumber, accountName: accountName,
		currency:        currency,
		providerBalance: vo.ZeroMoney(currency),
		shadowBalance:   vo.ZeroMoney(currency),
		glAccountID:     glAccountID,
		isActive:        true, createdAt: now, updatedAt: now,
	}
}

func (s *SettlementAccount) ID() string            { return s.id }
func (s *SettlementAccount) ProviderID() string    { return s.providerID }
func (s *SettlementAccount) AccountNumber() string { return s.accountNumber }
func (s *SettlementAccount) AccountName() string   { return s.accountName }
func (s *SettlementAccount) GLAccountID() string {
	if s.glAccountID == nil {
		return ""
	}
	return string(*s.glAccountID)
}
func (s *SettlementAccount) Currency() vo.CurrencyCode { return s.currency }
func (s *SettlementAccount) ProviderBalance() vo.Money { return s.providerBalance }
func (s *SettlementAccount) ShadowBalance() vo.Money   { return s.shadowBalance }
func (s *SettlementAccount) IsActive() bool            { return s.isActive }

// Discrepancy returns the absolute difference between provider and shadow balance.
func (s *SettlementAccount) Discrepancy() vo.Money {
	diff := s.providerBalance.MinorUnits() - s.shadowBalance.MinorUnits()
	if diff < 0 {
		diff = -diff
	}
	m, _ := vo.NewMoneyFromMinor(diff, s.currency)
	return m
}

func (s *SettlementAccount) UpdateProviderBalance(bal vo.Money) {
	now := time.Now().UTC()
	s.providerBalance = bal
	s.balanceAsOf = &now
	s.updatedAt = now
}

func (s *SettlementAccount) UpdateShadowBalance(bal vo.Money) {
	s.shadowBalance = bal
	s.updatedAt = time.Now().UTC()
}
