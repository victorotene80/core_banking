package valueobjects

type SpendLimits struct {
	daily     *Money
	monthly   *Money
	singleTxn *Money
}

func NewSpendLimits(daily, monthly, singleTxn *Money) SpendLimits {
	return SpendLimits{daily: daily, monthly: monthly, singleTxn: singleTxn}
}

func (s SpendLimits) Daily() *Money     { return s.daily }
func (s SpendLimits) Monthly() *Money   { return s.monthly }
func (s SpendLimits) SingleTxn() *Money { return s.singleTxn }

func (s SpendLimits) ExceedsSingleTxn(amount Money) bool {
	return s.singleTxn != nil && amount.GreaterThan(*s.singleTxn)
}
