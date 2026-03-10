package enums

type AlertStatus string

const (
	AlertOpen        AlertStatus = "open"
	AlertUnderReview AlertStatus = "under_review"
	AlertEscalated   AlertStatus = "escalated"
	AlertClosed      AlertStatus = "closed"
	AlertSARFiled    AlertStatus = "sar_filed"
)