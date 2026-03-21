package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxFeeRuleRepository struct{ pool *pgxpool.Pool }

func NewPgxFeeRuleRepository(pool *pgxpool.Pool) *PgxFeeRuleRepository {
	return &PgxFeeRuleRepository{pool: pool}
}

// Compile-time assertion: PgxFeeRuleRepository must satisfy the interface.
var _ repository.FeeRuleRepository = (*PgxFeeRuleRepository)(nil)

// feeRuleCols and selectFeeRule cover config.fee_rules only.
// For treasury.corridor_fee_rules see pgx_corridor_fee_repository.go.
const feeRuleCols = `
    id, code, name, applies_to, currency_code,
    is_percentage, flat_amount, percentage_rate,
    minimum_fee, maximum_fee, apply_vat, waive_below,
    income_gl_code, effective_from, effective_to,
    is_active, created_at, updated_at`

const selectFeeRule = `SELECT ` + feeRuleCols + ` FROM config.fee_rules`

func scanFeeRuleModel(row interface{ Scan(...any) error }) (*models.FeeRuleModel, error) {
	var m models.FeeRuleModel
	err := row.Scan(
		&m.ID, &m.Code, &m.Name, &m.AppliesTo, &m.CurrencyCode,
		&m.IsPercentage, &m.FlatAmount, &m.PercentageRate,
		&m.MinimumFee, &m.MaximumFee, &m.ApplyVAT, &m.WaiveBelow,
		&m.IncomeGLCode, &m.EffectiveFrom, &m.EffectiveTo,
		&m.IsActive, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func feeRuleFromModel(m *models.FeeRuleModel) (*entities.FeeRule, error) {
	currency := vo.CurrencyCode(m.CurrencyCode)

	minimumFee, err := PgNumericToMoney(m.MinimumFee, currency)
	if err != nil {
		return nil, fmt.Errorf("fee_rule %s minimum_fee: %w", m.ID, err)
	}
	flatAmount, err := PgNullableNumericToMoney(m.FlatAmount, currency)
	if err != nil {
		return nil, fmt.Errorf("fee_rule %s flat_amount: %w", m.ID, err)
	}
	maximumFee, err := PgNullableNumericToMoney(m.MaximumFee, currency)
	if err != nil {
		return nil, fmt.Errorf("fee_rule %s maximum_fee: %w", m.ID, err)
	}
	waiveBelow, err := PgNullableNumericToMoney(m.WaiveBelow, currency)
	if err != nil {
		return nil, fmt.Errorf("fee_rule %s waive_below: %w", m.ID, err)
	}
	percentageRate, err := PgNumericToFloat64(m.PercentageRate)
	if err != nil {
		return nil, fmt.Errorf("fee_rule %s percentage_rate: %w", m.ID, err)
	}

	var incomeGLCode *vo.GLCode
	if m.IncomeGLCode.Valid {
		gl := vo.GLCode(m.IncomeGLCode.String)
		incomeGLCode = &gl
	}

	var effectiveTo *time.Time
	if m.EffectiveTo.Valid {
		t := m.EffectiveTo.Time
		effectiveTo = &t
	}

	return entities.NewFeeRule(
		m.ID, m.Code, m.Name,
		enums.EntryKind(m.AppliesTo),
		currency,
		m.IsPercentage,
		flatAmount,
		percentageRate,
		minimumFee,
		maximumFee,
		m.ApplyVAT,
		waiveBelow,
		incomeGLCode,
		m.EffectiveFrom,
		effectiveTo,
		m.IsActive,
	), nil
}

// GetActiveForEntryKind returns the active domestic fee rule for the given
// entry kind and currency.
//
// Returns (nil, nil) when no rule exists — the caller should treat this as
// "no fee charged". Never surfaces pgx.ErrNoRows to the caller.
func (r *PgxFeeRuleRepository) GetActiveForEntryKind(
	ctx context.Context,
	entryKind string,
	currency vo.CurrencyCode,
) (*entities.FeeRule, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanFeeRuleModel(q.QueryRow(ctx,
		selectFeeRule+`
        WHERE applies_to    = $1
          AND currency_code = $2
          AND is_active     = TRUE
          AND effective_from <= CURRENT_DATE
          AND (effective_to IS NULL OR effective_to >= CURRENT_DATE)
        ORDER BY effective_from DESC
        LIMIT 1`,
		entryKind, string(currency),
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // no fee configured — not an error
		}
		return nil, fmt.Errorf("fee_rule GetActiveForEntryKind %s/%s: %w",
			entryKind, currency, err)
	}
	return feeRuleFromModel(m)
}

// GetByCode loads a fee rule by its unique code.
// Returns a wrapped pgx.ErrNoRows if no rule with that code exists.
func (r *PgxFeeRuleRepository) GetByCode(
	ctx context.Context,
	code string,
) (*entities.FeeRule, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanFeeRuleModel(q.QueryRow(ctx,
		selectFeeRule+` WHERE code = $1`, code,
	))
	if err != nil {
		return nil, fmt.Errorf("fee_rule GetByCode %s: %w", code, err)
	}
	return feeRuleFromModel(m)
}
