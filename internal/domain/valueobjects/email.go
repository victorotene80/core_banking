package valueobjects

import (
	"regexp"
	"strings"

	"github.com/victorotene80/core_banking/internal/domain"
)

type Email string

var emailRE = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func NewEmail(s string) (Email, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if !emailRE.MatchString(s) {
		return "", domain.ErrInvalidEmail
	}
	return Email(s), nil
}
func (e Email) String() string { return string(e) }
