package models

import (
	"database/sql"
	"time"
)

type AddressModel struct {
	ID            string         `db:"id"`
	PartyID       string         `db:"party_id"`
	AddressType   string         `db:"address_type"` // identity.address_type enum
	IsPrimary     bool           `db:"is_primary"`
	Line1         string         `db:"line1"`
	Line2         sql.NullString `db:"line2"`
	City          string         `db:"city"`
	StateProvince sql.NullString `db:"state_province"`
	PostalCode    sql.NullString `db:"postal_code"`
	CountryCode   string         `db:"country_code"` // CHAR(2), NOT NULL default 'NG'
	IsVerified    bool           `db:"is_verified"`
	VerifiedAt    sql.NullTime   `db:"verified_at"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
}
