package models

import (
	"database/sql"
	"time"
)

type NextOfKinModel struct {
	ID              string         `db:"id"`
	CustomerID      string         `db:"customer_id"`
	FullName        string         `db:"full_name"`
	Relationship    string         `db:"relationship"`
	Phone           sql.NullString `db:"phone"`
	Email           sql.NullString `db:"email"`            // citext, nullable
	PercentageShare float64        `db:"percentage_share"` // NUMERIC(5,2)
	CreatedAt       time.Time      `db:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at"`
}
