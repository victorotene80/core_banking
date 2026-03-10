package repository

import (
	"context"

	customer "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CustomerRepository interface {
	GetByID(ctx context.Context, id string) (*customer.Customer, error)
	GetByCustomerNumber(ctx context.Context, n vo.CustomerNumber) (*customer.Customer, error)
	GetByAuthUserID(ctx context.Context, authUserID string) (*customer.Customer, error) // cross-schema link
	Save(ctx context.Context, c *customer.Customer) error
	ExistsByEmail(ctx context.Context, email vo.Email) (bool, error)
}
