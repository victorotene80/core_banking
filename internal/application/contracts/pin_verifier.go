package contracts

import (
	"context"
	"errors"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
)

type PINVerifier interface {
	// Verify checks that the customer recently proved their PIN.
	// Returns nil if verified, an error describing why not otherwise.
	// The proof may be a JWT token string, a Redis session key, or
	// anything else — the domain does not care.
	Verify(ctx context.Context, customerID string, proof string) error
}

func VerifyIfRequired(
	ctx context.Context,
	v PINVerifier,
	payment *aggregates.Payment,
	customerID string,
	token string,
) error {
	if !payment.RequiresPINVerification() {
		return nil
	}
	if token == "" {
		return errors.New("PIN verification required for this transaction")
	}
	return v.Verify(ctx, customerID, token)
}
