package valueobjects

import (
	"regexp"

	"github.com/victorotene80/core_banking/internal/domain"
)

type NUBAN string

var nubanRE = regexp.MustCompile(`^\d{10}$`)

func NewNUBAN(s string) (NUBAN, error) {
	if !nubanRE.MatchString(s) {
		return "", domain.ErrInvalidNUBAN
	}
	return NUBAN(s), nil
}
func (n NUBAN) String() string { return string(n) }
