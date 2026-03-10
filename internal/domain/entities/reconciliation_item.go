package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ReconItem struct {
	id              int64
	batchID         string
	paymentID       *string
	dc              enums.DC
	amount          vo.Money
	narrative       string
	providerRef     string
	status          enums.ReconStatus
	matchedBy       *string // authentication.users.id
	matchedAt       *time.Time
	exceptionReason string
	createdAt       time.Time
}

func NewReconItem(id int64, batchID string, dc enums.DC, amount vo.Money, providerRef string) *ReconItem {
	return &ReconItem{
		id: id, batchID: batchID,
		dc: dc, amount: amount, providerRef: providerRef,
		status: enums.ReconUnmatched, createdAt: time.Now().UTC(),
	}
}

func (r *ReconItem) ID() int64                 { return r.id }
func (r *ReconItem) BatchID() string           { return r.batchID }
func (r *ReconItem) DC() enums.DC              { return r.dc }
func (r *ReconItem) Amount() vo.Money          { return r.amount }
func (r *ReconItem) ProviderRef() string       { return r.providerRef }
func (r *ReconItem) Status() enums.ReconStatus { return r.status }
func (r *ReconItem) PaymentID() *string        { return r.paymentID }

func (r *ReconItem) Match(paymentID, matchedBy string) {
	now := time.Now().UTC()
	r.paymentID = &paymentID
	r.status = enums.ReconMatched
	r.matchedBy = &matchedBy
	r.matchedAt = &now
}

func (r *ReconItem) ForceMatch(paymentID, matchedBy, reason string) {
	r.Match(paymentID, matchedBy)
	r.status = enums.ReconForceMatched
	r.exceptionReason = reason
}

func (r *ReconItem) MarkException(reason string) {
	r.status = enums.ReconException
	r.exceptionReason = reason
}
