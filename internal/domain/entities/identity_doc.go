package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type IdentityDocument struct {
	id                 string
	partyID            string
	documentType       enums.IDDocType
	documentNumber     string
	bvnPhone           *vo.Phone
	bvnDOB             *time.Time
	issuingCountry     vo.CountryCode
	expiryDate         *time.Time
	isPrimary          bool
	verificationStatus enums.DocVerificationStatus
	verifiedAt         *time.Time
	provider           string
	providerRef        string
	providerResponse   map[string]any
	frontImageRef      string
	backImageRef       string
	selfieImageRef     string
	ocrData            map[string]any

	createdAt time.Time
	updatedAt time.Time
}

func NewIdentityDocument(id, partyID string, docType enums.IDDocType, docNumber string, isPrimary bool) *IdentityDocument {
	now := time.Now().UTC()
	return &IdentityDocument{
		id: id, partyID: partyID,
		documentType: docType, documentNumber: docNumber,
		issuingCountry: "NG", isPrimary: isPrimary,
		verificationStatus: enums.DocPending,
		createdAt:          now, updatedAt: now,
	}
}

func (d *IdentityDocument) ID() string                    { return d.id }
func (d *IdentityDocument) PartyID() string               { return d.partyID }
func (d *IdentityDocument) DocumentType() enums.IDDocType { return d.documentType }
func (d *IdentityDocument) DocumentNumber() string        { return d.documentNumber }
func (d *IdentityDocument) IsPrimary() bool               { return d.isPrimary }
func (d *IdentityDocument) VerificationStatus() enums.DocVerificationStatus {
	return d.verificationStatus
}
func (d *IdentityDocument) IsVerified() bool    { return d.verificationStatus == enums.DocVerified }
func (d *IdentityDocument) Provider() string    { return d.provider }
func (d *IdentityDocument) ProviderRef() string { return d.providerRef }

func (d *IdentityDocument) MarkVerified(provider, ref string, resp map[string]any) {
	now := time.Now().UTC()
	d.verificationStatus = enums.DocVerified
	d.verifiedAt = &now
	d.provider = provider
	d.providerRef = ref
	d.providerResponse = resp
	d.updatedAt = now
}

func (d *IdentityDocument) MarkFailed(provider, ref string, resp map[string]any) {
	d.verificationStatus = enums.DocFailed
	d.provider = provider
	d.providerRef = ref
	d.providerResponse = resp
	d.updatedAt = time.Now().UTC()
}

func (d *IdentityDocument) SetImageRefs(front, back, selfie string) {
	d.frontImageRef = front
	d.backImageRef = back
	d.selfieImageRef = selfie
	d.updatedAt = time.Now().UTC()
}
