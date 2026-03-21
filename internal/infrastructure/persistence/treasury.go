package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxTreasuryCorridorRepository struct{ pool *pgxpool.Pool }

func NewPgxTreasuryCorridorRepository(pool *pgxpool.Pool) *PgxTreasuryCorridorRepository {
	return &PgxTreasuryCorridorRepository{pool: pool}
}

const corridorScanCols = `
    id, provider_id, provider_code, source_currency, dest_currency,
    source_suspense_gl, dest_suspense_gl, dest_settlement_gl,
    rebalance_threshold_minor, auto_rebalance_enabled,
    accumulated_source_minor, accumulated_dest_minor,
    last_rebalanced_at, created_at, updated_at`


// corridorFromModel converts a TreasuryCorridorModel into a TreasuryCorridor
// entity using ReconstituteTreasuryCorridor so that all DB-stored state —
// including accumulated counters and lastRebalancedAt — is preserved exactly.
func corridorFromModel(m *models.TreasuryCorridorModel) *entities.TreasuryCorridor {
	var lastRebalancedAt *time.Time
	if m.LastRebalancedAt.Valid {
		t := m.LastRebalancedAt.Time
		lastRebalancedAt = &t
	}

	return entities.ReconstituteTreasuryCorridor(
		m.ID, m.ProviderID, m.ProviderCode,
		vo.CurrencyCode(m.SourceCurrency), vo.CurrencyCode(m.DestCurrency),
		vo.GLCode(m.SourceSuspenseGL), vo.GLCode(m.DestSuspenseGL), vo.GLCode(m.DestSettlementGL),
		m.RebalanceThresholdMinor, m.AutoRebalanceEnabled,
		m.AccumulatedSourceMinor, m.AccumulatedDestMinor,
		lastRebalancedAt,
	)
}

func (r *PgxTreasuryCorridorRepository) GetByID(
	ctx context.Context, id string,
) (*entities.TreasuryCorridor, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.TreasuryCorridorModel
	err := q.QueryRow(ctx,
		`SELECT `+corridorScanCols+` FROM treasury.corridors WHERE id = $1`, id,
	).Scan(
		&m.ID, &m.ProviderID, &m.ProviderCode, &m.SourceCurrency, &m.DestCurrency,
		&m.SourceSuspenseGL, &m.DestSuspenseGL, &m.DestSettlementGL,
		&m.RebalanceThresholdMinor, &m.AutoRebalanceEnabled,
		&m.AccumulatedSourceMinor, &m.AccumulatedDestMinor,
		&m.LastRebalancedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("corridor GetByID %s: %w", id, err)
	}
	return corridorFromModel(&m), nil
}

func (r *PgxTreasuryCorridorRepository) GetActive(
	ctx context.Context, providerID string,
	source, dest vo.CurrencyCode,
) (*entities.TreasuryCorridor, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.TreasuryCorridorModel
	err := q.QueryRow(ctx,
		`SELECT `+corridorScanCols+`
         FROM treasury.corridors
         WHERE provider_id = $1 AND source_currency = $2 AND dest_currency = $3`,
		providerID, string(source), string(dest),
	).Scan(
		&m.ID, &m.ProviderID, &m.ProviderCode, &m.SourceCurrency, &m.DestCurrency,
		&m.SourceSuspenseGL, &m.DestSuspenseGL, &m.DestSettlementGL,
		&m.RebalanceThresholdMinor, &m.AutoRebalanceEnabled,
		&m.AccumulatedSourceMinor, &m.AccumulatedDestMinor,
		&m.LastRebalancedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("corridor GetActive %s/%s→%s: %w", providerID, source, dest, err)
	}
	return corridorFromModel(&m), nil
}

func (r *PgxTreasuryCorridorRepository) FindThresholdBreached(
	ctx context.Context,
) ([]*entities.TreasuryCorridor, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		`SELECT `+corridorScanCols+`
         FROM treasury.corridors
         WHERE accumulated_dest_minor >= rebalance_threshold_minor
         ORDER BY accumulated_dest_minor DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("corridor FindThresholdBreached: %w", err)
	}
	defer rows.Close()

	var result []*entities.TreasuryCorridor
	for rows.Next() {
		var m models.TreasuryCorridorModel
		if err := rows.Scan(
			&m.ID, &m.ProviderID, &m.ProviderCode, &m.SourceCurrency, &m.DestCurrency,
			&m.SourceSuspenseGL, &m.DestSuspenseGL, &m.DestSettlementGL,
			&m.RebalanceThresholdMinor, &m.AutoRebalanceEnabled,
			&m.AccumulatedSourceMinor, &m.AccumulatedDestMinor,
			&m.LastRebalancedAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("corridor FindThresholdBreached scan: %w", err)
		}
		result = append(result, corridorFromModel(&m))
	}
	return result, rows.Err()
}

func (r *PgxTreasuryCorridorRepository) Save(
	ctx context.Context, c *entities.TreasuryCorridor,
) error {
	q := ChooseQuerier(ctx, r.pool)
	_, err := q.Exec(ctx, `
        INSERT INTO treasury.corridors (
            id, provider_id, provider_code, source_currency, dest_currency,
            source_suspense_gl, dest_suspense_gl, dest_settlement_gl,
            rebalance_threshold_minor, auto_rebalance_enabled,
            accumulated_source_minor, accumulated_dest_minor,
            last_rebalanced_at, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            rebalance_threshold_minor = EXCLUDED.rebalance_threshold_minor,
            auto_rebalance_enabled    = EXCLUDED.auto_rebalance_enabled,
            accumulated_source_minor  = EXCLUDED.accumulated_source_minor,
            accumulated_dest_minor    = EXCLUDED.accumulated_dest_minor,
            last_rebalanced_at        = EXCLUDED.last_rebalanced_at,
            updated_at                = NOW()`,
		c.ID(), c.ProviderID(), c.ProviderCode(),
		string(c.SourceCurrency()), string(c.DestCurrency()),
		string(c.SourceSuspenseGL()), string(c.DestSuspenseGL()), string(c.DestSettlementGL()),
		c.RebalanceThresholdMinor(), c.AutoRebalanceEnabled(),
		c.AccumulatedSourceMinor(), c.AccumulatedDestMinor(),
		c.LastRebalancedAt(),
	)
	if err != nil {
		return fmt.Errorf("corridor Save %s: %w", c.ID(), err)
	}
	return nil
}

func (r *PgxTreasuryCorridorRepository) GetByIDForUpdate(
	ctx context.Context, id string,
) (*entities.TreasuryCorridor, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.TreasuryCorridorModel
	if err := q.QueryRow(ctx,
		`SELECT `+corridorScanCols+
			` FROM treasury.corridors WHERE id = $1 FOR UPDATE`,
		id,
	).Scan(
		&m.ID, &m.ProviderID, &m.ProviderCode, &m.SourceCurrency, &m.DestCurrency,
		&m.SourceSuspenseGL, &m.DestSuspenseGL, &m.DestSettlementGL,
		&m.RebalanceThresholdMinor, &m.AutoRebalanceEnabled,
		&m.AccumulatedSourceMinor, &m.AccumulatedDestMinor,
		&m.LastRebalancedAt, &m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("corridor GetByIDForUpdate %s: %w", id, err)
	}
	return corridorFromModel(&m), nil
}
