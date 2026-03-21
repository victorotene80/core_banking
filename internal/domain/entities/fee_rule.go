// fee_rule.go — add to the entities package
//
// FeeRule mirrors config.fee_rules. It is read-only from the application layer
// (fee rules are managed via migration/admin, not through domain operations).

package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type FeeRule struct {
	id            string
	code          string
	name          string
	appliesTo     enums.EntryKind // ledger.entry_kind
	currencyCode  vo.CurrencyCode
	isPercentage  bool
	flatAmount    *vo.Money // nil when percentage-only
	percentageRate float64
	minimumFee    vo.Money
	maximumFee    *vo.Money // nil when uncapped
	applyVAT      bool
	waiveBelow    *vo.Money // nil when no waiver threshold
	incomeGLCode  *vo.GLCode
	effectiveFrom time.Time
	effectiveTo   *time.Time
	isActive      bool
	createdAt     time.Time
	updatedAt     time.Time
}

func NewFeeRule(
	id, code, name string,
	appliesTo enums.EntryKind,
	currency vo.CurrencyCode,
	isPercentage bool,
	flatAmount *vo.Money,
	percentageRate float64,
	minimumFee vo.Money,
	maximumFee *vo.Money,
	applyVAT bool,
	waiveBelow *vo.Money,
	incomeGLCode *vo.GLCode,
	effectiveFrom time.Time,
	effectiveTo *time.Time,
	isActive bool,
) *FeeRule {
	now := time.Now().UTC()
	return &FeeRule{
		id: id, code: code, name: name,
		appliesTo:      appliesTo,
		currencyCode:   currency,
		isPercentage:   isPercentage,
		flatAmount:     flatAmount,
		percentageRate: percentageRate,
		minimumFee:     minimumFee,
		maximumFee:     maximumFee,
		applyVAT:       applyVAT,
		waiveBelow:     waiveBelow,
		incomeGLCode:   incomeGLCode,
		effectiveFrom:  effectiveFrom,
		effectiveTo:    effectiveTo,
		isActive:       isActive,
		createdAt:      now,
		updatedAt:      now,
	}
}

func (f *FeeRule) ID() string                   { return f.id }
func (f *FeeRule) Code() string                 { return f.code }
func (f *FeeRule) Name() string                 { return f.name }
func (f *FeeRule) AppliesTo() enums.EntryKind   { return f.appliesTo }
func (f *FeeRule) Currency() vo.CurrencyCode    { return f.currencyCode }
func (f *FeeRule) IsPercentage() bool           { return f.isPercentage }
func (f *FeeRule) FlatAmount() *vo.Money        { return f.flatAmount }
func (f *FeeRule) PercentageRate() float64      { return f.percentageRate }
func (f *FeeRule) MinimumFee() vo.Money         { return f.minimumFee }
func (f *FeeRule) MaximumFee() *vo.Money        { return f.maximumFee }
func (f *FeeRule) ApplyVAT() bool               { return f.applyVAT }
func (f *FeeRule) WaiveBelow() *vo.Money        { return f.waiveBelow }
func (f *FeeRule) IncomeGLCode() *vo.GLCode     { return f.incomeGLCode }
func (f *FeeRule) IsActive() bool               { return f.isActive }
func (f *FeeRule) EffectiveFrom() time.Time     { return f.effectiveFrom }
func (f *FeeRule) EffectiveTo() *time.Time      { return f.effectiveTo }

// Calculate returns the fee amount in minor units for the given transaction
// amount (also in minor units), respecting min/max caps and the waive-below
// threshold.
func (f *FeeRule) Compute(amountMinor int64) int64 {
	if f.waiveBelow != nil && amountMinor < f.waiveBelow.MinorUnits() {
		return 0
	}

	var feeMinor int64
	if f.isPercentage {
		feeMinor = int64(float64(amountMinor) * f.percentageRate / 100)
	} else if f.flatAmount != nil {
		feeMinor = f.flatAmount.MinorUnits()
	}

	// Apply minimum.
	if feeMinor < f.minimumFee.MinorUnits() {
		feeMinor = f.minimumFee.MinorUnits()
	}

	// Apply maximum if set.
	if f.maximumFee != nil && feeMinor > f.maximumFee.MinorUnits() {
		feeMinor = f.maximumFee.MinorUnits()
	}

	return feeMinor
}

// IsActiveOn returns true when the rule is in effect on the given time.
func (f *FeeRule) IsActiveOn(t time.Time) bool {
	if !f.isActive {
		return false
	}
	if t.Before(f.effectiveFrom) {
		return false
	}
	if f.effectiveTo != nil && t.After(*f.effectiveTo) {
		return false
	}
	return true
}