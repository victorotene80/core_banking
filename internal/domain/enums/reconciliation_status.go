package enums

type ReconStatus string

const (
	ReconUnmatched    ReconStatus = "unmatched"
	ReconMatched      ReconStatus = "matched"
	ReconForceMatched ReconStatus = "force_matched"
	ReconException    ReconStatus = "exception"
)