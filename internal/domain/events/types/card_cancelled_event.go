package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardCancelledEventName = "card.cancelled"

type CardCancelledPayload struct {
	CardID      string
	Reason      string
	CancelledAt string
}

func NewCardCancelledEvent(
	cardID string,
	reason string,
	cancelledAt string,
) events.DomainEvent {
	return events.NewEvent(
		CardCancelledEventName,
		cardID,
		CardCancelledPayload{
			CardID:      cardID,
			Reason:      reason,
			CancelledAt: cancelledAt,
		},
		nil,
	)
}
