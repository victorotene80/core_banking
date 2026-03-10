package nimc

import "time"

type CachedToken struct {
	LoginString string    `json:"loginString"`
	ExpiresAt   time.Time `json:"expiresAt"`
}