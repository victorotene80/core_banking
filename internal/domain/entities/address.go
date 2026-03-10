package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type AddressRecord struct {
	id        string
	partyID   string
	address   vo.Address 
	createdAt time.Time
	updatedAt time.Time
}

func NewAddressRecord(id, partyID string, addr vo.Address) *AddressRecord {
	now := time.Now().UTC()
	return &AddressRecord{id: id, partyID: partyID, address: addr, createdAt: now, updatedAt: now}
}

func (a *AddressRecord) ID() string           { return a.id }
func (a *AddressRecord) PartyID() string      { return a.partyID }
func (a *AddressRecord) Address() vo.Address  { return a.address }
func (a *AddressRecord) CreatedAt() time.Time { return a.createdAt }

func (a *AddressRecord) Verify(at time.Time) {
	a.address = a.address.Verify(at)
	a.updatedAt = time.Now().UTC()
}
