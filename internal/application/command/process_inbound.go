package command

import (
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
)

// ProcessCollectionWebhook is dispatched when Monnify fires a
// SUCCESSFUL_TRANSACTION event for an inbound deposit.
type ProcessCollectionWebhook struct {
	ProviderID string
	ChannelID  string // pre-resolved at delivery layer (NIP channel UUID)
	Result     appcontracts.CollectionWebhookResult
}

// ProcessDisbursementCallback is dispatched when Monnify fires
// a SUCCESS/FAILED event for an outbound transfer.
type ProcessDisbursementCallback struct {
	Result appcontracts.DisbursementWebhookResult
}
