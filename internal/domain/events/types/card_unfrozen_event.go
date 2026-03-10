package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardUnfrozenEventName = "card.unfrozen"

type CardUnfrozenPayload struct {
	CardID     string
	UnfrozenAt string
}

func NewCardUnfrozenEvent(
	cardID string,
	unfrozenAt string,
) events.DomainEvent {
	return events.NewEvent(
		CardUnfrozenEventName,
		cardID,
		CardUnfrozenPayload{
			CardID:     cardID,
			UnfrozenAt: unfrozenAt,
		},
		nil,
	)
}
