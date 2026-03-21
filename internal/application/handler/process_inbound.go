package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// ProcessInboundHandler processes inbound deposits from Monnify.
//
// Balance update path (trigger-free):
//   - Credit entry is NewWalletJournalEntry (wallet_id set).
//   - Journal.Post(postedBy, wallets) calls ApplyCredit automatically.
//   - No explicit ApplyCredit call anywhere.
//   - walletRepo.Save persists the updated available_balance.
type ProcessInboundHandler struct {
	walletRepo  repository.WalletRepository
	paymentRepo repository.PaymentRepository
	journalRepo repository.JournalRepository
	uow         appcontracts.UnitOfWork
	publisher   appcontracts.EventPublisher
}

func NewProcessInboundHandler(
	walletRepo repository.WalletRepository,
	paymentRepo repository.PaymentRepository,
	journalRepo repository.JournalRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
) *ProcessInboundHandler {
	return &ProcessInboundHandler{
		walletRepo:  walletRepo,
		paymentRepo: paymentRepo,
		journalRepo: journalRepo,
		uow:         uow,
		publisher:   publisher,
	}
}

// HandleCollection processes an inbound deposit.
// Monnify fires SUCCESSFUL_TRANSACTION when a customer pays into their
// virtual account. We credit their wallet and record the journal entry.
func (h *ProcessInboundHandler) HandleCollection(
	ctx context.Context,
	cmd command.ProcessCollectionWebhook,
) error {
	result := cmd.Result

	// 1. Idempotency — Monnify can fire the same webhook more than once.
	exists, err := h.paymentRepo.ExistsByExternalRef(ctx, result.TransactionRef)
	if err != nil {
		return fmt.Errorf("process collection: idempotency check: %w", err)
	}
	if exists {
		return nil
	}

	// 2. Find the wallet that owns this virtual account.
	//    wallet.virtual_accounts.provider_ref stores the accountReference
	//    returned when the reserved account was created.
	wallet, err := h.walletRepo.GetByVirtualAccountRef(ctx, result.AccountReference)
	if err != nil {
		return fmt.Errorf("process collection: resolve wallet for ref %q: %w",
			result.AccountReference, err)
	}

	// 3. Build the credited amount.
	amount, err := vo.NewMoneyFromMinor(result.AmountMinor, result.Currency)
	if err != nil {
		return fmt.Errorf("process collection: construct amount: %w", err)
	}

	// 4. Guard credit — enforces KYC balance cap.
	if err := wallet.GuardCredit(amount); err != nil {
		return fmt.Errorf("process collection: credit guard failed for wallet %s: %w",
			wallet.WalletNumber(), err)
	}

	// 5. Build the payment record.
	paymentID := uuid.NewString()
	paymentRef := vo.NewPaymentRef()
	zero := vo.ZeroMoney(result.Currency)
	walletID := wallet.ID()

	payment := aggregates.NewPaymentAggregate(
		paymentID,
		paymentRef,
		enums.DirectionInbound,
		cmd.ChannelID,
		result.Currency,
		amount,
		zero,
		zero,
		amount,
	)
	payment.SetWallets(nil, &walletID)
	payment.SetCustomer(wallet.CustomerID())
	payment.SetNarration(fmt.Sprintf(
		"Inbound deposit via virtual account %s", result.AccountNumber,
	))
	payment.SetExternalRef(result.TransactionRef)

	// 6. Build the double-entry journal.
	//
	//   DR 1110  NGN Settlement Account  ← GL entry (asset up — cash at Monnify)
	//   CR wallet                         ← wallet entry → Post() calls ApplyCredit

	journalID := uuid.NewString()
	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		fmt.Sprintf("Inbound deposit — %s", result.TransactionRef),
		"payment",
		&paymentID,
		result.Currency,
		time.Now().UTC(),
		nil,
	)

	// DR settlement GL — GL entry, no wallet balance change
	drSettlement := entities.NewGLEntry(
		uuid.NewString(), journalID, 1,
		enums.Debit,
		vo.GLNGNSettlement,
		amount,
	)
	drSettlement.SetNarration(
		fmt.Sprintf("Monnify inbound: %s", result.TransactionRef),
	)

	// CR wallet — wallet entry: Post() calls ApplyCredit
	crWallet := entities.NewWalletJournalEntry(
		uuid.NewString(), journalID, 2,
		enums.Credit,
		walletID, // wallet_id — Post() uses this to call ApplyCredit
		amount,
	)
	crWallet.SetNarration(fmt.Sprintf(
		"Customer deposit from %s/%s", result.BankCode, result.AccountNumber,
	))

	if err := journal.AddEntry(*drSettlement); err != nil {
		return fmt.Errorf("process collection: add debit entry: %w", err)
	}
	if err := journal.AddEntry(*crWallet); err != nil {
		return fmt.Errorf("process collection: add credit entry: %w", err)
	}

	// 7. Persist everything atomically.
	// Post() is called INSIDE the transaction.
	// wallet entry in crWallet triggers ApplyCredit on the wallet aggregate.

	return h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Pass wallet so Post() can call ApplyCredit on it
		walletMap := map[string]*aggregates.Wallet{
			wallet.ID(): wallet,
		}
		if err := journal.Post(nil, walletMap); err != nil {
			return fmt.Errorf("post inbound journal: %w", err)
		}

		// Two-step transition: initiated → pending → completed.
		// Inbound has no async phase so we move through both immediately.
		if err := payment.Transition(
			vo.PayPending,
			"inbound received from Monnify",
			nil,
			uuid.NewString(),
		); err != nil {
			return fmt.Errorf("transition inbound payment to pending: %w", err)
		}
		if err := payment.Transition(
			vo.PayCompleted,
			"inbound collection confirmed by Monnify",
			nil,
			uuid.NewString(),
		); err != nil {
			return fmt.Errorf("transition inbound payment to completed: %w", err)
		}

		payment.LinkJournal(journalID)

		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("save inbound journal: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("save inbound payment: %w", err)
		}
		// Save wallet — carries updated available_balance from ApplyCredit in Post()
		if err := h.walletRepo.Save(txCtx, wallet); err != nil {
			return fmt.Errorf("save wallet after inbound credit: %w", err)
		}

		allEvents := payment.PullEvents()
		allEvents = append(allEvents, wallet.PullEvents()...)
		return h.publisher.Publish(txCtx, allEvents, map[string]string{
			"payment_id": paymentID,
			"type":       "inbound_collection",
		})
	})
}