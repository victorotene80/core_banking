package valueobjects

import (
	"errors"
	"strings"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
)

type Address struct {
	addrType    enums.AddressType
	line1       string
	line2       string
	city        string
	state       string
	postalCode  string
	countryCode CountryCode
	isPrimary   bool
	isVerified  bool
	verifiedAt  *time.Time
}

func NewAddress(
	addrType enums.AddressType,
	line1, city string,
	country CountryCode,
	isPrimary bool,
) (Address, error) {
	if strings.TrimSpace(line1) == "" {
		return Address{}, errors.New("address line1 is required")
	}
	if strings.TrimSpace(city) == "" {
		return Address{}, errors.New("city is required")
	}
	return Address{addrType: addrType, line1: line1, city: city,
		countryCode: country, isPrimary: isPrimary}, nil
}

func (a Address) Type() enums.AddressType      { return a.addrType }
func (a Address) Line1() string          { return a.line1 }
func (a Address) Line2() string          { return a.line2 }
func (a Address) City() string           { return a.city }
func (a Address) State() string          { return a.state }
func (a Address) PostalCode() string     { return a.postalCode }
func (a Address) Country() CountryCode   { return a.countryCode }
func (a Address) IsPrimary() bool        { return a.isPrimary }
func (a Address) IsVerified() bool       { return a.isVerified }
func (a Address) VerifiedAt() *time.Time { return a.verifiedAt }

// With* return new copies — immutability by convention
func (a Address) WithLine2(s string) Address      { a.line2 = s; return a }
func (a Address) WithState(s string) Address      { a.state = s; return a }
func (a Address) WithPostalCode(s string) Address { a.postalCode = s; return a }
func (a Address) Verify(at time.Time) Address {
	a.isVerified = true
	a.verifiedAt = &at
	return a
}
