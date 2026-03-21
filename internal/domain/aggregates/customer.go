package aggregates

import (
	"errors"
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/events/types"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Customer struct {
	*AggregateRoot

	customerNumber     vo.CustomerNumber
	partyID            string
	party              *entities.Party
	status             enums.CustomerStatus
	kycTier            vo.KYCTier
	kycUpgradedAt      *time.Time
	kycExpiresAt       *time.Time
	riskRating         vo.RiskRating
	riskReviewedAt     *time.Time
	isPEP              bool
	isSanctioned       bool
	referralCode       *vo.CustomerNumber
	referredByID       *string
	acquisitionChannel string
	onboardedAt        *time.Time
	appVersionAtSignup string
	deviceFingerprint  string
	suspendedAt        *time.Time
	suspensionReason   string
	closedAt           *time.Time
	closeReason        string
	addresses          []entities.AddressRecord
	documents          []entities.IdentityDocument
	nextOfKin          []entities.NextOfKin
	createdAt          time.Time
	updatedAt          time.Time
	deletedAt          *time.Time
}

func NewCustomerAggregate(
	id string,
	customerNumber vo.CustomerNumber,
	party *entities.Party,
) *Customer {
	now := time.Now().UTC()

	c := &Customer{
		AggregateRoot:  NewAggregateRoot(id, 0),
		customerNumber: customerNumber,
		partyID:        party.ID(),
		party:          party,
		status:         enums.CustomerOnboarding,
		kycTier:        vo.KYCTier0,
		riskRating:     vo.RiskLow,
		createdAt:      now,
		updatedAt:      now,
	}

	c.RaiseEvent(types.NewCustomerCreatedEvent(
		id,
		customerNumber.String(),
		party.ID(),
		string(enums.CustomerOnboarding),
		string(vo.KYCTier0),
		string(vo.RiskLow),
		now,
	))

	return c
}

// Reconstitute rebuilds a Customer from persisted state.
// Only the repository layer should call this.
func ReconstituteCustomerAggregate(
	id string,
	version int,
	customerNumber vo.CustomerNumber,
	party *entities.Party,
	status enums.CustomerStatus,
	kycTier vo.KYCTier,
	riskRating vo.RiskRating,
	isPEP, isSanctioned bool,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) *Customer {
	return &Customer{
		AggregateRoot:  NewAggregateRoot(id, version),
		customerNumber: customerNumber,
		partyID:        party.ID(),
		party:          party,
		status:         status,
		kycTier:        kycTier,
		riskRating:     riskRating,
		isPEP:          isPEP,
		isSanctioned:   isSanctioned,
		createdAt:      createdAt,
		updatedAt:      updatedAt,
		deletedAt:      deletedAt,
	}
}

func (c *Customer) CustomerNumber() vo.CustomerNumber      { return c.customerNumber }
func (c *Customer) PartyID() string                        { return c.partyID }
func (c *Customer) Party() *entities.Party                 { return c.party }
func (c *Customer) Status() enums.CustomerStatus           { return c.status }
func (c *Customer) KYCTier() vo.KYCTier                    { return c.kycTier }
func (c *Customer) KYCUpgradedAt() *time.Time              { return c.kycUpgradedAt }
func (c *Customer) KYCExpiresAt() *time.Time               { return c.kycExpiresAt }
func (c *Customer) RiskRating() vo.RiskRating              { return c.riskRating }
func (c *Customer) IsPEP() bool                            { return c.isPEP }
func (c *Customer) IsSanctioned() bool                     { return c.isSanctioned }
func (c *Customer) ReferralCode() *vo.CustomerNumber       { return c.referralCode }
func (c *Customer) ReferredByID() *string                  { return c.referredByID }
func (c *Customer) AcquisitionChannel() string             { return c.acquisitionChannel }
func (c *Customer) OnboardedAt() *time.Time                { return c.onboardedAt }
func (c *Customer) SuspendedAt() *time.Time                { return c.suspendedAt }
func (c *Customer) SuspensionReason() string               { return c.suspensionReason }
func (c *Customer) ClosedAt() *time.Time                   { return c.closedAt }
func (c *Customer) CloseReason() string                    { return c.closeReason }
func (c *Customer) Addresses() []entities.AddressRecord    { return c.addresses }
func (c *Customer) Documents() []entities.IdentityDocument { return c.documents }
func (c *Customer) NextOfKin() []entities.NextOfKin        { return c.nextOfKin }
func (c *Customer) CreatedAt() time.Time                   { return c.createdAt }
func (c *Customer) UpdatedAt() time.Time                   { return c.updatedAt }
func (c *Customer) IsDeleted() bool                        { return c.deletedAt != nil }
func (c *Customer) Email() vo.Email                        { return c.Party().Email() }

func (c *Customer) CanTransact() error {
	if c.isSanctioned {
		return errors.New("customer is on the sanctions list")
	}
	if !c.status.IsTransactable() {
		return fmt.Errorf("customer status %q does not permit transactions", c.status)
	}
	return nil
}

func (c *Customer) RestoreKYCDates(upgradedAt, expiresAt *time.Time) {
	c.kycUpgradedAt = upgradedAt
	c.kycExpiresAt = expiresAt
}

func (c *Customer) RestoreRiskReviewedAt(t *time.Time) {
	c.riskReviewedAt = t
}

func (c *Customer) RestoreReferral(referralCode *vo.CustomerNumber, referredByID *string) {
	c.referralCode = referralCode
	c.referredByID = referredByID
}

func (c *Customer) RestoreAcquisition(channel string) {
	c.acquisitionChannel = channel
}

func (c *Customer) RestoreOnboardedAt(t *time.Time) {
	c.onboardedAt = t
}

func (c *Customer) RestoreDeviceInfo(appVersion, fingerprint string) {
	c.appVersionAtSignup = appVersion
	c.deviceFingerprint = fingerprint
}

func (c *Customer) RestoreSuspension(suspendedAt *time.Time, reason string) {
	c.suspendedAt = suspendedAt
	c.suspensionReason = reason
}

func (c *Customer) RestoreClosure(closedAt *time.Time, reason string) {
	c.closedAt = closedAt
	c.closeReason = reason
}

// CanTransactAtTier checks that the customer meets a minimum KYC tier requirement.
func (c *Customer) CanTransactAtTier(required vo.KYCTier) error {
	if err := c.CanTransact(); err != nil {
		return err
	}
	if !c.kycTier.AtLeast(required) {
		return fmt.Errorf("operation requires KYC %s; customer is %s", required, c.kycTier)
	}
	return nil
}

// Activate moves the customer from onboarding → active.
// Requires tier1 KYC (BVN verified) at minimum.
func (c *Customer) Activate() error {
	if c.status != enums.CustomerOnboarding {
		return fmt.Errorf("can only activate an onboarding customer; current status: %s", c.status)
	}
	if !c.kycTier.AtLeast(vo.KYCTier1) {
		return errors.New("cannot activate: customer has not completed tier1 KYC (BVN)")
	}

	now := time.Now().UTC()
	c.status = enums.CustomerActive
	c.onboardedAt = &now
	c.updatedAt = now

	c.RaiseEvent(types.NewCustomerActivatedEvent(
		c.ID(),
		string(c.kycTier),
		now,
	))

	return nil
}

// UpgradeKYCTier upgrades the KYC tier after the caller has verified the
// required documents. The tier can only move upward.
func (c *Customer) UpgradeKYCTier(newTier vo.KYCTier, expiresAt *time.Time) error {
	if !newTier.IsHigherThan(c.kycTier) {
		return fmt.Errorf("new tier %s is not higher than current tier %s", newTier, c.kycTier)
	}

	now := time.Now().UTC()
	old := c.kycTier
	c.kycTier = newTier
	c.kycUpgradedAt = &now
	c.kycExpiresAt = expiresAt
	c.updatedAt = now

	c.RaiseEvent(types.NewKYCTierUpgradedEvent(
		c.ID(),
		string(old),
		string(newTier),
		expiresAt,
		now,
	))

	return nil
}

// Suspend blocks the customer from transacting.
func (c *Customer) Suspend(reason string) error {
	if c.status == enums.CustomerClosed {
		return errors.New("cannot suspend a closed customer")
	}
	if c.status == enums.CustomerSuspended {
		return errors.New("customer is already suspended")
	}

	now := time.Now().UTC()
	c.status = enums.CustomerSuspended
	c.suspendedAt = &now
	c.suspensionReason = reason
	c.updatedAt = now

	c.RaiseEvent(types.NewCustomerSuspendedEvent(
		c.ID(),
		reason,
		now,
	))

	return nil
}

// Reinstate lifts a suspension and returns the customer to active.
func (c *Customer) Reinstate() error {
	if c.status != enums.CustomerSuspended {
		return fmt.Errorf("can only reinstate a suspended customer; current status: %s", c.status)
	}

	now := time.Now().UTC()
	c.status = enums.CustomerActive
	c.suspendedAt = nil
	c.suspensionReason = ""
	c.updatedAt = now

	c.RaiseEvent(types.NewCustomerReinstatedEvent(
		c.ID(),
		now,
	))

	return nil
}

// Close permanently closes the customer account.
func (c *Customer) Close(reason string) error {
	if c.status == enums.CustomerClosed {
		return errors.New("customer account is already closed")
	}

	now := time.Now().UTC()
	c.status = enums.CustomerClosed
	c.closedAt = &now
	c.closeReason = reason
	c.updatedAt = now

	c.RaiseEvent(types.NewCustomerClosedEvent(
		c.ID(),
		reason,
		now,
	))

	return nil
}

// UpdateRiskRating records a new risk review outcome.
func (c *Customer) UpdateRiskRating(rating vo.RiskRating, isPEP, isSanctioned bool) {
	now := time.Now().UTC()
	c.riskRating = rating
	c.isPEP = isPEP
	c.isSanctioned = isSanctioned
	c.riskReviewedAt = &now
	c.updatedAt = now

	if isSanctioned {
		c.RaiseEvent(types.NewCustomerSanctionedEvent(
			c.ID(),
			string(rating),
			isPEP,
			isSanctioned,
			now,
		))
	}
}

// AssignReferralCode gives this customer their own referral code.
func (c *Customer) AssignReferralCode(code vo.CustomerNumber) {
	c.referralCode = &code
	c.updatedAt = time.Now().UTC()
}

// SetReferral records who referred this customer.
func (c *Customer) SetReferral(referredByID, channel string) {
	c.referredByID = &referredByID
	c.acquisitionChannel = channel
	c.updatedAt = time.Now().UTC()
}

// AddDocument attaches a verified or pending identity document.
func (c *Customer) AddDocument(doc entities.IdentityDocument) {
	c.documents = append(c.documents, doc)
	c.updatedAt = time.Now().UTC()
}

// AddAddress attaches an address record.
func (c *Customer) AddAddress(addr entities.AddressRecord) {
	c.addresses = append(c.addresses, addr)
	c.updatedAt = time.Now().UTC()
}

// AddNextOfKin attaches a next-of-kin record.
func (c *Customer) AddNextOfKin(nok entities.NextOfKin) {
	c.nextOfKin = append(c.nextOfKin, nok)
	c.updatedAt = time.Now().UTC()
}

// LoadChildren is called by the repository to hydrate child collections
// after reconstitution.
func (c *Customer) LoadChildren(
	addresses []entities.AddressRecord,
	docs []entities.IdentityDocument,
	nok []entities.NextOfKin,
) {
	c.addresses = addresses
	c.documents = docs
	c.nextOfKin = nok
}
