package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type WalletModel struct {
	ID                string         `db:"id"`
	WalletNumber      string         `db:"wallet_number"`
	CustomerID        string         `db:"customer_id"`
	ProductID         string         `db:"product_id"`
	CurrencyCode      string         `db:"currency_code"`
	LedgerBalance     pgtype.Numeric `db:"ledger_balance"`
	AvailableBalance  pgtype.Numeric `db:"available_balance"`
	BlockedBalance    pgtype.Numeric `db:"blocked_balance"`
	CurrentBalanceCap pgtype.Numeric `db:"current_balance_cap"` // NULL when no KYC cap set
	CurrentDailyCap   pgtype.Numeric `db:"current_daily_cap"`   // NULL when no KYC cap set
	Status            string         `db:"status"`
	FrozenAt          sql.NullTime   `db:"frozen_at"`
	FrozenReason      sql.NullString `db:"frozen_reason"`
	ClosedAt          sql.NullTime   `db:"closed_at"`
	CloseReason       sql.NullString `db:"close_reason"`
	AllowDebit        bool           `db:"allow_debit"`
	AllowCredit       bool           `db:"allow_credit"`
	PushNotifications bool           `db:"push_notifications"`
	GLAccountID       string         `db:"gl_account_id"`
	OpenedAt          time.Time      `db:"opened_at"`
	LastTxnAt         sql.NullTime   `db:"last_txn_at"`
	CreatedAt         time.Time      `db:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at"`
	DeletedAt         sql.NullTime   `db:"deleted_at"`
}

func (m *WalletModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.WalletNumber,
		&m.CustomerID,
		&m.ProductID,
		&m.CurrencyCode,
		&m.LedgerBalance,
		&m.AvailableBalance,
		&m.BlockedBalance,
		&m.CurrentBalanceCap,
		&m.CurrentDailyCap,
		&m.Status,
		&m.FrozenAt,
		&m.FrozenReason,
		&m.ClosedAt,
		&m.CloseReason,
		&m.AllowDebit,
		&m.AllowCredit,
		&m.PushNotifications,
		&m.GLAccountID,
		&m.OpenedAt,
		&m.LastTxnAt,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.DeletedAt,
	}
}