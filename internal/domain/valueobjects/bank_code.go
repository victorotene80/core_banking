package valueobjects

type BankCode string

func (b BankCode) String() string { return string(b) }
