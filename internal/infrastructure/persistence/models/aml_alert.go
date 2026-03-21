package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type AMLAlertModel struct {
	ID              string         `db:"id"`
	AlertRef        string         `db:"alert_ref"`
	CustomerID      string         `db:"customer_id"`
	WalletID        sql.NullString `db:"wallet_id"`     // uuid, nullable
	WalletTxnID     sql.NullString `db:"wallet_txn_id"` // uuid, nullable
	RuleTriggered   string         `db:"rule_triggered"`
	Description     string         `db:"description"`
	RiskScore       pgtype.Numeric `db:"risk_score"`  // NUMERIC(5,2), nullable
	Status          string         `db:"status"`      // compliance.alert_status enum
	AssignedTo      sql.NullString `db:"assigned_to"` // uuid → auth.users
	AssignedAt      sql.NullTime   `db:"assigned_at"`
	ResolvedAt      sql.NullTime   `db:"resolved_at"`
	ResolvedBy      sql.NullString `db:"resolved_by"` // uuid → auth.users
	ResolutionNotes sql.NullString `db:"resolution_notes"`
	SARID           sql.NullString `db:"sar_id"`   // uuid → compliance.suspicious_activity_reports
	Metadata        []byte         `db:"metadata"` // JSONB — unmarshal at call site
	CreatedAt       time.Time      `db:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at"`
}
