package handler

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/shared"
)

// ProcessLocalDisbursementWebhookHandler processes Monnify's async callback
// for outbound NIP/local transfers.
//
// Success path — clears suspense, confirms outflow:
//
//	DR 2910 Payment Suspense  (GL entry — clear what was parked at initiation)
//	CR 1110 NGN Settlement    (GL entry — confirms money left Monnify account)
//	Both are GL entries — no wallet balance changes, empty wallets map to Post().
//
// Failure path — reverses the debit, restores customer balance:
//
//	DR 2910 Payment Suspense  (GL entry — clear liability)
//	CR customer wallet        (wallet entry — Post() calls ApplyCredit)
//	Pass sourceWallet to Post() so ApplyCredit fires automatically.
type ProcessLocalDisbursementWebhookHandler struct {
	bankingProvider appcontracts.BankingProvider
	providerRepo    repository.ProviderRepository
	paymentRepo     repository.PaymentRepository
	walletRepo      repository.WalletRepository
	journalRepo     repository.JournalRepository
	uow             appcontracts.UnitOfWork
	publisher       appcontracts.EventPublisher
}

func NewProcessLocalDisbursementWebhookHandler(
	bp appcontracts.BankingProvider,
	providerRepo repository.ProviderRepository,
	paymentRepo repository.PaymentRepository,
	walletRepo repository.WalletRepository,
	journalRepo repository.JournalRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
) *ProcessLocalDisbursementWebhookHandler {
	return &ProcessLocalDisbursementWebhookHandler{
		bankingProvider: bp,
		providerRepo:    providerRepo,
		paymentRepo:     paymentRepo,
		walletRepo:      walletRepo,
		journalRepo:     journalRepo,
		uow:             uow,
		publisher:       publisher,
	}
}

func (h *ProcessLocalDisbursementWebhookHandler) Handle(
	ctx context.Context,
	in command.DisbursementWebhookInput,
) error {
	// 1. Load provider for its ID
	provider, err := h.providerRepo.GetActiveByCode(ctx, in.ProviderCode)
	if err != nil {
		return fmt.Errorf("disbursement webhook: load provider: %w", err)
	}

	// 2. Parse and verify signature — only the adapter knows the wire format
	result, err := h.bankingProvider.ParseDisbursementWebhook(in.Payload, in.Signature)
	if err != nil {
		return fmt.Errorf("disbursement webhook: parse: %w", err)
	}

	// 3. Idempotency — UNIQUE(provider_id, event_id) guards the DB
	exists, err := h.providerRepo.WebhookExistsByEventID(ctx, provider.ID(), result.Reference)
	if err != nil {
		return fmt.Errorf("disbursement webhook: idempotency check: %w", err)
	}
	if exists {
		return nil // already processed — return 200 to Monnify
	}

	// 4. Load the payment by the reference we sent to Monnify at initiation
	payment, err := h.paymentRepo.GetByExternalRef(ctx, result.Reference)
	if err != nil {
		return fmt.Errorf("disbursement webhook: load payment for ref %q: %w",
			result.Reference, err)
	}

	// 5. Guard — already in terminal state (double delivery after crash recovery)
	if payment.Status().IsFinal() {
		return nil
	}

	// 6. Build audit entity — stored regardless of outcome
	webhookID := uuid.NewString()
	webhook := entities.NewProviderWebhook(
		webhookID,
		provider.ID(),
		result.EventType,
		result.Reference, // our reference used as event_id for idempotency
		map[string]any{"raw": string(in.Payload)},
	)

	if result.Status == enums.ProviderTransferSuccess {
		return h.handleSuccess(ctx, provider, payment, webhook, result)
	}
	return h.handleFailure(ctx, provider, payment, webhook, result)
}

// ── SUCCESS ───────────────────────────────────────────────────────────────────
// DR 2910  Payment Suspense  (clear what was parked at initiation)
// CR 1110  NGN Settlement    (confirms money left Monnify settlement account)
//
// Both entries are GL-only — no wallet balance changes here.
// The wallet was already debited at initiation when the outbound journal posted.

func (h *ProcessLocalDisbursementWebhookHandler) handleSuccess(
	ctx context.Context,
	provider *aggregates.Provider,
	payment *aggregates.Payment,
	webhook *entities.ProviderWebhook,
	result *appcontracts.DisbursementWebhookResult,
) error {
	totalDebit := payment.TotalDebitAmount()

	journalID := uuid.NewString()
	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		fmt.Sprintf("NIP clearing %s: disbursement confirmed", payment.PaymentRef()),
		"payment_clearing",
		shared.StrPtr(payment.ID()),
		payment.Currency(),
		payment.ValueDate(),
		nil,
	)

	// DR suspense GL — clears the liability created at initiation
	dr := entities.NewGLEntry(uuid.NewString(), journalID, 1,
		enums.Debit, vo.GLPaymentSuspense, totalDebit)
	dr.SetNarration("clear NIP suspense: " + string(payment.PaymentRef()))

	// CR settlement GL — confirms outflow from provider settlement account
	cr := entities.NewGLEntry(uuid.NewString(), journalID, 2,
		enums.Credit, vo.GLNGNSettlement, totalDebit)
	cr.SetNarration("NIP settlement outflow: " + string(payment.PaymentRef()))

	if err := journal.AddEntry(*dr); err != nil {
		return fmt.Errorf("success: add dr entry: %w", err)
	}
	if err := journal.AddEntry(*cr); err != nil {
		return fmt.Errorf("success: add cr entry: %w", err)
	}

	if err := payment.Complete(journalID, result.ProviderRef); err != nil {
		return fmt.Errorf("success: complete payment: %w", err)
	}

	paymentID := payment.ID()
	webhook.MarkProcessed(&paymentID, nil)

	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// GL-only journal — empty wallets map, no ApplyDebit/ApplyCredit needed
		if err := journal.Post(nil, map[string]*aggregates.Wallet{}); err != nil {
			return fmt.Errorf("success: post journal: %w", err)
		}
		if err := h.providerRepo.SaveWebhook(txCtx, webhook); err != nil {
			return fmt.Errorf("success: save webhook: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("success: save journal: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("success: save payment: %w", err)
		}
		// No walletRepo.Save — wallet balance not changing on success path
		events := payment.PullEvents()
		events = append(events, provider.PullEvents()...)
		return h.publisher.Publish(txCtx, events, nil)
	})
}

// ── FAILURE ───────────────────────────────────────────────────────────────────
// DR 2910  Payment Suspense  (GL entry — clear liability)
// CR customer wallet         (wallet entry — Post() calls ApplyCredit to restore balance)
//
// Pass sourceWallet in the wallets map so Post() can call ApplyCredit.
// walletRepo.Save persists the restored available_balance.

func (h *ProcessLocalDisbursementWebhookHandler) handleFailure(
	ctx context.Context,
	provider *aggregates.Provider,
	payment *aggregates.Payment,
	webhook *entities.ProviderWebhook,
	result *appcontracts.DisbursementWebhookResult,
) error {
	// Load the source wallet so we can restore its balance
	sourceWallet, err := h.walletRepo.GetByID(ctx, *payment.DebitWalletID())
	if err != nil {
		return fmt.Errorf("failure: load source wallet: %w", err)
	}

	totalDebit := payment.TotalDebitAmount()

	journalID := uuid.NewString()
	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		fmt.Sprintf("NIP reversal %s: provider failure", payment.PaymentRef()),
		"payment_reversal",
		shared.StrPtr(payment.ID()),
		payment.Currency(),
		payment.ValueDate(),
		nil,
	)

	// DR suspense GL — clear the liability created at initiation
	dr := entities.NewGLEntry(uuid.NewString(), journalID, 1,
		enums.Debit, vo.GLPaymentSuspense, totalDebit)
	dr.SetNarration("REVERSAL: clear suspense — " + result.Comment)

	// CR customer wallet — wallet entry: Post() calls ApplyCredit to restore balance
	cr := entities.NewWalletJournalEntry(uuid.NewString(), journalID, 2,
		enums.Credit,
		sourceWallet.ID(), // wallet_id — Post() calls ApplyCredit on this wallet
		totalDebit)
	cr.SetNarration("REVERSAL: restore customer wallet — " + result.Comment)

	if err := journal.AddEntry(*dr); err != nil {
		return fmt.Errorf("failure: add dr entry: %w", err)
	}
	if err := journal.AddEntry(*cr); err != nil {
		return fmt.Errorf("failure: add cr entry: %w", err)
	}

	failReason := result.Comment
	if failReason == "" {
		failReason = "provider rejected transfer"
	}
	if err := payment.Fail(failReason); err != nil {
		return fmt.Errorf("failure: fail payment: %w", err)
	}

	paymentID := payment.ID()
	webhook.MarkProcessed(&paymentID, nil)

	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Pass sourceWallet so Post() can call ApplyCredit on it
		walletMap := map[string]*aggregates.Wallet{
			sourceWallet.ID(): sourceWallet,
		}
		if err := journal.Post(nil, walletMap); err != nil {
			return fmt.Errorf("failure: post journal: %w", err)
		}
		if err := h.providerRepo.SaveWebhook(txCtx, webhook); err != nil {
			return fmt.Errorf("failure: save webhook: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("failure: save journal: %w", err)
		}
		// Save wallet — carries restored available_balance from ApplyCredit in Post()
		if err := h.walletRepo.Save(txCtx, sourceWallet); err != nil {
			return fmt.Errorf("failure: save wallet: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("failure: save payment: %w", err)
		}
		events := payment.PullEvents()
		events = append(events, sourceWallet.PullEvents()...)
		events = append(events, provider.PullEvents()...)
		return h.publisher.Publish(txCtx, events, nil)
	})
}
