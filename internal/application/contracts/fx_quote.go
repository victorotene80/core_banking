package contracts

import (
	"context"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type FXQuoteCache interface {
	StoreQuote(ctx context.Context, quoteID string, rate vo.FXRate) error
	GetQuote(ctx context.Context, quoteID string) (vo.FXRate, error)
	InvalidateQuote(ctx context.Context, quoteID string) error
}