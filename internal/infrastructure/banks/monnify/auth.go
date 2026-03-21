package monnify

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/victorotene80/core_banking/internal/application/contracts"
	infraErrors "github.com/victorotene80/core_banking/internal/infrastructure"
	"github.com/victorotene80/core_banking/internal/infrastructure/banks/monnify/response"
	"github.com/victorotene80/core_banking/internal/infrastructure/persistence/cache"
	infhttp "github.com/victorotene80/core_banking/internal/infrastructure/http"
)

var _ contracts.Cache[string, CachedToken] = (*cache.RedisCache[string, CachedToken])(nil)

func (a *Adapter) getBearerToken(ctx context.Context) (string, error) {
	now := time.Now().UTC()
	refreshSkew := time.Duration(a.cfg.TokenRefreshSkewSecs) * time.Second

	cached, err := a.cache.Get(ctx, a.cfg.TokenCacheKey)
	switch {
	case err == nil && cached != nil:
		if strings.TrimSpace(cached.AccessToken) != "" && now.Before(cached.ExpiresAt.Add(-refreshSkew)) {
			return cached.AccessToken, nil
		}
	case err != nil && !errors.Is(err, infraErrors.ErrCacheMiss):
		return "", fmt.Errorf("failed reading monnify token from cache: %w", err)
	}

	token, err := a.createToken(ctx)
	if err != nil {
		return "", err
	}

	if err := a.cache.Set(ctx, a.cfg.TokenCacheKey, token); err != nil {
		return "", fmt.Errorf("failed to cache monnify token: %w", err)
	}

	return token.AccessToken, nil
}

func (a *Adapter) createToken(ctx context.Context) (*CachedToken, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	var resp response.LoginResponse

	err := a.httpClient.Post(ctx, infhttp.Request{
		BaseURL:     a.cfg.BaseURL,
		Endpoint:    a.cfg.LoginEndpoint,
		ContentType: "application/x-www-form-urlencoded",
		Body:        strings.NewReader(form.Encode()),
		Headers: map[string]string{
			"Authorization": "Basic " + base64.StdEncoding.EncodeToString(
				[]byte(a.cfg.APIKey+":"+a.cfg.SecretKey),
			),
		},
	}, &resp)
	if err != nil {
		return nil, fmt.Errorf("monnify createToken failed: %w", err)
	}

	if !resp.RequestSuccessful {
		return nil, fmt.Errorf(
			"monnify auth failed [%s]: %s",
			resp.ResponseCode,
			resp.ResponseMessage,
		)
	}

	accessToken := strings.TrimSpace(resp.ResponseBody.AccessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("monnify auth returned empty access token")
	}

	expiresIn := time.Duration(resp.ResponseBody.ExpiresIn) * time.Second
	if expiresIn <= 0 {
		expiresIn = 50 * time.Minute
	}

	return &CachedToken{
		AccessToken: accessToken,
		ExpiresAt:   time.Now().UTC().Add(expiresIn),
	}, nil
}
