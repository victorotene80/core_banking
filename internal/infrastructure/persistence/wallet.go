package persistence

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type PgxWalletRepository struct{ pool *pgxpool.Pool }

func NewPgxWalletRepository(pool *pgxpool.Pool) *PgxWalletRepository {
	return &PgxWalletRepository{pool: pool}
}

// walletCols lists every column in the exact order scanWalletModel scans them.
// Keep this in sync with WalletModel field order.
const walletCols = `
    id, wallet_number, customer_id, product_id, currency_code,
    ledger_balance, available_balance, blocked_balance,
    current_balance_cap, current_daily_cap,
    status, frozen_at, frozen_reason, closed_at, close_reason,
    allow_debit, allow_credit, push_notifications,
    gl_account_id, opened_at, last_txn_at,
    created_at, updated_at, deleted_at`

const selectWallet = `SELECT ` + walletCols + ` FROM wallet.wallets`
const selectWalletFOR = selectWallet + ` WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`

// ─────────────────────────────────────────────────────────────────────────────
// Scan helpers
// ─────────────────────────────────────────────────────────────────────────────

// scanWalletModel scans one row into a WalletModel.
// The column order must match walletCols above.
func scanWalletModel(row pgx.Row) (*models.WalletModel, error) {
	var m models.WalletModel
	err := row.Scan(
		&m.ID,
		&m.WalletNumber,
		&m.CustomerID,
		&m.ProductID,
		&m.CurrencyCode,
		&m.LedgerBalance,
		&m.AvailableBalance,
		&m.BlockedBalance,
		&m.CurrentBalanceCap,
		&m.CurrentDailyCap,
		&m.Status,
		&m.FrozenAt,
		&m.FrozenReason,
		&m.ClosedAt,
		&m.CloseReason,
		&m.AllowDebit,
		&m.AllowCredit,
		&m.PushNotifications,
		&m.GLAccountID,
		&m.OpenedAt,
		&m.LastTxnAt,
		&m.CreatedAt,
		&m.UpdatedAt,
		&m.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// scanWalletModels drains pgx.Rows into a slice of WalletModel.
func scanWalletModels(rows pgx.Rows) ([]*models.WalletModel, error) {
	defer rows.Close()

	var out []*models.WalletModel
	for rows.Next() {
		var m models.WalletModel
		if err := rows.Scan(
			&m.ID,
			&m.WalletNumber,
			&m.CustomerID,
			&m.ProductID,
			&m.CurrencyCode,
			&m.LedgerBalance,
			&m.AvailableBalance,
			&m.BlockedBalance,
			&m.CurrentBalanceCap,
			&m.CurrentDailyCap,
			&m.Status,
			&m.FrozenAt,
			&m.FrozenReason,
			&m.ClosedAt,
			&m.CloseReason,
			&m.AllowDebit,
			&m.AllowCredit,
			&m.PushNotifications,
			&m.GLAccountID,
			&m.OpenedAt,
			&m.LastTxnAt,
			&m.CreatedAt,
			&m.UpdatedAt,
			&m.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scanWalletModels: %w", err)
		}
		out = append(out, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scanWalletModels rows: %w", err)
	}
	return out, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Model → Aggregate conversion
// ─────────────────────────────────────────────────────────────────────────────

// walletFromModel converts a WalletModel into a fully reconstituted Wallet
// aggregate, including all previously-dropped nullable fields.
func walletFromModel(m *models.WalletModel) (*aggregates.Wallet, error) {
	currency := vo.CurrencyCode(m.CurrencyCode)

	ledger, err := PgNumericToMoney(m.LedgerBalance, currency)
	if err != nil {
		return nil, fmt.Errorf("wallet %s ledger_balance: %w", m.ID, err)
	}
	available, err := PgNumericToMoney(m.AvailableBalance, currency)
	if err != nil {
		return nil, fmt.Errorf("wallet %s available_balance: %w", m.ID, err)
	}
	blocked, err := PgNumericToMoney(m.BlockedBalance, currency)
	if err != nil {
		return nil, fmt.Errorf("wallet %s blocked_balance: %w", m.ID, err)
	}

	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}

	number := vo.ParseWalletNumber(m.WalletNumber)

	w := aggregates.ReconstituteWalletAggregate(
		m.ID, 0,
		number,
		//vo.WalletNumber(m.WalletNumber),
		m.CustomerID, m.ProductID,
		currency,
		ledger, available, blocked,
		vo.WalletStatus(m.Status),
		m.AllowDebit, m.AllowCredit,
		vo.GLCode(m.GLAccountID),
		m.OpenedAt, m.CreatedAt, m.UpdatedAt,
		deletedAt,
	)

	// ── Restore nullable fields that ReconstituteWalletAggregate does not accept ──

	if m.FrozenAt.Valid {
		w.RestoreFreezeState(m.FrozenAt.Time, m.FrozenReason.String)
	}
	if m.ClosedAt.Valid {
		w.RestoreCloseState(m.ClosedAt.Time, m.CloseReason.String)
	}
	if m.LastTxnAt.Valid {
		w.RestoreLastTxnAt(m.LastTxnAt.Time)
	}
	w.RestorePushNotifications(m.PushNotifications)

	// ── Restore KYC caps ──────────────────────────────────────────────────────

	balanceCap, err := PgNullableNumericToMoney(m.CurrentBalanceCap, currency)
	if err != nil {
		return nil, fmt.Errorf("wallet %s current_balance_cap: %w", m.ID, err)
	}
	dailyCap, err := PgNullableNumericToMoney(m.CurrentDailyCap, currency)
	if err != nil {
		return nil, fmt.Errorf("wallet %s current_daily_cap: %w", m.ID, err)
	}
	if balanceCap != nil || dailyCap != nil {
		w.UpdateCaps(balanceCap, dailyCap)
	}

	return w, nil
}

func (r *PgxWalletRepository) GetByID(ctx context.Context, id string) (*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanWalletModel(q.QueryRow(ctx,
		selectWallet+` WHERE id = $1 AND deleted_at IS NULL`, id,
	))
	if err != nil {
		return nil, fmt.Errorf("wallet GetByID %s: %w", id, err)
	}
	return walletFromModel(m)
}

func (r *PgxWalletRepository) GetByIDForUpdate(ctx context.Context, id string) (*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanWalletModel(q.QueryRow(ctx, selectWalletFOR, id))
	if err != nil {
		return nil, fmt.Errorf("wallet GetByIDForUpdate %s: %w", id, err)
	}
	return walletFromModel(m)
}

func (r *PgxWalletRepository) GetManyByIDForUpdate(
	ctx context.Context,
	ids []string,
) (map[string]*aggregates.Wallet, error) {
	if len(ids) == 0 {
		return map[string]*aggregates.Wallet{}, nil
	}

	// Sort to guarantee consistent lock-acquisition order → no deadlock.
	sorted := make([]string, len(ids))
	copy(sorted, ids)
	sort.Strings(sorted)

	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		selectWallet+` WHERE id = ANY($1) AND deleted_at IS NULL ORDER BY id FOR UPDATE`,
		sorted,
	)
	if err != nil {
		return nil, fmt.Errorf("wallet GetManyByIDForUpdate: %w", err)
	}

	ms, err := scanWalletModels(rows)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*aggregates.Wallet, len(ids))
	for _, m := range ms {
		w, err := walletFromModel(m)
		if err != nil {
			return nil, err
		}
		result[w.ID()] = w
	}

	// Verify all requested IDs were found.
	for _, id := range ids {
		if _, ok := result[id]; !ok {
			return nil, fmt.Errorf("wallet %s not found (or deleted)", id)
		}
	}
	return result, nil
}

func (r *PgxWalletRepository) GetManyByID(
	ctx context.Context, ids []string,
) ([]*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		selectWallet+` WHERE id = ANY($1) AND deleted_at IS NULL`, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("wallet GetManyByID: %w", err)
	}

	ms, err := scanWalletModels(rows)
	if err != nil {
		return nil, err
	}

	result := make([]*aggregates.Wallet, 0, len(ms))
	for _, m := range ms {
		w, err := walletFromModel(m)
		if err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, nil
}

func (r *PgxWalletRepository) GetByWalletNumber(
	ctx context.Context, number vo.WalletNumber,
) (*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanWalletModel(q.QueryRow(ctx,
		selectWallet+` WHERE wallet_number = $1 AND deleted_at IS NULL`, string(number),
	))
	if err != nil {
		return nil, fmt.Errorf("wallet GetByWalletNumber %s: %w", number, err)
	}
	return walletFromModel(m)
}

func (r *PgxWalletRepository) GetByVirtualAccountRef(
	ctx context.Context, accountReference string,
) (*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanWalletModel(q.QueryRow(ctx, `
        SELECT `+walletCols+`
        FROM wallet.wallets w
        JOIN wallet.virtual_accounts va ON va.wallet_id = w.id
        WHERE va.provider_ref = $1
          AND va.is_active = TRUE
          AND w.deleted_at IS NULL
        LIMIT 1`,
		accountReference,
	))
	if err != nil {
		return nil, fmt.Errorf("wallet GetByVirtualAccountRef %s: %w", accountReference, err)
	}
	return walletFromModel(m)
}

func (r *PgxWalletRepository) FindByCustomerID(
	ctx context.Context, customerID string,
) ([]*aggregates.Wallet, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx,
		selectWallet+` WHERE customer_id = $1 AND deleted_at IS NULL ORDER BY opened_at`,
		customerID,
	)
	if err != nil {
		return nil, fmt.Errorf("wallet FindByCustomerID %s: %w", customerID, err)
	}

	ms, err := scanWalletModels(rows)
	if err != nil {
		return nil, err
	}

	result := make([]*aggregates.Wallet, 0, len(ms))
	for _, m := range ms {
		w, err := walletFromModel(m)
		if err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Save
// ─────────────────────────────────────────────────────────────────────────────

func (r *PgxWalletRepository) Save(ctx context.Context, w *aggregates.Wallet) error {
	q := ChooseQuerier(ctx, r.pool)

	_, err := q.Exec(ctx, `
        INSERT INTO wallet.wallets (
            id, wallet_number, customer_id, product_id, currency_code,
            ledger_balance, available_balance, blocked_balance,
            current_balance_cap, current_daily_cap,
            status, frozen_at, frozen_reason, closed_at, close_reason,
            allow_debit, allow_credit, push_notifications,
            gl_account_id, opened_at, last_txn_at, created_at, updated_at
        ) VALUES (
            $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,
            $11,$12,$13,$14,$15,$16,$17,$18,
            $19,$20,$21,$22,NOW()
        )
        ON CONFLICT (id) DO UPDATE SET
            ledger_balance      = EXCLUDED.ledger_balance,
            available_balance   = EXCLUDED.available_balance,
            blocked_balance     = EXCLUDED.blocked_balance,
            current_balance_cap = EXCLUDED.current_balance_cap,
            current_daily_cap   = EXCLUDED.current_daily_cap,
            status              = EXCLUDED.status,
            frozen_at           = EXCLUDED.frozen_at,
            frozen_reason       = EXCLUDED.frozen_reason,
            closed_at           = EXCLUDED.closed_at,
            close_reason        = EXCLUDED.close_reason,
            allow_debit         = EXCLUDED.allow_debit,
            allow_credit        = EXCLUDED.allow_credit,
            push_notifications  = EXCLUDED.push_notifications,  -- was missing before
            last_txn_at         = EXCLUDED.last_txn_at,
            updated_at          = NOW()`,
		w.ID(),
		string(w.WalletNumber()),
		w.CustomerID(),
		w.ProductID(),
		string(w.Currency()),
		MoneyToPgNumeric(w.LedgerBalance()),
		MoneyToPgNumeric(w.AvailableBalance()),
		MoneyToPgNumeric(w.BlockedBalance()),
		NullableMoneyToPgNumeric(w.CurrentBalanceCap()),
		NullableMoneyToPgNumeric(w.CurrentDailyCap()),
		string(w.Status()),
		w.FrozenAt(),     // *time.Time — pgx maps nil → NULL
		w.FrozenReason(), // now readable after RestoreFreezeState
		w.ClosedAt(),
		w.CloseReason(),
		w.AllowDebit(),
		w.AllowCredit(),
		w.PushNotifications(), // now persisted in the UPDATE branch
		string(w.GLAccountID()),
		w.OpenedAt(),
		w.LastTxnAt(),
		w.CreatedAt(),
	)
	if err != nil {
		return fmt.Errorf("wallet Save %s: %w", w.ID(), err)
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// SaveVirtualAccount  (unchanged except using model for clarity)
// ─────────────────────────────────────────────────────────────────────────────

func (r *PgxWalletRepository) SaveVirtualAccount(
	ctx context.Context, va entities.VirtualAccount,
) error {
	q := ChooseQuerier(ctx, r.pool)

	// va.ProviderID() returns *string; pass nil directly — pgx maps it to NULL.
	_, err := q.Exec(ctx, `
        INSERT INTO wallet.virtual_accounts (
            id, wallet_id, customer_id, account_number, account_name,
            bank_name, bank_code, provider_id, provider_ref,
            is_active, is_primary, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            is_active  = EXCLUDED.is_active,
            is_primary = EXCLUDED.is_primary,
            updated_at = NOW()`,
		va.ID(), va.WalletID(), va.CustomerID(),
		string(va.AccountNumber()), va.AccountName(),
		va.BankName(), va.BankCode(),
		va.ProviderID(),  // *string — nil becomes NULL
		va.ProviderRef(), // plain string
		va.IsActive(), va.IsPrimary(),
	)
	if err != nil {
		return fmt.Errorf("virtual account Save %s: %w", va.ID(), err)
	}
	return nil
}
