package command

import (
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// command/initiate_international_transfer.go
type InitiateInternationalTransfer struct {
    PaymentID          string
    CustomerID         string
    SourceWalletID     string
    ChannelID          string
    ProviderID         string          // ← add this
    ProviderCode       string          // ← add this (used for disbursement worker)
    FXQuoteID          string
    GrossAmountMinor   int64
    SourceCurrency     vo.CurrencyCode
    DestCurrency       vo.CurrencyCode
    BeneficiaryName    string
    BeneficiaryAccount string
    BeneficiaryBankCode string
    BeneficiaryBankName string
    Narration          string
    DeviceID           string
    IPAddress          string
}
