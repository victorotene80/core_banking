package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const AMLAlertResolvedEventName = "compliance.aml_alert_resolved"

type AMLAlertResolvedPayload struct {
	AMLCaseID string
	AlertRef  string
	Notes     string
}

func NewAMLAlertResolvedEvent(
	amlCaseID string,
	alertRef string,
	notes string,
) events.DomainEvent {
	return events.NewEvent(
		AMLAlertResolvedEventName,
		amlCaseID,
		AMLAlertResolvedPayload{
			AMLCaseID: amlCaseID,
			AlertRef:  alertRef,
			Notes:     notes,
		},
		nil,
	)
}
