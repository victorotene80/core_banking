package valueobjects

import (
	"fmt"

	"github.com/victorotene80/core_banking/internal/domain/enums"
)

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
	// Settlement assets
	GLNGNSettlement      GLCode = "1110"
	GLUSDSettlement      GLCode = "1120"
	GLPendingSettlements GLCode = "1210"

	// Customer wallet liabilities
	GLMainWalletBals  GLCode = "2110"
	GLSavingsGoalBals GLCode = "2120"
	GLGHSWalletBals   GLCode = "2130"

	// Suspense
	GLPaymentSuspense          GLCode = "2910"
	GLWebhookSuspense          GLCode = "2920"
	GLCrossBorderCorrespondent GLCode = "2940"

	// Fee and FX income
	GLTransferFees        GLCode = "4210"
	GLCardMaintenanceFees GLCode = "4220"
	GLEarlyBreakPenalties GLCode = "4230"
	GLIntlTransferFees    GLCode = "4240"
	GLFXSpreadIncome      GLCode = "4250"
)

type GLMetadata struct {
	Code        GLCode
	Parent      GLCode
	AccountType enums.GLAccountType
	IsLeaf      bool
	Name        string
}

var glRegistry = map[GLCode]GLMetadata{
	// Assets
	GLAssets: {
		Code:        GLAssets,
		AccountType: enums.GLAsset,
		IsLeaf:      false,
		Name:        "Assets",
	},
	GLCashAtPartnerBanks: {
		Code:        GLCashAtPartnerBanks,
		Parent:      GLAssets,
		AccountType: enums.GLAsset,
		IsLeaf:      false,
		Name:        "Cash at Partner Banks",
	},
	GLNGNSettlement: {
		Code:        GLNGNSettlement,
		Parent:      GLCashAtPartnerBanks,
		AccountType: enums.GLAsset,
		IsLeaf:      true,
		Name:        "NGN Settlement Account",
	},
	GLUSDSettlement: {
		Code:        GLUSDSettlement,
		Parent:      GLCashAtPartnerBanks,
		AccountType: enums.GLAsset,
		IsLeaf:      true,
		Name:        "USD Settlement Account",
	},
	GLReceivables: {
		Code:        GLReceivables,
		Parent:      GLAssets,
		AccountType: enums.GLAsset,
		IsLeaf:      false,
		Name:        "Receivables",
	},
	GLPendingSettlements: {
		Code:        GLPendingSettlements,
		Parent:      GLReceivables,
		AccountType: enums.GLAsset,
		IsLeaf:      true,
		Name:        "Pending Settlements",
	},

	// Liabilities
	GLLiabilities: {
		Code:        GLLiabilities,
		AccountType: enums.GLLiability,
		IsLeaf:      false,
		Name:        "Liabilities",
	},
	GLCustomerWalletBals: {
		Code:        GLCustomerWalletBals,
		Parent:      GLLiabilities,
		AccountType: enums.GLLiability,
		IsLeaf:      false,
		Name:        "Customer Wallet Balances",
	},
	GLMainWalletBals: {
		Code:        GLMainWalletBals,
		Parent:      GLCustomerWalletBals,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "Main Wallet Balances",
	},
	GLSavingsGoalBals: {
		Code:        GLSavingsGoalBals,
		Parent:      GLCustomerWalletBals,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "Savings Goal Balances",
	},
	GLGHSWalletBals: {
		Code:        GLGHSWalletBals,
		Parent:      GLCustomerWalletBals,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "GHS Customer Wallet Balances",
	},
	GLSuspense: {
		Code:        GLSuspense,
		Parent:      GLLiabilities,
		AccountType: enums.GLLiability,
		IsLeaf:      false,
		Name:        "Suspense",
	},
	GLPaymentSuspense: {
		Code:        GLPaymentSuspense,
		Parent:      GLSuspense,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "Payment Suspense",
	},
	GLWebhookSuspense: {
		Code:        GLWebhookSuspense,
		Parent:      GLSuspense,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "Webhook Suspense",
	},
	GLCrossBorderCorrespondent: {
		Code:        GLCrossBorderCorrespondent,
		Parent:      GLSuspense,
		AccountType: enums.GLLiability,
		IsLeaf:      true,
		Name:        "Cross-Border Correspondent Suspense",
	},

	// Equity
	GLEquity: {
		Code:        GLEquity,
		AccountType: enums.GLEquity,
		IsLeaf:      false,
		Name:        "Equity",
	},
	GLRetainedEarnings: {
		Code:        GLRetainedEarnings,
		Parent:      GLEquity,
		AccountType: enums.GLEquity,
		IsLeaf:      true,
		Name:        "Retained Earnings",
	},

	// Income
	GLIncome: {
		Code:        GLIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      false,
		Name:        "Income",
	},
	GLInterestIncome: {
		Code:        GLInterestIncome,
		Parent:      GLIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "Interest Income",
	},
	GLFeeIncome: {
		Code:        GLFeeIncome,
		Parent:      GLIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      false,
		Name:        "Fee Income",
	},
	GLTransferFees: {
		Code:        GLTransferFees,
		Parent:      GLFeeIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "Transfer Fees",
	},
	GLCardMaintenanceFees: {
		Code:        GLCardMaintenanceFees,
		Parent:      GLFeeIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "Card Maintenance Fees",
	},
	GLEarlyBreakPenalties: {
		Code:        GLEarlyBreakPenalties,
		Parent:      GLFeeIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "Early Break Penalties",
	},
	GLIntlTransferFees: {
		Code:        GLIntlTransferFees,
		Parent:      GLFeeIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "International Transfer Fees",
	},
	GLFXSpreadIncome: {
		Code:        GLFXSpreadIncome,
		Parent:      GLFeeIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "FX Spread Income",
	},
	GLCashbackRewardsRev: {
		Code:        GLCashbackRewardsRev,
		Parent:      GLIncome,
		AccountType: enums.GLIncome,
		IsLeaf:      true,
		Name:        "Cashback & Rewards Reversal",
	},

	// Expenses
	GLExpenses: {
		Code:        GLExpenses,
		AccountType: enums.GLExpense,
		IsLeaf:      false,
		Name:        "Expenses",
	},
	GLBaaSPartnerFees: {
		Code:        GLBaaSPartnerFees,
		Parent:      GLExpenses,
		AccountType: enums.GLExpense,
		IsLeaf:      true,
		Name:        "BaaS Partner Fees",
	},
	GLCardIssuerFees: {
		Code:        GLCardIssuerFees,
		Parent:      GLExpenses,
		AccountType: enums.GLExpense,
		IsLeaf:      true,
		Name:        "Card Issuer Fees",
	},
	GLCashbackRewards: {
		Code:        GLCashbackRewards,
		Parent:      GLExpenses,
		AccountType: enums.GLExpense,
		IsLeaf:      true,
		Name:        "Cashback & Rewards",
	},
	GLInterestExpense: {
		Code:        GLInterestExpense,
		Parent:      GLExpenses,
		AccountType: enums.GLExpense,
		IsLeaf:      true,
		Name:        "Interest Expense",
	},
}

func (g GLCode) String() string {
	return string(g)
}

func (g GLCode) Metadata() (GLMetadata, bool) {
	meta, ok := glRegistry[g]
	return meta, ok
}

func (g GLCode) MustMetadata() GLMetadata {
	meta, ok := g.Metadata()
	if !ok {
		panic(fmt.Sprintf("unregistered GL code: %s", g))
	}
	return meta
}

func (g GLCode) IsValid() bool {
	_, ok := glRegistry[g]
	return ok
}

func (g GLCode) Name() string {
	meta, ok := g.Metadata()
	if !ok {
		return ""
	}
	return meta.Name
}

func (g GLCode) Parent() GLCode {
	meta, ok := g.Metadata()
	if !ok {
		return ""
	}
	return meta.Parent
}

func (g GLCode) HasParent() bool {
	return g.Parent() != ""
}

func (g GLCode) IsPostable() bool {
	meta, ok := g.Metadata()
	if !ok {
		return false
	}
	return meta.IsLeaf
}

func (g GLCode) AccountType() enums.GLAccountType {
	meta, ok := g.Metadata()
	if !ok {
		return ""
	}
	return meta.AccountType
}

func (g GLCode) IsLeaf() bool {
	meta, ok := g.Metadata()
	if !ok {
		return false
	}
	return meta.IsLeaf
}

func (g GLCode) IsRoot() bool {
	if !g.IsValid() {
		return false
	}
	return g.Parent() == ""
}

func (g GLCode) Root() GLCode {
	if !g.IsValid() {
		return ""
	}

	cur := g
	for cur.HasParent() {
		cur = cur.Parent()
	}
	return cur
}

func (g GLCode) IsIncomeStatement() bool {
	if !g.IsValid() {
		return false
	}
	switch g.AccountType() {
	case enums.GLIncome, enums.GLExpense:
		return true
	default:
		return false
	}
}

func (g GLCode) IsBalanceSheet() bool {
	if !g.IsValid() {
		return false
	}
	switch g.AccountType() {
	case enums.GLAsset, enums.GLLiability, enums.GLEquity:
		return true
	default:
		return false
	}
}

func (g GLCode) IsDebitNormal() bool {
	if !g.IsValid() {
		return false
	}
	return g.AccountType().IsDebitNormal()
}

func (g GLCode) IsCreditNormal() bool {
	if !g.IsValid() {
		return false
	}
	return g.AccountType().IsCreditNormal()
}

func AllGLCodes() []GLCode {
	out := make([]GLCode, 0, len(glRegistry))
	for code := range glRegistry {
		out = append(out, code)
	}
	return out
}

func ValidateGLRegistry() error {
	for code, meta := range glRegistry {
		if code == "" {
			return fmt.Errorf("registry contains empty GL code")
		}
		if meta.Code == "" {
			return fmt.Errorf("registry entry for %s has empty metadata code", code)
		}
		if meta.Code != code {
			return fmt.Errorf("registry key/code mismatch: key=%s metadata=%s", code, meta.Code)
		}
		if meta.Name == "" {
			return fmt.Errorf("registry entry for %s has empty name", code)
		}
		if meta.AccountType == "" {
			return fmt.Errorf("registry entry for %s has empty account type", code)
		}
		if meta.Parent != "" {
			parentMeta, ok := glRegistry[meta.Parent]
			if !ok {
				return fmt.Errorf("registry entry for %s references unknown parent %s", code, meta.Parent)
			}
			if parentMeta.IsLeaf {
				return fmt.Errorf("registry entry for %s references leaf parent %s", code, meta.Parent)
			}
			if parentMeta.AccountType != meta.AccountType {
				return fmt.Errorf(
					"registry entry for %s has account type %s but parent %s has type %s",
					code, meta.AccountType, meta.Parent, parentMeta.AccountType,
				)
			}
		}
	}

	for _, root := range []GLCode{GLAssets, GLLiabilities, GLEquity, GLIncome, GLExpenses} {
		meta, ok := glRegistry[root]
		if !ok {
			return fmt.Errorf("missing root GL code %s", root)
		}
		if meta.Parent != "" {
			return fmt.Errorf("root GL code %s must not have a parent", root)
		}
		if meta.IsLeaf {
			return fmt.Errorf("root GL code %s cannot be leaf", root)
		}
	}

	return nil
}