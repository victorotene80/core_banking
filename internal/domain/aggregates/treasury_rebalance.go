package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CorridorSnapshot struct {
	CorridorID           string
	ProviderCode         string
	SourceCurrency       vo.CurrencyCode
	DestCurrency         vo.CurrencyCode
	SourceSuspenseGL     vo.GLCode
	DestSuspenseGL       vo.GLCode
	DestSettlementGL     vo.GLCode
	AutoRebalanceEnabled bool
}

type TreasuryRebalance struct {
	*AggregateRoot

	rebalanceRef      string
	corridor          CorridorSnapshot
	status            enums.RebalanceStatus
	isAdminOverride   bool
	notes             string
	sourceAmountMinor int64
	sourceCurrency    vo.CurrencyCode
	destAmountMinor   int64
	destCurrency      vo.CurrencyCode
	appliedFXRate     *float64
	sourceJournalID   *string
	destJournalID     *string
	triggeredBy       string // "system" or a user ID
	approvedBy        *string
	approvedAt        *time.Time
	executedBy        *string
	executedAt        *time.Time
	providerRef       string
	failureReason     string
	createdAt         time.Time
	updatedAt         time.Time
}

func NewTreasuryRebalance(
	id, rebalanceRef string,
	corridor CorridorSnapshot,
	sourceMinor int64, sourceCurrency vo.CurrencyCode,
	destMinor int64, destCurrency vo.CurrencyCode,
	triggeredBy string,
	isAdminOverride bool,
) (*TreasuryRebalance, error) {
	if sourceMinor <= 0 {
		return nil, errors.New("NewTreasuryRebalance: source amount must be positive")
	}
	if destMinor <= 0 {
		return nil, errors.New("NewTreasuryRebalance: dest amount must be positive")
	}
	if sourceCurrency == destCurrency {
		return nil, errors.New("NewTreasuryRebalance: source and dest currencies must differ")
	}
	if corridor.CorridorID == "" {
		return nil, errors.New("NewTreasuryRebalance: corridor ID is required")
	}

	now := time.Now().UTC()

	status := enums.RebalancePendingApproval
	if corridor.AutoRebalanceEnabled || isAdminOverride {
		status = enums.RebalanceApproved
	}

	return &TreasuryRebalance{
		AggregateRoot:     NewAggregateRoot(id, 0),
		rebalanceRef:      rebalanceRef,
		corridor:          corridor,
		status:            status,
		isAdminOverride:   isAdminOverride,
		triggeredBy:       triggeredBy,
		sourceAmountMinor: sourceMinor,
		sourceCurrency:    sourceCurrency,
		destAmountMinor:   destMinor,
		destCurrency:      destCurrency,
		createdAt:         now,
		updatedAt:         now,
	}, nil
}

func ReconstituteTreasuryRebalance(
	id string,
	version int,
	rebalanceRef string,
	corridor CorridorSnapshot,
	status enums.RebalanceStatus,
	sourceMinor int64, sourceCurrency vo.CurrencyCode,
	destMinor int64, destCurrency vo.CurrencyCode,
	triggeredBy string,
	isAdminOverride bool,
	createdAt, updatedAt time.Time,
) *TreasuryRebalance {
	return &TreasuryRebalance{
		AggregateRoot:     NewAggregateRoot(id, version),
		rebalanceRef:      rebalanceRef,
		corridor:          corridor,
		status:            status,
		isAdminOverride:   isAdminOverride,
		triggeredBy:       triggeredBy,
		sourceAmountMinor: sourceMinor,
		sourceCurrency:    sourceCurrency,
		destAmountMinor:   destMinor,
		destCurrency:      destCurrency,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
	}
}

func (r *TreasuryRebalance) RebalanceRef() string            { return r.rebalanceRef }
func (r *TreasuryRebalance) Corridor() CorridorSnapshot      { return r.corridor }
func (r *TreasuryRebalance) Status() enums.RebalanceStatus   { return r.status }
func (r *TreasuryRebalance) IsAdminOverride() bool           { return r.isAdminOverride }
func (r *TreasuryRebalance) SourceAmountMinor() int64        { return r.sourceAmountMinor }
func (r *TreasuryRebalance) SourceCurrency() vo.CurrencyCode { return r.sourceCurrency }
func (r *TreasuryRebalance) DestAmountMinor() int64          { return r.destAmountMinor }
func (r *TreasuryRebalance) DestCurrency() vo.CurrencyCode   { return r.destCurrency }
func (r *TreasuryRebalance) AppliedFXRate() *float64         { return r.appliedFXRate }
func (r *TreasuryRebalance) SourceJournalID() *string        { return r.sourceJournalID }
func (r *TreasuryRebalance) DestJournalID() *string          { return r.destJournalID }
func (r *TreasuryRebalance) TriggeredBy() string             { return r.triggeredBy }
func (r *TreasuryRebalance) ApprovedBy() *string             { return r.approvedBy }
func (r *TreasuryRebalance) ExecutedBy() *string             { return r.executedBy }
func (r *TreasuryRebalance) ExecutedAt() *time.Time          { return r.executedAt }
func (r *TreasuryRebalance) ProviderRef() string             { return r.providerRef }
func (r *TreasuryRebalance) FailureReason() string           { return r.failureReason }
func (r *TreasuryRebalance) Notes() string                   { return r.notes }
func (r *TreasuryRebalance) CreatedAt() time.Time            { return r.createdAt }
func (r *TreasuryRebalance) ApprovedAt() time.Time           { return *r.approvedAt }

func (r *TreasuryRebalance) Approve(approvedByUserID, notes string) error {
	if r.status != enums.RebalancePendingApproval {
		return fmt.Errorf("cannot approve a rebalance in status %s", r.status)
	}
	now := time.Now().UTC()
	r.status = enums.RebalanceApproved
	r.approvedBy = &approvedByUserID
	r.approvedAt = &now
	r.notes = notes
	r.updatedAt = now
	return nil
}

// Cancel scraps a pending or approved rebalance that has not yet executed.
func (r *TreasuryRebalance) Cancel(reason string) error {
	if r.status == enums.RebalanceProcessing || r.status == enums.RebalanceCompleted || r.status == enums.RebalanceFailed {
		return fmt.Errorf("cannot cancel a rebalance in status %s", r.status)
	}
	now := time.Now().UTC()
	r.status = enums.RebalanceCancelled
	r.failureReason = reason
	r.updatedAt = now
	return nil
}

// BeginExecution marks the rebalance as in-flight. Called by the worker
// immediately before posting the clearing journals and calling the banking
// partner.
func (r *TreasuryRebalance) BeginExecution(executedByUserID string, fxRate float64) error {
	if r.status != enums.RebalanceApproved {
		return fmt.Errorf("rebalance must be approved before execution; current: %s", r.status)
	}
	now := time.Now().UTC()
	r.status = enums.RebalanceProcessing
	r.executedBy = &executedByUserID
	r.executedAt = &now
	r.appliedFXRate = &fxRate
	r.updatedAt = now
	return nil
}

// RecordJournals stores the IDs of the clearing journals that were posted.
// Must be called while in Processing state, before calling Complete.
func (r *TreasuryRebalance) RecordJournals(sourceJournalID, destJournalID string) error {
	if r.status != enums.RebalanceProcessing {
		return fmt.Errorf("cannot record journals on a %s rebalance", r.status)
	}
	if sourceJournalID == "" || destJournalID == "" {
		return errors.New("both journal IDs are required")
	}
	r.sourceJournalID = &sourceJournalID
	r.destJournalID = &destJournalID
	r.updatedAt = time.Now().UTC()
	return nil
}

// Complete marks the rebalance as done after the banking partner confirms
// the fund movement.
func (r *TreasuryRebalance) Complete(providerRef string) error {
	if r.status != enums.RebalanceProcessing {
		return fmt.Errorf("cannot complete a %s rebalance", r.status)
	}
	if r.sourceJournalID == nil || r.destJournalID == nil {
		return errors.New("journals must be recorded before completing a rebalance")
	}
	r.status = enums.RebalanceCompleted
	r.providerRef = providerRef
	r.updatedAt = time.Now().UTC()
	return nil
}

// Fail records that the execution failed.
func (r *TreasuryRebalance) Fail(reason string) error {
	if r.status != enums.RebalanceProcessing {
		return fmt.Errorf("cannot fail a %s rebalance", r.status)
	}
	r.status = enums.RebalanceFailed
	r.failureReason = reason
	r.updatedAt = time.Now().UTC()
	return nil
}

// ── Corridor accumulation helpers ────────────────────────────────────────────

// ThresholdExceeded returns true if the accumulated dest exposure breaches
// the configured threshold.  The check happens in the application layer using
// a freshly-loaded CorridorThresholdConfig; the aggregate does not hold the
// threshold value itself (it can change without requiring aggregate mutation).
func (r *TreasuryRebalance) IsExecutable() bool {
	return r.status == enums.RebalanceApproved
}

// SourceMoney returns the source amount as a vo.Money value.
func (r *TreasuryRebalance) SourceMoney() (vo.Money, error) {
	return vo.NewMoneyFromMinor(r.sourceAmountMinor, r.sourceCurrency)
}

// DestMoney returns the destination amount as a vo.Money value.
func (r *TreasuryRebalance) DestMoney() (vo.Money, error) {
	return vo.NewMoneyFromMinor(r.destAmountMinor, r.destCurrency)
}
