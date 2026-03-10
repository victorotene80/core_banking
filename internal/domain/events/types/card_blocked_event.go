package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardBlockedEventName = "card.blocked"

type CardBlockedPayload struct {
	CardID         string
	Reason         string
	PINFailedCount int
	BlockedAt      string
}

func NewCardBlockedEvent(
	cardID string,
	reason string,
	pinFailedCount int,
	blockedAt string,
) events.DomainEvent {
	return events.NewEvent(
		CardBlockedEventName,
		cardID,
		CardBlockedPayload{
			CardID:         cardID,
			Reason:         reason,
			PINFailedCount: pinFailedCount,
			BlockedAt:      blockedAt,
		},
		nil,
	)
}
