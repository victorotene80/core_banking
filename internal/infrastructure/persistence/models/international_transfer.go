package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type InternationalTransferModel struct {
	ID                   string         `db:"id"`
	PaymentID            string         `db:"payment_id"`
	CorridorID           string         `db:"corridor_id"`
	SourceJournalID      string         `db:"source_journal_id"`
	SourceCurrency       string         `db:"source_currency"` // CHAR(3)
	GrossDebitMinor      int64          `db:"gross_debit_minor"`
	FeeMinor             int64          `db:"fee_minor"`
	SpreadMinor          int64          `db:"spread_minor"`
	NetSourceMinor       int64          `db:"net_source_minor"`
	DestJournalID        string         `db:"dest_journal_id"`
	DestCurrency         string         `db:"dest_currency"` // CHAR(3)
	CreditMinor          int64          `db:"credit_minor"`
	FXRate               pgtype.Numeric `db:"fx_rate"` // NUMERIC(20,8)
	DisbursementProvider sql.NullString `db:"disbursement_provider"`
	ProviderRef          sql.NullString `db:"provider_ref"`
	Status               string         `db:"status"`       // treasury.intl_transfer_status enum
	RebalanceID          sql.NullString `db:"rebalance_id"` // uuid → treasury.rebalances
	DisbursedAt          sql.NullTime   `db:"disbursed_at"`
	FailedAt             sql.NullTime   `db:"failed_at"`
	FailureReason        sql.NullString `db:"failure_reason"`
	CreatedAt            time.Time      `db:"created_at"`
	UpdatedAt            time.Time      `db:"updated_at"`
}
