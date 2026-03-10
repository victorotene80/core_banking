package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const CustomerReinstatedEventName = "customer.reinstated"

type CustomerReinstatedPayload struct {
	CustomerID   string
	ReinstatedAt time.Time
}

func NewCustomerReinstatedEvent(
	customerID string,
	reinstatedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerReinstatedEventName,
		customerID,
		CustomerReinstatedPayload{
			CustomerID:   customerID,
			ReinstatedAt: reinstatedAt,
		},
		nil,
	)
}
