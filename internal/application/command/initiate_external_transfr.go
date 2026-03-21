package command

import vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"

type InitiateExternalTransfer struct {
	PaymentID           string
	CustomerID          string
	DebitWalletID       string
	AmountMinor         int64
	Currency            string
	Narration           string
	ChannelID           string
	ChannelCode         string
	DeviceID            string
	IPAddress           string
	BeneficiaryName     string
	BeneficiaryAccount  string
	BeneficiaryBankCode string
	BeneficiaryBankName string
	InitiatedBy         vo.Actor
}
