package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const ProviderRegisteredEventName = "provider.registered"

type ProviderRegisteredPayload struct {
	ProviderID   string
	Code         string
	Name         string
	ProviderType string
}

func NewProviderRegisteredEvent(
	providerID string,
	code string,
	name string,
	providerType string,
) events.DomainEvent {
	return events.NewEvent(
		ProviderRegisteredEventName,
		providerID,
		ProviderRegisteredPayload{
			ProviderID:   providerID,
			Code:         code,
			Name:         name,
			ProviderType: providerType,
		},
		nil,
	)
}
