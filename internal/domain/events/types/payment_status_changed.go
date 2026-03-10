package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const PaymentStatusChangedEventName = "payment.status_changed"

type PaymentStatusChangedPayload struct {
	PaymentID string
	OldStatus string
	NewStatus string
	Reason    string
}

func NewPaymentStatusChangedEvent(
	paymentID string,
	oldStatus string,
	newStatus string,
	reason string,
) events.DomainEvent {
	return events.NewEvent(
		PaymentStatusChangedEventName,
		paymentID,
		PaymentStatusChangedPayload{
			PaymentID: paymentID,
			OldStatus: oldStatus,
			NewStatus: newStatus,
			Reason:    reason,
		},
		nil,
	)
}
