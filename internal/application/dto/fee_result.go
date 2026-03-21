package dto


type FeeRuleDTO struct {
	IsPercentage   bool
	FlatAmountMinor int64
	PercentageRate float64
	MinimumFeeMinor int64
	MaximumFeeMinor *int64
	WaiveBelowMinor *int64
}
