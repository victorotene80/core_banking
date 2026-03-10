package valueobjects

type BalanceCaps struct {
	balT1, balT2, balT3          *Money // balance_cap_tier*
	dailyT1, dailyT2, dailyT3    *Money // daily_transfer_cap_tier*
	singleT1, singleT2, singleT3 *Money // max_single_txn_tier*
}

func NewBalanceCaps(
	balT1, balT2, balT3 *Money,
	dailyT1, dailyT2, dailyT3 *Money,
	singleT1, singleT2, singleT3 *Money,
) BalanceCaps {
	return BalanceCaps{
		balT1: balT1, balT2: balT2, balT3: balT3,
		dailyT1: dailyT1, dailyT2: dailyT2, dailyT3: dailyT3,
		singleT1: singleT1, singleT2: singleT2, singleT3: singleT3,
	}
}

func (b BalanceCaps) BalanceCapFor(tier KYCTier) *Money {
	switch tier {
	case KYCTier1:
		return b.balT1
	case KYCTier2:
		return b.balT2
	default:
		return b.balT3 // tier3 → nil = unlimited
	}
}

func (b BalanceCaps) DailyCapFor(tier KYCTier) *Money {
	switch tier {
	case KYCTier1:
		return b.dailyT1
	case KYCTier2:
		return b.dailyT2
	default:
		return b.dailyT3
	}
}

func (b BalanceCaps) SingleTxnCapFor(tier KYCTier) *Money {
	switch tier {
	case KYCTier1:
		return b.singleT1
	case KYCTier2:
		return b.singleT2
	default:
		return b.singleT3
	}
}
