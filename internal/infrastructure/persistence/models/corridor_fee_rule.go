package models

import (
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type CorridorFeeRuleModel struct {
	ID             string         `db:"id"`
	SourceCurrency string         `db:"source_currency"` // CHAR(3)
	DestCurrency   string         `db:"dest_currency"`   // CHAR(3)
	FlatFeeMinor   int64          `db:"flat_fee_minor"`  // BIGINT
	PercentageRate pgtype.Numeric `db:"percentage_rate"` // NUMERIC(10,6)
	MinFeeMinor    int64          `db:"min_fee_minor"`
	MaxFeeMinor    sql.NullInt64  `db:"max_fee_minor"` // nullable
	SpreadRate     pgtype.Numeric `db:"spread_rate"`   // NUMERIC(10,6)
	FeeIncomeGL    string         `db:"fee_income_gl"` // varchar(20)
	SpreadIncomeGL string         `db:"spread_income_gl"`
	EffectiveFrom  time.Time      `db:"effective_from"` // DATE, NOT NULL
	EffectiveTo    sql.NullTime   `db:"effective_to"`   // DATE, nullable
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}
