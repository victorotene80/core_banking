package monnify

import "time"

type CachedToken struct {
	AccessToken string
	ExpiresAt   time.Time
}