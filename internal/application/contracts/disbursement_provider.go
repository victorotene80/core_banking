package contracts

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type DisbursementInput struct {
	Reference                string
	BeneficiaryAccountNumber string
	BeneficiaryBankCode      string
	BeneficiaryAccountName   string
	AmountMinor              int64
	Currency                 vo.CurrencyCode
	Narration                string
}

type DisbursementResponse struct {
	ProviderReference string
	Status            enums.DisbursementStatus
	FeeMinor          int64
}

type DisbursementStatusResponse struct {
	Reference   string
	ProviderRef string
	Status      enums.DisbursementStatus
	Comment     string
}

type DisbursementWebhookEvent struct {
	EventType   string
	Reference   string
	ProviderRef string
	Status      enums.DisbursementStatus
	AmountMinor int64
	FeeMinor    int64
	Currency    vo.CurrencyCode
}

type DisbursementProvider interface {
	Disburse(ctx context.Context, in DisbursementInput) (*DisbursementResponse, error)
	GetStatus(ctx context.Context, reference string) (*DisbursementStatusResponse, error)
	ParseWebhook(payload []byte, signature string) (*DisbursementWebhookEvent, error)
	ProviderCode() string
	SupportedCurrency() vo.CurrencyCode
}

// ProviderRoutingKey identifies which DisbursementProvider to use.
// Currently keyed by destination currency only.
// Extend this struct when you need per-country or per-rail granularity —
// existing call sites only need to populate the new fields where relevant.
type ProviderRoutingKey struct {
	DestCurrency vo.CurrencyCode
	// Future fields — add here without breaking existing callers:
	// DestCountry string   // e.g. "NG", "GH"
	// Rail        string   // "nip", "mobile_money", "bank_transfer"
	// AmountMinor int64    // for amount-threshold routing
}
