package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTPINVerifier struct {
	secretKey []byte
	maxAge    time.Duration

	issuer   string
	audience string
}

type PinTokenClaims struct {
	CustomerID string `json:"cid"`
	jwt.RegisteredClaims
}

func NewJWTPINVerifier(secretKey []byte, maxAge time.Duration, issuer, audience string) *JWTPINVerifier {
	return &JWTPINVerifier{
		secretKey: secretKey,
		maxAge:    maxAge,
		issuer:    issuer,
		audience:  audience,
	}
}

func (v *JWTPINVerifier) Verify(ctx context.Context, customerID, tokenStr string) error {
	claims, err := v.parseAndValidate(tokenStr)
	if err != nil {
		return fmt.Errorf("invalid PIN token: %w", err)
	}

	if claims.CustomerID != customerID {
		return errors.New("PIN token does not belong to this customer")
	}

	if claims.IssuedAt == nil || claims.IssuedAt.Time.IsZero() {
		return errors.New("PIN token missing iat")
	}
	if time.Since(claims.IssuedAt.Time) > v.maxAge {
		return errors.New("PIN token has expired — please re-enter your PIN")
	}

	return nil
}

func (v *JWTPINVerifier) parseAndValidate(tokenStr string) (*PinTokenClaims, error) {
	if tokenStr == "" {
		return nil, errors.New("empty token")
	}

	claims := &PinTokenClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return v.secretKey, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token invalid")
	}

	// Optional issuer check
	if v.issuer != "" && claims.Issuer != v.issuer {
		return nil, errors.New("invalid issuer")
	}

	// Optional audience check (manual)
	if v.audience != "" && !audienceContains(claims.Audience, v.audience) {
		return nil, errors.New("invalid audience")
	}

	if claims.CustomerID == "" {
		return nil, errors.New("missing customer id claim")
	}

	return claims, nil
}

func audienceContains(aud jwt.ClaimStrings, expected string) bool {
	for _, a := range aud {
		if a == expected {
			return true
		}
	}
	return false
}