package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const SARFiledEventName = "compliance.sar_filed"

type SARFiledPayload struct {
	AMLCaseID  string
	AlertRef   string
	SARRef     string
	CustomerID string
}

func NewSARFiledEvent(
	amlCaseID string,
	alertRef string,
	sarRef string,
	customerID string,
) events.DomainEvent {
	return events.NewEvent(
		SARFiledEventName,
		amlCaseID,
		SARFiledPayload{
			AMLCaseID:  amlCaseID,
			AlertRef:   alertRef,
			SARRef:     sarRef,
			CustomerID: customerID,
		},
		nil,
	)
}
