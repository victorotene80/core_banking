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

// ParseWalletNumber is used exclusively by the persistence layer when
// reading wallet rows from the database. It trusts that the DB value
// was written correctly and skips the format assertion.
//
// Do NOT use this in business logic or API input parsing.
// The only valid caller is walletFromModel() in the wallet repository.
func ParseWalletNumber(s string) WalletNumber {
	return WalletNumber(s)
}

func (w WalletNumber) String() string { return string(w) }