package fx

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	appcontracts "github.com/victorotene80/core_banking/internal/application/contracts"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

var _ appcontracts.FXQuoteCache = (*RedisQuoteCache)(nil)

type RedisQuoteCache struct {
	cache appcontracts.Cache[string, vo.FXRate]
}

func NewRedisQuoteCache(cache appcontracts.Cache[string, vo.FXRate]) *RedisQuoteCache {
	return &RedisQuoteCache{cache: cache}
}

func (r *RedisQuoteCache) StoreQuote(
	ctx context.Context,
	quoteID string,
	rate vo.FXRate,
) error {
	if err := r.cache.Set(ctx, quoteKey(quoteID), &rate); err != nil {
		return fmt.Errorf("fx quote cache: store %s: %w", quoteID, err)
	}
	return nil
}

func (r *RedisQuoteCache) GetQuote(
	ctx context.Context,
	quoteID string,
) (vo.FXRate, error) {
	rate, err := r.cache.Get(ctx, quoteKey(quoteID))
	if err != nil {
		return vo.FXRate{}, fmt.Errorf("fx quote cache: get %s: %w", quoteID, err)
	}
	return *rate, nil
}

func (r *RedisQuoteCache) InvalidateQuote(ctx context.Context, quoteID string) error {
	if err := r.cache.Delete(ctx, quoteKey(quoteID)); err != nil {
		return fmt.Errorf("fx quote cache: invalidate %s: %w", quoteID, err)
	}
	return nil
}

func GenerateQuoteID() string {
	return uuid.NewString()
}

func quoteKey(quoteID string) string {
	return "fxquote:" + quoteID
}