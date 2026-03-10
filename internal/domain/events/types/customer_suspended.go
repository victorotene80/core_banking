package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const CustomerSuspendedEventName = "customer.suspended"

type CustomerSuspendedPayload struct {
	CustomerID  string
	Reason      string
	SuspendedAt time.Time
}

func NewCustomerSuspendedEvent(
	customerID string,
	reason string,
	suspendedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerSuspendedEventName,
		customerID,
		CustomerSuspendedPayload{
			CustomerID:  customerID,
			Reason:      reason,
			SuspendedAt: suspendedAt,
		},
		nil,
	)
}
