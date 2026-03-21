package enums

type DisbursementStatus string

const (
	DisbursementPending    DisbursementStatus = "pending"
	DisbursementProcessing DisbursementStatus = "processing"
	DisbursementSuccessful DisbursementStatus = "successful"
	DisbursementFailed     DisbursementStatus = "failed"
)
