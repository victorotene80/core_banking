package contracts

import (
	"context"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
)

type KYCProvider interface {
	VerifyBVN(ctx context.Context, input BVNVerificationInput) (*KYCVerificationResult, error)
	VerifyNIN(ctx context.Context, input NINVerificationInput) (*KYCVerificationResult, error)
}

type BVNVerificationInput struct {
	CustomerID  string
	BVN         string
	FirstName   string
	LastName    string
	DateOfBirth *time.Time
	Phone       string
}

type NINVerificationInput struct {
	CustomerID string
	NIN        string
}

type KYCVerificationResult struct {
	ReferenceID      string
	CustomerID       string
	VerificationType string
	Status           enums.KYCStatus
	FailReason       string
	VerifiedAt       time.Time

	VerifiedName       string
	VerifiedPhone      string
	VerifiedDOB        *time.Time
	VerifiedGender     string
	VerifiedImageBase64 string
}