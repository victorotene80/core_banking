package models

import (
	"database/sql"
	"time"
)

type CustomerModel struct {
	ID                 string         `db:"id"`
	CustomerNumber     string         `db:"customer_number"`
	PartyID            string         `db:"party_id"`
	Status             string         `db:"status"`   // identity.customer_status enum
	KYCTier            string         `db:"kyc_tier"` // identity.kyc_tier enum
	KYCUpgradedAt      sql.NullTime   `db:"kyc_upgraded_at"`
	KYCExpiresAt       sql.NullTime   `db:"kyc_expires_at"`
	RiskRating         string         `db:"risk_rating"` // identity.risk_rating enum
	RiskReviewedAt     sql.NullTime   `db:"risk_reviewed_at"`
	IsPEP              bool           `db:"is_pep"`
	IsSanctioned       bool           `db:"is_sanctioned"`
	ReferralCode       sql.NullString `db:"referral_code"`
	ReferredByID       sql.NullString `db:"referred_by_id"` // uuid → self
	AcquisitionChannel sql.NullString `db:"acquisition_channel"`
	OnboardedAt        sql.NullTime   `db:"onboarded_at"`
	AppVersionAtSignup sql.NullString `db:"app_version_at_signup"`
	DeviceFingerprint  sql.NullString `db:"device_fingerprint"`
	SuspendedAt        sql.NullTime   `db:"suspended_at"`
	SuspensionReason   sql.NullString `db:"suspension_reason"`
	ClosedAt           sql.NullTime   `db:"closed_at"`
	CloseReason        sql.NullString `db:"close_reason"`
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          time.Time      `db:"updated_at"`
	DeletedAt          sql.NullTime   `db:"deleted_at"`
}
