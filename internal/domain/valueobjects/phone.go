package valueobjects

import (
	"regexp"
	"strings"

	"github.com/victorotene80/core_banking/internal/domain"
)

type Phone string

var phoneRE = regexp.MustCompile(`^\+?[0-9]{7,15}$`)

func NewPhone(s string) (Phone, error) {
	s = strings.TrimSpace(s)
	if !phoneRE.MatchString(s) {
		return "", domain.ErrInvalidPhone
	}
	return Phone(s), nil
}
func (p Phone) String() string { return string(p) }
