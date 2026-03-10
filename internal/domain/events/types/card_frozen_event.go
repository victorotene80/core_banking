package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardFrozenEventName = "card.frozen"

type CardFrozenPayload struct {
	CardID   string
	Reason   string
	FrozenAt string
}

func NewCardFrozenEvent(
	cardID string,
	reason string,
	frozenAt string,
) events.DomainEvent {
	return events.NewEvent(
		CardFrozenEventName,
		cardID,
		CardFrozenPayload{
			CardID:   cardID,
			Reason:   reason,
			FrozenAt: frozenAt,
		},
		nil,
	)
}
