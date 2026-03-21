package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type PaymentOrderModel struct {
	ID                  string         `db:"id"`
	PaymentRef          string         `db:"payment_ref"`
	Direction           string         `db:"direction"`        // payments.direction enum
	ChannelID           string         `db:"channel_id"`       // uuid → payments.channels
	Status              string         `db:"status"`           // payments.pay_status enum
	DebitWalletID       sql.NullString `db:"debit_wallet_id"`  // uuid, nullable
	CreditWalletID      sql.NullString `db:"credit_wallet_id"` // uuid, nullable
	CustomerID          sql.NullString `db:"customer_id"`      // uuid, nullable
	BeneficiaryName     sql.NullString `db:"beneficiary_name"`
	BeneficiaryAccount  sql.NullString `db:"beneficiary_account"`
	BeneficiaryBankCode sql.NullString `db:"beneficiary_bank_code"`
	BeneficiaryBankName sql.NullString `db:"beneficiary_bank_name"`
	CurrencyCode        string         `db:"currency_code"`
	Amount              pgtype.Numeric `db:"amount"`
	FeeAmount           pgtype.Numeric `db:"fee_amount"`
	VATAmount           pgtype.Numeric `db:"vat_amount"`
	TotalDebitAmount    pgtype.Numeric `db:"total_debit_amount"`
	IsCrossCurrency     bool           `db:"is_cross_currency"`
	CreditCurrency      sql.NullString `db:"credit_currency"` // CHAR(3), nullable
	FXRate              pgtype.Numeric `db:"fx_rate"`         // nullable
	CreditAmount        pgtype.Numeric `db:"credit_amount"`   // nullable
	Narration           sql.NullString `db:"narration"`
	InitiatedBy         sql.NullString `db:"initiated_by"` // uuid → auth.users, nullable
	Channel             sql.NullString `db:"channel"`
	ProviderRef         sql.NullString `db:"provider_ref"`
	ExternalRef         sql.NullString `db:"external_ref"`
	SubmittedAt         sql.NullTime   `db:"submitted_at"`
	CompletedAt         sql.NullTime   `db:"completed_at"`
	FailedAt            sql.NullTime   `db:"failed_at"`
	FailureReason       sql.NullString `db:"failure_reason"`
	RetryCount          int16          `db:"retry_count"`
	JournalID           sql.NullString `db:"journal_id"` // uuid → ledger.journals, nullable
	ValueDate           time.Time      `db:"value_date"` // DATE, never null
	PINVerifiedAt       sql.NullTime   `db:"pin_verified_at"`
	CreatedAt           time.Time      `db:"created_at"`
	UpdatedAt           time.Time      `db:"updated_at"`
}
