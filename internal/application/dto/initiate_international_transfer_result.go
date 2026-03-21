package dto

import (
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type InitiateInternationalTransferResult struct {
	PaymentID       string
	PaymentRef      string
	GrossDebitMinor int64
	FeeMinor        int64
	CreditMinor     int64
	DestCurrency    vo.CurrencyCode
	AppliedFXRate   float64
	Status          string
}
