package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type JournalModel struct {
	ID                  string         `db:"id"`
	JournalRef          string         `db:"journal_ref"`
	Description         string         `db:"description"`
	SourceType          string         `db:"source_type"`
	SourceID            sql.NullString `db:"source_id"` // uuid, nullable
	CurrencyCode        string         `db:"currency_code"`
	TotalDebit          pgtype.Numeric `db:"total_debit"`
	TotalCredit         pgtype.Numeric `db:"total_credit"`
	ValueDate           time.Time      `db:"value_date"` // DATE, never null
	Status              string         `db:"status"`     // ledger.journal_status enum
	PostedAt            sql.NullTime   `db:"posted_at"`
	PostedBy            sql.NullString `db:"posted_by"`              // uuid → auth.users, nullable
	ReversedByJournalID sql.NullString `db:"reversed_by_journal_id"` // uuid → self, nullable
	CreatedBy           sql.NullString `db:"created_by"`             // uuid → auth.users, nullable
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
}
