package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const WalletClosedEventName = "wallet.closed"

type WalletClosedPayload struct {
	WalletID string
	Reason   string
}

func NewWalletClosedEvent(
	walletID string,
	reason string,
) events.DomainEvent {
	return events.NewEvent(
		WalletClosedEventName,
		walletID,
		WalletClosedPayload{
			WalletID: walletID,
			Reason:   reason,
		},
		nil,
	)
}
