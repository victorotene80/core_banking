package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const CustomerSanctionedEventName = "customer.sanctioned"

type CustomerSanctionedPayload struct {
	CustomerID   string
	RiskRating   string
	IsPEP        bool
	IsSanctioned bool
	ReviewedAt   time.Time
}

func NewCustomerSanctionedEvent(
	customerID string,
	riskRating string,
	isPEP bool,
	isSanctioned bool,
	reviewedAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerSanctionedEventName,
		customerID,
		CustomerSanctionedPayload{
			CustomerID:   customerID,
			RiskRating:   riskRating,
			IsPEP:        isPEP,
			IsSanctioned: isSanctioned,
			ReviewedAt:   reviewedAt,
		},
		nil,
	)
}
