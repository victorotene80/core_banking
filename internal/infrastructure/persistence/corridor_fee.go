package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxCorridorFeeRepository struct{ pool *pgxpool.Pool }

func NewPgxCorridorFeeRepository(pool *pgxpool.Pool) *PgxCorridorFeeRepository {
	return &PgxCorridorFeeRepository{pool: pool}
}

// Compile-time assertion: PgxCorridorFeeRepository must satisfy the interface.
var _ repository.CorridorFeeRepository = (*PgxCorridorFeeRepository)(nil)

// corridorFeeCols lists every column in the exact order the Scan call below
// reads them. Keep in sync with models.CorridorFeeRuleModel field order.
const corridorFeeCols = `
    id, source_currency, dest_currency,
    flat_fee_minor, percentage_rate, min_fee_minor, max_fee_minor,
    spread_rate, fee_income_gl, spread_income_gl,
    effective_from, effective_to, created_at, updated_at`

func corridorFeeRuleFromModel(m *models.CorridorFeeRuleModel) (*entities.CorridorFeeRule, error) {
	percentageRate, err := PgNumericToFloat64(m.PercentageRate)
	if err != nil {
		return nil, fmt.Errorf("corridor_fee_rule %s percentage_rate: %w", m.ID, err)
	}

	spreadRate, err := PgNumericToFloat64(m.SpreadRate)
	if err != nil {
		return nil, fmt.Errorf("corridor_fee_rule %s spread_rate: %w", m.ID, err)
	}

	var maxFeeMinor *int64
	if m.MaxFeeMinor.Valid {
		v := m.MaxFeeMinor.Int64
		maxFeeMinor = &v
	}

	var effectiveTo *time.Time
	if m.EffectiveTo.Valid {
		t := m.EffectiveTo.Time
		effectiveTo = &t
	}

	return entities.NewCorridorFeeRule(
		m.ID,
		vo.CurrencyCode(m.SourceCurrency),
		vo.CurrencyCode(m.DestCurrency),
		m.FlatFeeMinor,
		percentageRate,
		m.MinFeeMinor,
		maxFeeMinor,
		spreadRate,
		vo.GLCode(m.FeeIncomeGL),
		vo.GLCode(m.SpreadIncomeGL),
		m.EffectiveFrom,
		effectiveTo,
	), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Repository methods
// ─────────────────────────────────────────────────────────────────────────────

// GetActive returns the corridor fee rule in effect for the given currency pair
// at the given point in time.
//
// Returns (nil, nil) when no rule is configured — wrapped as repository.ErrNoCorridorFeeRule
// so callers can check with errors.Is without importing pgx.
//
// The uq_corridor_fee_active and uq_corridor_fee_start_date DB constraints
// (migration 005) prevent multiple active rules, but ORDER BY + LIMIT 1
// is kept as a safety net.
func (r *PgxCorridorFeeRepository) GetActive(
	ctx context.Context,
	sourceCurrency, destCurrency vo.CurrencyCode,
	asOf time.Time,
) (*entities.CorridorFeeRule, error) {
	q := ChooseQuerier(ctx, r.pool)

	var m models.CorridorFeeRuleModel
	err := q.QueryRow(ctx,
		`SELECT `+corridorFeeCols+`
         FROM treasury.corridor_fee_rules
         WHERE source_currency = $1
           AND dest_currency   = $2
           AND effective_from <= $3::date
           AND (effective_to IS NULL OR effective_to >= $3::date)
         ORDER BY effective_from DESC
         LIMIT 1`,
		string(sourceCurrency),
		string(destCurrency),
		asOf,
	).Scan(
		&m.ID,
		&m.SourceCurrency,
		&m.DestCurrency,
		&m.FlatFeeMinor,
		&m.PercentageRate,
		&m.MinFeeMinor,
		&m.MaxFeeMinor,
		&m.SpreadRate,
		&m.FeeIncomeGL,
		&m.SpreadIncomeGL,
		&m.EffectiveFrom,
		&m.EffectiveTo,
		&m.CreatedAt,
		&m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// No rule configured — not a DB error. Caller decides whether to
			// reject the transfer or proceed with zero fees.
			return nil, infrastructure.ErrNoCorridorFeeRule
		}
		return nil, fmt.Errorf("corridor_fee GetActive %s→%s: %w",
			sourceCurrency, destCurrency, err)
	}

	return corridorFeeRuleFromModel(&m)
}
