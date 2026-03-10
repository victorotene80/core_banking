package enums

type ProviderType string

const (
	ProviderTypeBaaS       ProviderType = "baas"
	ProviderTypeCardIssuer ProviderType = "card_issuer"
	ProviderTypeKYC        ProviderType = "kyc"
	ProviderTypeFX         ProviderType = "fx"
)
