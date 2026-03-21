package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type WalletTransactionModel struct {
	ID                  string         `db:"id"`
	TxnRef              string         `db:"txn_ref"`
	WalletID            string         `db:"wallet_id"`
	JournalEntryID      sql.NullString `db:"journal_entry_id"`
	EntryKind           string         `db:"entry_kind"`
	DC                  string         `db:"dc"`
	Amount              pgtype.Numeric `db:"amount"`
	FeeAmount           pgtype.Numeric `db:"fee_amount"`
	BalanceBefore       pgtype.Numeric `db:"balance_before"`
	BalanceAfter        pgtype.Numeric `db:"balance_after"`
	CurrencyCode        string         `db:"currency_code"`
	Status              string         `db:"status"`
	Narration           string         `db:"narration"`
	CounterpartyName    string         `db:"counterparty_name"`
	CounterpartyAccount string         `db:"counterparty_account"`
	CounterpartyBank    string         `db:"counterparty_bank"`
	Channel             string         `db:"channel"`
	InitiatedAt         time.Time      `db:"initiated_at"`
	PostedAt            sql.NullTime   `db:"posted_at"`
	FailedAt            sql.NullTime   `db:"failed_at"`
	FailureReason       sql.NullString `db:"failure_reason"`
	IsReversal          bool           `db:"is_reversal"`
	ReversedTxnID       sql.NullString `db:"reversed_txn_id"`
	Metadata            []byte         `db:"metadata"` // JSONB → unmarshal to map[string]any after scan
	CreatedAt           time.Time      `db:"created_at"`
}

func (m *WalletTransactionModel) ScanFields() []any {
	return []any{
		&m.ID,
		&m.TxnRef,
		&m.WalletID,
		&m.JournalEntryID,
		&m.EntryKind,
		&m.DC,
		&m.Amount,
		&m.FeeAmount,
		&m.BalanceBefore,
		&m.BalanceAfter,
		&m.CurrencyCode,
		&m.Status,
		&m.Narration,
		&m.CounterpartyName,
		&m.CounterpartyAccount,
		&m.CounterpartyBank,
		&m.Channel,
		&m.InitiatedAt,
		&m.PostedAt,
		&m.FailedAt,
		&m.FailureReason,
		&m.IsReversal,
		&m.ReversedTxnID,
		&m.Metadata,
		&m.CreatedAt,
	}
}
