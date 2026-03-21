package persistence

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxProviderRepository struct{ pool *pgxpool.Pool }

func NewPgxProviderRepository(pool *pgxpool.Pool) *PgxProviderRepository {
	return &PgxProviderRepository{pool: pool}
}

const providerCols = `
    id, code, name, provider_type, base_url,
    is_active, config, created_at, updated_at`

const selectProvider = `SELECT ` + providerCols + ` FROM provider.providers`

func scanProviderModel(row pgx.Row) (*models.ProviderModel, error) {
	var m models.ProviderModel
	err := row.Scan(
		&m.ID, &m.Code, &m.Name, &m.ProviderType, &m.BaseURL,
		&m.IsActive, &m.Config, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func providerFromModel(
	m *models.ProviderModel,
	accounts []entities.SettlementAccount,
	webhooks []entities.ProviderWebhook,
) (*aggregates.Provider, error) {
	p := aggregates.ReconstituteProviderAggregate(
		m.ID, 0,
		m.Code, m.Name,
		enums.ProviderType(m.ProviderType),
		m.BaseURL.String,
		m.IsActive,
		m.CreatedAt, m.UpdatedAt,
	)

	// Restore config from JSONB.
	if len(m.Config) > 0 {
		cfg, err := unmarshalJSONB(m.Config)
		if err != nil {
			return nil, fmt.Errorf("provider %s config: %w", m.ID, err)
		}
		p.SetConfig(cfg)
	}

	p.LoadChildren(accounts, webhooks)
	return p, nil
}


func (r *PgxProviderRepository) GetByID(ctx context.Context, id string) (*aggregates.Provider, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanProviderModel(q.QueryRow(ctx, selectProvider+` WHERE id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("provider GetByID %s: %w", id, err)
	}
	return r.hydrateProvider(ctx, m)
}

func (r *PgxProviderRepository) GetByCode(ctx context.Context, code string) (*aggregates.Provider, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanProviderModel(q.QueryRow(ctx, selectProvider+` WHERE code = $1`, code))
	if err != nil {
		return nil, fmt.Errorf("provider GetByCode %s: %w", code, err)
	}
	return r.hydrateProvider(ctx, m)
}

func (r *PgxProviderRepository) hydrateProvider(
	ctx context.Context, m *models.ProviderModel,
) (*aggregates.Provider, error) {
	accounts, err := r.loadSettlementAccounts(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	return providerFromModel(m, accounts, nil)
}

func (r *PgxProviderRepository) Save(ctx context.Context, p *aggregates.Provider) error {
	q := ChooseQuerier(ctx, r.pool)

	var configJSON []byte
	if cfg := p.Config(); len(cfg) > 0 {
		b, err := json.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("provider Save marshal config: %w", err)
		}
		configJSON = b
	}

	_, err := q.Exec(ctx, `
        INSERT INTO provider.providers (
            id, code, name, provider_type, base_url,
            is_active, config, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            name       = EXCLUDED.name,
            base_url   = EXCLUDED.base_url,
            is_active  = EXCLUDED.is_active,
            config     = EXCLUDED.config,
            updated_at = NOW()`,
		p.ID(), p.Code(), p.Name(), string(p.ProviderType()),
		nullableString(p.BaseURL()),
		p.IsActive(), configJSON,
	)
	if err != nil {
		return fmt.Errorf("provider Save %s: %w", p.ID(), err)
	}

	for _, sa := range p.SettlementAccounts() {
		if err := r.saveSettlementAccount(ctx, q, &sa); err != nil {
			return err
		}
	}

	for _, wh := range p.Webhooks() {
		if err := r.saveWebhook(ctx, q, &wh); err != nil {
			return err
		}
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Settlement accounts
// ─────────────────────────────────────────────────────────────────────────────

func (r *PgxProviderRepository) loadSettlementAccounts(
	ctx context.Context, providerID string,
) ([]entities.SettlementAccount, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, provider_id, account_number, account_name,
               currency_code, provider_balance, balance_as_of,
               shadow_balance, discrepancy,
               gl_account_id, is_active, created_at, updated_at
        FROM provider.settlement_accounts
        WHERE provider_id = $1 AND is_active = TRUE
        ORDER BY created_at`,
		providerID,
	)
	if err != nil {
		return nil, fmt.Errorf("loadSettlementAccounts %s: %w", providerID, err)
	}
	defer rows.Close()

	var result []entities.SettlementAccount
	for rows.Next() {
		var m models.SettlementAccountModel
		if err := rows.Scan(
			&m.ID, &m.ProviderID, &m.AccountNumber, &m.AccountName,
			&m.CurrencyCode, &m.ProviderBalance, &m.BalanceAsOf,
			&m.ShadowBalance, &m.Discrepancy,
			&m.GLAccountID, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("loadSettlementAccounts scan: %w", err)
		}

		currency := vo.CurrencyCode(m.CurrencyCode)

		providerBal, err := PgNumericToMoney(m.ProviderBalance, currency)
		if err != nil {
			return nil, fmt.Errorf("settlement %s provider_balance: %w", m.ID, err)
		}
		shadowBal, err := PgNumericToMoney(m.ShadowBalance, currency)
		if err != nil {
			return nil, fmt.Errorf("settlement %s shadow_balance: %w", m.ID, err)
		}

		// SettlementAccount.glAccountID is *vo.GLCode, not *string.
		// Cast the scanned string to vo.GLCode before taking its address.
		var glAccountID *vo.GLCode
		if m.GLAccountID.Valid {
			gl := vo.GLCode(m.GLAccountID.String)
			glAccountID = &gl
		}

		sa := entities.NewSettlementAccount(
			m.ID, m.ProviderID, m.AccountNumber, m.AccountName,
			currency, glAccountID,
		)
		sa.UpdateProviderBalance(providerBal)
		sa.UpdateShadowBalance(shadowBal)

		result = append(result, *sa)
	}
	return result, rows.Err()
}

func (r *PgxProviderRepository) saveSettlementAccount(
	ctx context.Context, q Querier, sa *entities.SettlementAccount,
) error {
	// SettlementAccount.GLAccountID() returns string (via glAccountID.String()).
	// Pass it directly; pgx will send NULL when it's an empty string only if
	// we use nullableString. GLAccountID() returns "" when glAccountID is nil
	// because (*vo.GLCode).String() on nil would panic — guard it.
	var glAccountID *string
	if raw := sa.GLAccountID(); raw != "" {
		glAccountID = &raw
	}

	_, err := q.Exec(ctx, `
        INSERT INTO provider.settlement_accounts (
            id, provider_id, account_number, account_name,
            currency_code, provider_balance, shadow_balance,
            gl_account_id, is_active, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            provider_balance = EXCLUDED.provider_balance,
            balance_as_of    = CASE
                WHEN EXCLUDED.provider_balance != provider.settlement_accounts.provider_balance
                THEN NOW()
                ELSE provider.settlement_accounts.balance_as_of
            END,
            shadow_balance   = EXCLUDED.shadow_balance,
            is_active        = EXCLUDED.is_active,
            updated_at       = NOW()`,
		sa.ID(), sa.ProviderID(), sa.AccountNumber(), sa.AccountName(),
		string(sa.Currency()),
		MoneyToPgNumeric(sa.ProviderBalance()),
		MoneyToPgNumeric(sa.ShadowBalance()),
		glAccountID, sa.IsActive(),
	)
	if err != nil {
		return fmt.Errorf("saveSettlementAccount %s: %w", sa.ID(), err)
	}
	return nil
}

func (r *PgxProviderRepository) GetWebhookByEventID(
	ctx context.Context, providerID, eventID string,
) (*entities.ProviderWebhook, error) {
	q := ChooseQuerier(ctx, r.pool)
	var m models.WebhookModel
	err := q.QueryRow(ctx, `
        SELECT id, provider_id, event_type, event_id,
               payload, headers, status, payment_id, wallet_txn_id,
               processed_at, failure_reason, retry_count, received_at
        FROM provider.webhooks
        WHERE provider_id = $1 AND event_id = $2`,
		providerID, eventID,
	).Scan(
		&m.ID, &m.ProviderID, &m.EventType, &m.EventID,
		&m.Payload, &m.Headers, &m.Status, &m.PaymentID, &m.WalletTxnID,
		&m.ProcessedAt, &m.FailureReason, &m.RetryCount, &m.ReceivedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("webhook GetByEventID %s/%s: %w", providerID, eventID, err)
	}
	return webhookFromModel(&m)
}

func webhookFromModel(m *models.WebhookModel) (*entities.ProviderWebhook, error) {
	payload, err := unmarshalJSONB(m.Payload)
	if err != nil {
		return nil, fmt.Errorf("webhook %s payload: %w", m.ID, err)
	}

	eventID := ""
	if m.EventID.Valid {
		eventID = m.EventID.String
	}

	wh := entities.NewProviderWebhook(m.ID, m.ProviderID, m.EventType, eventID, payload)

	switch enums.WebhookStatus(m.Status) {
	case enums.WebhookProcessed:
		if m.ProcessedAt.Valid {
			var paymentID, walletTxnID *string
			if m.PaymentID.Valid {
				s := m.PaymentID.String
				paymentID = &s
			}
			if m.WalletTxnID.Valid {
				s := m.WalletTxnID.String
				walletTxnID = &s
			}
			wh.MarkProcessed(paymentID, walletTxnID)
		}
	case enums.WebhookFailed:
		wh.MarkFailed(m.FailureReason.String)
	case enums.WebhookIgnored:
		wh.Ignore(m.FailureReason.String)
	}

	return wh, nil
}

func (r *PgxProviderRepository) saveWebhook(
	ctx context.Context, q Querier, wh *entities.ProviderWebhook,
) error {
	payloadJSON, err := json.Marshal(wh.Payload())
	if err != nil {
		return fmt.Errorf("webhook marshal payload: %w", err)
	}

	_, err = q.Exec(ctx, `
        INSERT INTO provider.webhooks (
            id, provider_id, event_type, event_id,
            payload, status, payment_id, wallet_txn_id,
            retry_count, received_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
        ON CONFLICT (id) DO UPDATE SET
            status        = EXCLUDED.status,
            payment_id    = EXCLUDED.payment_id,
            wallet_txn_id = EXCLUDED.wallet_txn_id,
            processed_at  = CASE
                WHEN EXCLUDED.status = 'processed' THEN NOW()
                ELSE provider.webhooks.processed_at
            END,
            failure_reason = EXCLUDED.failure_reason,
            retry_count    = EXCLUDED.retry_count`,
		wh.ID(), wh.ProviderID(), wh.EventType(), nullableString(wh.EventID()),
		payloadJSON, string(wh.Status()),
		wh.PaymentID(), wh.WalletTxnID(),
		wh.RetryCount(),
	)
	if err != nil {
		return fmt.Errorf("saveWebhook %s: %w", wh.ID(), err)
	}
	return nil
}

func (r *PgxProviderRepository) SaveWebhook(
	ctx context.Context, wh *entities.ProviderWebhook,
) error {
	q := ChooseQuerier(ctx, r.pool)
	return r.saveWebhook(ctx, q, wh)
}

func (r *PgxProviderRepository) GetActiveByCode(
	ctx context.Context, code string,
) (*aggregates.Provider, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanProviderModel(q.QueryRow(ctx,
		selectProvider+` WHERE code = $1 AND is_active = TRUE`, code,
	))
	if err != nil {
		return nil, fmt.Errorf("provider GetActiveByCode %s: %w", code, err)
	}
	return r.hydrateProvider(ctx, m)
}

// WebhookExistsByEventID returns true when a webhook with the given provider +
// event ID pair already exists in the DB. Used for idempotency checks before
// inserting a new webhook.
func (r *PgxProviderRepository) WebhookExistsByEventID(
	ctx context.Context, providerID, eventID string,
) (bool, error) {
	q := ChooseQuerier(ctx, r.pool)
	var exists bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS(
            SELECT 1 FROM provider.webhooks
            WHERE provider_id = $1 AND event_id = $2
        )`, providerID, eventID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("webhook WebhookExistsByEventID %s/%s: %w", providerID, eventID, err)
	}
	return exists, nil
}

// FindWebhookByEventID satisfies the interface method of the same name.
// It returns (true, nil) if any webhook with the event ID exists across all
// providers (global idempotency check), or (false, nil) otherwise.
func (r *PgxProviderRepository) FindWebhookByEventID(
	ctx context.Context, eventID string,
) (bool, error) {
	q := ChooseQuerier(ctx, r.pool)
	var exists bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS(
            SELECT 1 FROM provider.webhooks
            WHERE event_id = $1
        )`, eventID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("webhook FindWebhookByEventID %s: %w", eventID, err)
	}
	return exists, nil
}

// GetSettlementAccountByCurrency returns the active settlement account for the
// given provider and currency without loading the full provider aggregate.
// Useful on the hot path where you only need the account, not the whole graph.
func (r *PgxProviderRepository) GetSettlementAccountByCurrency(
	ctx context.Context,
	providerID string,
	currency vo.CurrencyCode,
) (*entities.SettlementAccount, error) {
	accounts, err := r.loadSettlementAccountsFiltered(ctx, providerID, string(currency))
	if err != nil {
		return nil, fmt.Errorf("GetSettlementAccountByCurrency %s/%s: %w", providerID, currency, err)
	}
	if len(accounts) == 0 {
		return nil, fmt.Errorf(
			"no active %s settlement account for provider %s", currency, providerID,
		)
	}
	sa := accounts[0]
	return &sa, nil
}

// loadSettlementAccountsFiltered is loadSettlementAccounts with an optional
// currency filter. currency="" means "all currencies" (same as the existing
// loadSettlementAccounts method). Having both avoids duplicating the scan loop.
func (r *PgxProviderRepository) loadSettlementAccountsFiltered(
	ctx context.Context, providerID, currency string,
) ([]entities.SettlementAccount, error) {
	q := ChooseQuerier(ctx, r.pool)

	query := `
        SELECT id, provider_id, account_number, account_name,
               currency_code, provider_balance, balance_as_of,
               shadow_balance, discrepancy,
               gl_account_id, is_active, created_at, updated_at
        FROM provider.settlement_accounts
        WHERE provider_id = $1 AND is_active = TRUE`

	args := []any{providerID}
	if currency != "" {
		query += ` AND currency_code = $2`
		args = append(args, currency)
	}
	query += ` ORDER BY created_at`

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Delegate to the shared model-scan + entity-build loop.
	// We can't call the private loadSettlementAccounts directly (it always
	// fetches all currencies), so we inline the same scan logic here.
	return scanSettlementAccountRows(rows)
}

// SaveSettlementAccount persists a settlement account without requiring the
// caller to load the full provider aggregate first.
func (r *PgxProviderRepository) SaveSettlementAccount(
	ctx context.Context, sa *entities.SettlementAccount,
) error {
	q := ChooseQuerier(ctx, r.pool)
	return r.saveSettlementAccount(ctx, q, sa)
}

func scanSettlementAccountRows(rows pgx.Rows) ([]entities.SettlementAccount, error) {
	var result []entities.SettlementAccount
	for rows.Next() {
		var m models.SettlementAccountModel
		if err := rows.Scan(
			&m.ID, &m.ProviderID, &m.AccountNumber, &m.AccountName,
			&m.CurrencyCode, &m.ProviderBalance, &m.BalanceAsOf,
			&m.ShadowBalance, &m.Discrepancy,
			&m.GLAccountID, &m.IsActive, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanSettlementAccountRows: %w", err)
		}

		currency := vo.CurrencyCode(m.CurrencyCode)

		providerBal, err := PgNumericToMoney(m.ProviderBalance, currency)
		if err != nil {
			return nil, fmt.Errorf("settlement %s provider_balance: %w", m.ID, err)
		}
		shadowBal, err := PgNumericToMoney(m.ShadowBalance, currency)
		if err != nil {
			return nil, fmt.Errorf("settlement %s shadow_balance: %w", m.ID, err)
		}

		var glAccountID *vo.GLCode
		if m.GLAccountID.Valid {
			gl := vo.GLCode(m.GLAccountID.String)
			glAccountID = &gl
		}

		sa := entities.NewSettlementAccount(
			m.ID, m.ProviderID, m.AccountNumber, m.AccountName,
			currency, glAccountID,
		)
		sa.UpdateProviderBalance(providerBal)
		sa.UpdateShadowBalance(shadowBal)

		result = append(result, *sa)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scanSettlementAccountRows rows: %w", err)
	}
	return result, nil
}
