package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/models"
)

type PgxJournalRepository struct{ pool *pgxpool.Pool }

func NewPgxJournalRepository(pool *pgxpool.Pool) *PgxJournalRepository {
	return &PgxJournalRepository{pool: pool}
}

// journalCols lists every column in the exact order scanJournalModel scans them.
const journalCols = `
    id, journal_ref, description, source_type, source_id,
    currency_code, total_debit, total_credit,
    value_date, status, posted_at, posted_by,
    reversed_by_journal_id, created_by, created_at, updated_at`

const selectJournal = `SELECT ` + journalCols + ` FROM ledger.journals`

func scanJournalModel(row pgx.Row) (*models.JournalModel, error) {
	var m models.JournalModel
	err := row.Scan(
		&m.ID, &m.JournalRef, &m.Description, &m.SourceType, &m.SourceID,
		&m.CurrencyCode, &m.TotalDebit, &m.TotalCredit,
		&m.ValueDate, &m.Status, &m.PostedAt, &m.PostedBy,
		&m.ReversedByJournalID, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}


func journalFromModel(m *models.JournalModel) (*aggregates.Journal, error) {
	currency := vo.CurrencyCode(m.CurrencyCode)

	debit, err := PgNumericToMoney(m.TotalDebit, currency)
	if err != nil {
		return nil, fmt.Errorf("journal %s total_debit: %w", m.ID, err)
	}
	credit, err := PgNumericToMoney(m.TotalCredit, currency)
	if err != nil {
		return nil, fmt.Errorf("journal %s total_credit: %w", m.ID, err)
	}

	j := aggregates.ReconstituteJournalAggregate(
		m.ID, 0,
		vo.JournalRef(m.JournalRef),
		m.Description, m.SourceType,
		currency,
		debit, credit,
		enums.JournalStatus(m.Status),
		m.CreatedAt, m.UpdatedAt,
	)

	if m.SourceID.Valid {
		s := m.SourceID.String
		j.RestoreSourceID(&s)
	}

	j.RestoreValueDate(m.ValueDate)

	var postedAt *time.Time
	if m.PostedAt.Valid {
		t := m.PostedAt.Time
		postedAt = &t
	}
	var postedBy *string
	if m.PostedBy.Valid {
		s := m.PostedBy.String
		postedBy = &s
	}
	j.RestorePostState(postedAt, postedBy)

	if m.ReversedByJournalID.Valid {
		s := m.ReversedByJournalID.String
		j.RestoreReversedByJournalID(&s)
	}
	if m.CreatedBy.Valid {
		s := m.CreatedBy.String
		j.RestoreCreatedBy(&s)
	}

	return j, nil
}


func (r *PgxJournalRepository) GetByID(ctx context.Context, id string) (*aggregates.Journal, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanJournalModel(q.QueryRow(ctx, selectJournal+` WHERE id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("journal GetByID %s: %w", id, err)
	}
	j, err := journalFromModel(m)
	if err != nil {
		return nil, err
	}
	entries, err := r.loadEntries(ctx, id)
	if err != nil {
		return nil, err
	}
	j.LoadEntries(entries)
	return j, nil
}

func (r *PgxJournalRepository) GetByRef(ctx context.Context, ref vo.JournalRef) (*aggregates.Journal, error) {
	q := ChooseQuerier(ctx, r.pool)
	m, err := scanJournalModel(q.QueryRow(ctx, selectJournal+` WHERE journal_ref = $1`, string(ref)))
	if err != nil {
		return nil, fmt.Errorf("journal GetByRef %s: %w", ref, err)
	}
	return journalFromModel(m)
}

// Save persists the journal and its entries, then updates GL balances.
//
// GL balance updates only fire when a new entry row is actually inserted
// (RowsAffected > 0). This prevents double-counting on re-saves of a
// journal whose entries are already persisted.
func (r *PgxJournalRepository) Save(ctx context.Context, j *aggregates.Journal) error {
	q := ChooseQuerier(ctx, r.pool)

	// 1. Upsert journal row.
	_, err := q.Exec(ctx, `
        INSERT INTO ledger.journals (
            id, journal_ref, description, source_type, source_id,
            currency_code, total_debit, total_credit,
            value_date, status, posted_at, posted_by,
            reversed_by_journal_id, created_by, created_at, updated_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,NOW(),NOW())
        ON CONFLICT (id) DO UPDATE SET
            status                 = EXCLUDED.status,
            total_debit            = EXCLUDED.total_debit,
            total_credit           = EXCLUDED.total_credit,
            posted_at              = EXCLUDED.posted_at,
            posted_by              = EXCLUDED.posted_by,
            reversed_by_journal_id = EXCLUDED.reversed_by_journal_id,
            updated_at             = NOW()`,
		j.ID(), string(j.JournalRef()), j.Description(), j.SourceType(), j.SourceID(),
		string(j.Currency()),
		MoneyToPgNumeric(j.TotalDebit()),
		MoneyToPgNumeric(j.TotalCredit()),
		j.ValueDate(), string(j.Status()),
		j.PostedAt(), j.PostedBy(),
		j.ReversedByJournalID(), j.CreatedBy(),
	)
	if err != nil {
		return fmt.Errorf("journal Save upsert %s: %w", j.ID(), err)
	}

	// 2. Insert entries and conditionally update GL balances.
	for _, entry := range j.Entries() {
		if err := r.saveEntry(ctx, q, entry, j.Currency()); err != nil {
			return fmt.Errorf("journal %s entry line %d: %w", j.ID(), entry.LineNumber(), err)
		}
	}
	return nil
}

func (r *PgxJournalRepository) saveEntry(
	ctx context.Context,
	q Querier,
	entry entities.JournalEntry,
	journalCurrency vo.CurrencyCode,
) error {
	currency := entry.Amount().Currency()
	if currency == "" {
		currency = journalCurrency
	}

	var glAccountID, walletID *string
	if id := entry.GLAccountID(); id != nil {
		s := string(*id)
		glAccountID = &s
	}
	if id := entry.WalletID(); id != nil {
		walletID = id
	}

	// ON CONFLICT DO NOTHING keeps entries immutable after first write.
	// Check RowsAffected to avoid a double GL-balance update on re-save.
	tag, err := q.Exec(ctx, `
        INSERT INTO ledger.entries (
            id, journal_id, line_number, dc,
            gl_account_id, wallet_id,
            currency_code, amount,
            balance_before, balance_after, narration,
            created_at
        ) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,NOW())
        ON CONFLICT (journal_id, line_number) DO NOTHING`,
		entry.ID(), entry.JournalID(), entry.LineNumber(), string(entry.DC()),
		glAccountID, walletID,
		string(currency),
		MoneyToPgNumeric(entry.Amount()),
		NullableMoneyToPgNumeric(entry.BalanceBefore()),
		NullableMoneyToPgNumeric(entry.BalanceAfter()),
		entry.Narration(),
	)
	if err != nil {
		return fmt.Errorf("insert entry: %w", err)
	}

	// Only update the GL balance if the row was actually new.
	if tag.RowsAffected() > 0 && glAccountID != nil {
		if err := r.updateGLBalance(ctx, q, *glAccountID, entry.DC(), entry.Amount()); err != nil {
			return fmt.Errorf("GL balance update %s: %w", *glAccountID, err)
		}
	}
	return nil
}

// updateGLBalance increments or decrements ledger.gl_accounts.current_balance
// respecting the account's balance_type convention.
//
//	debit_normal  (assets, expenses):               debit = +,  credit = −
//	credit_normal (liabilities, income, equity):    credit = +, debit  = −
func (r *PgxJournalRepository) updateGLBalance(
	ctx context.Context,
	q Querier,
	glAccountID string,
	dc enums.DC,
	amount vo.Money,
) error {
	_, err := q.Exec(ctx, `
        UPDATE ledger.gl_accounts
        SET
            current_balance = current_balance + (
                $1::numeric *
                CASE balance_type
                    WHEN 'debit_normal'  THEN CASE WHEN $2 = 'debit'  THEN 1 ELSE -1 END
                    WHEN 'credit_normal' THEN CASE WHEN $2 = 'credit' THEN 1 ELSE -1 END
                    ELSE 0
                END
            ),
            last_posted_at = NOW()
        WHERE id = $3`,
		MoneyToPgNumeric(amount),
		string(dc),
		glAccountID,
	)
	if err != nil {
		return fmt.Errorf("updateGLBalance: %w", err)
	}
	return nil
}

func (r *PgxJournalRepository) loadEntries(
	ctx context.Context, journalID string,
) ([]entities.JournalEntry, error) {
	q := ChooseQuerier(ctx, r.pool)
	rows, err := q.Query(ctx, `
        SELECT id, journal_id, line_number, dc,
               gl_account_id, wallet_id,
               currency_code, amount, base_amount, fx_rate,
               balance_before, balance_after, narration, created_at
        FROM ledger.entries
        WHERE journal_id = $1
        ORDER BY line_number`,
		journalID,
	)
	if err != nil {
		return nil, fmt.Errorf("loadEntries %s: %w", journalID, err)
	}
	defer rows.Close()

	var result []entities.JournalEntry
	for rows.Next() {
		var m models.JournalEntryModel
		if err := rows.Scan(
			&m.ID, &m.JournalID, &m.LineNumber, &m.DC,
			&m.GLAccountID, &m.WalletID,
			&m.CurrencyCode, &m.Amount, &m.BaseAmount, &m.FXRate,
			&m.BalanceBefore, &m.BalanceAfter, &m.Narration, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("loadEntries scan: %w", err)
		}
		entry, err := journalEntryFromModel(&m)
		if err != nil {
			return nil, err
		}
		result = append(result, *entry)
	}
	return result, rows.Err()
}

// journalEntryFromModel converts a JournalEntryModel to a JournalEntry entity.
func journalEntryFromModel(m *models.JournalEntryModel) (*entities.JournalEntry, error) {
	currency := vo.CurrencyCode(m.CurrencyCode)

	amount, err := PgNumericToMoney(m.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf("entry %s amount: %w", m.ID, err)
	}

	var entry *entities.JournalEntry
	switch {
	case m.GLAccountID.Valid:
		entry = entities.NewGLEntry(
			m.ID, m.JournalID, int(m.LineNumber),
			enums.DC(m.DC), vo.GLCode(m.GLAccountID.String), amount,
		)
	case m.WalletID.Valid:
		// NewWalletJournalEntry takes walletID string (not *string).
		// The old repo had a bug passing &wid — corrected here.
		entry = entities.NewWalletJournalEntry(
			m.ID, m.JournalID, int(m.LineNumber),
			enums.DC(m.DC), m.WalletID.String, amount,
		)
	default:
		return nil, fmt.Errorf("entry %s: neither gl_account_id nor wallet_id is set", m.ID)
	}

	if m.Narration.Valid {
		entry.SetNarration(m.Narration.String)
	}

	// Restore balance snapshots (wallet entries only).
	before, err := PgNullableNumericToMoney(m.BalanceBefore, currency)
	if err != nil {
		return nil, fmt.Errorf("entry %s balance_before: %w", m.ID, err)
	}
	after, err := PgNullableNumericToMoney(m.BalanceAfter, currency)
	if err != nil {
		return nil, fmt.Errorf("entry %s balance_after: %w", m.ID, err)
	}
	if before != nil && after != nil {
		entry.SetBalances(*before, *after)
	}

	// Restore FX data for cross-currency entries.
	if m.BaseAmount.Valid {
		base, err := PgNumericToMoney(m.BaseAmount, currency)
		if err != nil {
			return nil, fmt.Errorf("entry %s base_amount: %w", m.ID, err)
		}
		rate, err := PgNumericToFloat64(m.FXRate)
		if err != nil {
			return nil, fmt.Errorf("entry %s fx_rate: %w", m.ID, err)
		}
		entry.SetFX(base, rate)
	}

	return entry, nil
}

func (r *PgxJournalRepository) GetGLAccount(
	ctx context.Context, code vo.GLCode,
) (*aggregates.GLAccountAggregate, error) {
	q := ChooseQuerier(ctx, r.pool)

	var m models.GLAccountModel
	err := q.QueryRow(ctx, `
        SELECT id, gl_code, name, description, parent_id, level,
               account_type, balance_type, currency_code,
               is_leaf, is_system, is_active,
               current_balance, last_posted_at, created_at, updated_at
        FROM ledger.gl_accounts
        WHERE gl_code = $1`, string(code),
	).Scan(
		&m.ID, &m.GLCode, &m.Name, &m.Description, &m.ParentID, &m.Level,
		&m.AccountType, &m.BalanceType, &m.CurrencyCode,
		&m.IsLeaf, &m.IsSystem, &m.IsActive,
		&m.CurrentBalance, &m.LastPostedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("GL GetAccount %s: %w", code, err)
	}

	// GL accounts may be currency-agnostic; default to NGN for balance math.
	currency := vo.NGN
	if m.CurrencyCode.Valid {
		currency = vo.CurrencyCode(m.CurrencyCode.String)
	}

	balance, err := PgNumericToMoney(m.CurrentBalance, currency)
	if err != nil {
		return nil, fmt.Errorf("GL %s current_balance: %w", code, err)
	}

	// NewGLAccount sets isActive=true and currentBalance=zero by default.
	// Use Restore* to overwrite with actual DB values.
	account := entities.NewGLAccount(
		m.ID, vo.GLCode(m.GLCode), m.Name,
		enums.GLAccountType(m.AccountType),
		int(m.Level),
		m.IsLeaf, m.IsSystem,
		currency,
	)
	account.RestoreBalanceType(enums.BalanceType(m.BalanceType))
	account.RestoreCurrentBalance(balance)
	account.RestoreIsActive(m.IsActive)
	account.RestoreTimestamps(m.CreatedAt, m.UpdatedAt)
	if m.LastPostedAt.Valid {
		t := m.LastPostedAt.Time
		account.RestoreLastPostedAt(&t)
	}

	return aggregates.NewGLAccountAggregate(m.ID, account), nil
}

func (r *PgxJournalRepository) SaveGLAccount(
	ctx context.Context, gl *aggregates.GLAccountAggregate,
) error {
	q := ChooseQuerier(ctx, r.pool)
	_, err := q.Exec(ctx, `
        UPDATE ledger.gl_accounts
        SET current_balance = $1, is_active = $2, updated_at = NOW()
        WHERE id = $3`,
		MoneyToPgNumeric(gl.Account().CurrentBalance()),
		gl.Account().IsActive(),
		gl.ID(),
	)
	if err != nil {
		return fmt.Errorf("GL SaveGLAccount %s: %w", gl.ID(), err)
	}
	return nil
}
