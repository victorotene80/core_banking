package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Beneficiary struct {
	id            string
	customerID    string
	nickname      string
	accountName   string
	accountNumber string
	bankCode      vo.BankCode
	bankName      string
	currency      vo.CurrencyCode
	isOwnAccount  bool
	lastUsedAt    *time.Time
	useCount      int
	createdAt     time.Time
	updatedAt     time.Time
}

func NewBeneficiary(
	id, customerID, accountName, accountNumber string,
	bankCode vo.BankCode,
	bankName string,
	currency vo.CurrencyCode,
) *Beneficiary {
	now := time.Now().UTC()
	return &Beneficiary{
		id: id, customerID: customerID,
		accountName: accountName, accountNumber: accountNumber,
		bankCode: bankCode, bankName: bankName, currency: currency,
		createdAt: now, updatedAt: now,
	}
}

func (b *Beneficiary) ID() string                { return b.id }
func (b *Beneficiary) CustomerID() string        { return b.customerID }
func (b *Beneficiary) AccountName() string       { return b.accountName }
func (b *Beneficiary) AccountNumber() string     { return b.accountNumber }
func (b *Beneficiary) BankCode() vo.BankCode     { return b.bankCode }
func (b *Beneficiary) BankName() string          { return b.bankName }
func (b *Beneficiary) Currency() vo.CurrencyCode { return b.currency }
func (b *Beneficiary) Nickname() string          { return b.nickname }
func (b *Beneficiary) UseCount() int             { return b.useCount }
func (b *Beneficiary) IsOwnAccount() bool        { return b.isOwnAccount }

func (b *Beneficiary) RecordUsage() {
	now := time.Now().UTC()
	b.useCount++
	b.lastUsedAt = &now
	b.updatedAt = now
}

func (b *Beneficiary) SetNickname(n string) {
	b.nickname = n
	b.updatedAt = time.Now().UTC()
}
