package command

type InitiateInternalTransfer struct {
	PaymentID      string
	CustomerID     string
	DebitWalletID  string
	CreditWalletID string
	AmountMinor    int64
	Currency       string
	Narration      string
	ChannelID      string
	DeviceID       string
	IPAddress      string
}
