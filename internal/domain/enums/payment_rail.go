package enums

type PaymentRail string

const (
	RailInternal     PaymentRail = "internal"
	RailNIP          PaymentRail = "nip"
	RailUSSD         PaymentRail = "ussd"
	RailCardNetwork  PaymentRail = "card_network"
	RailMobileMoney  PaymentRail = "mobile_money"
	RailBankTransfer PaymentRail = "bank_transfer"
	RailCash         PaymentRail = "cash"
)