package valueobjects

import (
	"strings"

	"github.com/victorotene80/core_banking/internal/domain"
)

type WalletNumber string

func NewWalletNumber(s string) (WalletNumber, error) {
	if len(s) != 13 || !strings.HasPrefix(s, "WLT") {
		return "", domain.ErrInvalidWalletNo
	}
	return WalletNumber(s), nil
}
func (w WalletNumber) String() string { return string(w) }
