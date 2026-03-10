package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const WalletDebitedEventName = "wallet.debited"

type WalletDebitedPayload struct {
	WalletID   string
	Amount     float64
	Currency   string
	NewBalance float64
}

func NewWalletDebitedEvent(
	walletID string,
	amount float64,
	currency string,
	newBalance float64,
) events.DomainEvent {
	return events.NewEvent(
		WalletDebitedEventName,
		walletID,
		WalletDebitedPayload{
			WalletID:   walletID,
			Amount:     amount,
			Currency:   currency,
			NewBalance: newBalance,
		},
		nil,
	)
}
