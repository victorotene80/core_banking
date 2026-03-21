package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type TreasuryCorridor struct {
	id                      string
	providerID              string
	providerCode            string
	sourceCurrency          vo.CurrencyCode
	destCurrency            vo.CurrencyCode
	sourceSuspenseGL        vo.GLCode
	destSuspenseGL          vo.GLCode
	destSettlementGL        vo.GLCode
	rebalanceThresholdMinor int64
	autoRebalanceEnabled    bool
	accumulatedSourceMinor  int64
	accumulatedDestMinor    int64
	lastRebalancedAt        *time.Time
}

func NewTreasuryCorridor(
	id, providerID, providerCode string,
	source, dest vo.CurrencyCode,
	sourceSuspenseGL, destSuspenseGL, destSettlementGL vo.GLCode,
	thresholdMinor int64,
	autoRebalance bool,
) *TreasuryCorridor {
	return &TreasuryCorridor{
		id:                      id,
		providerID:              providerID,
		providerCode:            providerCode,
		sourceCurrency:          source,
		destCurrency:            dest,
		sourceSuspenseGL:        sourceSuspenseGL,
		destSuspenseGL:          destSuspenseGL,
		destSettlementGL:        destSettlementGL,
		rebalanceThresholdMinor: thresholdMinor,
		autoRebalanceEnabled:    autoRebalance,
	}
}

func ReconstituteTreasuryCorridor(
	id, providerID, providerCode string,
	source, dest vo.CurrencyCode,
	sourceSuspenseGL, destSuspenseGL, destSettlementGL vo.GLCode,
	thresholdMinor int64,
	autoRebalance bool,
	accumulatedSourceMinor, accumulatedDestMinor int64,
	lastRebalancedAt *time.Time,
) *TreasuryCorridor {
	return &TreasuryCorridor{
		id:                      id,
		providerID:              providerID,
		providerCode:            providerCode,
		sourceCurrency:          source,
		destCurrency:            dest,
		sourceSuspenseGL:        sourceSuspenseGL,
		destSuspenseGL:          destSuspenseGL,
		destSettlementGL:        destSettlementGL,
		rebalanceThresholdMinor: thresholdMinor,
		autoRebalanceEnabled:    autoRebalance,
		accumulatedSourceMinor:  accumulatedSourceMinor,
		accumulatedDestMinor:    accumulatedDestMinor,
		lastRebalancedAt:        lastRebalancedAt,
	}
}

func (c *TreasuryCorridor) ID() string                      { return c.id }
func (c *TreasuryCorridor) ProviderID() string              { return c.providerID }
func (c *TreasuryCorridor) ProviderCode() string            { return c.providerCode }
func (c *TreasuryCorridor) SourceCurrency() vo.CurrencyCode { return c.sourceCurrency }
func (c *TreasuryCorridor) DestCurrency() vo.CurrencyCode   { return c.destCurrency }
func (c *TreasuryCorridor) SourceSuspenseGL() vo.GLCode     { return c.sourceSuspenseGL }
func (c *TreasuryCorridor) DestSuspenseGL() vo.GLCode       { return c.destSuspenseGL }
func (c *TreasuryCorridor) DestSettlementGL() vo.GLCode     { return c.destSettlementGL }
func (c *TreasuryCorridor) AutoRebalanceEnabled() bool      { return c.autoRebalanceEnabled }
func (c *TreasuryCorridor) AccumulatedSourceMinor() int64   { return c.accumulatedSourceMinor }
func (c *TreasuryCorridor) AccumulatedDestMinor() int64     { return c.accumulatedDestMinor }
func (c *TreasuryCorridor) LastRebalancedAt() *time.Time    { return c.lastRebalancedAt }
func (c *TreasuryCorridor) RebalanceThresholdMinor() int64 {
	return c.rebalanceThresholdMinor
}

func (c *TreasuryCorridor) ThresholdBreached() bool {
	return c.accumulatedDestMinor >= c.rebalanceThresholdMinor
}

// Accumulate adds to the running exposure counters after a successful transfer.
// Called inside the same DB transaction as the transfer journals.
func (c *TreasuryCorridor) Accumulate(sourceMinorDelta, destMinorDelta int64) {
	c.accumulatedSourceMinor += sourceMinorDelta
	c.accumulatedDestMinor += destMinorDelta
}

// ResetAccumulation zeros the counters after a rebalance completes.
func (c *TreasuryCorridor) ResetAccumulation() {
	now := time.Now().UTC()
	c.accumulatedSourceMinor = 0
	c.accumulatedDestMinor = 0
	c.lastRebalancedAt = &now
}

// SnapshotForRebalance returns the values the rebalance aggregate needs
// at the moment a rebalance is triggered.
func (c *TreasuryCorridor) SnapshotForRebalance() (sourceMinor, destMinor int64) {
	return c.accumulatedSourceMinor, c.accumulatedDestMinor
}
