package response

type CollectionWebhookPayload struct {
	EventType string `json:"eventType"`
	EventData struct {
		TransactionReference string  `json:"transactionReference"`
		PaymentReference     string  `json:"paymentReference"`
		AmountPaid           float64 `json:"amountPaid"`
		SettlementAmount     float64 `json:"settlementAmount"`
		PaidOn               string  `json:"paidOn"`
		PaymentDescription   string  `json:"paymentDescription"`
		PaymentStatus        string  `json:"paymentStatus"`
		Currency             string  `json:"currency"`
		PaymentMethod        string  `json:"paymentMethod"`
		Product              struct {
			Reference string `json:"reference"`
			Type      string `json:"type"`
		} `json:"product"`
		AccountDetails struct {
			AccountName   string `json:"accountName"`
			AccountNumber string `json:"accountNumber"`
			BankCode      string `json:"bankCode"`
			BankName      string `json:"bankName"`
		} `json:"accountDetails"`
	} `json:"eventData"`
}
