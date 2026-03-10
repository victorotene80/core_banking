package enums

type DC string

const (
	Debit  DC = "debit"
	Credit DC = "credit"
)

func (d DC) Opposite() DC {
	if d == Debit {
		return Credit
	}
	return Debit
}