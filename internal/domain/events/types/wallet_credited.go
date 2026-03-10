package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const WalletCreditedEventName = "wallet.credited"

type WalletCreditedPayload struct {
	WalletID   string
	Amount     float64
	Currency   string
	NewBalance float64
}

func NewWalletCreditedEvent(
	walletID string,
	amount float64,
	currency string,
	newBalance float64,
) events.DomainEvent {
	return events.NewEvent(
		WalletCreditedEventName,
		walletID,
		WalletCreditedPayload{
			WalletID:   walletID,
			Amount:     amount,
			Currency:   currency,
			NewBalance: newBalance,
		},
		nil,
	)
}
