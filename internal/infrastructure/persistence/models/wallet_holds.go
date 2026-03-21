package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type WalletHoldModel struct {
	ID             string         `db:"id"`
	WalletID       string         `db:"wallet_id"`
	Amount         pgtype.Numeric `db:"amount"`
	CurrencyCode   string         `db:"currency_code"`
	HoldType       string         `db:"hold_type"`
	Reference      string         `db:"reference"`
	Reason         string         `db:"reason"`
	PlacedByType   string         `db:"placed_by_type"`
	PlacedByID     string         `db:"placed_by_id"`
	PlacedAt       time.Time      `db:"placed_at"`
	ExpiresAt      sql.NullTime   `db:"expires_at"`
	ReleasedAt     sql.NullTime   `db:"released_at"`
	ReleasedByType sql.NullString `db:"released_by_type"`
	ReleasedByID   sql.NullString `db:"released_by_id"`
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}

func (m *WalletHoldModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.WalletID,
		&m.Amount,
		&m.CurrencyCode,
		&m.HoldType,
		&m.Reference,
		&m.Reason,
		&m.PlacedByType,
		&m.PlacedByID,
		&m.PlacedAt,
		&m.ExpiresAt,
		&m.ReleasedAt,
		&m.ReleasedByType,
		&m.ReleasedByID,
		&m.CreatedAt,
		&m.UpdatedAt,
	}
}
