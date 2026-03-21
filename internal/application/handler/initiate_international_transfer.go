package handler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application"
	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/application/dto"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	svc "github.com/victorotene80/core_banking/internal/domain/services"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	infraErrors "github.com/victorotene80/core_banking/internal/infrastructure"
)

// InitiateInternationalTransferHandler orchestrates the end-to-end domain logic
// for a cross-border transfer:
//
//  1. Validate customer and wallet eligibility.
//  2. Load the active corridor and its fee rule.
//  3. Compute fees via InternationalTransferService.CalculateFee.
//  4. Load and validate the FX rate from the quote cache.
//  5. Build the Payment aggregate and two journal shells.
//  6. Delegate to InternationalTransferService.Execute:
//     a) Build and balance the source journal (3 entries, source currency).
//     b) Build and balance the dest journal (2 entries, dest currency).
//     c) Apply the source wallet debit in memory.
//  7. Inside a single UnitOfWork transaction:
//     - Post both journals (domain balance check inside the transaction boundary)
//     - Persist payment, wallet, both journals, InternationalTransfer entity
//     - Call corridor.Accumulate + corridorRepo.Save (atomically updates running totals)
//     - Publish outbox events (triggers the disbursement worker)
type InitiateInternationalTransferHandler struct {
	customerRepo    repository.CustomerRepository
	walletRepo      repository.WalletRepository
	paymentRepo     repository.PaymentRepository
	journalRepo     repository.JournalRepository
	corridorFeeRepo repository.CorridorFeeRepository
	corridorRepo    repository.TreasuryCorridorRepository
	intlTxRepo      repository.InternationalTransferRepository
	uow             appcontracts.UnitOfWork
	publisher       appcontracts.EventPublisher
	fxCache         appcontracts.FXQuoteCache
	intlSvc         *svc.InternationalTransferService
}

func NewInitiateInternationalTransferHandler(
	customerRepo repository.CustomerRepository,
	walletRepo repository.WalletRepository,
	paymentRepo repository.PaymentRepository,
	journalRepo repository.JournalRepository,
	corridorFeeRepo repository.CorridorFeeRepository,
	corridorRepo repository.TreasuryCorridorRepository,
	intlTxRepo repository.InternationalTransferRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
	fxCache appcontracts.FXQuoteCache,
) *InitiateInternationalTransferHandler {
	return &InitiateInternationalTransferHandler{
		customerRepo:    customerRepo,
		walletRepo:      walletRepo,
		paymentRepo:     paymentRepo,
		journalRepo:     journalRepo,
		corridorFeeRepo: corridorFeeRepo,
		corridorRepo:    corridorRepo,
		intlTxRepo:      intlTxRepo,
		uow:             uow,
		publisher:       publisher,
		fxCache:         fxCache,
		intlSvc:         svc.NewInternationalTransferService(),
	}
}

func (h *InitiateInternationalTransferHandler) Handle(
	ctx context.Context,
	cmd command.InitiateInternationalTransfer,
) (dto.InitiateInternationalTransferResult, error) {
	zero := dto.InitiateInternationalTransferResult{}

	// ── 1. Customer eligibility (read-only, no lock needed) ──────────────────
	customer, err := h.customerRepo.GetByID(ctx, cmd.CustomerID)
	if err != nil {
		return zero, fmt.Errorf("load customer: %w", err)
	}
	if err := customer.CanTransact(); err != nil {
		return zero, fmt.Errorf("customer not eligible: %w", err)
	}

	// ── 2. Corridor (config data, no lock needed) ─────────────────────────────
	corridor, err := h.corridorRepo.GetActive(ctx, cmd.ProviderID, cmd.SourceCurrency, cmd.DestCurrency)
	if err != nil {
		return zero, fmt.Errorf("load corridor: %w", err)
	}

	// ── 3. Fee rule (config data, no lock needed) ─────────────────────────────
	feeRule, err := h.corridorFeeRepo.GetActive(ctx, cmd.SourceCurrency, cmd.DestCurrency, time.Now())
	if err != nil {
		if errors.Is(err, application.ErrNoCorridorFeeRule) {
			return zero, fmt.Errorf(
				"corridor %s→%s has no active fee rule",
				cmd.SourceCurrency, cmd.DestCurrency,
			)
		}
		return zero, fmt.Errorf("load corridor fee rule: %w", err)
	}

	// ── 4. FX quote ───────────────────────────────────────────────────────────
	rate, err := h.fxCache.GetQuote(ctx, cmd.FXQuoteID)
	if err != nil {
		if errors.Is(err, infraErrors.ErrCacheMiss) {
			return zero, fmt.Errorf(
				"fx quote %s has expired or does not exist — please re-fetch the rate",
				cmd.FXQuoteID,
			)
		}
		return zero, fmt.Errorf("load fx quote: %w", err)
	}

	// ── 5. Fee calculation (pure, no DB) ──────────────────────────────────────
	fee, err := h.intlSvc.CalculateFee(cmd.GrossAmountMinor, feeRule)
	if err != nil {
		return zero, fmt.Errorf("fee calculation: %w", err)
	}

	grossMoney, err := vo.NewMoneyFromMinor(cmd.GrossAmountMinor, cmd.SourceCurrency)
	if err != nil {
		return zero, fmt.Errorf("construct gross amount: %w", err)
	}
	feeMoney, err := vo.NewMoneyFromMinor(fee.TotalFeeMinor, cmd.SourceCurrency)
	if err != nil {
		return zero, fmt.Errorf("construct fee money: %w", err)
	}

	// ── 6. Payment aggregate (no DB writes yet) ───────────────────────────────
	paymentRef := vo.NewPaymentRef()
	payment := aggregates.NewPaymentAggregate(
		cmd.PaymentID,
		paymentRef,
		enums.DirectionOutbound,
		cmd.ChannelID,
		cmd.SourceCurrency,
		grossMoney,
		feeMoney,
		vo.ZeroMoney(cmd.SourceCurrency),
		grossMoney, // totalDebit = gross (fee is inside gross for intl)
	)
	payment.SetWallets(&cmd.SourceWalletID, nil)
	payment.SetCustomer(cmd.CustomerID)
	payment.SetBeneficiary(
		cmd.BeneficiaryName,
		cmd.BeneficiaryAccount,
		cmd.BeneficiaryBankCode,
		cmd.BeneficiaryBankName,
	)
	payment.SetNarration(cmd.Narration)
	payment.SetInitiationContext("", cmd.ChannelID, cmd.DeviceID, cmd.IPAddress)
	payment.RecordPINVerified()

	// ── 7. Journal shells (no DB writes yet) ──────────────────────────────────
	sourceJournalID := uuid.NewString()
	sourceJournal := aggregates.NewJournalAggregate(
		sourceJournalID,
		vo.NewJournalRef(),
		fmt.Sprintf("Intl transfer out %s: %s→%s", paymentRef, cmd.SourceCurrency, cmd.DestCurrency),
		"international_transfer",
		&cmd.PaymentID,
		cmd.SourceCurrency,
		time.Now().UTC(),
		nil,
	)

	destJournalID := uuid.NewString()
	destJournal := aggregates.NewJournalAggregate(
		destJournalID,
		vo.NewJournalRef(),
		fmt.Sprintf("Intl disbursement %s: %s payout", paymentRef, cmd.DestCurrency),
		"international_transfer_disbursement",
		&cmd.PaymentID,
		cmd.DestCurrency,
		time.Now().UTC(),
		nil,
	)

	var result *svc.IntlTransferResult
var intlTransfer *entities.InternationalTransfer

if err := h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {

    // Lock wallet — authoritative balance check
    sourceWallet, err := h.walletRepo.GetByIDForUpdate(txCtx, cmd.SourceWalletID)
    if err != nil {
        return fmt.Errorf("lock source wallet: %w", err)
    }
    if sourceWallet.CustomerID() != cmd.CustomerID {
        return fmt.Errorf("wallet does not belong to customer")
    }
    if sourceWallet.Currency() != cmd.SourceCurrency {
        return fmt.Errorf(
            "wallet currency %s does not match source currency %s",
            sourceWallet.Currency(), cmd.SourceCurrency,
        )
    }

    // Build entries + apply debit in memory (GuardDebit runs inside Execute)
    result, err = h.intlSvc.Execute(svc.IntlTransferInput{
        SourceWallet:     sourceWallet,
        Payment:          payment,
        SourceJournal:    sourceJournal,
        DestJournal:      destJournal,
        Rate:             rate,
        GrossDebitAmount: grossMoney,
        Fee:              fee,
        SourceSuspenseGL: corridor.SourceSuspenseGL(),
        DestSuspenseGL:   corridor.DestSuspenseGL(),
        DestSettlementGL: corridor.DestSettlementGL(),
        FeeIncomeGL:      feeRule.FeeIncomeGL(),
        SourceEntryIDs:   [3]string{uuid.NewString(), uuid.NewString(), uuid.NewString()},
        DestEntryIDs:     [2]string{uuid.NewString(), uuid.NewString()},
        Narration:        cmd.Narration,
    })
    if err != nil {
        return fmt.Errorf("domain service: %w", err)
    }

    // FIX 5 — stamp cross-currency details on payment before Save
    creditMoney, err := vo.NewMoneyFromMinor(result.CreditMinor, cmd.DestCurrency)
    if err != nil {
        return fmt.Errorf("construct credit money for payment: %w", err)
    }
    payment.SetCrossCurrency(cmd.DestCurrency, result.AppliedFXRate, creditMoney)

    // Post journals
    sourceWallets := map[string]*aggregates.Wallet{sourceWallet.ID(): sourceWallet}
    if err := sourceJournal.Post(nil, sourceWallets); err != nil {
        return fmt.Errorf("post source journal: %w", err)
    }
    if err := destJournal.Post(nil, map[string]*aggregates.Wallet{}); err != nil {
        return fmt.Errorf("post dest journal: %w", err)
    }

    // Build InternationalTransfer entity
    intlTransfer = entities.NewInternationalTransfer(
        uuid.NewString(), cmd.PaymentID, corridor.ID(),
        sourceJournalID, cmd.SourceCurrency,
        result.GrossDebitMinor, result.FeeMinor, result.SpreadMinor, result.NetSourceMinor,
        destJournalID, cmd.DestCurrency,
        result.CreditMinor, result.AppliedFXRate,
    )

    // Persist
    if err := h.paymentRepo.Save(txCtx, payment); err != nil {
        return fmt.Errorf("save payment: %w", err)
    }
    if err := h.walletRepo.Save(txCtx, sourceWallet); err != nil {
        return fmt.Errorf("save source wallet: %w", err)
    }
    if err := h.journalRepo.Save(txCtx, sourceJournal); err != nil {
        return fmt.Errorf("save source journal: %w", err)
    }
    if err := h.journalRepo.Save(txCtx, destJournal); err != nil {
        return fmt.Errorf("save dest journal: %w", err)
    }
    if err := h.intlTxRepo.Save(txCtx, intlTransfer); err != nil {
        return fmt.Errorf("save intl transfer: %w", err)
    }

    // FIX 6 — lock corridor before accumulating to prevent counter races
    lockedCorridor, err := h.corridorRepo.GetByIDForUpdate(txCtx, corridor.ID())
    if err != nil {
        return fmt.Errorf("lock corridor for accumulation: %w", err)
    }
    lockedCorridor.Accumulate(result.NetSourceMinor, result.CreditMinor)
    if err := h.corridorRepo.Save(txCtx, lockedCorridor); err != nil {
        return fmt.Errorf("save corridor accumulation: %w", err)
    }

    // Consume the FX quote
    _ = h.fxCache.InvalidateQuote(txCtx, cmd.FXQuoteID)

    // Publish outbox events
    allEvents := payment.PullEvents()
    allEvents = append(allEvents, sourceWallet.PullEvents()...)
    return h.publisher.Publish(txCtx, allEvents, map[string]string{
        "intl_transfer_id": intlTransfer.ID(),
        "corridor_id":      corridor.ID(),
        "provider_code":    cmd.ProviderCode,
    })

}); err != nil {
    return zero, fmt.Errorf("transaction failed: %w", err)
}

	return dto.InitiateInternationalTransferResult{
		PaymentID:       cmd.PaymentID,
		PaymentRef:      string(payment.PaymentRef()),
		GrossDebitMinor: result.GrossDebitMinor,
		FeeMinor:        result.FeeMinor,
		CreditMinor:     result.CreditMinor,
		DestCurrency:    cmd.DestCurrency,
		AppliedFXRate:   result.AppliedFXRate,
		Status:          string(payment.Status()),
	}, nil
}
