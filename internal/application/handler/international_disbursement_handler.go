package handler

/*import (
	"context"
	"fmt"

	"github.com/google/uuid"

	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	svc "github.com/victorotene80/core_banking/internal/domain/services"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/shared"
)

// ProcessInternationalDisbursementWebhookHandler processes the async payout
// result for an international (cross-border) transfer.
//
// This is separate from ProcessLocalDisbursementWebhookHandler because:
//   - International transfers have two journals (source + dest currency).
//   - Failure requires InternationalTransferService.Reverse() to unwind both.
//   - Success simply completes the payment — the dest journal was already
//     posted at initiation so no further GL entries are needed.
//
// Success path (GL-only — no wallet changes):
//
//	Payment transitions to completed.
//	No new journal — both journals were posted at initiation.
//
// Failure path:
//
//	Source reversal journal (source currency):
//	  DR Source Suspense GL    NetSource   (GL entry)
//	  DR Fee Income GL         Fee         (GL entry)
//	  CR Customer Wallet       GrossDebit  (wallet entry → Post() calls ApplyCredit)
//
//	Dest reversal journal (dest currency):
//	  DR Dest Settlement GL    CreditAmount  (GL entry)
//	  CR Dest Suspense GL      CreditAmount  (GL entry)
//
//	Pass sourceWallet to sourceRevJournal.Post() — ApplyCredit fires automatically.
//	Pass empty map to destRevJournal.Post() — GL-only.
type ProcessInternationalDisbursementWebhookHandler struct {
	bankingProvider appcontracts.BankingProvider
	providerRepo    repository.ProviderRepository
	paymentRepo     repository.PaymentRepository
	walletRepo      repository.WalletRepository
	journalRepo     repository.JournalRepository
	intlTxRepo      repository.InternationalTransferRepository
	corridorRepo    repository.TreasuryCorridorRepository
	corridorFeeRepo repository.CorridorFeeRepository
	uow             appcontracts.UnitOfWork
	publisher       appcontracts.EventPublisher
	intlSvc         *svc.InternationalTransferService
}

func NewProcessInternationalDisbursementWebhookHandler(
	bp appcontracts.BankingProvider,
	providerRepo repository.ProviderRepository,
	paymentRepo repository.PaymentRepository,
	walletRepo repository.WalletRepository,
	journalRepo repository.JournalRepository,
	intlTxRepo repository.InternationalTransferRepository,
	corridorRepo repository.TreasuryCorridorRepository,
	corridorFeeRepo repository.CorridorFeeRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
) *ProcessInternationalDisbursementWebhookHandler {
	return &ProcessInternationalDisbursementWebhookHandler{
		bankingProvider: bp,
		providerRepo:    providerRepo,
		paymentRepo:     paymentRepo,
		walletRepo:      walletRepo,
		journalRepo:     journalRepo,
		intlTxRepo:      intlTxRepo,
		corridorRepo:    corridorRepo,
		corridorFeeRepo: corridorFeeRepo,
		uow:             uow,
		publisher:       publisher,
		intlSvc:         svc.NewInternationalTransferService(),
	}
}

type IntlDisbursementWebhookInput struct {
	ProviderCode string
	Payload      []byte
	Signature    string
}

func (h *ProcessInternationalDisbursementWebhookHandler) Handle(
	ctx context.Context,
	in IntlDisbursementWebhookInput,
) error {
	// 1. Load provider
	provider, err := h.providerRepo.GetActiveByCode(ctx, in.ProviderCode)
	if err != nil {
		return fmt.Errorf("intl disbursement webhook: load provider: %w", err)
	}

	// 2. Parse and verify signature
	result, err := h.bankingProvider.ParseDisbursementWebhook(in.Payload, in.Signature)
	if err != nil {
		return fmt.Errorf("intl disbursement webhook: parse: %w", err)
	}

	// 3. Idempotency
	exists, err := h.providerRepo.WebhookExistsByEventID(ctx, provider.ID(), result.Reference)
	if err != nil {
		return fmt.Errorf("intl disbursement webhook: idempotency check: %w", err)
	}
	if exists {
		return nil
	}

	// 4. Load payment by the reference we sent to provider
	payment, err := h.paymentRepo.GetByExternalRef(ctx, result.Reference)
	if err != nil {
		return fmt.Errorf("intl disbursement webhook: load payment for ref %q: %w",
			result.Reference, err)
	}
	if payment.Status().IsFinal() {
		return nil
	}

	// 5. Load the InternationalTransfer entity — holds journal IDs and amounts
	intlTransfer, err := h.intlTxRepo.GetByPaymentID(ctx, payment.ID())
	if err != nil {
		return fmt.Errorf("intl disbursement webhook: load intl transfer: %w", err)
	}

	// 6. Build audit entity
	webhookID := uuid.NewString()
	webhook := entities.NewProviderWebhook(
		webhookID,
		provider.ID(),
		result.EventType,
		result.Reference,
		map[string]any{"raw": string(in.Payload)},
	)

	if result.Status == enums.ProviderTransferSuccess {
		return h.handleSuccess(ctx, provider, payment, intlTransfer, webhook, result)
	}
	return h.handleFailure(ctx, provider, payment, intlTransfer, webhook, result)
}

// ── SUCCESS ───────────────────────────────────────────────────────────────────
// The dest journal was already posted at initiation (DR dest suspense / CR dest settlement).
// On success we only need to complete the payment — no new journals required.

func (h *ProcessInternationalDisbursementWebhookHandler) handleSuccess(
	ctx context.Context,
	provider *aggregates.Provider,
	payment *aggregates.Payment,
	intlTransfer repository.InternationalTransferRecord,
	webhook *entities.ProviderWebhook,
	result *appcontracts.DisbursementWebhookResult,
) error {
	// Complete the payment using the dest journal ID recorded at initiation
	if err := payment.Complete(intlTransfer.DestJournalID(), result.ProviderRef); err != nil {
		return fmt.Errorf("intl disbursement success: complete payment: %w", err)
	}

	paymentID := payment.ID()
	webhook.MarkProcessed(&paymentID, nil)

	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := h.providerRepo.SaveWebhook(txCtx, webhook); err != nil {
			return fmt.Errorf("intl disbursement success: save webhook: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("intl disbursement success: save payment: %w", err)
		}
		events := payment.PullEvents()
		events = append(events, provider.PullEvents()...)
		return h.publisher.Publish(txCtx, events, nil)
	})
}

// ── FAILURE ───────────────────────────────────────────────────────────────────
// Unwinds both source and dest journals via InternationalTransferService.Reverse().
//
// Source reversal entries:
//   [0] DR Source Suspense GL  NetSource  (GL entry)
//   [1] DR Fee Income GL       Fee        (GL entry)
//   [2] CR Customer Wallet     Gross      (wallet entry → Post() calls ApplyCredit)
//
// Dest reversal entries:
//   [0] DR Dest Settlement GL  CreditAmount  (GL entry)
//   [1] CR Dest Suspense GL    CreditAmount  (GL entry)

func (h *ProcessInternationalDisbursementWebhookHandler) handleFailure(
	ctx context.Context,
	provider *aggregates.Provider,
	payment *aggregates.Payment,
	intlTransfer repository.InternationalTransferRecord,
	webhook *entities.ProviderWebhook,
	result *appcontracts.DisbursementWebhookResult,
) error {
	// Load source wallet so ApplyCredit can be called via Post()
	sourceWallet, err := h.walletRepo.GetByID(ctx, *payment.DebitWalletID())
	if err != nil {
		return fmt.Errorf("intl disbursement failure: load source wallet: %w", err)
	}

	// Load the original journals so Reverse() can mark them reversed
	origSourceJournal, err := h.journalRepo.GetByID(ctx, intlTransfer.SourceJournalID())
	if err != nil {
		return fmt.Errorf("intl disbursement failure: load source journal: %w", err)
	}
	origDestJournal, err := h.journalRepo.GetByID(ctx, intlTransfer.DestJournalID())
	if err != nil {
		return fmt.Errorf("intl disbursement failure: load dest journal: %w", err)
	}

	// Load corridor to get the GL codes used at initiation
	corridor, err := h.corridorRepo.GetByID(ctx, intlTransfer.CorridorID())
	if err != nil {
		return fmt.Errorf("intl disbursement failure: load corridor: %w", err)
	}

	// Load fee rule for the fee income GL code
	feeRule, err := h.corridorFeeRepo.GetActiveByCorridorID(ctx, intlTransfer.CorridorID())
	if err != nil {
		return fmt.Errorf("intl disbursement failure: load fee rule: %w", err)
	}

	// Build two reversal journal shells
	sourceRevID := uuid.NewString()
	sourceRevJournal := aggregates.NewJournalAggregate(
		sourceRevID,
		vo.NewJournalRef(),
		fmt.Sprintf("REVERSAL source: %s — %s", payment.PaymentRef(), result.Comment),
		"international_transfer_reversal",
		shared.StrPtr(payment.ID()),
		sourceWallet.Currency(),
		payment.ValueDate(),
		nil,
	)

	destRevID := uuid.NewString()
	destRevJournal := aggregates.NewJournalAggregate(
		destRevID,
		vo.NewJournalRef(),
		fmt.Sprintf("REVERSAL dest: %s — %s", payment.PaymentRef(), result.Comment),
		"international_transfer_reversal",
		shared.StrPtr(payment.ID()),
		*payment.CreditCurrency(),
		payment.ValueDate(),
		nil,
	)

	// Reconstruct the original result from stored values
	originalResult := &svc.IntlTransferResult{
		GrossDebitMinor: intlTransfer.GrossDebitMinor(),
		FeeMinor:        intlTransfer.FeeMinor(),
		NetSourceMinor:  intlTransfer.NetSourceMinor(),
		CreditMinor:     intlTransfer.CreditMinor(),
		AppliedFXRate:   intlTransfer.AppliedFXRate(),
	}

	// Reverse() builds all journal entries.
	// Source reversal entry [2] is a NewWalletJournalEntry — Post() calls ApplyCredit.
	// NOTE: Reverse() does NOT call ApplyCredit directly — Post() handles it.
	failReason := result.Comment
	if failReason == "" {
		failReason = "provider rejected international transfer"
	}

	if err := h.intlSvc.Reverse(
		originalResult,
		sourceWallet,
		payment,
		origSourceJournal,
		origDestJournal,
		sourceRevJournal,
		destRevJournal,
		[3]string{uuid.NewString(), uuid.NewString(), uuid.NewString()},
		[2]string{uuid.NewString(), uuid.NewString()},
		corridor.SourceSuspenseGL(),
		corridor.DestSuspenseGL(),
		corridor.DestSettlementGL(),
		feeRule.FeeIncomeGL(),
		failReason,
		nil,
	); err != nil {
		return fmt.Errorf("intl disbursement failure: reverse: %w", err)
	}

	paymentID := payment.ID()
	webhook.MarkProcessed(&paymentID, nil)

	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Source reversal: wallet entry present → pass sourceWallet for ApplyCredit
		sourceWallets := map[string]*aggregates.Wallet{
			sourceWallet.ID(): sourceWallet,
		}
		if err := sourceRevJournal.Post(nil, sourceWallets); err != nil {
			return fmt.Errorf("intl reversal: post source journal: %w", err)
		}

		// Dest reversal: GL-only → empty wallets map
		if err := destRevJournal.Post(nil, map[string]*aggregates.Wallet{}); err != nil {
			return fmt.Errorf("intl reversal: post dest journal: %w", err)
		}

		if err := h.providerRepo.SaveWebhook(txCtx, webhook); err != nil {
			return fmt.Errorf("intl reversal: save webhook: %w", err)
		}
		// Save reversal journals
		if err := h.journalRepo.Save(txCtx, sourceRevJournal); err != nil {
			return fmt.Errorf("intl reversal: save source reversal journal: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, destRevJournal); err != nil {
			return fmt.Errorf("intl reversal: save dest reversal journal: %w", err)
		}
		// Save original journals — status changed to reversed by Reverse()
		if err := h.journalRepo.Save(txCtx, origSourceJournal); err != nil {
			return fmt.Errorf("intl reversal: update original source journal: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, origDestJournal); err != nil {
			return fmt.Errorf("intl reversal: update original dest journal: %w", err)
		}
		// Save wallet — carries restored available_balance from ApplyCredit in Post()
		if err := h.walletRepo.Save(txCtx, sourceWallet); err != nil {
			return fmt.Errorf("intl reversal: save source wallet: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("intl reversal: save payment: %w", err)
		}

		events := payment.PullEvents()
		events = append(events, sourceWallet.PullEvents()...)
		events = append(events, provider.PullEvents()...)
		return h.publisher.Publish(txCtx, events, nil)
	})
}*/
