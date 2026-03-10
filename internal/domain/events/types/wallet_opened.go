package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const WalletOpenedEventName = "wallet.opened"

type WalletOpenedPayload struct {
	WalletID     string
	WalletNumber string
	CustomerID   string
	Currency     string
}

func NewWalletOpenedEvent(
	walletID string,
	walletNumber string,
	customerID string,
	currency string,
) events.DomainEvent {
	return events.NewEvent(
		WalletOpenedEventName,
		walletID,
		WalletOpenedPayload{
			WalletID:     walletID,
			WalletNumber: walletNumber,
			CustomerID:   customerID,
			Currency:     currency,
		},
		nil,
	)
}
