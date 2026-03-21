package services

import (
	"errors"
	"fmt"
	"math"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// ComputedFee holds fee breakdown in source currency minor units.
type ComputedFee struct {
	FlatMinor       int64
	PercentageMinor int64
	SpreadMinor     int64 // informational only — stored on transfer row, never journalled here
	TotalFeeMinor   int64 // flat + percentage; spread NOT included
}

// IntlTransferInput bundles every domain object Execute needs.
type IntlTransferInput struct {
	SourceWallet *aggregates.Wallet
	Payment      *aggregates.Payment

	// Two independent journal shells — each balances in its own currency.
	SourceJournal *aggregates.Journal // denominated in SourceWallet.Currency()
	DestJournal   *aggregates.Journal // denominated in Rate.Quote()

	// FX rate: Base = source currency, Quote = dest currency.
	Rate vo.FXRate

	// Gross amount charged to the customer (source currency).
	GrossDebitAmount vo.Money

	// Fee breakdown — computed by CalculateFee before calling Execute.
	Fee ComputedFee

	// Corridor GLs
	SourceSuspenseGL vo.GLCode
	DestSuspenseGL   vo.GLCode
	DestSettlementGL vo.GLCode

	// Fee income GL
	FeeIncomeGL vo.GLCode

	SourceEntryIDs [3]string
	DestEntryIDs   [2]string

	Narration          string
	TransitionEventIDs [2]string
	InitiatedByUserID  *string
}

type IntlTransferResult struct {
	GrossDebitMinor int64
	FeeMinor        int64
	SpreadMinor     int64
	NetSourceMinor  int64
	CreditMinor     int64
	AppliedFXRate   float64
}

type InternationalTransferService struct{}

func NewInternationalTransferService() *InternationalTransferService {
	return &InternationalTransferService{}
}

// CalculateFee computes fee components from a gross amount and a CorridorFeeRule.
// All returned values are in source currency minor units.
func (s *InternationalTransferService) CalculateFee(
	grossMinor int64,
	rule *entities.CorridorFeeRule,
) (ComputedFee, error) {
	if grossMinor <= 0 {
		return ComputedFee{}, errors.New("CalculateFee: gross amount must be positive")
	}
	if rule == nil {
		return ComputedFee{}, errors.New("CalculateFee: fee rule is nil")
	}

	pctMinor := int64(math.Floor(float64(grossMinor) * rule.PercentageRate() / 100.0))
	if pctMinor < rule.MinFeeMinor() {
		pctMinor = rule.MinFeeMinor()
	}
	if rule.MaxFeeMinor() != nil && pctMinor > *rule.MaxFeeMinor() {
		pctMinor = *rule.MaxFeeMinor()
	}

	spreadMinor := int64(math.Floor(float64(grossMinor) * rule.SpreadRate() / 100.0))
	totalFee := rule.FlatFeeMinor() + pctMinor

	if totalFee >= grossMinor {
		return ComputedFee{}, fmt.Errorf(
			"CalculateFee: total fee (%d) >= gross (%d) — transfer is uneconomic",
			totalFee, grossMinor,
		)
	}

	return ComputedFee{
		FlatMinor:       rule.FlatFeeMinor(),
		PercentageMinor: pctMinor,
		SpreadMinor:     spreadMinor,
		TotalFeeMinor:   totalFee,
	}, nil
}

// Execute builds and balances both journals, transitions the payment to Pending,
// and returns the computed amounts.
//
// IMPORTANT:
//   - Does NOT call sourceWallet.ApplyDebit().
//   - Does NOT call journal.Post().
//   - Does NOT persist anything.
//
// Caller must:
//  1. Call sourceJournal.Post(nil, map[string]*Wallet{sourceWallet.ID(): sourceWallet})
//  2. Call destJournal.Post(nil, map[string]*Wallet{})
//  3. Persist all mutated aggregates atomically inside a UnitOfWork.
func (s *InternationalTransferService) Execute(in IntlTransferInput) (*IntlTransferResult, error) {
	if err := s.validateInput(in); err != nil {
		return nil, err
	}

	if in.Rate.IsExpired() {
		return nil, fmt.Errorf(
			"InternationalTransferService: fx rate %s/%s expired — re-fetch and retry",
			in.Rate.Base(), in.Rate.Quote(),
		)
	}

	if in.SourceWallet.Currency() != in.Rate.Base() {
		return nil, fmt.Errorf(
			"InternationalTransferService: source wallet currency %s != rate base %s",
			in.SourceWallet.Currency(), in.Rate.Base(),
		)
	}

	if in.GrossDebitAmount.Currency() != in.SourceWallet.Currency() {
		return nil, fmt.Errorf(
			"InternationalTransferService: gross debit currency %s != source wallet currency %s",
			in.GrossDebitAmount.Currency(), in.SourceWallet.Currency(),
		)
	}

	feeMoney, err := vo.NewMoneyFromMinor(in.Fee.TotalFeeMinor, in.SourceWallet.Currency())
	if err != nil {
		return nil, fmt.Errorf("InternationalTransferService: construct fee money: %w", err)
	}

	netSourceMoney, err := in.GrossDebitAmount.Subtract(feeMoney)
	if err != nil {
		return nil, fmt.Errorf("InternationalTransferService: compute net source: %w", err)
	}

	creditMoney, err := s.applyRate(in.Rate, netSourceMoney)
	if err != nil {
		return nil, fmt.Errorf("InternationalTransferService: fx conversion: %w", err)
	}

	if err := in.SourceWallet.GuardDebit(in.GrossDebitAmount); err != nil {
		return nil, fmt.Errorf("InternationalTransferService: wallet guard: %w", err)
	}

	if err := in.Payment.Transition(
		vo.PayPending,
		"international transfer validated — source wallet reserved",
		in.InitiatedByUserID,
		in.TransitionEventIDs[0],
	); err != nil {
		return nil, fmt.Errorf("InternationalTransferService: transition to pending: %w", err)
	}

	in.Payment.SetNarration(in.Narration)
	in.Payment.SetCrossCurrency(in.Rate.Quote(), in.Rate.SellRate(), creditMoney)

	// Project source wallet balance for audit fields on the wallet entry.
	sourceBefore := in.SourceWallet.LedgerBalance()
	sourceAfter, err := sourceBefore.Subtract(in.GrossDebitAmount)
	if err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "source balance projection failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: project source balance: %w", err)
	}

	// ── Source journal ────────────────────────────────────────────────────────
	// DR Customer Wallet      GrossDebit
	// CR Source Suspense GL   NetSource
	// CR Fee Income GL        Fee

	walletDebitEntry := entities.NewWalletJournalEntry(
		in.SourceEntryIDs[0],
		in.SourceJournal.ID(),
		1,
		enums.Debit,
		in.SourceWallet.ID(),
		in.GrossDebitAmount,
	)
	walletDebitEntry.SetNarration("intl transfer gross debit: " + in.Narration)
	walletDebitEntry.SetBalances(sourceBefore, sourceAfter)

	if err := in.SourceJournal.AddEntry(*walletDebitEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "source journal construction failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: source entry line 1: %w", err)
	}

	suspenseEntry := entities.NewGLEntry(
		in.SourceEntryIDs[1],
		in.SourceJournal.ID(),
		2,
		enums.Credit,
		in.SourceSuspenseGL,
		netSourceMoney,
	)
	suspenseEntry.SetNarration("cross-border suspense — awaiting settlement: " + in.Narration)

	if err := in.SourceJournal.AddEntry(*suspenseEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "source journal construction failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: source entry line 2: %w", err)
	}

	feeEntry := entities.NewGLEntry(
		in.SourceEntryIDs[2],
		in.SourceJournal.ID(),
		3,
		enums.Credit,
		in.FeeIncomeGL,
		feeMoney,
	)
	feeEntry.SetNarration("intl transfer fee income: " + in.Narration)

	if err := in.SourceJournal.AddEntry(*feeEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "source journal construction failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: source entry line 3: %w", err)
	}

	// ── Dest journal ──────────────────────────────────────────────────────────
	// DR Dest Suspense GL     CreditAmount
	// CR Dest Settlement GL   CreditAmount

	destDrEntry := entities.NewGLEntry(
		in.DestEntryIDs[0],
		in.DestJournal.ID(),
		1,
		enums.Debit,
		in.DestSuspenseGL,
		creditMoney,
	)
	destDrEntry.SetNarration("intl disbursement obligation: " + in.Narration)

	if err := in.DestJournal.AddEntry(*destDrEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "dest journal construction failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: dest entry line 1: %w", err)
	}

	destCrEntry := entities.NewGLEntry(
		in.DestEntryIDs[1],
		in.DestJournal.ID(),
		2,
		enums.Credit,
		in.DestSettlementGL,
		creditMoney,
	)
	destCrEntry.SetNarration("dest settlement outflow: " + in.Narration)

	if err := in.DestJournal.AddEntry(*destCrEntry); err != nil {
		_ = in.Payment.Transition(vo.PayFailed, "dest journal construction failed", nil, "")
		return nil, fmt.Errorf("InternationalTransferService: dest entry line 2: %w", err)
	}

	return &IntlTransferResult{
		GrossDebitMinor: in.GrossDebitAmount.MinorUnits(),
		FeeMinor:        in.Fee.TotalFeeMinor,
		SpreadMinor:     in.Fee.SpreadMinor,
		NetSourceMinor:  netSourceMoney.MinorUnits(),
		CreditMinor:     creditMoney.MinorUnits(),
		AppliedFXRate:   in.Rate.SellRate(),
	}, nil
}

// Reverse unwinds an international transfer where source journals have been
// posted but disbursement failed or was rejected.
func (s *InternationalTransferService) Reverse(
	originalResult *IntlTransferResult,
	sourceWallet *aggregates.Wallet,
	payment *aggregates.Payment,
	originalSourceJournal *aggregates.Journal,
	originalDestJournal *aggregates.Journal,
	sourceRevJournal *aggregates.Journal,
	destRevJournal *aggregates.Journal,
	sourceRevEntryIDs [3]string,
	destRevEntryIDs [2]string,
	sourceSuspenseGL vo.GLCode,
	destSuspenseGL vo.GLCode,
	destSettlementGL vo.GLCode,
	feeIncomeGL vo.GLCode,
	reason string,
	reversedByUserID *string,
) error {
	if originalResult == nil {
		return errors.New("InternationalTransferService.Reverse: result is nil")
	}
	if sourceWallet == nil {
		return errors.New("InternationalTransferService.Reverse: source wallet is nil")
	}
	if payment == nil {
		return errors.New("InternationalTransferService.Reverse: payment is nil")
	}
	if originalSourceJournal == nil || originalDestJournal == nil {
		return errors.New("InternationalTransferService.Reverse: original journals are nil")
	}
	if sourceRevJournal == nil || destRevJournal == nil {
		return errors.New("InternationalTransferService.Reverse: reversal journals are nil")
	}
	if !originalSourceJournal.IsPosted() {
		return errors.New("InternationalTransferService.Reverse: original source journal must be posted")
	}
	if !originalDestJournal.IsPosted() {
		return errors.New("InternationalTransferService.Reverse: original dest journal must be posted")
	}
	if payment.CreditCurrency() == nil {
		return errors.New("InternationalTransferService.Reverse: payment credit currency is nil")
	}

	if err := s.validateReversalGLs(sourceSuspenseGL, destSuspenseGL, destSettlementGL, feeIncomeGL); err != nil {
		return err
	}

	sourceCurrency := sourceWallet.Currency()
	destCurrency := *payment.CreditCurrency()

	grossMoney, err := vo.NewMoneyFromMinor(originalResult.GrossDebitMinor, sourceCurrency)
	if err != nil {
		return fmt.Errorf("Reverse: reconstruct gross: %w", err)
	}
	netSourceMoney, err := vo.NewMoneyFromMinor(originalResult.NetSourceMinor, sourceCurrency)
	if err != nil {
		return fmt.Errorf("Reverse: reconstruct net source: %w", err)
	}
	feeMoney, err := vo.NewMoneyFromMinor(originalResult.FeeMinor, sourceCurrency)
	if err != nil {
		return fmt.Errorf("Reverse: reconstruct fee: %w", err)
	}
	creditMoney, err := vo.NewMoneyFromMinor(originalResult.CreditMinor, destCurrency)
	if err != nil {
		return fmt.Errorf("Reverse: reconstruct credit: %w", err)
	}

	narration := "REVERSAL: " + reason

	// Project source wallet balance for reversal wallet credit.
	sourceBefore := sourceWallet.LedgerBalance()
	sourceAfter, err := sourceBefore.Add(grossMoney)
	if err != nil {
		return fmt.Errorf("Reverse: project source balance after credit: %w", err)
	}

	// ── Source reversal journal ───────────────────────────────────────────────
	// DR Source Suspense GL
	// DR Fee Income GL
	// CR Customer Wallet

	srcDr1 := entities.NewGLEntry(
		sourceRevEntryIDs[0], sourceRevJournal.ID(), 1,
		enums.Debit, sourceSuspenseGL, netSourceMoney,
	)
	srcDr1.SetNarration(narration)
	if err := sourceRevJournal.AddEntry(*srcDr1); err != nil {
		return fmt.Errorf("Reverse: source entry line 1: %w", err)
	}

	srcDr2 := entities.NewGLEntry(
		sourceRevEntryIDs[1], sourceRevJournal.ID(), 2,
		enums.Debit, feeIncomeGL, feeMoney,
	)
	srcDr2.SetNarration(narration)
	if err := sourceRevJournal.AddEntry(*srcDr2); err != nil {
		return fmt.Errorf("Reverse: source entry line 2: %w", err)
	}

	srcCr := entities.NewWalletJournalEntry(
		sourceRevEntryIDs[2], sourceRevJournal.ID(), 3,
		enums.Credit,
		sourceWallet.ID(),
		grossMoney,
	)
	srcCr.SetNarration(narration)
	srcCr.SetBalances(sourceBefore, sourceAfter)

	if err := sourceRevJournal.AddEntry(*srcCr); err != nil {
		return fmt.Errorf("Reverse: source entry line 3: %w", err)
	}

	if err := originalSourceJournal.Reverse(sourceRevJournal.ID()); err != nil {
		return fmt.Errorf("Reverse: mark source journal reversed: %w", err)
	}

	// ── Dest reversal journal ────────────────────────────────────────────────
	// DR Dest Settlement GL
	// CR Dest Suspense GL

	dstDr := entities.NewGLEntry(
		destRevEntryIDs[0], destRevJournal.ID(), 1,
		enums.Debit, destSettlementGL, creditMoney,
	)
	dstDr.SetNarration(narration)
	if err := destRevJournal.AddEntry(*dstDr); err != nil {
		return fmt.Errorf("Reverse: dest entry line 1: %w", err)
	}

	dstCr := entities.NewGLEntry(
		destRevEntryIDs[1], destRevJournal.ID(), 2,
		enums.Credit, destSuspenseGL, creditMoney,
	)
	dstCr.SetNarration(narration)
	if err := destRevJournal.AddEntry(*dstCr); err != nil {
		return fmt.Errorf("Reverse: dest entry line 2: %w", err)
	}

	if err := originalDestJournal.Reverse(destRevJournal.ID()); err != nil {
		return fmt.Errorf("Reverse: mark dest journal reversed: %w", err)
	}

	if err := payment.Transition(vo.PayReversed, reason, reversedByUserID, ""); err != nil {
		return fmt.Errorf("Reverse: transition payment: %w", err)
	}

	return nil
}

func (s *InternationalTransferService) applyRate(rate vo.FXRate, amount vo.Money) (vo.Money, error) {
	if amount.Currency() != rate.Base() {
		return vo.Money{}, fmt.Errorf(
			"applyRate: amount currency %s != rate base %s",
			amount.Currency(), rate.Base(),
		)
	}

	// Use explicit floor rounding for deterministic ledger behavior.
	minor := int64(math.Floor(float64(amount.MinorUnits()) * rate.SellRate()))
	if minor <= 0 {
		return vo.Money{}, fmt.Errorf(
			"applyRate: conversion produced non-positive amount (input=%d, rate=%f)",
			amount.MinorUnits(), rate.SellRate(),
		)
	}

	return vo.NewMoneyFromMinor(minor, rate.Quote())
}

func (s *InternationalTransferService) validateInput(in IntlTransferInput) error {
	var errs []error

	if in.SourceWallet == nil {
		errs = append(errs, errors.New("source wallet is nil"))
	}
	if in.Payment == nil {
		errs = append(errs, errors.New("payment is nil"))
	}
	if in.SourceJournal == nil {
		errs = append(errs, errors.New("source journal is nil"))
	}
	if in.DestJournal == nil {
		errs = append(errs, errors.New("dest journal is nil"))
	}
	if in.GrossDebitAmount.IsZero() {
		errs = append(errs, errors.New("gross debit amount must be greater than zero"))
	}
	if in.SourceSuspenseGL == "" {
		errs = append(errs, errors.New("source suspense GL is required"))
	}
	if in.DestSuspenseGL == "" {
		errs = append(errs, errors.New("dest suspense GL is required"))
	}
	if in.DestSettlementGL == "" {
		errs = append(errs, errors.New("dest settlement GL is required"))
	}
	if in.FeeIncomeGL == "" {
		errs = append(errs, errors.New("fee income GL is required"))
	}

	for i, id := range in.SourceEntryIDs {
		if id == "" {
			errs = append(errs, fmt.Errorf("source entry ID[%d] is empty", i))
		}
	}
	for i, id := range in.DestEntryIDs {
		if id == "" {
			errs = append(errs, fmt.Errorf("dest entry ID[%d] is empty", i))
		}
	}

	if in.SourceWallet != nil && in.SourceJournal != nil &&
		in.SourceJournal.Currency() != in.SourceWallet.Currency() {
		errs = append(errs, fmt.Errorf(
			"source journal currency %s must match source wallet currency %s",
			in.SourceJournal.Currency(), in.SourceWallet.Currency(),
		))
	}

	if in.DestJournal != nil && in.Rate.Quote() != "" &&
		in.DestJournal.Currency() != in.Rate.Quote() {
		errs = append(errs, fmt.Errorf(
			"dest journal currency %s must match FX quote currency %s",
			in.DestJournal.Currency(), in.Rate.Quote(),
		))
	}

	if in.GrossDebitAmount.Currency() != "" && in.SourceWallet != nil &&
		in.GrossDebitAmount.Currency() != in.SourceWallet.Currency() {
		errs = append(errs, fmt.Errorf(
			"gross debit amount currency %s must match source wallet currency %s",
			in.GrossDebitAmount.Currency(), in.SourceWallet.Currency(),
		))
	}

	if err := s.validateExecutionGLs(
		in.SourceSuspenseGL,
		in.DestSuspenseGL,
		in.DestSettlementGL,
		in.FeeIncomeGL,
	); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("InternationalTransferService: invalid input: %w", errors.Join(errs...))
	}
	return nil
}

func (s *InternationalTransferService) validateExecutionGLs(
	sourceSuspenseGL vo.GLCode,
	destSuspenseGL vo.GLCode,
	destSettlementGL vo.GLCode,
	feeIncomeGL vo.GLCode,
) error {
	var errs []error

	if err := validateGLForPosting(sourceSuspenseGL, enums.GLLiability, "source suspense GL"); err != nil {
		errs = append(errs, err)
	}
	if err := validateGLForPosting(destSuspenseGL, enums.GLLiability, "dest suspense GL"); err != nil {
		errs = append(errs, err)
	}
	if err := validateGLForPosting(destSettlementGL, enums.GLAsset, "dest settlement GL"); err != nil {
		errs = append(errs, err)
	}
	if err := validateGLForPosting(feeIncomeGL, enums.GLIncome, "fee income GL"); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

func (s *InternationalTransferService) validateReversalGLs(
	sourceSuspenseGL vo.GLCode,
	destSuspenseGL vo.GLCode,
	destSettlementGL vo.GLCode,
	feeIncomeGL vo.GLCode,
) error {
	return s.validateExecutionGLs(sourceSuspenseGL, destSuspenseGL, destSettlementGL, feeIncomeGL)
}

func validateGLForPosting(
	code vo.GLCode,
	expectedType enums.GLAccountType,
	label string,
) error {
	if !code.IsValid() {
		return fmt.Errorf("%s %s is invalid", label, code)
	}
	if !code.IsPostable() {
		return fmt.Errorf("%s %s is not postable", label, code)
	}
	if code.AccountType() != expectedType {
		return fmt.Errorf(
			"%s %s must have account type %s, got %s",
			label, code, expectedType, code.AccountType(),
		)
	}
	return nil
}