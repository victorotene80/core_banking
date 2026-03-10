package valueobjects

import (
	"strings"

	"github.com/victorotene80/core_banking/internal/domain"
)

type CountryCode string

func NewCountryCode(s string) (CountryCode, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 2 {
		return "", domain.ErrInvalidCountry
	}
	return CountryCode(s), nil
}
func (c CountryCode) String() string { return string(c) }
