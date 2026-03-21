package entities

import (
	"fmt"
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type WalletHold struct {
	id         string
	walletID   string
	amount     vo.Money
	holdType   enums.HoldType
	reference  string
	reason     string
	placedBy   vo.Actor
	placedAt   time.Time
	expiresAt  *time.Time
	releasedAt *time.Time
	releasedBy *vo.Actor
}

func NewWalletHold(
	id, walletID string,
	amount vo.Money,
	holdType enums.HoldType,
	reference, reason string,
	placedBy vo.Actor,
) *WalletHold {
	return &WalletHold{
		id:        id,
		walletID:  walletID,
		amount:    amount,
		holdType:  holdType,
		reference: reference,
		reason:    reason,
		placedBy:  placedBy,
		placedAt:  time.Now().UTC(),
	}
}

func (h *WalletHold) ID() string               { return h.id }
func (h *WalletHold) WalletID() string         { return h.walletID }
func (h *WalletHold) Amount() vo.Money         { return h.amount }
func (h *WalletHold) HoldType() enums.HoldType { return h.holdType }
func (h *WalletHold) Reference() string        { return h.reference }
func (h *WalletHold) Reason() string           { return h.reason }
func (h *WalletHold) PlacedBy() vo.Actor       { return h.placedBy }
func (h *WalletHold) PlacedAt() time.Time      { return h.placedAt }
func (h *WalletHold) ReleasedAt() *time.Time   { return h.releasedAt }
func (h *WalletHold) ReleasedBy() *vo.Actor    { return h.releasedBy }
func (h *WalletHold) IsReleased() bool         { return h.releasedAt != nil }

func (h *WalletHold) IsExpired() bool {
	return h.expiresAt != nil && time.Now().UTC().After(*h.expiresAt)
}

func (h *WalletHold) SetExpiry(t time.Time) {
	h.expiresAt = &t
}

func (h *WalletHold) Release(by vo.Actor) error {
	if h.IsReleased() {
		return fmt.Errorf("hold %s is already released", h.id)
	}

	now := time.Now().UTC()
	h.releasedAt = &now
	h.releasedBy = &by
	return nil
}
