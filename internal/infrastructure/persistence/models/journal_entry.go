package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type JournalEntryModel struct {
	ID         string `db:"id"`
	JournalID  string `db:"journal_id"`
	LineNumber int16  `db:"line_number"`
	DC         string `db:"dc"` // public.dc_t enum
	// Exactly one of these is non-null (enforced by chk_entry_xor).
	GLAccountID   sql.NullString `db:"gl_account_id"` // uuid → ledger.gl_accounts
	WalletID      sql.NullString `db:"wallet_id"`     // uuid → wallet.wallets
	CurrencyCode  string         `db:"currency_code"`
	Amount        pgtype.Numeric `db:"amount"`
	BaseAmount    pgtype.Numeric `db:"base_amount"`    // nullable — cross-currency base
	FXRate        pgtype.Numeric `db:"fx_rate"`        // nullable
	BalanceBefore pgtype.Numeric `db:"balance_before"` // nullable
	BalanceAfter  pgtype.Numeric `db:"balance_after"`  // nullable
	Narration     sql.NullString `db:"narration"`
	CreatedAt     time.Time      `db:"created_at"`
}
