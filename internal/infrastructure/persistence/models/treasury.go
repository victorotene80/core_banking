package models

import (
	"database/sql"
	"time"
)

type TreasuryCorridorModel struct {
	ID                      string       `db:"id"`
	ProviderID              string       `db:"provider_id"`
	ProviderCode            string       `db:"provider_code"`
	SourceCurrency          string       `db:"source_currency"` // CHAR(3)
	DestCurrency            string       `db:"dest_currency"`   // CHAR(3)
	SourceSuspenseGL        string       `db:"source_suspense_gl"`
	DestSuspenseGL          string       `db:"dest_suspense_gl"`
	DestSettlementGL        string       `db:"dest_settlement_gl"`
	RebalanceThresholdMinor int64        `db:"rebalance_threshold_minor"`
	AutoRebalanceEnabled    bool         `db:"auto_rebalance_enabled"`
	AccumulatedSourceMinor  int64        `db:"accumulated_source_minor"`
	AccumulatedDestMinor    int64        `db:"accumulated_dest_minor"`
	LastRebalancedAt        sql.NullTime `db:"last_rebalanced_at"`
	CreatedAt               time.Time    `db:"created_at"`
	UpdatedAt               time.Time    `db:"updated_at"`
}
