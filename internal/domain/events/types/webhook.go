package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const WebhookReceivedEventName = "provider.webhook_received"

type WebhookReceivedPayload struct {
	ProviderID string
	EventType  string
	EventID    string
}

func NewWebhookReceivedEvent(
	providerID string,
	eventType string,
	eventID string,
) events.DomainEvent {
	return events.NewEvent(
		WebhookReceivedEventName,
		providerID,
		WebhookReceivedPayload{
			ProviderID: providerID,
			EventType:  eventType,
			EventID:    eventID,
		},
		nil,
	)
}
