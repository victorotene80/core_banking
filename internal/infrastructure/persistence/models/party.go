package models

import (
	"database/sql"
	"time"
)

type PartyModel struct {
	ID                 string         `db:"id"`
	PartyType          string         `db:"party_type"` // identity.party_type enum
	FirstName          sql.NullString `db:"first_name"`
	MiddleName         sql.NullString `db:"middle_name"`
	LastName           sql.NullString `db:"last_name"`
	DateOfBirth        sql.NullTime   `db:"date_of_birth"` // DATE, nullable
	Gender             sql.NullString `db:"gender"`        // identity.gender enum, nullable
	Nationality        sql.NullString `db:"nationality"`   // CHAR(2), nullable
	LegalName          sql.NullString `db:"legal_name"`
	RegistrationNumber sql.NullString `db:"registration_number"`
	TaxID              sql.NullString `db:"tax_id"`
	Email              sql.NullString `db:"email"` // citext, nullable
	Phone              sql.NullString `db:"phone"`
	AuthUserID         sql.NullString `db:"auth_user_id"` // uuid → auth.users
	CreatedAt          time.Time      `db:"created_at"`
	UpdatedAt          time.Time      `db:"updated_at"`
	DeletedAt          sql.NullTime   `db:"deleted_at"`
}
