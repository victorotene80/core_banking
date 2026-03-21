package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type SettlementAccountModel struct {
	ID              string         `db:"id"`
	ProviderID      string         `db:"provider_id"`
	AccountNumber   string         `db:"account_number"`
	AccountName     string         `db:"account_name"`
	CurrencyCode    string         `db:"currency_code"`
	ProviderBalance pgtype.Numeric `db:"provider_balance"`
	BalanceAsOf     sql.NullTime   `db:"balance_as_of"`
	ShadowBalance   pgtype.Numeric `db:"shadow_balance"`
	// Discrepancy is GENERATED ALWAYS AS (provider_balance - shadow_balance) STORED.
	// We scan it for read, never write it.
	Discrepancy pgtype.Numeric `db:"discrepancy"`
	GLAccountID sql.NullString `db:"gl_account_id"` // uuid → ledger.gl_accounts
	IsActive    bool           `db:"is_active"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
}
