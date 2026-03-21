package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type ScreeningRecordModel struct {
	ID               string         `db:"id"`
	CustomerID       string         `db:"customer_id"`
	ScreeningType    string         `db:"screening_type"`
	Provider         sql.NullString `db:"provider"`
	Result           string         `db:"result"` // compliance.screen_result enum
	MatchedName      sql.NullString `db:"matched_name"`
	MatchedList      sql.NullString `db:"matched_list"`
	MatchScore       pgtype.Numeric `db:"match_score"` // NUMERIC(5,2), nullable
	ReviewedBy       sql.NullString `db:"reviewed_by"` // uuid → auth.users
	ReviewedAt       sql.NullTime   `db:"reviewed_at"`
	ReviewNotes      sql.NullString `db:"review_notes"`
	ProviderResponse []byte         `db:"provider_response"` // JSONB
	ProviderRef      sql.NullString `db:"provider_ref"`
	ScreenedAt       time.Time      `db:"screened_at"`
	CreatedAt        time.Time      `db:"created_at"`
}
