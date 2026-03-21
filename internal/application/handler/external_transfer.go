package handler

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/command"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/application/dto"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/repository"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// InitiateExternalTransferHandler handles NIP/USSD/BANK_TFR outbound transfers.
//
// Balance update path (trigger-free):
//   - Debit entry is NewWalletJournalEntry (wallet_id set).
//   - Journal.Post(postedBy, wallets) calls ApplyDebit automatically.
//   - No PlaceHold, no ReleaseHold, no explicit ApplyDebit.
//   - GuardDebit is the only pre-flight balance check.
//   - walletRepo.Save persists the updated available_balance.
//
// Async continuation:
//   - Payment is left in "pending" state.
//   - publisher.Publish fires payment.initiated event.
//   - A background disbursement worker picks up the event, calls
//     bankingProvider.InitiateTransfer, and sets payment to "processing".
//   - ProcessLocalDisbursementWebhookHandler handles the provider callback.
type InitiateExternalTransferHandler struct {
	customerRepo repository.CustomerRepository
	walletRepo   repository.WalletRepository
	paymentRepo  repository.PaymentRepository
	journalRepo  repository.JournalRepository
	feeRepo      repository.FeeRuleRepository
	uow          appcontracts.UnitOfWork
	publisher    appcontracts.EventPublisher
}

func NewInitiateExternalTransferHandler(
	customerRepo repository.CustomerRepository,
	walletRepo repository.WalletRepository,
	paymentRepo repository.PaymentRepository,
	journalRepo repository.JournalRepository,
	feeRepo repository.FeeRuleRepository,
	uow appcontracts.UnitOfWork,
	publisher appcontracts.EventPublisher,
) *InitiateExternalTransferHandler {
	return &InitiateExternalTransferHandler{
		customerRepo: customerRepo,
		walletRepo:   walletRepo,
		paymentRepo:  paymentRepo,
		journalRepo:  journalRepo,
		feeRepo:      feeRepo,
		uow:          uow,
		publisher:    publisher,
	}
}

func (h *InitiateExternalTransferHandler) Handle(
	ctx context.Context,
	cmd command.InitiateExternalTransfer,
) (dto.InitiateTransferResult, error) {
	zero := dto.InitiateTransferResult{}

	switch cmd.ChannelCode {
	case "NIP", "USSD", "BANK_TFR":
	default:
		return zero, fmt.Errorf("unsupported external channel code %q", cmd.ChannelCode)
	}

	currency, err := vo.NewCurrencyCode(cmd.Currency)
	if err != nil {
		return zero, err
	}

	if cmd.BeneficiaryAccount == "" || cmd.BeneficiaryBankCode == "" {
		return zero, fmt.Errorf("external transfer requires BeneficiaryAccount and BeneficiaryBankCode")
	}

	// ── 1. Customer eligibility ───────────────────────────────────────────────

	customer, err := h.customerRepo.GetByID(ctx, cmd.CustomerID)
	if err != nil {
		return zero, fmt.Errorf("load customer: %w", err)
	}
	if err := customer.CanTransact(); err != nil {
		return zero, fmt.Errorf("customer ineligible: %w", err)
	}

	// ── 2. Source wallet ─────────────────────────────────────────────────────

	sourceWallet, err := h.walletRepo.GetByID(ctx, cmd.DebitWalletID)
	if err != nil {
		return zero, fmt.Errorf("load source wallet: %w", err)
	}
	if sourceWallet.CustomerID() != cmd.CustomerID {
		return zero, fmt.Errorf("wallet does not belong to customer")
	}

	// ── 3. Fee ───────────────────────────────────────────────────────────────

	feeRule, err := h.feeRepo.GetActiveForEntryKind(ctx, "transfer", currency)
	if err != nil {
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

	// ── 4. Pre-flight balance check ──────────────────────────────────────────
	// GuardDebit checks allowDebit flag, wallet status, and spendable balance.
	// No hold placed — the wallet journal entry triggers ApplyDebit in Post().

	if err := sourceWallet.GuardDebit(totalDebit); err != nil {
		return zero, fmt.Errorf("insufficient funds: %w", err)
	}

	// ── 5. Payment aggregate ─────────────────────────────────────────────────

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
	payment.SetWallets(&cmd.DebitWalletID, nil)
	payment.SetCustomer(cmd.CustomerID)
	payment.SetBeneficiary(
		cmd.BeneficiaryName,
		cmd.BeneficiaryAccount,
		cmd.BeneficiaryBankCode,
		cmd.BeneficiaryBankName,
	)
	payment.SetNarration(cmd.Narration)
	payment.SetInitiationContext("", cmd.ChannelCode, cmd.DeviceID, cmd.IPAddress)
	payment.RecordPINVerified()

	// ── 6. Journal ───────────────────────────────────────────────────────────

	journalID := uuid.NewString()
	journal := aggregates.NewJournalAggregate(
		journalID,
		vo.NewJournalRef(),
		fmt.Sprintf(
			"%s outbound %s to %s/%s",
			cmd.ChannelCode, paymentRef,
			cmd.BeneficiaryBankCode, cmd.BeneficiaryAccount,
		),
		"payment",
		&cmd.PaymentID,
		currency,
		time.Now().UTC(),
		nil,
	)

	// DR source wallet — wallet entry: Post() calls ApplyDebit
	debitEntry := entities.NewWalletJournalEntry(
		uuid.NewString(), journalID, 1,
		enums.Debit,
		sourceWallet.ID(), // wallet_id — Post() uses this to call ApplyDebit
		totalDebit,
	)
	debitEntry.SetNarration(cmd.Narration)

	// CR payment suspense — GL entry: no wallet balance change
	creditEntry := entities.NewGLEntry(
		uuid.NewString(), journalID, 2,
		enums.Credit,
		vo.GLPaymentSuspense,
		totalDebit,
	)
	creditEntry.SetNarration(cmd.ChannelCode + " outbound suspense: " + cmd.Narration)

	if err := journal.AddEntry(*debitEntry); err != nil {
		return zero, fmt.Errorf("add debit entry: %w", err)
	}
	if err := journal.AddEntry(*creditEntry); err != nil {
		return zero, fmt.Errorf("add credit entry: %w", err)
	}

	// ── 7. Atomic transaction ────────────────────────────────────────────────
	// Post() is called INSIDE the transaction so any DB failure rolls back
	// including the in-memory balance change applied by ApplyDebit.

	if err := h.uow.WithinTransaction(ctx, func(txCtx context.Context) error {
		// Pass sourceWallet so Post() can call ApplyDebit on it
		walletMap := map[string]*aggregates.Wallet{
			sourceWallet.ID(): sourceWallet,
		}
		if err := journal.Post(nil, walletMap); err != nil {
			return fmt.Errorf("post journal: %w", err)
		}

		if err := payment.Transition(
			vo.PayPending,
			fmt.Sprintf("%s outbound journal posted", cmd.ChannelCode),
			nil,
			uuid.NewString(),
		); err != nil {
			return fmt.Errorf("advance payment to pending: %w", err)
		}

		// Save wallet — carries updated available_balance from ApplyDebit in Post()
		if err := h.walletRepo.Save(txCtx, sourceWallet); err != nil {
			return fmt.Errorf("save source wallet: %w", err)
		}
		if err := h.paymentRepo.Save(txCtx, payment); err != nil {
			return fmt.Errorf("save payment: %w", err)
		}
		if err := h.journalRepo.Save(txCtx, journal); err != nil {
			return fmt.Errorf("save journal: %w", err)
		}

		allEvents := payment.PullEvents()
		allEvents = append(allEvents, sourceWallet.PullEvents()...)
		return h.publisher.Publish(txCtx, allEvents, map[string]string{
			"payment_id": cmd.PaymentID,
			"channel":    cmd.ChannelCode,
		})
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