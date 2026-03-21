package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type SARModel struct {
	ID                  string         `db:"id"`
	SARRef              string         `db:"sar_ref"`
	CustomerID          string         `db:"customer_id"`
	PrimaryAlertID      sql.NullString `db:"primary_alert_id"` // uuid → compliance.aml_alerts
	ActivityDescription string         `db:"activity_description"`
	ActivityStartDate   time.Time      `db:"activity_start_date"` // DATE
	ActivityEndDate     sql.NullTime   `db:"activity_end_date"`   // DATE, nullable
	TotalAmount         pgtype.Numeric `db:"total_amount"`        // nullable
	CurrencyCode        sql.NullString `db:"currency_code"`       // CHAR(3), nullable
	PreparedBy          string         `db:"prepared_by"`         // uuid → auth.users
	ApprovedBy          sql.NullString `db:"approved_by"`         // uuid → auth.users
	SubmittedTo         sql.NullString `db:"submitted_to"`
	SubmissionRef       sql.NullString `db:"submission_ref"`
	SubmittedAt         sql.NullTime   `db:"submitted_at"`
	Status              string         `db:"status"` // varchar(30): draft/submitted/closed
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
}
