package enums

type RebalanceStatus string

const (
	RebalancePendingApproval RebalanceStatus = "pending_approval"
	RebalanceApproved        RebalanceStatus = "approved"
	RebalanceProcessing      RebalanceStatus = "processing"
	RebalanceCompleted       RebalanceStatus = "completed"
	RebalanceFailed          RebalanceStatus = "failed"
	RebalanceCancelled       RebalanceStatus = "cancelled"
)
