package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type FeeRuleModel struct {
	ID             string         `db:"id"`
	Code           string         `db:"code"`
	Name           string         `db:"name"`
	AppliesTo      string         `db:"applies_to"`    // ledger.entry_kind enum
	CurrencyCode   string         `db:"currency_code"` // CHAR(3)
	IsPercentage   bool           `db:"is_percentage"`
	FlatAmount     pgtype.Numeric `db:"flat_amount"`     // NUMERIC(20,4), nullable
	PercentageRate pgtype.Numeric `db:"percentage_rate"` // NUMERIC(10,6), nullable
	MinimumFee     pgtype.Numeric `db:"minimum_fee"`     // NOT NULL, default 0
	MaximumFee     pgtype.Numeric `db:"maximum_fee"`     // NUMERIC(20,4), nullable
	ApplyVAT       bool           `db:"apply_vat"`
	WaiveBelow     pgtype.Numeric `db:"waive_below"`    // NUMERIC(20,4), nullable
	IncomeGLCode   sql.NullString `db:"income_gl_code"` // varchar(20), nullable
	EffectiveFrom  time.Time      `db:"effective_from"` // DATE, NOT NULL
	EffectiveTo    sql.NullTime   `db:"effective_to"`   // DATE, nullable
	IsActive       bool           `db:"is_active"`
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}
