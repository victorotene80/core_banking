package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

type KYCTierUpgradedPayload struct {
	CustomerID string
	OldTier    string
	NewTier    string
	ExpiresAt  *time.Time
	UpgradedAt time.Time
}

const KYCTierUpgradedEventName = "customer.kyc_tier_upgraded"

func NewKYCTierUpgradedEvent(
	customerID string,
	oldTier string,
	newTier string,
	expiresAt *time.Time,
	upgradedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		KYCTierUpgradedEventName,
		customerID,
		KYCTierUpgradedPayload{
			CustomerID: customerID,
			OldTier:    oldTier,
			NewTier:    newTier,
			ExpiresAt:  expiresAt,
			UpgradedAt: upgradedAt,
		},
		nil,
	)
}
