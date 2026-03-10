package fincra

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/victorotene80/core_banking/internal/application/contracts"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/infrastructure/http"
	"github.com/victorotene80/core_banking/internal/infrastructure/kyc/fincra/request"
	"github.com/victorotene80/core_banking/internal/infrastructure/kyc/fincra/response"
	"github.com/victorotene80/core_banking/internal/shared/config"
)

type Provider struct {
	client *http.Client
	cfg    config.FincraConfig
}

func NewProvider(client *http.Client, cfg config.FincraConfig) *Provider {
	return &Provider{
		client: client,
		cfg:    cfg,
	}
}

var _ contracts.KYCProvider = (*Provider)(nil)

func (p *Provider) VerifyBVN(ctx context.Context, input contracts.BVNVerificationInput) (*contracts.KYCVerificationResult, error) {
	if strings.TrimSpace(input.BVN) == "" {
		return nil, fmt.Errorf("bvn is required")
	}
	if strings.TrimSpace(input.FirstName) == "" {
		return nil, fmt.Errorf("first name is required")
	}
	if strings.TrimSpace(input.LastName) == "" {
		return nil, fmt.Errorf("last name is required")
	}

	reqBody := request.BVNVerificationRequest{
		BVN:      input.BVN,
		Business: p.cfg.BusinessID,
	}

	var resp response.BVNVerificationResponse

	err := p.client.Post(ctx, http.Request{
		BaseURL:  p.cfg.BaseURL,
		Endpoint: p.cfg.BVNVerificationEndpoint,
		Headers: map[string]string{
			"Accept": "application/json",
		},
		Body: reqBody,
	}, &resp)
	if err != nil {
		return nil, fmt.Errorf("fincra bvn verification failed: %w", err)
	}

	now := time.Now().UTC()

	if !resp.Success {
		return &contracts.KYCVerificationResult{
			ReferenceID:      "BVN_" + uuid.NewString(),
			CustomerID:       input.CustomerID,
			VerificationType: "bvn",
			Status:           enums.KYCStatusFailed,
			FailReason:       resp.Message,
			VerifiedAt:       now,
		}, nil
	}

	if !strings.EqualFold(resp.Data.VerificationStatus, "verified") {
		return &contracts.KYCVerificationResult{
			ReferenceID:      "BVN_" + uuid.NewString(),
			CustomerID:       input.CustomerID,
			VerificationType: "bvn",
			Status:           enums.KYCStatusFailed,
			FailReason:       resp.Data.VerificationStatus,
			VerifiedAt:       now,
		}, nil
	}

	fullName := strings.TrimSpace(strings.Join([]string{
		resp.Data.Response.FirstName,
		resp.Data.Response.MiddleName,
		resp.Data.Response.LastName,
	}, " "))

	var verifiedDOB *time.Time
	if dob, err := time.Parse("02-Jan-2006", resp.Data.Response.DateOfBirth); err == nil {
		d := dob.UTC()
		verifiedDOB = &d
	}

	return &contracts.KYCVerificationResult{
		ReferenceID:        "BVN_" + uuid.NewString(),
		CustomerID:         input.CustomerID,
		VerificationType:   "bvn",
		Status:             enums.KYCStatusPassed,
		FailReason:         "",
		VerifiedAt:         now,
		VerifiedName:       fullName,
		VerifiedPhone:      resp.Data.Response.PhoneNo,
		VerifiedDOB:        verifiedDOB,
		VerifiedGender:     resp.Data.Response.Gender,
		VerifiedImageBase64: resp.Data.Response.PixBase64,
	}, nil
}

func (p *Provider) VerifyNIN(ctx context.Context, input contracts.NINVerificationInput) (*contracts.KYCVerificationResult, error) {
	return nil, fmt.Errorf("fincra provider does not support nin verification")
}