package types

import (
	"github.com/victorotene80/core_banking/internal/domain/events"
)

const GoalOpenedEventName = "wallet.goal_opened"

type GoalOpenedPayload struct {
	WalletID     string
	GoalID       string
	GoalName     string
	TargetAmount float64
	Currency     string
}

func NewGoalOpenedEvent(
	walletID string,
	goalID string,
	goalName string,
	targetAmount float64,
	currency string,
) events.DomainEvent {
	return events.NewEvent(
		GoalOpenedEventName,
		walletID,
		GoalOpenedPayload{
			WalletID:     walletID,
			GoalID:       goalID,
			GoalName:     goalName,
			TargetAmount: targetAmount,
			Currency:     currency,
		},
		nil,
	)
}
