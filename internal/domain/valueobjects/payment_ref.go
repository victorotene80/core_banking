package valueobjects

type PaymentRef string

func (p PaymentRef) String() string { return string(p) }
