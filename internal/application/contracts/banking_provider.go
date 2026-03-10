package contracts

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type BankingProvider interface {
	CreateVirtualAccount(ctx context.Context, in CreateVirtualAccountInput) (*VirtualAccountResponse, error)
	VerifyAccountName(ctx context.Context, accountNumber, bankCode string) (string, error)
	InitiateTransfer(ctx context.Context, in BankTransferInput) (*BankTransferResponse, error)
	GetTransferStatus(ctx context.Context, paymentReference string) (*BankTransferStatus, error)
	ParseDisbursementWebhook(payload []byte, signature string) (*DisbursementWebhookResult, error)
}

type CreateVirtualAccountInput struct {
	AccountReference string
	AccountName      string
	Currency         vo.CurrencyCode
	CustomerEmail    string
	CustomerName     string
	BVN              string
}

type VirtualAccountDetail struct {
	AccountNumber string
	AccountName   string
	BankCode      string
	BankName      string
}

type VirtualAccountResponse struct {
	AccountReference string
	Accounts         []VirtualAccountDetail
}

type BankTransferInput struct {
	Reference                string
	Narration                string
	AmountMinor              int64
	Currency                 vo.CurrencyCode
	DestinationBankCode      string
	DestinationAccountNumber string
	DestinationAccountName   string
}

type BankTransferResponse struct {
	ProviderReference string
	Status            enums.ProviderTransferStatus
	FeeMinor          int64
}

type BankTransferStatus struct {
	Reference string
	Status    enums.ProviderTransferStatus
	Comment   string
}

type DisbursementWebhookResult struct {
	EventType   string
	Reference   string
	ProviderRef string
	Status      enums.ProviderTransferStatus
	AmountMinor int64
	FeeMinor    int64
	Currency    vo.CurrencyCode
}
