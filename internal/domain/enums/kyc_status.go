package enums

type KYCStatus string

const (
	KYCStatusPassed  KYCStatus = "passed"
	KYCStatusFailed  KYCStatus = "failed"
	KYCStatusPending KYCStatus = "pending"
)
