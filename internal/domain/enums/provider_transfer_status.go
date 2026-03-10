package enums

type ProviderTransferStatus string

const (
	ProviderTransferPending  ProviderTransferStatus = "pending"
	ProviderTransferSuccess  ProviderTransferStatus = "success"
	ProviderTransferFailed   ProviderTransferStatus = "failed"
	ProviderTransferReversed ProviderTransferStatus = "reversed"
)
