package enums

type CustomerStatus string

const (
	CustomerOnboarding CustomerStatus = "onboarding"
	CustomerActive     CustomerStatus = "active"
	CustomerSuspended  CustomerStatus = "suspended"
	CustomerClosed     CustomerStatus = "closed"
)

func (s CustomerStatus) IsTransactable() bool { return s == CustomerActive }