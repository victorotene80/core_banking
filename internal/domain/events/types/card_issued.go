package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const CardIssuedEventName = "card.issued"

type CardIssuedPayload struct {
	CardID     string
	WalletID   string
	CustomerID string
	CardType   string
	Network    string
}

func NewCardIssuedEvent(
	cardID string,
	walletID string,
	customerID string,
	cardType string,
	network string,
) events.DomainEvent {
	return events.NewEvent(
		CardIssuedEventName,
		cardID,
		CardIssuedPayload{
			CardID:     cardID,
			WalletID:   walletID,
			CustomerID: customerID,
			CardType:   cardType,
			Network:    network,
		},
		nil,
	)
}
