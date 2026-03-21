package infrastructure

import "errors"

var (
	ErrConflict           = errors.New("session version conflict, optimistic lock failed")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionExpired     = errors.New("session expired")
	ErrCacheMiss          = errors.New("cache miss")
	ErrNoProviderForRoute = errors.New("no disbursement provider registered for this route")
	ErrNoCorridorFeeRule  = errors.New("No fees set")
)
