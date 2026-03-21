package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type SavingsGoalModel struct {
	ID                string         `db:"id"`
	WalletID          string         `db:"wallet_id"`
	CustomerID        string         `db:"customer_id"`
	Name              string         `db:"name"`
	Emoji             sql.NullString `db:"emoji"`
	TargetAmount      pgtype.Numeric `db:"target_amount"`
	BalanceAmount     pgtype.Numeric `db:"balance_amount"`
	CurrencyCode      string         `db:"currency_code"`
	Status            string         `db:"status"`
	GLAccountID       string         `db:"gl_account_id"`
	AutoSaveEnabled   bool           `db:"auto_save_enabled"`
	AutoSaveAmount    pgtype.Numeric `db:"auto_save_amount"` // NULL when disabled
	AutoSaveFreq      sql.NullString `db:"auto_save_freq"`
	NextAutoSaveAt    sql.NullTime   `db:"next_auto_save_at"`
	IsLocked          bool           `db:"is_locked"`
	LockUntil         sql.NullTime   `db:"lock_until"`
	AllowEarlyBreak   bool           `db:"allow_early_break"`
	EarlyBreakPenalty pgtype.Numeric `db:"early_break_penalty"` // stored as basis points or decimal
	InterestRate      pgtype.Numeric `db:"interest_rate"`
	InterestEarned    pgtype.Numeric `db:"interest_earned"`
	StartDate         time.Time      `db:"start_date"`
	TargetDate        sql.NullTime   `db:"target_date"`
	CompletedAt       sql.NullTime   `db:"completed_at"`
	BrokenAt          sql.NullTime   `db:"broken_at"`
	CancelledAt       sql.NullTime   `db:"cancelled_at"`
	CreatedAt         time.Time      `db:"created_at"`
	UpdatedAt         time.Time      `db:"updated_at"`
}

func (m *SavingsGoalModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.WalletID,
		&m.CustomerID,
		&m.Name,
		&m.Emoji,
		&m.TargetAmount,
		&m.BalanceAmount,
		&m.CurrencyCode,
		&m.Status,
		&m.GLAccountID,
		&m.AutoSaveEnabled,
		&m.AutoSaveAmount,
		&m.AutoSaveFreq,
		&m.NextAutoSaveAt,
		&m.IsLocked,
		&m.LockUntil,
		&m.AllowEarlyBreak,
		&m.EarlyBreakPenalty,
		&m.InterestRate,
		&m.InterestEarned,
		&m.StartDate,
		&m.TargetDate,
		&m.CompletedAt,
		&m.BrokenAt,
		&m.CancelledAt,
		&m.CreatedAt,
		&m.UpdatedAt,
	}
}
