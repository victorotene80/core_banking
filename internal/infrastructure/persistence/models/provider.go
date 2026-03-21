package models

import (
	"database/sql"
	"time"
)

type ProviderModel struct {
	ID           string         `db:"id"`
	Code         string         `db:"code"`
	Name         string         `db:"name"`
	ProviderType string         `db:"provider_type"` // varchar(50): baas/card_issuer/kyc/fx
	BaseURL      sql.NullString `db:"base_url"`
	IsActive     bool           `db:"is_active"`
	Config       []byte         `db:"config"` // JSONB — unmarshal at call site
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}
