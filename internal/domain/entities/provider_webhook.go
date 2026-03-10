package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
)

type ProviderWebhook struct {
	id            string
	providerID    string
	eventType     string
	eventID       string // provider's idempotency key
	payload       map[string]any
	headers       map[string]any
	status        enums.WebhookStatus
	paymentID     *string
	walletTxnID   *string
	processedAt   *time.Time
	failureReason string
	retryCount    int
	receivedAt    time.Time
}

func NewProviderWebhook(id, providerID, eventType, eventID string, payload map[string]any) *ProviderWebhook {
	return &ProviderWebhook{
		id: id, providerID: providerID,
		eventType: eventType, eventID: eventID,
		payload: payload, status: enums.WebhookReceived,
		receivedAt: time.Now().UTC(),
	}
}

func (w *ProviderWebhook) ID() string                  { return w.id }
func (w *ProviderWebhook) ProviderID() string          { return w.providerID }
func (w *ProviderWebhook) EventType() string           { return w.eventType }
func (w *ProviderWebhook) EventID() string             { return w.eventID }
func (w *ProviderWebhook) Status() enums.WebhookStatus { return w.status }
func (w *ProviderWebhook) RetryCount() int             { return w.retryCount }
func (w *ProviderWebhook) Payload() map[string]any     { return w.payload }
func (w *ProviderWebhook) PaymentID() *string          { return w.paymentID }
func (w *ProviderWebhook) WalletTxnID() *string        { return w.walletTxnID }

func (w *ProviderWebhook) MarkProcessed(paymentID, walletTxnID *string) {
	now := time.Now().UTC()
	w.status = enums.WebhookProcessed
	w.processedAt = &now
	w.paymentID = paymentID
	w.walletTxnID = walletTxnID
}

func (w *ProviderWebhook) MarkFailed(reason string) {
	w.status = enums.WebhookFailed
	w.failureReason = reason
	w.retryCount++
}

func (w *ProviderWebhook) Ignore(reason string) {
	w.status = enums.WebhookIgnored
	w.failureReason = reason
}
