package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const CustomerSanctionedAndFrozenEventName = "compliance.customer_sanctioned_and_frozen"

type CustomerSanctionedAndFrozenPayload struct {
	CustomerID     string
	CustomerNumber string
	WalletsFrozen  int
	AMLCaseID      string
	AlertRef       string
	MatchedList    string
	OccurredAt     time.Time
}

func NewCustomerSanctionedAndFrozenEvent(
	customerID string,
	customerNumber string,
	walletsFrozen int,
	amlCaseID string,
	alertRef string,
	matchedList string,
	occurredAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerSanctionedAndFrozenEventName,
		customerID,
		CustomerSanctionedAndFrozenPayload{
			CustomerID:     customerID,
			CustomerNumber: customerNumber,
			WalletsFrozen:  walletsFrozen,
			AMLCaseID:      amlCaseID,
			AlertRef:       alertRef,
			MatchedList:    matchedList,
			OccurredAt:     occurredAt,
		},
		nil,
	)
}
