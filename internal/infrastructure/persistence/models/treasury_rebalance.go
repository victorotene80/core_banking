package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type TreasuryRebalanceModel struct {
	ID           string `db:"id"`
	RebalanceRef string `db:"rebalance_ref"`
	CorridorID   string `db:"corridor_id"`
	// CorridorSnapshot is stored as JSONB so the rebalance record is self-contained
	// even if the corridor configuration changes later.
	CorridorSnapshot  []byte         `db:"corridor_snapshot"` // JSONB → aggregates.CorridorSnapshot
	Status            string         `db:"status"`            // treasury.rebalance_status enum
	IsAdminOverride   bool           `db:"is_admin_override"`
	Notes             sql.NullString `db:"notes"`
	SourceAmountMinor int64          `db:"source_amount_minor"`
	SourceCurrency    string         `db:"source_currency"` // CHAR(3)
	DestAmountMinor   int64          `db:"dest_amount_minor"`
	DestCurrency      string         `db:"dest_currency"`     // CHAR(3)
	AppliedFXRate     pgtype.Numeric `db:"applied_fx_rate"`   // nullable — set at execution
	SourceJournalID   sql.NullString `db:"source_journal_id"` // uuid → ledger.journals
	DestJournalID     sql.NullString `db:"dest_journal_id"`   // uuid → ledger.journals
	TriggeredBy       string         `db:"triggered_by"`      // "system" or user UUID
	ApprovedBy        sql.NullString `db:"approved_by"`       // uuid → auth.users
	ApprovedAt        sql.NullTime   `db:"approved_at"`
	ExecutedBy        sql.NullString `db:"executed_by"` // uuid → auth.users
	ExecutedAt        sql.NullTime   `db:"executed_at"`
	ProviderRef       sql.NullString `db:"provider_ref"`
	FailureReason     sql.NullString `db:"failure_reason"`
	CreatedAt         time.Time      `db:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at"`
}
