package entities

import (
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ScreeningRecord struct {
	id               string
	customerID       string
	screeningType    string // onboarding/periodic/name_change/trigger
	provider         string
	result           vo.ScreenResult
	matchedName      string
	matchedList      string
	matchScore       *float64
	reviewedBy       *string
	reviewedAt       *time.Time
	reviewNotes      string
	providerResponse map[string]any
	providerRef      string
	screenedAt       time.Time
	createdAt        time.Time
}

func NewScreeningRecord(id, customerID, screeningType, provider string, result vo.ScreenResult) *ScreeningRecord {
	now := time.Now().UTC()
	return &ScreeningRecord{
		id: id, customerID: customerID,
		screeningType: screeningType, provider: provider,
		result: result, screenedAt: now, createdAt: now,
	}
}

func (s *ScreeningRecord) ID() string              { return s.id }
func (s *ScreeningRecord) CustomerID() string      { return s.customerID }
func (s *ScreeningRecord) ScreeningType() string   { return s.screeningType }
func (s *ScreeningRecord) Result() vo.ScreenResult { return s.result }
func (s *ScreeningRecord) RequiresReview() bool    { return s.result.RequiresReview() }
func (s *ScreeningRecord) ReviewedAt() *time.Time  { return s.reviewedAt }
func(s *ScreeningRecord) MatchedList() string {return s.matchedList}
func(s *ScreeningRecord) MatchedName() string {return s.matchedName}


func (s *ScreeningRecord) SetMatch(name, list string, score float64) {
	s.matchedName = name
	s.matchedList = list
	s.matchScore = &score
}

func (s *ScreeningRecord) Review(reviewerID, notes string) {
	now := time.Now().UTC()
	s.reviewedBy = &reviewerID
	s.reviewedAt = &now
	s.reviewNotes = notes
}
