package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const PaymentInitiatedEventName = "payment.initiated"

type PaymentInitiatedPayload struct {
	PaymentID string
	Ref       string
	Direction string
	Amount    float64
	Currency  string
}

func NewPaymentInitiatedEvent(
	paymentID string,
	ref string,
	direction string,
	amount float64,
	currency string,
) events.DomainEvent {
	return events.NewEvent(
		PaymentInitiatedEventName,
		paymentID,
		PaymentInitiatedPayload{
			PaymentID: paymentID,
			Ref:       ref,
			Direction: direction,
			Amount:    amount,
			Currency:  currency,
		},
		nil,
	)
}
