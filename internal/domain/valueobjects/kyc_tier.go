package valueobjects

type KYCTier string

const (
	KYCTier0 KYCTier = "tier0" // No-KYC / pre-signup
	KYCTier1 KYCTier = "tier1" // BVN only              → ₦50k bal / ₦20k daily
	KYCTier2 KYCTier = "tier2" // BVN + ID doc          → ₦300k bal / ₦100k daily
	KYCTier3 KYCTier = "tier3" // BVN + ID + address    → unlimited
)

var kycOrder = map[KYCTier]int{KYCTier0: 0, KYCTier1: 1, KYCTier2: 2, KYCTier3: 3}

func (k KYCTier) AtLeast(min KYCTier) bool    { return kycOrder[k] >= kycOrder[min] }
func (k KYCTier) IsHigherThan(o KYCTier) bool { return kycOrder[k] > kycOrder[o] }
func (k KYCTier) String() string              { return string(k) }
