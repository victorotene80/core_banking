package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const WalletFrozenEventName = "wallet.frozen"

type WalletFrozenPayload struct {
	WalletID string
	Reason   string
}

func NewWalletFrozenEvent(
	walletID string,
	reason string,
) events.DomainEvent {
	return events.NewEvent(
		WalletFrozenEventName,
		walletID,
		WalletFrozenPayload{
			WalletID: walletID,
			Reason:   reason,
		},
		nil,
	)
}
