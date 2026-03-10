package valueobjects

type RiskRating string

const (
	RiskLow        RiskRating = "low"
	RiskMedium     RiskRating = "medium"
	RiskHigh       RiskRating = "high"
	RiskPEP        RiskRating = "pep"
	RiskSanctioned RiskRating = "sanctioned"
)

func (r RiskRating) BlocksTransactions() bool { return r == RiskSanctioned }
