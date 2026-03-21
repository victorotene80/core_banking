package persistence

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxInternationalTransferRepository struct{ pool *pgxpool.Pool }

func NewPgxInternationalTransferRepository(pool *pgxpool.Pool) *PgxInternationalTransferRepository {
	return &PgxInternationalTransferRepository{pool: pool}
}

const intlTransferCols = `
    id, payment_id, corridor_id,
    source_journal_id, source_currency,
    gross_debit_minor, fee_minor, spread_minor, net_source_minor,
    dest_journal_id, dest_currency, credit_minor,
    fx_rate, disbursement_provider, provider_ref,
    status, rebalance_id,
    disbursed_at, failed_at, failure_reason,
    created_at, updated_at`

func (r *PgxInternationalTransferRepository) Save(
	ctx context.Context, t *entities.InternationalTransfer,
) error {
	q := ChooseQuerier(ctx, r.pool)
	_, err := q.Exec(ctx, `
        INSERT INTO treasury.international_transfers (
            id, payment_id, corridor_id,
            source_journal_id, source_currency,
            gross_debit_minor, fee_minor, spread_minor, net_source_minor,
            dest_journal_id, dest_currency, credit_minor,
            fx_rate, status, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,NOW(),NOW())
        ON CONFLICT (id) DO NOTHING`,
		t.ID(), t.PaymentID(), t.CorridorID(),
		t.SourceJournalID(), string(t.SourceCurrency()),
		t.GrossDebitMinor(), t.FeeMinor(), t.SpreadMinor(), t.NetSourceMinor(),
		t.DestJournalID(), string(t.DestCurrency()), t.CreditMinor(),
		t.FXRate(), string(t.Status()),
	)
	if err != nil {
		return fmt.Errorf("intlTransfer Save %s: %w", t.ID(), err)
	}
	return nil
}

func (r *PgxInternationalTransferRepository) Update(
	ctx context.Context, t *entities.InternationalTransfer,
) error {
	q := ChooseQuerier(ctx, r.pool)
	_, err := q.Exec(ctx, `
        UPDATE treasury.international_transfers
        SET status                 = $1,
            disbursement_provider  = $2,
            provider_ref           = $3,
            rebalance_id           = $4,
            disbursed_at           = CASE WHEN $1 = 'disbursed' THEN NOW() ELSE disbursed_at END,
            failed_at              = CASE WHEN $1 = 'failed'    THEN NOW() ELSE failed_at    END,
            failure_reason         = $5,
            updated_at             = NOW()
        WHERE id = $6`,
		string(t.Status()),
		nullableString(t.DisbursementProvider()),
		nullableString(t.ProviderRef()),
		t.RebalanceID(),
		nullableString(t.FailureReason()),
		t.ID(),
	)
	if err != nil {
		return fmt.Errorf("intlTransfer Update %s: %w", t.ID(), err)
	}
	return nil
}

func (r *PgxInternationalTransferRepository) GetByPaymentID(
	ctx context.Context, paymentID string,
) (*entities.InternationalTransfer, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.InternationalTransferModel
	err := q.QueryRow(ctx,
		`SELECT `+intlTransferCols+` FROM treasury.international_transfers WHERE payment_id = $1`,
		paymentID,
	).Scan(
		&m.ID, &m.PaymentID, &m.CorridorID,
		&m.SourceJournalID, &m.SourceCurrency,
		&m.GrossDebitMinor, &m.FeeMinor, &m.SpreadMinor, &m.NetSourceMinor,
		&m.DestJournalID, &m.DestCurrency, &m.CreditMinor,
		&m.FXRate, &m.DisbursementProvider, &m.ProviderRef,
		&m.Status, &m.RebalanceID,
		&m.DisbursedAt, &m.FailedAt, &m.FailureReason,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("intlTransfer GetByPaymentID %s: %w", paymentID, err)
	}
	return intlTransferFromModel(&m)
}

func (r *PgxInternationalTransferRepository) FindUnlinkedByCorridorID(
	ctx context.Context, corridorID string,
) ([]*entities.InternationalTransfer, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		`SELECT `+intlTransferCols+`
         FROM treasury.international_transfers
         WHERE corridor_id = $1 AND rebalance_id IS NULL
           AND status IN ('source_journaled','disbursement_queued','disbursed')
         ORDER BY created_at`,
		corridorID,
	)
	if err != nil {
		return nil, fmt.Errorf("intlTransfer FindUnlinkedByCorridorID %s: %w", corridorID, err)
	}
	defer rows.Close()

	var result []*entities.InternationalTransfer
	for rows.Next() {
		var m models.InternationalTransferModel
		if err := rows.Scan(
			&m.ID, &m.PaymentID, &m.CorridorID,
			&m.SourceJournalID, &m.SourceCurrency,
			&m.GrossDebitMinor, &m.FeeMinor, &m.SpreadMinor, &m.NetSourceMinor,
			&m.DestJournalID, &m.DestCurrency, &m.CreditMinor,
			&m.FXRate, &m.DisbursementProvider, &m.ProviderRef,
			&m.Status, &m.RebalanceID,
			&m.DisbursedAt, &m.FailedAt, &m.FailureReason,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("intlTransfer scan: %w", err)
		}
		t, err := intlTransferFromModel(&m)
		if err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func intlTransferFromModel(m *models.InternationalTransferModel) (*entities.InternationalTransfer, error) {
	rate, err := PgNumericToFloat64(m.FXRate)
	if err != nil {
		return nil, fmt.Errorf("intlTransfer %s fx_rate: %w", m.ID, err)
	}

	t := entities.NewInternationalTransfer(
		m.ID, m.PaymentID, m.CorridorID,
		m.SourceJournalID, vo.CurrencyCode(m.SourceCurrency),
		m.GrossDebitMinor, m.FeeMinor, m.SpreadMinor, m.NetSourceMinor,
		m.DestJournalID, vo.CurrencyCode(m.DestCurrency),
		m.CreditMinor, rate,
	)

	// Restore mutable state after initial construction.
	switch enums.IntlTransferStatus(m.Status) {
	case enums.IntlTransferDisbursementQueued:
		_ = t.MarkQueued(m.DisbursementProvider.String)
	case enums.IntlTransferDisbursed:
		_ = t.MarkQueued(m.DisbursementProvider.String)
		_ = t.MarkDisbursed(m.ProviderRef.String)
	case enums.IntlTransferFailed:
		_ = t.MarkFailed(m.FailureReason.String)
	case enums.IntlTransferReversed:
		_ = t.MarkFailed(m.FailureReason.String)
		_ = t.MarkReversed()
	}

	if m.RebalanceID.Valid {
		t.LinkRebalance(m.RebalanceID.String)
	}
	return t, nil
}

type PgxTreasuryRebalanceRepository struct{ pool *pgxpool.Pool }

func NewPgxTreasuryRebalanceRepository(pool *pgxpool.Pool) *PgxTreasuryRebalanceRepository {
	return &PgxTreasuryRebalanceRepository{pool: pool}
}

const rebalanceCols = `
    id, rebalance_ref, corridor_id, corridor_snapshot,
    status, is_admin_override, notes,
    source_amount_minor, source_currency, dest_amount_minor, dest_currency,
    applied_fx_rate, source_journal_id, dest_journal_id,
    triggered_by, approved_by, approved_at,
    executed_by, executed_at,
    provider_ref, failure_reason,
    created_at, updated_at`

func (r *PgxTreasuryRebalanceRepository) GetByID(
	ctx context.Context, id string,
) (*aggregates.TreasuryRebalance, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.TreasuryRebalanceModel
	err := q.QueryRow(ctx,
		`SELECT `+rebalanceCols+` FROM treasury.rebalances WHERE id = $1`, id,
	).Scan(
		&m.ID, &m.RebalanceRef, &m.CorridorID, &m.CorridorSnapshot,
		&m.Status, &m.IsAdminOverride, &m.Notes,
		&m.SourceAmountMinor, &m.SourceCurrency, &m.DestAmountMinor, &m.DestCurrency,
		&m.AppliedFXRate, &m.SourceJournalID, &m.DestJournalID,
		&m.TriggeredBy, &m.ApprovedBy, &m.ApprovedAt,
		&m.ExecutedBy, &m.ExecutedAt,
		&m.ProviderRef, &m.FailureReason,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("rebalance GetByID %s: %w", id, err)
	}
	return rebalanceFromModel(&m)
}

func (r *PgxTreasuryRebalanceRepository) Save(
	ctx context.Context, rb *aggregates.TreasuryRebalance,
) error {
	q := ChooseQuerier(ctx, r.pool)

	snapshotJSON, err := json.Marshal(rb.Corridor())
	if err != nil {
		return fmt.Errorf("rebalance Save marshal snapshot: %w", err)
	}

	_, err = q.Exec(ctx, `
        INSERT INTO treasury.rebalances (
            id, rebalance_ref, corridor_id, corridor_snapshot,
            status, is_admin_override, notes,
            source_amount_minor, source_currency, dest_amount_minor, dest_currency,
            triggered_by, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            status            = EXCLUDED.status,
            notes             = EXCLUDED.notes,
            applied_fx_rate   = EXCLUDED.applied_fx_rate,
            source_journal_id = EXCLUDED.source_journal_id,
            dest_journal_id   = EXCLUDED.dest_journal_id,
            approved_by       = EXCLUDED.approved_by,
            approved_at       = EXCLUDED.approved_at,
            executed_by       = EXCLUDED.executed_by,
            executed_at       = EXCLUDED.executed_at,
            provider_ref      = EXCLUDED.provider_ref,
            failure_reason    = EXCLUDED.failure_reason,
            updated_at        = NOW()`,
		rb.ID(), rb.RebalanceRef(), rb.Corridor().CorridorID, snapshotJSON,
		string(rb.Status()), rb.IsAdminOverride(), nullableString(rb.Notes()),
		rb.SourceAmountMinor(), string(rb.SourceCurrency()),
		rb.DestAmountMinor(), string(rb.DestCurrency()),
		rb.TriggeredBy(),
	)
	if err != nil {
		return fmt.Errorf("rebalance Save %s: %w", rb.ID(), err)
	}

	// If the rebalance has progressed past initial creation, update the mutable
	// columns separately so the INSERT above stays clean.
	if rb.Status() != enums.RebalancePendingApproval && rb.Status() != enums.RebalanceApproved {
		return r.updateMutableFields(ctx, q, rb)
	}
	return nil
}

func (r *PgxTreasuryRebalanceRepository) updateMutableFields(
	ctx context.Context, q Querier, rb *aggregates.TreasuryRebalance,
) error {
	var fxRate interface{}
	if rb.AppliedFXRate() != nil {
		fxRate = *rb.AppliedFXRate()
	}

	_, err := q.Exec(ctx, `
        UPDATE treasury.rebalances
        SET status            = $1,
            applied_fx_rate   = $2,
            source_journal_id = $3,
            dest_journal_id   = $4,
            approved_by       = $5,
            approved_at       = $6,
            executed_by       = $7,
            executed_at       = $8,
            provider_ref      = $9,
            failure_reason    = $10,
            updated_at        = NOW()
        WHERE id = $11`,
		string(rb.Status()), fxRate,
		rb.SourceJournalID(), rb.DestJournalID(),
		rb.ApprovedBy(), rb.ApprovedAt(),
		rb.ExecutedBy(), rb.ExecutedAt(),
		nullableString(rb.ProviderRef()),
		nullableString(rb.FailureReason()),
		rb.ID(),
	)
	return err
}

func rebalanceFromModel(m *models.TreasuryRebalanceModel) (*aggregates.TreasuryRebalance, error) {
	var snapshot aggregates.CorridorSnapshot
	if err := json.Unmarshal(m.CorridorSnapshot, &snapshot); err != nil {
		return nil, fmt.Errorf("rebalance %s corridor_snapshot: %w", m.ID, err)
	}

	rb := aggregates.ReconstituteTreasuryRebalance(
		m.ID, 0,
		m.RebalanceRef, snapshot,
		enums.RebalanceStatus(m.Status),
		m.SourceAmountMinor, vo.CurrencyCode(m.SourceCurrency),
		m.DestAmountMinor, vo.CurrencyCode(m.DestCurrency),
		m.TriggeredBy, m.IsAdminOverride,
		m.CreatedAt, m.UpdatedAt,
	)

	// Restore execution state fields not included in Reconstitute.
	if m.ApprovedBy.Valid {
		notes := ""
		if m.Notes.Valid {
			notes = m.Notes.String
		}
		if m.ApprovedAt.Valid {
			_ = rb.Approve(m.ApprovedBy.String, notes) // idempotent — ignores error if already approved
		}
	}

	if rb.Status() == enums.RebalanceProcessing ||
		rb.Status() == enums.RebalanceCompleted ||
		rb.Status() == enums.RebalanceFailed {

		fxRate := 0.0
		if m.AppliedFXRate.Valid {
			f, _ := m.AppliedFXRate.Float64Value()
			fxRate = f.Float64
		}
		executedBy := ""
		if m.ExecutedBy.Valid {
			executedBy = m.ExecutedBy.String
		}
		_ = rb.BeginExecution(executedBy, fxRate)

		if m.SourceJournalID.Valid && m.DestJournalID.Valid {
			_ = rb.RecordJournals(m.SourceJournalID.String, m.DestJournalID.String)
		}
	}

	switch enums.RebalanceStatus(m.Status) {
	case enums.RebalanceCompleted:
		_ = rb.Complete(m.ProviderRef.String)
	case enums.RebalanceFailed:
		_ = rb.Fail(m.FailureReason.String)
	case enums.RebalanceCancelled:
		_ = rb.Cancel(m.FailureReason.String)
	}

	return rb, nil
}
