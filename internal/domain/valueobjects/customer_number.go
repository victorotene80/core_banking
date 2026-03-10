package valueobjects

import (
	"strings"

	"github.com/victorotene80/core_banking/internal/domain"
)

type CustomerNumber string

func NewCustomerNumber(s string) (CustomerNumber, error) {
	if len(s) != 13 || !strings.HasPrefix(s, "NBK") {
		return "", domain.ErrInvalidCustomerNo
	}
	return CustomerNumber(s), nil
}
func (c CustomerNumber) String() string { return string(c) }
