package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	types "github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxPaymentRepository struct{ pool *pgxpool.Pool }

func NewPgxPaymentRepository(pool *pgxpool.Pool) *PgxPaymentRepository {
	return &PgxPaymentRepository{pool: pool}
}

const paymentCols = `
    id, payment_ref, direction, channel_id, status,
    debit_wallet_id, credit_wallet_id, customer_id,
    beneficiary_name, beneficiary_account, beneficiary_bank_code, beneficiary_bank_name,
    currency_code, amount, fee_amount, vat_amount, total_debit_amount,
    is_cross_currency, credit_currency, fx_rate, credit_amount,
    narration, initiated_by, channel, provider_ref, external_ref,
    submitted_at, completed_at, failed_at, failure_reason,
    retry_count, journal_id, value_date, pin_verified_at,
    created_at, updated_at`

const selectPayment = `SELECT ` + paymentCols + ` FROM payments.orders`

func scanPaymentModel(row pgx.Row) (*models.PaymentOrderModel, error) {
	var m models.PaymentOrderModel
	err := row.Scan(
		&m.ID, &m.PaymentRef, &m.Direction, &m.ChannelID, &m.Status,
		&m.DebitWalletID, &m.CreditWalletID, &m.CustomerID,
		&m.BeneficiaryName, &m.BeneficiaryAccount, &m.BeneficiaryBankCode, &m.BeneficiaryBankName,
		&m.CurrencyCode, &m.Amount, &m.FeeAmount, &m.VATAmount, &m.TotalDebitAmount,
		&m.IsCrossCurrency, &m.CreditCurrency, &m.FXRate, &m.CreditAmount,
		&m.Narration, &m.InitiatedBy, &m.Channel, &m.ProviderRef, &m.ExternalRef,
		&m.SubmittedAt, &m.CompletedAt, &m.FailedAt, &m.FailureReason,
		&m.RetryCount, &m.JournalID, &m.ValueDate, &m.PINVerifiedAt,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func paymentFromModel(
	m *models.PaymentOrderModel,
	history []types.PaymentStatusEvent,
) (*aggregates.Payment, error) {
	currency := vo.CurrencyCode(m.CurrencyCode)

	amount, err := PgNumericToMoney(m.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf("payment %s amount: %w", m.ID, err)
	}
	fee, err := PgNumericToMoney(m.FeeAmount, currency)
	if err != nil {
		return nil, fmt.Errorf("payment %s fee_amount: %w", m.ID, err)
	}
	vat, err := PgNumericToMoney(m.VATAmount, currency)
	if err != nil {
		return nil, fmt.Errorf("payment %s vat_amount: %w", m.ID, err)
	}
	total, err := PgNumericToMoney(m.TotalDebitAmount, currency)
	if err != nil {
		return nil, fmt.Errorf("payment %s total_debit_amount: %w", m.ID, err)
	}

	var pinAt *time.Time
	if m.PINVerifiedAt.Valid {
		t := m.PINVerifiedAt.Time
		pinAt = &t
	}

	p := aggregates.ReconstitutePaymentAggregate(
		m.ID, 0,
		vo.PaymentRef(m.PaymentRef),
		enums.PaymentDirection(m.Direction),
		m.ChannelID,
		vo.PaymentStatus(m.Status),
		currency,
		amount, fee, vat, total,
		pinAt,
		m.CreatedAt, m.UpdatedAt,
	)

	if m.DebitWalletID.Valid || m.CreditWalletID.Valid {
		var dw, cw *string
		if m.DebitWalletID.Valid {
			s := m.DebitWalletID.String
			dw = &s
		}
		if m.CreditWalletID.Valid {
			s := m.CreditWalletID.String
			cw = &s
		}
		p.SetWallets(dw, cw)
	}
	if m.CustomerID.Valid {
		p.SetCustomer(m.CustomerID.String)
	}
	if m.BeneficiaryAccount.Valid {
		p.SetBeneficiary(
			m.BeneficiaryName.String,
			m.BeneficiaryAccount.String,
			m.BeneficiaryBankCode.String,
			m.BeneficiaryBankName.String,
		)
	}
	if m.Narration.Valid {
		p.SetNarration(m.Narration.String)
	}
	if m.ProviderRef.Valid {
		p.SetProviderRef(m.ProviderRef.String)
	}
	if m.ExternalRef.Valid {
		p.SetExternalRef(m.ExternalRef.String)
	}
	if m.JournalID.Valid {
		p.LinkJournal(m.JournalID.String)
	}

	if m.IsCrossCurrency && m.CreditCurrency.Valid {
		creditCurrency := vo.CurrencyCode(m.CreditCurrency.String)
		creditAmount, err := PgNullableNumericToMoney(m.CreditAmount, creditCurrency)
		if err != nil {
			return nil, fmt.Errorf("payment %s credit_amount: %w", m.ID, err)
		}
		rate, err := PgNumericToFloat64(m.FXRate)
		if err != nil {
			return nil, fmt.Errorf("payment %s fx_rate: %w", m.ID, err)
		}
		if creditAmount != nil {
			p.SetCrossCurrency(creditCurrency, rate, *creditAmount)
		}
	}

	p.LoadChildren(history)
	return p, nil
}

func (r *PgxPaymentRepository) GetByID(ctx context.Context, id string) (*aggregates.Payment, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanPaymentModel(q.QueryRow(ctx, selectPayment+` WHERE id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("payment GetByID %s: %w", id, err)
	}
	history, err := r.loadHistory(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return paymentFromModel(m, history)
}

func (r *PgxPaymentRepository) GetByPaymentRef(ctx context.Context, ref vo.PaymentRef) (*aggregates.Payment, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanPaymentModel(q.QueryRow(ctx, selectPayment+` WHERE payment_ref = $1`, string(ref)))
	if err != nil {
		return nil, fmt.Errorf("payment GetByPaymentRef %s: %w", ref, err)
	}
	history, err := r.loadHistory(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return paymentFromModel(m, history)
}

func (r *PgxPaymentRepository) GetByExternalRef(ctx context.Context, externalRef string) (*aggregates.Payment, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanPaymentModel(q.QueryRow(ctx, selectPayment+` WHERE external_ref = $1`, externalRef))
	if err != nil {
		return nil, fmt.Errorf("payment GetByExternalRef %s: %w", externalRef, err)
	}
	history, err := r.loadHistory(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return paymentFromModel(m, history)
}

func (r *PgxPaymentRepository) GetByProviderRef(ctx context.Context, providerRef string) (*aggregates.Payment, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanPaymentModel(q.QueryRow(ctx, selectPayment+` WHERE provider_ref = $1`, providerRef))
	if err != nil {
		return nil, fmt.Errorf("payment GetByProviderRef %s: %w", providerRef, err)
	}
	history, err := r.loadHistory(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return paymentFromModel(m, history)
}

func (r *PgxPaymentRepository) ExistsByExternalRef(ctx context.Context, externalRef string) (bool, error) {
	q := ChooseQuerier(ctx, r.pool)
	var exists bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM payments.orders WHERE external_ref = $1)`, externalRef,
	).Scan(&exists)
	return exists, err
}

func (r *PgxPaymentRepository) FindPendingByWalletID(
	ctx context.Context, walletID string, limit int,
) ([]*aggregates.Payment, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		selectPayment+`
        WHERE debit_wallet_id = $1
          AND status IN ('initiated','pending','processing')
        ORDER BY created_at DESC
        LIMIT $2`,
		walletID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("payment FindPendingByWalletID: %w", err)
	}
	defer rows.Close()

	var result []*aggregates.Payment
	for rows.Next() {
		m, err := scanPaymentModel(rows)
		if err != nil {
			return nil, fmt.Errorf("payment FindPendingByWalletID scan: %w", err)
		}
		p, err := paymentFromModel(m, nil)
		if err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *PgxPaymentRepository) Save(ctx context.Context, p *aggregates.Payment) error {
	q := ChooseQuerier(ctx, r.pool)

	_, err := q.Exec(ctx, `
        INSERT INTO payments.orders (
            id, payment_ref, direction, channel_id, status,
            debit_wallet_id, credit_wallet_id, customer_id,
            currency_code, amount, fee_amount, vat_amount, total_debit_amount,
            is_cross_currency,
            narration, provider_ref, external_ref,
            failure_reason, retry_count, journal_id, value_date,
            created_at, updated_at
        ) VALUES (
            $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,NOW(),NOW()
        )
        ON CONFLICT (id) DO UPDATE SET
            status             = EXCLUDED.status,
            provider_ref       = EXCLUDED.provider_ref,
            external_ref       = EXCLUDED.external_ref,
            failure_reason     = EXCLUDED.failure_reason,
            retry_count        = EXCLUDED.retry_count,
            journal_id         = EXCLUDED.journal_id,
            fee_amount         = EXCLUDED.fee_amount,
            vat_amount         = EXCLUDED.vat_amount,
            total_debit_amount = EXCLUDED.total_debit_amount,
            completed_at = CASE
                WHEN EXCLUDED.status = 'completed' THEN NOW()
                ELSE payments.orders.completed_at
            END,
            failed_at = CASE
                WHEN EXCLUDED.status = 'failed' THEN NOW()
                ELSE payments.orders.failed_at
            END,
            submitted_at = CASE
                WHEN EXCLUDED.status = 'pending' THEN NOW()
                ELSE payments.orders.submitted_at
            END,
            updated_at = NOW()`,
		p.ID(), string(p.PaymentRef()), string(p.Direction()), p.ChannelID(),
		string(p.Status()),
		p.DebitWalletID(), p.CreditWalletID(), p.CustomerID(),
		string(p.Currency()),
		MoneyToPgNumeric(p.Amount()),
		MoneyToPgNumeric(p.FeeAmount()),
		MoneyToPgNumeric(p.VATAmount()),
		MoneyToPgNumeric(p.TotalDebitAmount()),
		p.IsCrossCurrency(),
		p.Narration(), p.ProviderRef(), p.ExternalRef(),
		p.FailureReason(), p.RetryCount(), p.JournalID(),
		p.ValueDate(),
	)
	if err != nil {
		return fmt.Errorf("payment Save %s: %w", p.ID(), err)
	}

	for _, ev := range p.StatusHistory() {
		var oldStatus *string
		if ev.OldStatus != nil {
			s := string(*ev.OldStatus)
			oldStatus = &s
		}
		_, err := q.Exec(ctx, `
            INSERT INTO payments.status_history
                (id, payment_id, old_status, new_status, reason, changed_by, created_at)
            VALUES ($1,$2,$3,$4,$5,$6,$7)
            ON CONFLICT (id) DO NOTHING`,
			ev.ID, ev.PaymentID,
			oldStatus, string(ev.NewStatus),
			ev.Reason, ev.ChangedBy, ev.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("payment Save status_history %s: %w", ev.ID, err)
		}
	}
	return nil
}

func (r *PgxPaymentRepository) loadHistory(
	ctx context.Context, paymentID string,
) ([]types.PaymentStatusEvent, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, payment_id, old_status, new_status, reason, changed_by, created_at
        FROM payments.status_history
        WHERE payment_id = $1
        ORDER BY created_at`,
		paymentID,
	)
	if err != nil {
		return nil, fmt.Errorf("payment loadHistory %s: %w", paymentID, err)
	}
	defer rows.Close()

	var result []types.PaymentStatusEvent
	for rows.Next() {
		var m models.PaymentStatusHistoryModel
		if err := rows.Scan(
			&m.ID, &m.PaymentID, &m.OldStatus, &m.NewStatus,
			&m.Reason, &m.ChangedBy, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("payment loadHistory scan: %w", err)
		}
		ev := types.PaymentStatusEvent{
			ID:        m.ID,
			PaymentID: m.PaymentID,
			NewStatus: vo.PaymentStatus(m.NewStatus),
			CreatedAt: m.CreatedAt,
		}
		if m.OldStatus.Valid {
			s := vo.PaymentStatus(m.OldStatus.String)
			ev.OldStatus = &s
		}
		if m.Reason.Valid {
			ev.Reason = m.Reason.String
		}
		if m.ChangedBy.Valid {
			s := m.ChangedBy.String
			ev.ChangedBy = &s
		}
		result = append(result, ev)
	}
	return result, rows.Err()
}
