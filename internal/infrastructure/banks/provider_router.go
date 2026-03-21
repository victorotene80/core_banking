package banks

import (
	"context"
	"fmt"
	"sync"

	"github.com/victorotene80/core_banking/internal/application/contracts"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	errors "github.com/victorotene80/core_banking/internal/infrastructure"
)

// InMemoryProviderRouter is a thread-safe ProviderRouter that is populated
// at bootstrap time.  It is intentionally simple: one provider per destination
// currency.  Extend ProviderRoutingKey if you need per-country or per-rail
// granularity later.
type InMemoryProviderRouter struct {
	mu        sync.RWMutex
	providers map[vo.CurrencyCode]contracts.DisbursementProvider
}

func NewProviderRouter() *InMemoryProviderRouter {
	return &InMemoryProviderRouter{
		providers: make(map[vo.CurrencyCode]contracts.DisbursementProvider),
	}
}

// Register adds a provider for a destination currency.
// Panics on duplicate registration to surface misconfiguration at startup.
func (r *InMemoryProviderRouter) Register(p contracts.DisbursementProvider) {
	r.mu.Lock()
	defer r.mu.Unlock()

	cur := p.SupportedCurrency()
	if _, exists := r.providers[cur]; exists {
		panic(fmt.Sprintf("ProviderRouter: duplicate registration for currency %s", cur))
	}
	r.providers[cur] = p
}

// Route satisfies contracts.ProviderRouter.
func (r *InMemoryProviderRouter) Route(
	_ context.Context,
	key contracts.ProviderRoutingKey,
) (contracts.DisbursementProvider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.providers[key.DestCurrency]
	if !ok {
		return nil, fmt.Errorf(
			"%w: dest_currency=%s",
			errors.ErrNoProviderForRoute, key.DestCurrency,
		)
	}
	return p, nil
}

// RegisteredCurrencies satisfies contracts.ProviderRouter.
func (r *InMemoryProviderRouter) RegisteredCurrencies() []vo.CurrencyCode {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]vo.CurrencyCode, 0, len(r.providers))
	for cur := range r.providers {
		out = append(out, cur)
	}
	return out
}
