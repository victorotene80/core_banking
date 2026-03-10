package auth

import "context"

type NoopPINVerifier struct{}

func (v *NoopPINVerifier) Verify(_ context.Context, _, _ string) error {
	return nil // PIN not required for this integration
}
