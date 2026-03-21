package messaging

// Topic constants — single source of truth for all message names in the system.
// Producers and consumers both import from here so topic strings never drift.
const (
	// Payment lifecycle
	TopicPaymentInitiated  = "payment.initiated"
	TopicPaymentCompleted  = "payment.completed"
	TopicPaymentFailed     = "payment.failed"
	TopicPaymentReversed   = "payment.reversed"

	// Wallet
	TopicWalletCredited    = "wallet.credited"
	TopicWalletDebited     = "wallet.debited"

	// International transfer
	TopicIntlTransferInitiated    = "intl_transfer.initiated"
	TopicIntlTransferDisbursed    = "intl_transfer.disbursed"
	TopicIntlTransferFailed       = "intl_transfer.failed"

	// Provider webhooks
	TopicProviderWebhookReceived  = "provider.webhook.received"

	// Outbox relay (internal — not exposed to external consumers)
	TopicOutboxRelay              = "outbox.relay"
)