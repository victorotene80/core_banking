package auth

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

type RedisPINVerifier struct {
	redis      *redis.Client
	maxAgeSecs int
}

func (v *RedisPINVerifier) Verify(ctx context.Context, customerID, proof string) error {
	val, err := v.redis.Get(ctx, "pin_verified:"+proof).Result()
	if err != nil {
		return errors.New("PIN not verified or expired")
	}
	if val != customerID {
		return errors.New("token mismatch")
	}
	return nil
}
