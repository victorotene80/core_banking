package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type Party struct {
	id                 string
	partyType          enums.PartyType
	firstName          string
	middleName         string
	lastName           string
	dob                *time.Time
	gender             *enums.Gender
	nationality        vo.CountryCode
	legalName          string
	registrationNumber string
	taxID              string
	email              vo.Email
	phone              vo.Phone
	authUserID         *string
	createdAt          time.Time
	updatedAt          time.Time
	deletedAt          *time.Time
}

func NewPersonParty(id, firstName, lastName string, email vo.Email, phone vo.Phone, authUserID *string) *Party {
	now := time.Now().UTC()
	return &Party{
		id: id, partyType: enums.PartyPerson,
		firstName: firstName, lastName: lastName,
		email: email, phone: phone, authUserID: authUserID,
		createdAt: now, updatedAt: now,
	}
}

func NewOrgParty(id, legalName, regNumber string, email vo.Email) *Party {
	now := time.Now().UTC()
	return &Party{
		id: id, partyType: enums.PartyOrganization,
		legalName: legalName, registrationNumber: regNumber,
		email: email, createdAt: now, updatedAt: now,
	}
}

func ReconstituteParty(
	id string,
	partyType enums.PartyType,
	firstName, middleName, lastName string,
	dob *time.Time,
	gender, nationality string,
	legalName, registrationNumber, taxID string,
	email vo.Email,
	phone vo.Phone,
	authUserID *string,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) *Party {
	p := &Party{
		id:                 id,
		partyType:          partyType,
		firstName:          firstName,
		middleName:         middleName,
		lastName:           lastName,
		dob:                dob,
		legalName:          legalName,
		registrationNumber: registrationNumber,
		taxID:              taxID,
		email:              email,
		phone:              phone,
		authUserID:         authUserID,
		createdAt:          createdAt,
		updatedAt:          updatedAt,
		deletedAt:          deletedAt,
	}

	if nationality != "" {
		p.nationality = vo.CountryCode(nationality)
	}

	if gender != "" {
		g := enums.Gender(gender)
		p.gender = &g
	}

	return p
}

func (p *Party) ID() string                  { return p.id }
func (p *Party) Type() enums.PartyType       { return p.partyType }
func (p *Party) FirstName() string           { return p.firstName }
func (p *Party) MiddleName() string          { return p.middleName }
func (p *Party) LastName() string            { return p.lastName }
func (p *Party) Email() vo.Email             { return p.email }
func (p *Party) Phone() vo.Phone             { return p.phone }
func (p *Party) AuthUserID() *string         { return p.authUserID }
func (p *Party) DOB() *time.Time             { return p.dob }
func (p *Party) Gender() *enums.Gender       { return p.gender }
func (p *Party) Nationality() vo.CountryCode { return p.nationality }
func (p *Party) LegalName() string           { return p.legalName }
func (p *Party) CreatedAt() time.Time        { return p.createdAt }
func (p *Party) UpdatedAt() time.Time        { return p.updatedAt }
func (p *Party) IsDeleted() bool             { return p.deletedAt != nil }

func (p *Party) FullName() string {
	if p.middleName != "" {
		return p.firstName + " " + p.middleName + " " + p.lastName
	}
	return p.firstName + " " + p.lastName
}

func (p *Party) SetProfile(dob time.Time, gender enums.Gender, nationality vo.CountryCode) {
	p.dob = &dob
	p.gender = &gender
	p.nationality = nationality
	p.updatedAt = time.Now().UTC()
}

func (p *Party) UpdateContact(email vo.Email, phone vo.Phone) {
	p.email = email
	p.phone = phone
	p.updatedAt = time.Now().UTC()
}

func (p *Party) PartyType() enums.PartyType { return p.partyType }

func (p *Party) RestoreMiddleName(name string) {
	p.middleName = name
}

func (p *Party) RestoreDOB(dob *time.Time) {
	p.dob = dob
}

func (p *Party) RestoreGender(gender *enums.Gender) {
	p.gender = gender
}

func (p *Party) RestoreNationality(c vo.CountryCode) {
	p.nationality = c
}

func (p *Party) RestoreOrgDetails(legalName, regNumber, taxID string) {
	p.legalName = legalName
	p.registrationNumber = regNumber
	p.taxID = taxID
}

func (p *Party) RestoreTimestamps(createdAt, updatedAt time.Time, deletedAt *time.Time) {
	p.createdAt = createdAt
	p.updatedAt = updatedAt
	p.deletedAt = deletedAt
}
