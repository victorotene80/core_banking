package entities

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ScheduledPayment struct {
	id             string
	name           string
	customerID     string
	debitWalletID  string
	creditWalletID *string
	beneficiaryID  *string
	currency       vo.CurrencyCode
	amount         vo.Money
	narration      string
	frequency      enums.Frequency
	startDate      time.Time
	endDate        *time.Time
	nextRunDate    time.Time
	maxRuns        *int
	runCount       int
	isActive       bool
	lastRunAt      *time.Time
	lastPaymentID  *string
	lastFailure    string
	createdAt      time.Time
	updatedAt      time.Time
}

func NewScheduledPayment(
	id, name, customerID, debitWalletID string,
	amount vo.Money,
	frequency enums.Frequency,
	startDate time.Time,
) *ScheduledPayment {
	now := time.Now().UTC()
	return &ScheduledPayment{
		id: id, name: name,
		customerID: customerID, debitWalletID: debitWalletID,
		amount: amount, frequency: frequency,
		startDate: startDate, nextRunDate: startDate,
		isActive: true, createdAt: now, updatedAt: now,
	}
}

func (s *ScheduledPayment) ID() string                 { return s.id }
func (s *ScheduledPayment) Name() string               { return s.name }
func (s *ScheduledPayment) CustomerID() string         { return s.customerID }
func (s *ScheduledPayment) DebitWalletID() string      { return s.debitWalletID }
func (s *ScheduledPayment) Amount() vo.Money           { return s.amount }
func (s *ScheduledPayment) Frequency() enums.Frequency { return s.frequency }
func (s *ScheduledPayment) NextRunDate() time.Time     { return s.nextRunDate }
func (s *ScheduledPayment) IsActive() bool             { return s.isActive }
func (s *ScheduledPayment) RunCount() int              { return s.runCount }

func (s *ScheduledPayment) RecordRun(paymentID string, next time.Time) {
	now := time.Now().UTC()
	s.runCount++
	s.lastRunAt = &now
	s.lastPaymentID = &paymentID
	s.nextRunDate = next
	s.updatedAt = now
}

func (s *ScheduledPayment) Pause()  { s.isActive = false; s.updatedAt = time.Now().UTC() }
func (s *ScheduledPayment) Resume() { s.isActive = true; s.updatedAt = time.Now().UTC() }
