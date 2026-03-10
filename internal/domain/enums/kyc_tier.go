package enums

type KYCTier string

const (
	KYCTier0 KYCTier = "tier0" // No-KYC / pre-signup
	KYCTier1 KYCTier = "tier1" // BVN only              → ₦50k bal / ₦20k daily
	KYCTier2 KYCTier = "tier2" // BVN + ID doc          → ₦300k bal / ₦100k daily
	KYCTier3 KYCTier = "tier3" // BVN + ID + address    → unlimited
)