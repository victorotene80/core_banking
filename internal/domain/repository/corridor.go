package repository

import (
	"context"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CorridorFeeRepository interface {
	GetActive(
		ctx context.Context,
		sourceCurrency, destCurrency vo.CurrencyCode,
		asOf time.Time,
	) (*entities.CorridorFeeRule, error)
}
