package valueobjects

type GLCode string

const (
	// Level 1 — summary roots
	GLAssets      GLCode = "1000"
	GLLiabilities GLCode = "2000"
	GLEquity      GLCode = "3000"
	GLIncome      GLCode = "4000"
	GLExpenses    GLCode = "5000"

	// Level 2 — summary groups
	GLCashAtPartnerBanks GLCode = "1100"
	GLReceivables        GLCode = "1200"
	GLCustomerWalletBals GLCode = "2100"
	GLSuspense           GLCode = "2900"
	GLRetainedEarnings   GLCode = "3100"
	GLInterestIncome     GLCode = "4100"
	GLFeeIncome          GLCode = "4200"
	GLCashbackRewardsRev GLCode = "4300"
	GLBaaSPartnerFees    GLCode = "5100"
	GLCardIssuerFees     GLCode = "5200"
	GLCashbackRewards    GLCode = "5300"
	GLInterestExpense    GLCode = "5400"

	// Level 3 — leaf accounts (postable)
	GLNGNSettlement       GLCode = "1110"
	GLUSDSettlement       GLCode = "1120"
	GLPendingSettlements  GLCode = "1210"
	GLMainWalletBals      GLCode = "2110"
	GLSavingsGoalBals     GLCode = "2120"
	GLPaymentSuspense     GLCode = "2910"
	GLWebhookSuspense     GLCode = "2920"
	GLTransferFees        GLCode = "4210"
	GLCardMaintenanceFees GLCode = "4220"
	GLEarlyBreakPenalties GLCode = "4230"
)

func (g GLCode) IsLeaf() bool {
	switch g {
	case GLNGNSettlement, GLUSDSettlement, GLPendingSettlements,
		GLMainWalletBals, GLSavingsGoalBals,
		GLPaymentSuspense, GLWebhookSuspense,
		GLRetainedEarnings, GLInterestIncome,
		GLTransferFees, GLCardMaintenanceFees, GLEarlyBreakPenalties,
		GLCashbackRewardsRev,
		GLBaaSPartnerFees, GLCardIssuerFees, GLCashbackRewards, GLInterestExpense:
		return true
	}
	return false
}

func (g GLCode) IsDebitNormal() bool {
	switch g {
	case GLAssets, GLCashAtPartnerBanks, GLNGNSettlement,
		GLUSDSettlement, GLReceivables, GLPendingSettlements,
		GLExpenses, GLBaaSPartnerFees, GLCardIssuerFees,
		GLCashbackRewards, GLInterestExpense:
		return true
	}
	return false
}

// Root returns the level-1 parent of this account — useful for P&L bucketing.
func (g GLCode) Root() GLCode {
	if len(g) == 0 {
		return ""
	}
	switch string(g)[0] {
	case '1':
		return GLAssets
	case '2':
		return GLLiabilities
	case '3':
		return GLEquity
	case '4':
		return GLIncome
	case '5':
		return GLExpenses
	}
	return ""
}

// IsIncomeStatement returns true for income and expense accounts.
func (g GLCode) IsIncomeStatement() bool {
	r := g.Root()
	return r == GLIncome || r == GLExpenses
}

// IsBalanceSheet returns true for asset, liability, and equity accounts.
func (g GLCode) IsBalanceSheet() bool {
	r := g.Root()
	return r == GLAssets || r == GLLiabilities || r == GLEquity
}

func (g GLCode) String() string { return string(g) }
