package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

type CustomerActivatedPayload struct {
	CustomerID  string
	KYCTier     string
	ActivatedAt time.Time
}

const CustomerActivatedEventName = "customer.activated"

func NewCustomerActivatedEvent(
	customerID string,
	kycTier string,
	activatedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerActivatedEventName,
		customerID,
		CustomerActivatedPayload{
			CustomerID:  customerID,
			KYCTier:     kycTier,
			ActivatedAt: activatedAt,
		},
		nil,
	)
}
