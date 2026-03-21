package contracts

import (
	"context"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ProviderRouter interface {
	Register(provider DisbursementProvider)
	Route(ctx context.Context, key ProviderRoutingKey) (DisbursementProvider, error)
	RegisteredCurrencies() []vo.CurrencyCode
}
