package models

import (
	"database/sql"
	"time"
)

type DocumentModel struct {
	ID                 string         `db:"id"`
	PartyID            string         `db:"party_id"`
	DocumentType       string         `db:"document_type"` // identity.id_doc_type enum
	DocumentNumber     string         `db:"document_number"`
	BVNPhone           sql.NullString `db:"bvn_phone"`
	BVNDOB             sql.NullTime   `db:"bvn_dob"`         // DATE, nullable
	IssuingCountry     string         `db:"issuing_country"` // CHAR(2), default 'NG'
	ExpiryDate         sql.NullTime   `db:"expiry_date"`     // DATE, nullable
	IsPrimary          bool           `db:"is_primary"`
	VerificationStatus string         `db:"verification_status"` // varchar(30)
	VerifiedAt         sql.NullTime   `db:"verified_at"`
	Provider           sql.NullString `db:"provider"`
	ProviderRef        sql.NullString `db:"provider_ref"`
	ProviderResponse   []byte         `db:"provider_response"` // JSONB
	FrontImageRef      sql.NullString `db:"front_image_ref"`
	BackImageRef       sql.NullString `db:"back_image_ref"`
	SelfieImageRef     sql.NullString `db:"selfie_image_ref"`
	OCRData            []byte         `db:"ocr_data"` // JSONB
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          time.Time      `db:"updated_at"`
}
