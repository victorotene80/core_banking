package enums

type SARStatus string

const (
	SARDraft     SARStatus = "draft"
	SARSubmitted SARStatus = "submitted"
	SARClosed    SARStatus = "closed"
)