package models

import (
	"database/sql"
	"time"
)

type WebhookModel struct {
	ID            string         `db:"id"`
	ProviderID    string         `db:"provider_id"`
	EventType     string         `db:"event_type"`
	EventID       sql.NullString `db:"event_id"`      // provider idempotency key, nullable
	Payload       []byte         `db:"payload"`       // JSONB
	Headers       []byte         `db:"headers"`       // JSONB, nullable
	Status        string         `db:"status"`        // provider.webhook_status enum
	PaymentID     sql.NullString `db:"payment_id"`    // uuid → payments.orders
	WalletTxnID   sql.NullString `db:"wallet_txn_id"` // uuid → wallet.transactions
	ProcessedAt   sql.NullTime   `db:"processed_at"`
	FailureReason sql.NullString `db:"failure_reason"`
	RetryCount    int16          `db:"retry_count"`
	ReceivedAt    time.Time      `db:"received_at"`
}
