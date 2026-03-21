package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type InterestAccrualModel struct {
	ID            string         `db:"id"`
	WalletID      sql.NullString `db:"wallet_id"` // XOR with GoalID
	GoalID        sql.NullString `db:"goal_id"`   // XOR with WalletID
	AccrualDate   time.Time      `db:"accrual_date"`
	BalanceUsed   pgtype.Numeric `db:"balance_used"`
	CurrencyCode  string         `db:"currency_code"`
	AnnualRate    float64        `db:"annual_rate"`
	DailyRate     float64        `db:"daily_rate"`
	AccruedAmount pgtype.Numeric `db:"accrued_amount"`
	IsCapitalised bool           `db:"is_capitalised"`
	CapitalisedAt sql.NullTime   `db:"capitalised_at"`
	JournalID     sql.NullString `db:"journal_id"`
	CreatedAt     time.Time      `db:"created_at"`
}

func (m *InterestAccrualModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.WalletID,
		&m.GoalID,
		&m.AccrualDate,
		&m.BalanceUsed,
		&m.CurrencyCode,
		&m.AnnualRate,
		&m.DailyRate,
		&m.AccruedAmount,
		&m.IsCapitalised,
		&m.CapitalisedAt,
		&m.JournalID,
		&m.CreatedAt,
	}
}
