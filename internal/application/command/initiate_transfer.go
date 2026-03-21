package command

import (
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

// InitiateLocalTransfer covers two paths:
//
//	A. INTERNAL — both wallets live on Sirara.
//	   ChannelCode = "INTERNAL"
//	   CreditWalletID must be populated.
//	   No provider is called. The journal posts immediately and both
//	   wallets are updated in the same transaction.
//
//	B. EXTERNAL — destination is an account at another bank (NIP/USSD).
//	   ChannelCode = "NIP" (or "USSD", "BANK_TFR").
//	   CreditWalletID is nil.
//	   BeneficiaryAccount + BeneficiaryBankCode are required.
//	   A single-sided journal is posted (DR wallet / CR suspense).
//	   The disbursement worker handles the outbound call and final clearing.
type InitiateLocalTransfer struct {
	// Caller-generated UUID — used as payments.orders.id.
	PaymentID  string
	CustomerID string

	// Source
	DebitWalletID string
	Currency      vo.CurrencyCode

	// Amount in minor units (kobo for NGN, pesewas for GHS, etc.)
	AmountMinor int64

	// Destination — exactly one of the two groups must be populated.

	// Group A: internal Sirara wallet
	CreditWalletID *string // nil for external transfers

	// Group B: external bank account
	BeneficiaryName     string
	BeneficiaryAccount  string
	BeneficiaryBankCode string
	BeneficiaryBankName string

	// Routing
	ChannelID   string // FK to payments.channels.id
	ChannelCode string // "INTERNAL" | "NIP" | "USSD" | "BANK_TFR"

	Narration      string
	DeviceID       string
	IPAddress      string
	IdempotencyKey string
}

// InitiateLocalTransferResult is returned to the API layer.
type InitiateLocalTransferResult struct {
	PaymentID   string
	PaymentRef  string
	AmountMinor int64
	FeeMinor    int64
	Status      string // vo.PaymentStatus string
}
