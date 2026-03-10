package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/enums"
	"github.com/victorotene80/core_banking/internal/domain/events"

	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CustomerCreated struct {
	CustomerNumber string
	PartyID        string
	Status         enums.CustomerStatus
	KYCTier        vo.KYCTier
	RiskRating     vo.RiskRating
	CreatedAt      time.Time
}

const CustomerCreatedEventName = "customer.created"

type CustomerCreatedPayload struct {
	CustomerID     string
	CustomerNumber string
	PartyID        string
	Status         string
	KYCTier        string
	RiskRating     string
	CreatedAt      time.Time
}

func NewCustomerCreatedEvent(
	customerID string,
	customerNumber string,
	partyID string,
	status string,
	kycTier string,
	riskRating string,
	createdAt time.Time,
) events.DomainEvent {
	return events.NewEvent(
		CustomerCreatedEventName,
		customerID,
		CustomerCreatedPayload{
			CustomerID:     customerID,
			CustomerNumber: customerNumber,
			PartyID:        partyID,
			Status:         status,
			KYCTier:        kycTier,
			RiskRating:     riskRating,
			CreatedAt:      createdAt,
		},
		nil,
	)
}
