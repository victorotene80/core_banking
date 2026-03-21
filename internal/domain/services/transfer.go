package services

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	entities "github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type TransferInput struct {
	Source            *aggregates.Wallet
	Destination       *aggregates.Wallet
	Payment           *aggregates.Payment
	Journal           *aggregates.Journal
	Amount            vo.Money
	Narration         string
	EntryIDs          [2]string
	InitiatedByUserID *string

	// Optional: idempotency / tracing IDs for the transition history events.
	// Index 0 = initiated→pending event, Index 1 = pending→processing event.
	TransitionEventIDs [2]string
	//PINProof           string
}

type TransferResult struct {
	Source      *aggregates.Wallet
	Destination *aggregates.Wallet
	Payment     *aggregates.Payment
	Journal     *aggregates.Journal
}

type TransferService struct{}

func NewTransferService() *TransferService {
	return &TransferService{}
}

func (s *TransferService) Execute(in TransferInput) (*TransferResult, error) {
	if err := s.validateInput(in); err != nil {
		return nil, err
	}

	if in.Source.Currency() != in.Destination.Currency() {
		return nil, fmt.Errorf(
			"TransferService only handles same-currency transfers; source=%s destination=%s — use FXConversionService instead",
			in.Source.Currency(), in.Destination.Currency(),
		)
	}
	if in.Amount.Currency() != in.Source.Currency() {
		return nil, fmt.Errorf(
			"amount currency %s does not match source wallet currency %s",
			in.Amount.Currency(), in.Source.Currency(),
		)
	}

	if err := in.Source.GuardDebit(in.Amount); err != nil {
		return nil, fmt.Errorf("source wallet debit guard failed: %w", err)
	}
	if err := in.Destination.GuardCredit(in.Amount); err != nil {
		return nil, fmt.Errorf("destination wallet credit guard failed: %w", err)
	}

	if err := in.Payment.Transition(
		vo.PayPending,
		"transfer validated — wallets reserved",
		in.InitiatedByUserID,
		in.TransitionEventIDs[0],
	); err != nil {
		return nil, fmt.Errorf("cannot advance payment to pending: %w", err)
	}

	if err := in.Payment.Transition(
		vo.PayProcessing,
		"wallet debit and credit in progress",
		in.InitiatedByUserID,
		in.TransitionEventIDs[1],
	); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "internal transition error", nil, "")
		return nil, fmt.Errorf("cannot advance payment to processing: %w", err)
	}

	in.Payment.SetNarration(in.Narration)

	sourceBefore := in.Source.LedgerBalance()
	sourceAfter, err := sourceBefore.Subtract(in.Amount)
	if err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "source balance projection failed", nil, "")
		return nil, fmt.Errorf("compute source projected balance: %w", err)
	}

	destBefore := in.Destination.LedgerBalance()
	destAfter, err := destBefore.Add(in.Amount)
	if err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "destination balance projection failed", nil, "")
		return nil, fmt.Errorf("compute destination projected balance: %w", err)
	}

	debitEntry := *entities.NewWalletJournalEntry(
		in.EntryIDs[0], in.Journal.ID(),
		1, enums.Debit,
		in.Source.ID(),
		in.Amount,
	)
	debitEntry.SetNarration(in.Narration)
	debitEntry.SetBalances(sourceBefore, sourceAfter)

	creditEntry := *entities.NewWalletJournalEntry(
		in.EntryIDs[1], in.Journal.ID(),
		2, enums.Credit,
		in.Destination.ID(),
		in.Amount,
	)
	creditEntry.SetNarration(in.Narration)
	creditEntry.SetBalances(destBefore, destAfter)

	if err := in.Journal.AddEntry(debitEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "journal construction failed", nil, "")
		return nil, fmt.Errorf("failed to add debit journal entry: %w", err)
	}
	if err := in.Journal.AddEntry(creditEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "journal construction failed", nil, "")
		return nil, fmt.Errorf("failed to add credit journal entry: %w", err)
	}

	return &TransferResult{
		Source:      in.Source,
		Destination: in.Destination,
		Payment:     in.Payment,
		Journal:     in.Journal,
	}, nil
}

// Reverse unwinds a transfer that was successfully executed but where the
// enclosing operation subsequently failed (e.g. the DB transaction was rolled
// back but the in-memory aggregates are already mutated in a retry scenario,
// or a business-level reversal is requested post-settlement).
//
// Produces a reversing journal — the caller is responsible for persisting both
// the original (now reversed) journal and the new reversing journal together
// atomically with the wallet and payment mutations.
//
// Parameters:
//   - result:             the original TransferResult returned by Execute().
//   - reversingJournalID: caller-generated UUID for the new reversing journal.
//   - reversingEntryIDs:  two caller-generated UUIDs for the reversal entries.
//   - reversingJournal:   a blank ledger.Journal created by the caller.
//   - reason:             human-readable reason for the reversal.
/*func (s *TransferService) Reverse(
	result *TransferResult,
	reversingJournal *aggregates.Journal,
	reversingEntryIDs [2]string,
	reason string,
	reversedByUserID *string,
) error {
	if result == nil {
		return errors.New("TransferService.Reverse: result is nil")
	}
	if reversingJournal == nil {
		return errors.New("TransferService.Reverse: reversingJournal is nil")
	}

	amount := result.Payment.Amount()

	if err := result.Destination.GuardDebit(amount); err != nil {
		return fmt.Errorf("reversal guard failed — destination wallet cannot be debited: %w", err)
	}

	if !result.Payment.Status().IsFinal() ||
		result.Payment.Status() == vo.PayCompleted ||
		result.Payment.Status() == vo.PayProcessing {
		if err := result.Payment.Transition(
			vo.PayReversed, reason, reversedByUserID, "",
		); err != nil {
			return fmt.Errorf("cannot transition payment to reversed: %w", err)
		}
	}

	debitEntry := *entities.NewWalletJournalEntry(
		reversingEntryIDs[0], reversingJournal.ID(),
		1, enums.Debit,
		result.Destination.ID(),
		amount,
	)
	debitEntry.SetNarration("REVERSAL: " + reason)

	creditEntry := *entities.NewWalletJournalEntry(
		reversingEntryIDs[1], reversingJournal.ID(),
		2, enums.Credit,
		result.Source.ID(),
		amount,
	)
	creditEntry.SetNarration("REVERSAL: " + reason)

	if err := reversingJournal.AddEntry(debitEntry); err != nil {
		return fmt.Errorf("failed to add reversal debit entry: %w", err)
	}
	if err := reversingJournal.AddEntry(creditEntry); err != nil {
		return fmt.Errorf("failed to add reversal credit entry: %w", err)
	}

	if err := result.Journal.Reverse(reversingJournal.ID()); err != nil {
		return fmt.Errorf("failed to mark original journal as reversed: %w", err)
	}

	if err := result.Destination.ApplyDebit(amount); err != nil {
		return fmt.Errorf("failed to reverse credit on destination wallet: %w", err)
	}
	if err := result.Source.ApplyCredit(amount); err != nil {
		_ = result.Destination.ApplyCredit(amount) // restore in-memory state
		return fmt.Errorf("failed to restore debit on source wallet: %w", err)
	}

	return nil
}*/

func (s *TransferService) Reverse(
	result *TransferResult,
	reversingJournal *aggregates.Journal,
	reversingEntryIDs [2]string,
	reason string,
	reversedByUserID *string,
) error {
	if result == nil {
		return errors.New("TransferService.Reverse: result is nil")
	}
	if reversingJournal == nil {
		return errors.New("TransferService.Reverse: reversingJournal is nil")
	}

	amount := result.Payment.Amount()

	if err := result.Destination.GuardDebit(amount); err != nil {
		return fmt.Errorf("reversal guard failed — destination wallet cannot be debited: %w", err)
	}

	// ── Fixed: explicit reversible-state set instead of the broken IsFinal() logic ──
	// Old code:
	//   if !result.Payment.Status().IsFinal() ||
	//      result.Payment.Status() == vo.PayCompleted ||
	//      result.Payment.Status() == vo.PayProcessing {
	//
	// That was broken because IsFinal() already includes PayCompleted, making the
	// second OR redundant, and the whole condition was true for almost every status.
	// The intent is: only attempt the transition when the payment is in a state
	// that CanTransitionTo(PayReversed). Let the FSM be the single source of truth.

	if result.Payment.Status().CanTransitionTo(vo.PayReversed) {
		// Fixed: always pass a real event ID — empty string causes silent dedup
		// collisions in the status_history ON CONFLICT DO NOTHING path.
		if err := result.Payment.Transition(
			vo.PayReversed, reason, reversedByUserID, uuid.NewString(),
		); err != nil {
			return fmt.Errorf("cannot transition payment to reversed: %w", err)
		}
	}
	// If the payment is already PayReversed (idempotent retry), skip the transition
	// but still rebuild the journal entries so the caller can persist them.

	debitEntry := *entities.NewWalletJournalEntry(
		reversingEntryIDs[0], reversingJournal.ID(),
		1, enums.Debit,
		result.Destination.ID(),
		amount,
	)
	debitEntry.SetNarration("REVERSAL: " + reason)

	creditEntry := *entities.NewWalletJournalEntry(
		reversingEntryIDs[1], reversingJournal.ID(),
		2, enums.Credit,
		result.Source.ID(),
		amount,
	)
	creditEntry.SetNarration("REVERSAL: " + reason)

	if err := reversingJournal.AddEntry(debitEntry); err != nil {
		return fmt.Errorf("failed to add reversal debit entry: %w", err)
	}
	if err := reversingJournal.AddEntry(creditEntry); err != nil {
		return fmt.Errorf("failed to add reversal credit entry: %w", err)
	}

	if err := result.Journal.Reverse(reversingJournal.ID()); err != nil {
		return fmt.Errorf("failed to mark original journal as reversed: %w", err)
	}

	if err := result.Destination.ApplyDebit(amount); err != nil {
		return fmt.Errorf("failed to reverse credit on destination wallet: %w", err)
	}
	if err := result.Source.ApplyCredit(amount); err != nil {
		_ = result.Destination.ApplyCredit(amount) // restore in-memory state on partial failure
		return fmt.Errorf("failed to restore debit on source wallet: %w", err)
	}

	return nil
}

func (s *TransferService) validateInput(in TransferInput) error {
	var errs []error

	if in.Source == nil {
		errs = append(errs, errors.New("source wallet is nil"))
	}
	if in.Destination == nil {
		errs = append(errs, errors.New("destination wallet is nil"))
	}
	if in.Source != nil && in.Destination != nil &&
		in.Source.ID() == in.Destination.ID() {
		errs = append(errs, errors.New("source and destination wallets must be different"))
	}
	if in.Payment == nil {
		errs = append(errs, errors.New("payment is nil"))
	}
	if in.Journal == nil {
		errs = append(errs, errors.New("journal is nil"))
	}
	if in.Amount.IsZero() {
		errs = append(errs, errors.New("transfer amount must be greater than zero"))
	}
	for i, id := range in.EntryIDs {
		if id == "" {
			errs = append(errs, fmt.Errorf("entry ID at index %d is empty", i))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("TransferService.Execute: invalid input: %w", errors.Join(errs...))
	}
	return nil
}
