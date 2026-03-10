package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ReconBatch struct {
	id             string
	channelID      *string
	providerID     *string
	statementDate  time.Time
	reference      string
	totalCredits   vo.Money
	totalDebits    vo.Money
	matchedCount   int
	unmatchedCount int
	createdAt      time.Time
}

func NewReconBatch(id, reference string, date time.Time, credits, debits vo.Money) *ReconBatch {
	return &ReconBatch{
		id: id, reference: reference,
		statementDate: date,
		totalCredits:  credits, totalDebits: debits,
		createdAt: time.Now().UTC(),
	}
}

func (r *ReconBatch) ID() string               { return r.id }
func (r *ReconBatch) Reference() string        { return r.reference }
func (r *ReconBatch) StatementDate() time.Time { return r.statementDate }
func (r *ReconBatch) TotalCredits() vo.Money   { return r.totalCredits }
func (r *ReconBatch) TotalDebits() vo.Money    { return r.totalDebits }
func (r *ReconBatch) MatchedCount() int        { return r.matchedCount }
func (r *ReconBatch) UnmatchedCount() int      { return r.unmatchedCount }
