package command

import "time"

type CreateCustomerCommand struct {
	AuthUserID string
	Email      string
	FirstName  string
	LastName   string
	Phone      *string
	OccurredAt time.Time
}
