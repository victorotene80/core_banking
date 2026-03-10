package enums

type DocVerificationStatus string

const (
	DocPending  DocVerificationStatus = "pending"
	DocVerified DocVerificationStatus = "verified"
	DocFailed   DocVerificationStatus = "failed"
	DocExpired  DocVerificationStatus = "expired"
)