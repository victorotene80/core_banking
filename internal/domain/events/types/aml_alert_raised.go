package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const AMLAlertRaisedEventName = "compliance.aml_alert_raised"

type AMLAlertRaisedPayload struct {
	AMLCaseID     string
	AlertRef      string
	CustomerID    string
	RuleTriggered string
}

func NewAMLAlertRaisedEvent(
	amlCaseID string,
	alertRef string,
	customerID string,
	ruleTriggered string,
) events.DomainEvent {
	return events.NewEvent(
		AMLAlertRaisedEventName,
		amlCaseID,
		AMLAlertRaisedPayload{
			AMLCaseID:     amlCaseID,
			AlertRef:      alertRef,
			CustomerID:    customerID,
			RuleTriggered: ruleTriggered,
		},
		nil,
	)
}
