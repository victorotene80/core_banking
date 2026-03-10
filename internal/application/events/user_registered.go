package events

import "time"

type UserRegistered struct {
    UserID      string     `json:"user_id"`
    Email       string     `json:"email"`
    FirstName   string     `json:"first_name"`
    LastName    string     `json:"last_name"`
    Phone       *string    `json:"phone"`
    OccurredAt  time.Time  `json:"occurred_at"`
}

type CustomerOnboarded struct {
    CustomerID   string    `json:"customer_id"`
    AuthUserID   string    `json:"auth_user_id"`
    WalletID     string    `json:"wallet_id"`
    WalletNumber string    `json:"wallet_number"`
    OccurredAt   time.Time `json:"occurred_at"`
}