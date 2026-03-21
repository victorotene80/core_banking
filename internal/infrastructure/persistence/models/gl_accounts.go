package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type GLAccountModel struct {
	ID             string         `db:"id"`
	GLCode         string         `db:"gl_code"`
	Name           string         `db:"name"`
	Description    sql.NullString `db:"description"`
	ParentID       sql.NullString `db:"parent_id"` // uuid → self, nullable
	Level          int16          `db:"level"`
	AccountType    string         `db:"account_type"`  // ledger.gl_account_type enum
	BalanceType    string         `db:"balance_type"`  // public.balance_t enum
	CurrencyCode   sql.NullString `db:"currency_code"` // nullable — some GL accounts are currency-agnostic
	IsLeaf         bool           `db:"is_leaf"`
	IsSystem       bool           `db:"is_system"`
	IsActive       bool           `db:"is_active"`
	CurrentBalance pgtype.Numeric `db:"current_balance"`
	LastPostedAt   sql.NullTime   `db:"last_posted_at"`
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}
