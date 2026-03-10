package valueobjects

type TxnRef string

func (t TxnRef) String() string { return string(t) }