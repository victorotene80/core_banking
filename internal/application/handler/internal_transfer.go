package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/application/dto"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	svc "github.com/victorotene80/core_banking/internal/domain/services"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// InitiateInternalTransferHandler handles wallet-to-wallet transfers within
// the same system.
//
// Balance update path (trigger-free):
//   - TransferService.Execute builds the journal with NewWalletJournalEntry
//     for both the debit (source) and credit (dest) entries.
//   - Journal.Post(postedBy, wallets) calls ApplyDebit on source and
//     ApplyCredit on dest automatically.
//   - No explicit ApplyDebit/ApplyCredit calls in this handler.
//   - Both walletRepo.Save calls persist the updated balances.
type InitiateInternalTransferHandler struct {
	customerRepo repository.CustomerRepository
	walletRepo   repository.WalletRepository
	paymentRepo  repository.PaymentRepository
	journalRepo  repository.JournalRepository
	feeRepo      repository.FeeRuleRepository
	uow          appcontracts.UnitOfWork
	publisher    appcontracts.EventPublisher
	transferSvc  *svc.TransferService
}

func NewInitiateInternalTransferHandler(
	customerRepo repository.CustomerRepository,
	walletRepo repository.WalletRepository,
	paymentRepo repository.PaymentRepository,
	journalRepo repository.JournalRepository,
	feeRepo repository.FeeRuleRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
) *InitiateInternalTransferHandler {
	return &InitiateInternalTransferHandler{
		customerRepo: customerRepo,
		walletRepo:   walletRepo,
		paymentRepo:  paymentRepo,
		journalRepo:  journalRepo,
		feeRepo:      feeRepo,
		uow:          uow,
		publisher:    publisher,
		transferSvc:  svc.NewTransferService(),
	}
}

func (h *InitiateInternalTransferHandler) Handle(
	ctx context.Context,
	cmd command.InitiateInternalTransfer,
) (dto.InitiateTransferResult, error) {
	zero := dto.InitiateTransferResult{}

	if cmd.CreditWalletID == "" {
		return zero, fmt.Errorf("internal transfer requires CreditWalletID")
	}

	currency, err := vo.NewCurrencyCode(cmd.Currency)
	if err != nil {
		return zero, err
	}

	// ── 1. Customer eligibility (read-only, outside tx) ──────────────────────
	customer, err := h.customerRepo.GetByID(ctx, cmd.CustomerID)
	if err != nil {
		return zero, fmt.Errorf("load customer: %w", err)
	}
	if err := customer.CanTransact(); err != nil {
		return zero, fmt.Errorf("customer ineligible: %w", err)
	}

	// ── 2. Fee calculation (read-only, outside tx) ────────────────────────────
	// Load fee rule outside the transaction — it is config data, not a
	// row we need to lock, and loading it outside keeps the tx short.
	feeRule, err := h.feeRepo.GetActiveForEntryKind(ctx, string(enums.EntryTransfer), currency)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return zero, fmt.Errorf("load fee rule: %w", err)
	}

	amount, err := vo.NewMoneyFromMinor(cmd.AmountMinor, currency)
	if err != nil {
		return zero, fmt.Errorf("construct amount: %w", err)
	}

	var feeMinor int64
	if feeRule != nil {
		feeMinor = feeRule.Compute(cmd.AmountMinor)
	}

	feeMoney, err := vo.NewMoneyFromMinor(feeMinor, currency)
	if err != nil {
		return zero, fmt.Errorf("construct fee money: %w", err)
	}

	totalDebit, err := amount.Add(feeMoney)
	if err != nil {
		return zero, fmt.Errorf("compute total debit: %w", err)
	}

	// ── 3. Build payment aggregate (outside tx — no DB writes yet) ────────────
	paymentRef := vo.NewPaymentRef()
	payment := aggregates.NewPaymentAggregate(
		cmd.PaymentID,
		paymentRef,
		enums.DirectionOutbound,
		cmd.ChannelID,
		currency,
		amount,
		feeMoney,
		vo.ZeroMoney(currency),
		totalDebit,
	)
	payment.SetWallets(&cmd.DebitWalletID, &cmd.CreditWalletID)
	payment.SetCustomer(cmd.CustomerID)
	payment.SetNarration(cmd.Narration)
	payment.SetInitiationContext("", "INTERNAL", cmd.DeviceID, cmd.IPAddress)
	payment.RecordPINVerified()

	// ── 4. Journal shell (outside tx — no DB writes yet) ─────────────────────
	journalID := uuid.NewString()
	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		fmt.Sprintf(
			"Internal transfer %s: wallet %s → %s",
			paymentRef,
			cmd.DebitWalletID,
			cmd.CreditWalletID,
		),
		"payment",
		&cmd.PaymentID,
		currency,
		time.Now().UTC(),
		nil,
	)

	// ── 5. Atomic transaction ─────────────────────────────────────────────────
	// Everything that touches mutable state (wallet balances, journal entries,
	// payment status) lives inside the transaction boundary.
	//
	// Order inside the tx:
	//   a. Lock both wallet rows with SELECT FOR UPDATE (sorted by ID to prevent deadlock).
	//   b. Re-run guard checks against the now-authoritative, locked balances.
	//   c. Build journal entries using the locked balance snapshots.
	//   d. Post journal — calls ApplyDebit/ApplyCredit on in-memory aggregates.
	//   e. Persist everything.
	//   f. Publish outbox events (written in same tx, delivered at-least-once).

	if err := h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {

		// a. Lock rows — GetManyByIDForUpdate sorts IDs before locking (no deadlock).
		wallets, err := h.walletRepo.GetManyByIDForUpdate(txCtx, []string{
			cmd.DebitWalletID,
			cmd.CreditWalletID,
		})
		if err != nil {
			return fmt.Errorf("lock wallets: %w", err)
		}
		sourceWallet := wallets[cmd.DebitWalletID]
		destWallet := wallets[cmd.CreditWalletID]

		if sourceWallet.CustomerID() != cmd.CustomerID {
			return fmt.Errorf("source wallet does not belong to customer")
		}

		// b. Guard checks against locked, current balances.
		if err := sourceWallet.GuardDebit(totalDebit); err != nil {
			return fmt.Errorf("insufficient funds: %w", err)
		}
		if err := destWallet.GuardCredit(amount); err != nil {
			return fmt.Errorf("credit guard failed: %w", err)
		}

		// c. Build entries using the locked balance snapshots.
		//    TransferService.Execute also advances payment to PayProcessing —
		//    this is intentional: the transition happens under the lock.
		_, err = h.transferSvc.Execute(svc.TransferInput{
			Source:             sourceWallet,
			Destination:        destWallet,
			Payment:            payment,
			Journal:            journal,
			Amount:             amount,
			Narration:          cmd.Narration,
			EntryIDs:           [2]string{uuid.NewString(), uuid.NewString()},
			TransitionEventIDs: [2]string{uuid.NewString(), uuid.NewString()},
			InitiatedByUserID:  nil,
		})
		if err != nil {
			return fmt.Errorf("transfer service: %w", err)
		}

		// d. Post journal — ApplyDebit and ApplyCredit happen here.
		walletMap := map[string]*aggregates.Wallet{
			sourceWallet.ID(): sourceWallet,
			destWallet.ID():   destWallet,
		}
		if err := journal.Post(nil, walletMap); err != nil {
			return fmt.Errorf("post journal: %w", err)
		}

		// e. Complete the payment and persist everything.
		if err := payment.Complete(journal.ID(), ""); err != nil {
			return fmt.Errorf("complete payment: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("save payment: %w", err)
		}
		if err := h.walletRepo.Save(txCtx, sourceWallet); err != nil {
			return fmt.Errorf("save source wallet: %w", err)
		}
		if err := h.walletRepo.Save(txCtx, destWallet); err != nil {
			return fmt.Errorf("save dest wallet: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("save journal: %w", err)
		}

		// f. Publish domain events into the outbox (same transaction).
		allEvents := payment.PullEvents()
		allEvents = append(allEvents, sourceWallet.PullEvents()...)
		allEvents = append(allEvents, destWallet.PullEvents()...)
		return h.publisher.Publish(txCtx, allEvents, nil)

	}); err != nil {
		return zero, fmt.Errorf("transaction failed: %w", err)
	}

	return dto.InitiateTransferResult{
		PaymentID:   cmd.PaymentID,
		PaymentRef:  string(paymentRef),
		AmountMinor: cmd.AmountMinor,
		FeeMinor:    feeMinor,
		Status:      string(payment.Status()),
	}, nil
}
