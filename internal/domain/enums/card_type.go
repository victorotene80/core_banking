package enums

type CardType string

const (
	CardDebit   CardType = "debit"
	CardPrepaid CardType = "prepaid"
	CardVirtual CardType = "virtual"
)
