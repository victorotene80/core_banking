package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const PaymentCompletedEventName = "payment.completed"

type PaymentCompletedPayload struct {
	PaymentID   string
	Ref         string
	Amount      float64
	Currency    string
	ExternalRef string
}

func NewPaymentCompletedEvent(
	paymentID string,
	ref string,
	amount float64,
	currency string,
	externalRef string,
) events.DomainEvent {
	return events.NewEvent(
		PaymentCompletedEventName,
		paymentID,
		PaymentCompletedPayload{
			PaymentID:   paymentID,
			Ref:         ref,
			Amount:      amount,
			Currency:    currency,
			ExternalRef: externalRef,
		},
		nil,
	)
}
