package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardActivatedEventName = "card.activated"

type CardActivatedPayload struct {
	CardID      string
	ActivatedAt string
}

func NewCardActivatedEvent(
	cardID string,
	activatedAt string,
) events.DomainEvent {
	return events.NewEvent(
		CardActivatedEventName,
		cardID,
		CardActivatedPayload{
			CardID:      cardID,
			ActivatedAt: activatedAt,
		},
		nil,
	)
}
