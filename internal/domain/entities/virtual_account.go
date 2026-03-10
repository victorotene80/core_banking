package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type VirtualAccount struct {
	id                 string
	walletID           string
	customerID         string
	accountNumber      vo.NUBAN
	accountName        string
	bankName           string
	bankCode           vo.BankCode
	sortCode           string
	providerID         *string 
	providerRef        string
	isActive           bool
	isPrimary          bool
	deactivatedAt      *time.Time
	deactivationReason string
	createdAt          time.Time
	updatedAt          time.Time
}

func NewVirtualAccount(
	id, walletID, customerID string,
	nuban vo.NUBAN,
	accountName, bankName string,
	bankCode vo.BankCode,
	isPrimary bool,
) *VirtualAccount {
	now := time.Now().UTC()
	return &VirtualAccount{
		id: id, walletID: walletID, customerID: customerID,
		accountNumber: nuban, accountName: accountName,
		bankName: bankName, bankCode: bankCode,
		isPrimary: isPrimary, isActive: true,
		createdAt: now, updatedAt: now,
	}
}

func (v *VirtualAccount) ID() string              { return v.id }
func (v *VirtualAccount) WalletID() string        { return v.walletID }
func (v *VirtualAccount) CustomerID() string      { return v.customerID }
func (v *VirtualAccount) AccountNumber() vo.NUBAN { return v.accountNumber }
func (v *VirtualAccount) AccountName() string     { return v.accountName }
func (v *VirtualAccount) BankName() string        { return v.bankName }
func (v *VirtualAccount) BankCode() vo.BankCode   { return v.bankCode }
func (v *VirtualAccount) ProviderID() *string     { return v.providerID }
func (v *VirtualAccount) ProviderRef() string     { return v.providerRef }
func (v *VirtualAccount) IsActive() bool          { return v.isActive }
func (v *VirtualAccount) IsPrimary() bool         { return v.isPrimary }

func (v *VirtualAccount) AssignProvider(providerID, ref string) {
	v.providerID = &providerID
	v.providerRef = ref
	v.updatedAt = time.Now().UTC()
}

func (v *VirtualAccount) Deactivate(reason string) {
	now := time.Now().UTC()
	v.isActive = false
	v.deactivatedAt = &now
	v.deactivationReason = reason
	v.updatedAt = now
}
