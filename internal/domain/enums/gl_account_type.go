package enums

type GLAccountType string

const (
	GLAsset     GLAccountType = "asset"
	GLLiability GLAccountType = "liability"
	GLEquity    GLAccountType = "equity"
	GLIncome    GLAccountType = "income"
	GLExpense   GLAccountType = "expense"
)

func (t GLAccountType) IsDebitNormal() bool {
	switch t {
	case GLAsset, GLExpense:
		return true
	default:
		return false
	}
}

func (t GLAccountType) IsCreditNormal() bool {
	return !t.IsDebitNormal()
}

func (t GLAccountType) IsBalanceSheet() bool {
	switch t {
	case GLAsset, GLLiability, GLEquity:
		return true
	default:
		return false
	}
}

func (t GLAccountType) IsIncomeStatement() bool {
	switch t {
	case GLIncome, GLExpense:
		return true
	default:
		return false
	}
}