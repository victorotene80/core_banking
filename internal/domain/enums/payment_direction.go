package enums

type PaymentDirection string

const (
	DirectionInbound  PaymentDirection = "inbound"
	DirectionOutbound PaymentDirection = "outbound"
)