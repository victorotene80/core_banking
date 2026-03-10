package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	entities "github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type FXConversionInput struct {
	Source                *aggregates.Wallet
	Destination           *aggregates.Wallet
	Payment               *aggregates.Payment
	Journal               *aggregates.Journal
	Rate                  vo.FXRate
	DebitAmount           vo.Money
	EntryIDs              [4]string
	FXSuspenseGLAccountID vo.GLCode
	Narration             string
}

type FXConversionResult struct {
	Source       *aggregates.Wallet
	Destination  *aggregates.Wallet
	Payment      *aggregates.Payment
	Journal      *aggregates.Journal
	CreditAmount vo.Money
	Rate         vo.FXRate
}

type FXConversionService struct{}

func NewFXConversionService() *FXConversionService {
	return &FXConversionService{}
}

func (s *FXConversionService) Execute(in FXConversionInput) (*FXConversionResult, error) {
	if err := s.validateInput(in); err != nil {
		return nil, err
	}

	if in.Rate.IsExpired() {
		return nil, fmt.Errorf("fx rate %s/%s expired at %s — refresh the rate and retry",
			in.Rate.Base(), in.Rate.Quote(), in.Rate.ExpiresAt().Format(time.RFC3339))
	}

	if in.Source.Currency() != in.Rate.Base() {
		return nil, fmt.Errorf(
			"source wallet currency %s does not match rate base currency %s",
			in.Source.Currency(), in.Rate.Base())
	}
	if in.Destination.Currency() != in.Rate.Quote() {
		return nil, fmt.Errorf(
			"destination wallet currency %s does not match rate quote currency %s",
			in.Destination.Currency(), in.Rate.Quote())
	}
	if in.DebitAmount.Currency() != in.Source.Currency() {
		return nil, fmt.Errorf(
			"debit amount currency %s does not match source wallet currency %s",
			in.DebitAmount.Currency(), in.Source.Currency())
	}

	creditAmount, err := convertWithSellRate(in.Rate, in.DebitAmount)
	if err != nil {
		return nil, fmt.Errorf("fx conversion calculation failed: %w", err)
	}

	if err := in.Source.GuardDebit(in.DebitAmount); err != nil {
		return nil, fmt.Errorf("source wallet guard failed: %w", err)
	}
	if err := in.Destination.GuardCredit(creditAmount); err != nil {
		return nil, fmt.Errorf("destination wallet guard failed: %w", err)
	}

	in.Payment.SetCrossCurrency(
		in.Destination.Currency(),
		in.Rate.SellRate(),
		creditAmount,
	)

	entries := [4]entities.JournalEntry{
		*entities.NewGLEntry(
			in.EntryIDs[0], in.Journal.ID(),
			1, enums.Debit,
			in.Source.GLAccountID(),
			in.DebitAmount,
		),
		*entities.NewGLEntry(
			in.EntryIDs[1], in.Journal.ID(),
			2, enums.Credit,
			in.FXSuspenseGLAccountID,
			in.DebitAmount,
		),
		*entities.NewGLEntry(
			in.EntryIDs[2], in.Journal.ID(),
			3, enums.Debit,
			in.FXSuspenseGLAccountID,
			creditAmount,
		),
		*entities.NewGLEntry(
			in.EntryIDs[3], in.Journal.ID(),
			4, enums.Credit,
			in.Destination.GLAccountID(),
			creditAmount,
		),
	}

	entries[0].SetFX(creditAmount, in.Rate.SellRate())
	entries[1].SetFX(creditAmount, in.Rate.SellRate())
	entries[2].SetFX(in.DebitAmount, in.Rate.SellRate())
	entries[3].SetFX(in.DebitAmount, in.Rate.SellRate())

	for _, entry := range entries {
		if err := in.Journal.AddEntry(entry); err != nil {
			return nil, fmt.Errorf("failed to add journal entry (line %d): %w", entry.LineNumber(), err)
		}
	}

	if err := in.Source.ApplyDebit(in.DebitAmount); err != nil {
		return nil, fmt.Errorf("failed to apply debit to source wallet: %w", err)
	}
	if err := in.Destination.ApplyCredit(creditAmount); err != nil {
		_ = in.Source.ApplyCredit(in.DebitAmount)
		return nil, fmt.Errorf("failed to apply credit to destination wallet: %w", err)
	}

	return &FXConversionResult{
		Source:       in.Source,
		Destination:  in.Destination,
		Payment:      in.Payment,
		Journal:      in.Journal,
		CreditAmount: creditAmount,
		Rate:         in.Rate,
	}, nil
}

func (s *FXConversionService) ReverseConversion(
	source *aggregates.Wallet,
	destination *aggregates.Wallet,
	originalDebit vo.Money,
	originalCredit vo.Money,
	reversingJournal *aggregates.Journal,
	entryIDs [4]string,
	fxSuspenseGLAccountID vo.GLCode,
	originalRate vo.FXRate,
) error {
	if err := destination.GuardDebit(originalCredit); err != nil {
		return fmt.Errorf("reversal guard failed on destination wallet: %w", err)
	}

	entries := [4]entities.JournalEntry{
		*entities.NewGLEntry(entryIDs[0], reversingJournal.ID(), 1, enums.Debit, destination.GLAccountID(), originalCredit),
		*entities.NewGLEntry(entryIDs[1], reversingJournal.ID(), 2, enums.Credit, fxSuspenseGLAccountID, originalCredit),
		*entities.NewGLEntry(entryIDs[2], reversingJournal.ID(), 3, enums.Debit, fxSuspenseGLAccountID, originalDebit),
		*entities.NewGLEntry(entryIDs[3], reversingJournal.ID(), 4, enums.Credit, source.GLAccountID(), originalDebit),
	}

	for _, entry := range entries {
		if err := reversingJournal.AddEntry(entry); err != nil {
			return fmt.Errorf("failed to add reversal entry (line %d): %w", entry.LineNumber(), err)
		}
	}

	if err := destination.ApplyDebit(originalCredit); err != nil {
		return fmt.Errorf("failed to reverse credit on destination wallet: %w", err)
	}
	if err := source.ApplyCredit(originalDebit); err != nil {
		_ = destination.ApplyCredit(originalCredit) 
		return fmt.Errorf("failed to restore debit on source wallet: %w", err)
	}

	return nil
}

func convertWithSellRate(rate vo.FXRate, amount vo.Money) (vo.Money, error) {
	if amount.Currency() != rate.Base() {
		return vo.Money{}, fmt.Errorf("amount currency %s does not match rate base %s",
			amount.Currency(), rate.Base())
	}
	minor := int64(float64(amount.MinorUnits()) * rate.SellRate())
	return vo.NewMoneyFromMinor(minor, rate.Quote())
}

func (s *FXConversionService) validateInput(in FXConversionInput) error {
	var errs []error
	if in.Source == nil {
		errs = append(errs, errors.New("source wallet is nil"))
	}
	if in.Destination == nil {
		errs = append(errs, errors.New("destination wallet is nil"))
	}
	if in.Payment == nil {
		errs = append(errs, errors.New("payment is nil"))
	}
	if in.Journal == nil {
		errs = append(errs, errors.New("journal is nil"))
	}
	if in.FXSuspenseGLAccountID == "" {
		errs = append(errs, errors.New("fx suspense GL account ID is required"))
	}
	for i, id := range in.EntryIDs {
		if id == "" {
			errs = append(errs, fmt.Errorf("entry ID at index %d is empty", i))
		}
	}
	if in.DebitAmount.IsZero() {
		errs = append(errs, errors.New("debit amount must be greater than zero"))
	}
	if len(errs) > 0 {
		return fmt.Errorf("FXConversionService.Execute: invalid input: %w", errors.Join(errs...))
	}
	return nil
}
