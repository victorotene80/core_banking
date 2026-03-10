package entities

import (
	"errors"
	"time"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
	 "github.com/victorotene80/core_banking/internal/domain/enums"

)

type SAR struct {
	id                  string
	sarRef              string
	customerID          string
	primaryAlertID      *string
	activityDescription string
	activityStart       time.Time
	activityEnd         *time.Time
	totalAmount         *vo.Money
	preparedBy          string // authentication.users.id
	approvedBy          *string
	submittedTo         string
	submissionRef       string
	submittedAt         *time.Time
	status              enums.SARStatus
	createdAt           time.Time
	updatedAt           time.Time
}

func NewSAR(id, sarRef, customerID, description string, activityStart time.Time, preparedBy string) *SAR {
	now := time.Now().UTC()
	return &SAR{
		id: id, sarRef: sarRef, customerID: customerID,
		activityDescription: description,
		activityStart:       activityStart, preparedBy: preparedBy,
		status: enums.SARDraft, createdAt: now, updatedAt: now,
	}
}

func (s *SAR) ID() string              { return s.id }
func (s *SAR) SARRef() string          { return s.sarRef }
func (s *SAR) CustomerID() string      { return s.customerID }
func (s *SAR) PreparedBy() string      { return s.preparedBy }
func (s *SAR) ApprovedBy() *string     { return s.approvedBy }
func (s *SAR) Status() enums.SARStatus       { return s.status }
func (s *SAR) SubmittedAt() *time.Time { return s.submittedAt }

func (s *SAR) Approve(approverID string) error {
	if s.status != enums.SARDraft {
		return errors.New("only draft SARs can be approved")
	}
	s.approvedBy = &approverID
	s.updatedAt = time.Now().UTC()
	return nil
}

func (s *SAR) Submit(submittedTo, ref string) error {
	if s.approvedBy == nil {
		return errors.New("SAR must be approved before submission")
	}
	now := time.Now().UTC()
	s.submittedTo = submittedTo
	s.submissionRef = ref
	s.submittedAt = &now
	s.status = enums.SARSubmitted
	s.updatedAt = now
	return nil
}
