package models

import (
	"database/sql"
	"time"
)

type VirtualAccountModel struct {
	ID                 string         `db:"id"`
	WalletID           string         `db:"wallet_id"`
	CustomerID         string         `db:"customer_id"`
	AccountNumber      string         `db:"account_number"`
	AccountName        string         `db:"account_name"`
	BankName           string         `db:"bank_name"`
	BankCode           string         `db:"bank_code"`
	SortCode           sql.NullString `db:"sort_code"`
	ProviderID         sql.NullString `db:"provider_id"`
	ProviderRef        string         `db:"provider_ref"`
	IsActive           bool           `db:"is_active"`
	IsPrimary          bool           `db:"is_primary"`
	DeactivatedAt      sql.NullTime   `db:"deactivated_at"`
	DeactivationReason sql.NullString `db:"deactivation_reason"`
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          time.Time      `db:"updated_at"`
}

func (m *VirtualAccountModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.WalletID,
		&m.CustomerID,
		&m.AccountNumber,
		&m.AccountName,
		&m.BankName,
		&m.BankCode,
		&m.SortCode,
		&m.ProviderID,
		&m.ProviderRef,
		&m.IsActive,
		&m.IsPrimary,
		&m.DeactivatedAt,
		&m.DeactivationReason,
		&m.CreatedAt,
		&m.UpdatedAt,
	}
}
