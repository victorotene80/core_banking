package enums

type GLAccountType string

const (
	GLAsset     GLAccountType = "asset"
	GLLiability GLAccountType = "liability"
	GLEquity    GLAccountType = "equity"
	GLIncome    GLAccountType = "income"
	GLExpense   GLAccountType = "expense"
)
