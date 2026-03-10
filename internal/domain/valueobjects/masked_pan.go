package valueobjects

import (
	"regexp"

	"github.com/victorotene80/core_banking/internal/domain"
)

type MaskedPAN string

var maskedPANRE = regexp.MustCompile(`^\d{4,6}\*{4,8}\d{4}$`)

func NewMaskedPAN(s string) (MaskedPAN, error) {
	if !maskedPANRE.MatchString(s) {
		return "", domain.ErrInvalidMaskedPAN
	}
	return MaskedPAN(s), nil
}
func (m MaskedPAN) String() string { return string(m) }
