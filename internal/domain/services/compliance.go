package services

import (
	"errors"
	"fmt"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	entities "github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ScreeningInput struct {
	Customer     *aggregates.Customer
	Wallets      []*aggregates.Wallet
	Record       entities.ScreeningRecord
	NewAMLCaseID string
	// (e.g. AML-2024-001234).  Ignored when no case is opened.
	NewAMLAlertRef   string
	TriggeredByTxnID *string
}

type ScreeningOutcome struct {
	Customer            *aggregates.Customer
	Wallets             []*aggregates.Wallet // only wallets that were actually mutated
	AMLCase             *aggregates.AMLCase
	CustomerRiskUpdated bool
	WalletsFrozen       int
	AMLCaseOpened       bool
	Action              enums.ScreeningAction
}


type ComplianceScreeningService struct{}
 
func NewComplianceScreeningService() *ComplianceScreeningService {
	return &ComplianceScreeningService{}
}

func (s *ComplianceScreeningService) ProcessOnboardingScreen(
	in ScreeningInput,
) (*ScreeningOutcome, error) {
	if err := s.validateInput(in); err != nil {
		return nil, fmt.Errorf("ProcessOnboardingScreen: %w", err)
	}
	return s.process(in, "onboarding")
}

func (s *ComplianceScreeningService) ProcessPeriodicScreen(
	in ScreeningInput,
) (*ScreeningOutcome, error) {
	if err := s.validateInput(in); err != nil {
		return nil, fmt.Errorf("ProcessPeriodicScreen: %w", err)
	}
	return s.process(in, "periodic")
}

func (s *ComplianceScreeningService) ProcessTransactionScreen(
	in ScreeningInput,
) (*ScreeningOutcome, error) {
	if err := s.validateInput(in); err != nil {
		return nil, fmt.Errorf("ProcessTransactionScreen: %w", err)
	}
	return s.process(in, "trigger")
}


func (s *ComplianceScreeningService) process(
	in ScreeningInput,
	screeningType string,
) (*ScreeningOutcome, error) {

	out := &ScreeningOutcome{
		Customer: in.Customer,
		Wallets:  []*aggregates.Wallet{},
		Action:   enums.ActionNone,
	}
	switch in.Record.Result() {
	case vo.ScreenClear:
		out.Action = enums.ActionRecordAttached
	case vo.ScreenWhitelisted:
		out.Action = enums.ActionRecordAttached
	case vo.ScreenPossibleMatch:
		amlCase, err := s.openAMLCase(
			in.NewAMLCaseID, in.NewAMLAlertRef,
			in.Customer, in.Record,
			in.TriggeredByTxnID,
			fmt.Sprintf("Possible match on %s screening — awaiting analyst review",
				screeningType),
		)
		if err != nil {
			return nil, err
		}
		out.AMLCase = amlCase
		out.AMLCaseOpened = true
		out.Action = enums.ActionCaseOpened
	case vo.ScreenMatch:
		newRisk, isPEP := s.riskForMatch(in.Record, in.Customer)
		if s.shouldUpdateRisk(in.Customer.RiskRating(), newRisk) {
			in.Customer.UpdateRiskRating(newRisk, isPEP, false)
			out.CustomerRiskUpdated = true
		}

		amlCase, err := s.openAMLCase(
			in.NewAMLCaseID, in.NewAMLAlertRef,
			in.Customer, in.Record,
			in.TriggeredByTxnID,
			fmt.Sprintf("Name match on %s list during %s screening",
				in.Record.MatchedList(), screeningType),
		)
		if err != nil {
			return nil, err
		}
		out.AMLCase = amlCase
		out.AMLCaseOpened = true
		out.Action = enums.ActionRiskElevated

	default:
		return nil, fmt.Errorf("unrecognised screen result %q", in.Record.Result())
	}

	return out, nil
}

func (s *ComplianceScreeningService) ApplySanctionHit(
	cust *aggregates.Customer,
	wallets []*aggregates.Wallet,
	record entities.ScreeningRecord,
	existingCase *aggregates.AMLCase, 
	newCaseID string, 
	newAlertRef string, 
	triggeredByTxnID *string,
) (*ScreeningOutcome, error) {
	if cust == nil {
		return nil, errors.New("ApplySanctionHit: customer is nil")
	}

	out := &ScreeningOutcome{
		Customer: cust,
		Wallets:  []*aggregates.Wallet{},
		Action:   enums.ActionSanctioned,
	}

	cust.UpdateRiskRating(vo.RiskSanctioned, cust.IsPEP(), true)
	out.CustomerRiskUpdated = true

	if suspendErr := cust.Suspend("sanctions match — account frozen pending investigation"); suspendErr != nil {
		_ = suspendErr
	}

	reason := fmt.Sprintf("sanctions match — %s list — %s", record.MatchedList(), record.MatchedName())
	for _, w := range wallets {
		if w == nil {
			continue
		}
		if err := w.Freeze(reason); err != nil {
			continue
		}
		out.Wallets = append(out.Wallets, w)
		out.WalletsFrozen++
	}

	if existingCase != nil {
		existingCase.AddScreeningRecord(record)
		if escalateErr := existingCase.Escalate(); escalateErr != nil {
			_ = escalateErr
		}
		out.AMLCase = existingCase
	} else {
		if newCaseID == "" || newAlertRef == "" {
			return nil, errors.New("ApplySanctionHit: newCaseID and newAlertRef are required when no existing case is supplied")
		}
		amlCase, err := s.openAMLCase(
			newCaseID, newAlertRef,
			cust, record,
			triggeredByTxnID,
			fmt.Sprintf("Sanctions list hit: %s — immediate freeze applied", record.MatchedList()),
		)
		if err != nil {
			return nil, err
		}
		_ = amlCase.Assign("system")
		_ = amlCase.Escalate()
		out.AMLCase = amlCase
		out.AMLCaseOpened = true
	}

	return out, nil
}


func (s *ComplianceScreeningService) LiftSanctionFalsePositive(
	cust *aggregates.Customer,
	wallets []*aggregates.Wallet,
	amlCase *aggregates.AMLCase,
	resolvedBy string,
	resolutionNotes string,
) (*ScreeningOutcome, error) {
	if cust == nil {
		return nil, errors.New("LiftSanctionFalsePositive: customer is nil")
	}
	if amlCase == nil {
		return nil, errors.New("LiftSanctionFalsePositive: amlCase is nil")
	}
	if resolvedBy == "" {
		return nil, errors.New("LiftSanctionFalsePositive: resolvedBy is required")
	}

	out := &ScreeningOutcome{
		Customer: cust,
		Wallets:  []*aggregates.Wallet{},
	}

	newRisk := vo.RiskLow
	if cust.IsPEP() {
		newRisk = vo.RiskPEP
	}
	cust.UpdateRiskRating(newRisk, cust.IsPEP(), false)
	out.CustomerRiskUpdated = true

	if reinstateErr := cust.Reinstate(); reinstateErr != nil {
		_ = reinstateErr
	}

	for _, w := range wallets {
		if w == nil {
			continue
		}
		if unfreezeErr := w.Unfreeze(); unfreezeErr != nil {
			continue
		}
		out.Wallets = append(out.Wallets, w)
	}

	if err := amlCase.Resolve(resolvedBy, resolutionNotes); err != nil {
		return nil, fmt.Errorf("LiftSanctionFalsePositive: could not resolve AML case: %w", err)
	}
	out.AMLCase = amlCase
	out.Action = enums.ActionRecordAttached // case closed, no ongoing action

	return out, nil
}

// =============================================================================
// PRIVATE HELPERS
// =============================================================================

// openAMLCase creates a new AMLCase, attaches the screening record, and
// sets the optional transaction context.
func (s *ComplianceScreeningService) openAMLCase(
	caseID, alertRef string,
	cust *aggregates.Customer,
	record entities.ScreeningRecord,
	txnID *string,
	description string,
) (*aggregates.AMLCase, error) {
	if caseID == "" {
		return nil, errors.New("openAMLCase: caseID is required")
	}
	if alertRef == "" {
		return nil, errors.New("openAMLCase: alertRef is required")
	}

	ruleTriggered := fmt.Sprintf("%s_screening_%s", record.ScreeningType(), record.Result())

	amlCase := aggregates.NewComplianceAggregate(caseID, alertRef, cust.ID(), ruleTriggered, description)

	if txnID != nil {
		walletID := cust.ID() 
		amlCase.SetContext(&walletID, txnID, nil)
	}

	amlCase.AddScreeningRecord(record)

	return amlCase, nil
}

func (s *ComplianceScreeningService) riskForMatch(
	record entities.ScreeningRecord,
	cust *aggregates.Customer,
) (vo.RiskRating, bool) {
	list := record.MatchedList()
	isPEP := cust.IsPEP()

	switch {
	case isPEPList(list):
		return vo.RiskPEP, true
	case isHighRiskList(list):
		return vo.RiskHigh, isPEP
	default:
		return vo.RiskMedium, isPEP
	}
}

func (s *ComplianceScreeningService) shouldUpdateRisk(current, proposed vo.RiskRating) bool {
	order := map[vo.RiskRating]int{
		vo.RiskLow:        0,
		vo.RiskMedium:     1,
		vo.RiskHigh:       2,
		vo.RiskPEP:        3,
		vo.RiskSanctioned: 4,
	}
	return order[proposed] > order[current]
}

func (s *ComplianceScreeningService) validateInput(in ScreeningInput) error {
	if in.Customer == nil {
		return errors.New("customer is nil")
	}
	if in.Record.ID() == "" {
		return errors.New("screening record ID is empty")
	}
	return nil
}

func isPEPList(list string) bool {
	pepLists := map[string]bool{
		"pep":            true,
		"pep_class_1":    true,
		"pep_class_2":    true,
		"pep_class_3":    true,
		"worldcheck_pep": true,
	}
	return pepLists[list]
}

func isHighRiskList(list string) bool {
	highRisk := map[string]bool{
		"ofac_sdn":      true,
		"un_sanctions":  true,
		"eu_sanctions":  true,
		"hmt_sanctions": true,
		"interpol":      true,
		"adverse_media": true,
	}
	return highRisk[list]
}

