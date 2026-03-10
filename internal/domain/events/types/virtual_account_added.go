package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const VirtualAccountAddedEventName = "wallet.virtual_account_added"

type VirtualAccountAddedPayload struct {
	WalletID      string
	AccountNumber string
	BankName      string
	IsPrimary     bool
}

func NewVirtualAccountAddedEvent(
	walletID string,
	accountNumber string,
	bankName string,
	isPrimary bool,
) events.DomainEvent {
	return events.NewEvent(
		VirtualAccountAddedEventName,
		walletID,
		VirtualAccountAddedPayload{
			WalletID:      walletID,
			AccountNumber: accountNumber,
			BankName:      bankName,
			IsPrimary:     isPrimary,
		},
		nil,
	)
}
