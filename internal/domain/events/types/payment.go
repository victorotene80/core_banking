package types

import (
	"time"

	"github.com/victorotene80/core_banking/internal/domain/events"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type PaymentStatusEvent struct {
	ID               string
	PaymentID        string
	OldStatus        *vo.PaymentStatus
	NewStatus        vo.PaymentStatus
	Reason           string
	ProviderResponse map[string]any
	ChangedBy        *string
	CreatedAt        time.Time
	CreatedBy        *string
}

const PaymentStatusEventName = "payment.status"

func NewPaymentStatusEvent(
	id string,
	paymentID string,
	old *vo.PaymentStatus,
	next vo.PaymentStatus,
	reason string,
	providerResponse map[string]any,
	changedBy, createdBy *string,
) events.DomainEvent {
	return events.NewEvent(
		PaymentStatusEventName,
		id,
		PaymentStatusEvent{
			ID:               id,
			PaymentID:        paymentID,
			OldStatus:        old,
			NewStatus:        next,
			Reason:           reason,
			ProviderResponse: providerResponse,
			ChangedBy:        changedBy,
			CreatedAt:        time.Now().UTC(),
			CreatedBy:        createdBy,
		},
		nil,
	)
}
