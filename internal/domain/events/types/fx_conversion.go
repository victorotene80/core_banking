package types

import "github.com/victorotene80/core_banking/internal/domain/events"

const FXConversionExecutedEventName = "fx.conversion_executed"

type FXConversionExecutedPayload struct {
	PaymentID    string
	SourceWallet string
	DestWallet   string
	DebitAmount  float64
	DebitCCY     string
	CreditAmount float64
	CreditCCY    string
	SellRate     float64
	RateSource   string
}

func NewFXConversionExecutedEvent(
	paymentID string,
	sourceWallet string,
	destWallet string,
	debitAmount float64,
	debitCCY string,
	creditAmount float64,
	creditCCY string,
	sellRate float64,
	rateSource string,
) events.DomainEvent {
	return events.NewEvent(
		FXConversionExecutedEventName,
		paymentID,
		FXConversionExecutedPayload{
			PaymentID:    paymentID,
			SourceWallet: sourceWallet,
			DestWallet:   destWallet,
			DebitAmount:  debitAmount,
			DebitCCY:     debitCCY,
			CreditAmount: creditAmount,
			CreditCCY:    creditCCY,
			SellRate:     sellRate,
			RateSource:   rateSource,
		},
		nil,
	)
}
