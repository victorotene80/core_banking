package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
)

const SanctionFalsePositiveClearedEventName = "compliance.sanction_false_positive_cleared"

type SanctionFalsePositiveClearedPayload struct {
	CustomerID string
	AMLCaseID  string
	ResolvedBy string
	OccurredAt time.Time
}

func NewSanctionFalsePositiveClearedEvent(
	customerID string,
	amlCaseID string,
	resolvedBy string,
	occurredAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		SanctionFalsePositiveClearedEventName,
		customerID,
		SanctionFalsePositiveClearedPayload{
			CustomerID: customerID,
			AMLCaseID:  amlCaseID,
			ResolvedBy: resolvedBy,
			OccurredAt: occurredAt,
		},
		nil,
	)
}
