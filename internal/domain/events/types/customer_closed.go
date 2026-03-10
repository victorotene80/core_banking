package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const CustomerClosedEventName = "customer.closed"

type CustomerClosedPayload struct {
	CustomerID string
	Reason     string
	ClosedAt   time.Time
}

func NewCustomerClosedEvent(
	customerID string,
	reason string,
	closedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerClosedEventName,
		customerID,
		CustomerClosedPayload{
			CustomerID: customerID,
			Reason:     reason,
			ClosedAt:   closedAt,
		},
		nil,
	)
}
