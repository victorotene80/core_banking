package entities

import (
	"fmt"
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	"github.com/victorotene80/core_banking/internal/domain/enums"
)

type WalletHold struct {
	id         string
	walletID   string
	amount     vo.Money
	holdType   enums.HoldType
	reference  string
	reason     string
	placedBy   *string 
	placedAt   time.Time
	expiresAt  *time.Time
	releasedAt *time.Time
	releasedBy *string
}

func NewWalletHold(
	id, walletID string,
	amount vo.Money,
	holdType enums.HoldType,
	reference, reason string,
	placedBy *string,
) *WalletHold {
	return &WalletHold{
		id: id, walletID: walletID,
		amount: amount, holdType: holdType,
		reference: reference, reason: reason,
		placedBy: placedBy, placedAt: time.Now().UTC(),
	}
}

func (h *WalletHold) ID() string             { return h.id }
func (h *WalletHold) WalletID() string       { return h.walletID }
func (h *WalletHold) Amount() vo.Money       { return h.amount }
func (h *WalletHold) HoldType() enums.HoldType  { return h.holdType }
func (h *WalletHold) Reference() string      { return h.reference }
func (h *WalletHold) PlacedAt() time.Time    { return h.placedAt }
func (h *WalletHold) ReleasedAt() *time.Time { return h.releasedAt }
func (h *WalletHold) IsReleased() bool       { return h.releasedAt != nil }

func (h *WalletHold) IsExpired() bool {
	return h.expiresAt != nil && time.Now().UTC().After(*h.expiresAt)
}

func (h *WalletHold) SetExpiry(t time.Time) { h.expiresAt = &t }

func (h *WalletHold) Release(by *string) error {
	if h.IsReleased() {
		return fmt.Errorf("hold %s is already released", h.id)
	}
	now := time.Now().UTC()
	h.releasedAt = &now
	h.releasedBy = by
	return nil
}
