package models

import (
	"database/sql"
	"time"
)

type PaymentStatusHistoryModel struct {
	ID               string         `db:"id"`
	PaymentID        string         `db:"payment_id"`
	OldStatus        sql.NullString `db:"old_status"` // payments.pay_status enum, nullable on first event
	NewStatus        string         `db:"new_status"` // payments.pay_status enum
	Reason           sql.NullString `db:"reason"`
	ProviderResponse []byte         `db:"provider_response"`
	ChangedBy        sql.NullString `db:"changed_by"` // uuid → auth.users, nullable
	CreatedAt        time.Time      `db:"created_at"`
}
