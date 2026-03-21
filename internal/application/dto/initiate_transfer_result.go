package dto

type InitiateTransferResult struct {
	PaymentID   string `json:"paymentId"`
	PaymentRef  string `json:"paymentRef"`
	AmountMinor int64  `json:"amountMinor"`
	FeeMinor    int64  `json:"feeMinor"`
	Status      string `json:"status"`
}
