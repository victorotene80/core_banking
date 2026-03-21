package entities

import (
    "time"
    vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CorridorFeeRule struct {
    id             string
    sourceCurrency vo.CurrencyCode
    destCurrency   vo.CurrencyCode
    flatFeeMinor   int64
    percentageRate float64
    minFeeMinor    int64
    maxFeeMinor    *int64
    spreadRate     float64
    feeIncomeGL    vo.GLCode
    spreadIncomeGL vo.GLCode
    effectiveFrom  time.Time
    effectiveTo    *time.Time
}

func NewCorridorFeeRule(
    id string,
    source, dest vo.CurrencyCode,
    flatMinor int64,
    pctRate float64,
    minMinor int64,
    maxMinor *int64,
    spreadRate float64,
    feeGL, spreadGL vo.GLCode,
    effectiveFrom time.Time,
    effectiveTo *time.Time,
) *CorridorFeeRule {
    return &CorridorFeeRule{
        id:             id,
        sourceCurrency: source,
        destCurrency:   dest,
        flatFeeMinor:   flatMinor,
        percentageRate: pctRate,
        minFeeMinor:    minMinor,
        maxFeeMinor:    maxMinor,
        spreadRate:     spreadRate,
        feeIncomeGL:    feeGL,
        spreadIncomeGL: spreadGL,
        effectiveFrom:  effectiveFrom,
        effectiveTo:    effectiveTo,
    }
}

func (r *CorridorFeeRule) ID() string                  { return r.id }
func (r *CorridorFeeRule) SourceCurrency() vo.CurrencyCode { return r.sourceCurrency }
func (r *CorridorFeeRule) DestCurrency() vo.CurrencyCode   { return r.destCurrency }
func (r *CorridorFeeRule) FlatFeeMinor() int64         { return r.flatFeeMinor }
func (r *CorridorFeeRule) PercentageRate() float64     { return r.percentageRate }
func (r *CorridorFeeRule) MinFeeMinor() int64          { return r.minFeeMinor }
func (r *CorridorFeeRule) MaxFeeMinor() *int64         { return r.maxFeeMinor }
func (r *CorridorFeeRule) SpreadRate() float64         { return r.spreadRate }
func (r *CorridorFeeRule) FeeIncomeGL() vo.GLCode      { return r.feeIncomeGL }
func (r *CorridorFeeRule) SpreadIncomeGL() vo.GLCode   { return r.spreadIncomeGL }

// IsActiveOn returns true if the rule is in effect on the given date.
func (r *CorridorFeeRule) IsActiveOn(t time.Time) bool {
    if t.Before(r.effectiveFrom) {
        return false
    }
    if r.effectiveTo != nil && t.After(*r.effectiveTo) {
        return false
    }
    return true
}