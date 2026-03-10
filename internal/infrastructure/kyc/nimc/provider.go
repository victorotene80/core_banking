package nimc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	infraErrors "github.com/victorotene80/core_banking/internal/infrastructure"
	"github.com/victorotene80/core_banking/internal/infrastructure/http"
	"github.com/victorotene80/core_banking/internal/infrastructure/kyc/nimc/request"
	"github.com/victorotene80/core_banking/internal/infrastructure/kyc/nimc/response"
	"github.com/victorotene80/core_banking/internal/shared/config"
)

type Provider struct {
	client *http.Client
	cfg    config.NIMCConfig
	cache  contracts.Cache[string, CachedToken]
}

func NewProvider(
	client *http.Client,
	cfg config.NIMCConfig,
	cache contracts.Cache[string, CachedToken],
) *Provider {
	return &Provider{
		client: client,
		cfg:    cfg,
		cache:  cache,
	}
}

var _ contracts.KYCProvider = (*Provider)(nil)

func (p *Provider) VerifyBVN(ctx context.Context, input contracts.BVNVerificationInput) (*contracts.KYCVerificationResult, error) {
	return nil, fmt.Errorf("nimc provider does not support bvn verification")
}

func (p *Provider) VerifyNIN(ctx context.Context, input contracts.NINVerificationInput) (*contracts.KYCVerificationResult, error) {
	if strings.TrimSpace(input.NIN) == "" {
		return nil, fmt.Errorf("nin is required")
	}

	loginString, err := p.getLoginString(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get nimc login string: %w", err)
	}

	reqBody := request.SearchByNINRequest{
		Token: loginString,
		NIN:   input.NIN,
	}

	var resp response.SearchByNINResponse

	err = p.client.Post(ctx, http.Request{
		BaseURL:  p.cfg.BaseURL,
		Endpoint: p.cfg.SearchByNINEndpoint,
		Headers: map[string]string{
			"Accept": "application/json",
		},
		Body: reqBody,
	}, &resp)
	if err != nil {
		return nil, fmt.Errorf("nimc searchByNIN failed: %w", err)
	}

	now := time.Now().UTC()

	if len(resp.Return.Data) == 0 {
		failReason := strings.TrimSpace(resp.Return.ReturnMessage)
		if failReason == "" {
			failReason = "no record returned by nimc"
		}

		return &contracts.KYCVerificationResult{
			ReferenceID:      "NIN_" + uuid.NewString(),
			CustomerID:       input.CustomerID,
			VerificationType: "nin",
			Status:           enums.KYCStatusFailed,
			FailReason:       failReason,
			VerifiedAt:       now,
		}, nil
	}

	record := resp.Return.Data[0]

	fullName := strings.TrimSpace(strings.Join([]string{
		record.FirstName,
		record.MiddleName,
		record.Surname,
	}, " "))

	var verifiedDOB *time.Time
	for _, layout := range []string{
		"2006-01-02",
		"02-01-2006",
		"02/01/2006",
		"2006/01/02",
		time.RFC3339,
	} {
		if dob, err := time.Parse(layout, record.BirthDate); err == nil {
			d := dob.UTC()
			verifiedDOB = &d
			break
		}
	}

	return &contracts.KYCVerificationResult{
		ReferenceID:         "NIN_" + uuid.NewString(),
		CustomerID:          input.CustomerID,
		VerificationType:    "nin",
		Status:              enums.KYCStatusPassed,
		VerifiedAt:          now,
		VerifiedName:        fullName,
		VerifiedPhone:       record.TelephoneNo,
		VerifiedDOB:         verifiedDOB,
		VerifiedGender:      record.Gender,
		VerifiedImageBase64: record.Photo,
	}, nil
}

func (p *Provider) getLoginString(ctx context.Context) (string, error) {
	now := time.Now().UTC()
	refreshSkew := time.Duration(p.cfg.TokenRefreshSkewSecs) * time.Second

	cached, err := p.cache.Get(ctx, p.cfg.TokenCacheKey)
	switch {
	case err == nil && cached != nil:
		if strings.TrimSpace(cached.LoginString) != "" && now.Before(cached.ExpiresAt.Add(-refreshSkew)) {
			return cached.LoginString, nil
		}
	case err != nil && !errors.Is(err, infraErrors.ErrCacheMiss):
		return "", fmt.Errorf("failed reading nimc token from cache: %w", err)
	}

	token, err := p.createToken(ctx)
	if err != nil {
		return "", err
	}

	if err := p.cache.Set(ctx, p.cfg.TokenCacheKey, token); err != nil {
		return "", fmt.Errorf("failed to cache nimc token: %w", err)
	}

	return token.LoginString, nil
}

func (p *Provider) createToken(ctx context.Context) (*CachedToken, error) {
	reqBody := request.CreateTokenRequest{
		Username: p.cfg.Username,
		Password: p.cfg.Password,
		OrgID:    p.cfg.OrgID,
	}

	var resp response.CreateTokenResponse

	err := p.client.Post(ctx, http.Request{
		BaseURL:  p.cfg.BaseURL,
		Endpoint: p.cfg.CreateTokenEndpoint,
		Headers: map[string]string{
			"Accept": "application/json",
		},
		Body: reqBody,
	}, &resp)
	if err != nil {
		return nil, fmt.Errorf("nimc createToken failed: %w", err)
	}

	loginString := strings.TrimSpace(resp.Return.LoginString)
	if loginString == "" {
		return nil, fmt.Errorf("nimc createToken returned empty loginString")
	}

	expiresAt, err := p.resolveExpiresAt(resp)
	if err != nil {
		return nil, err
	}

	return &CachedToken{
		LoginString: loginString,
		ExpiresAt:   expiresAt,
	}, nil
}

func (p *Provider) resolveExpiresAt(resp response.CreateTokenResponse) (time.Time, error) {
	msg := resp.Return.LoginObject.LMessage
	now := time.Now().UTC()

	if msg.LoginExpiryTimeInMinutes > 0 {
		return now.Add(time.Duration(msg.LoginExpiryTimeInMinutes) * time.Minute), nil
	}

	if msg.ExpireTime > 0 {
		// If your actual NIMC transport returns seconds instead of milliseconds,
		// switch this to time.Unix(msg.ExpireTime, 0).
		exp := time.UnixMilli(msg.ExpireTime).UTC()
		return exp, nil
	}

	return time.Time{}, fmt.Errorf("nimc token response did not include expiry metadata")
}