package request

type InitiateTransferRequest struct {
	Amount                   float64 `json:"amount"`
	Reference                string  `json:"reference"`
	Narration                string  `json:"narration"`
	DestinationBankCode      string  `json:"destinationBankCode"`
	DestinationAccountNumber string  `json:"destinationAccountNumber"`
	DestinationAccountName   string  `json:"destinationAccountName"`
	Currency                 string  `json:"currency"`
	SourceAccountNumber      string  `json:"sourceAccountNumber"`
	Async                    bool    `json:"async"`
}

type ValidateAccountRequest struct {
	AccountNumber string `json:"accountNumber"`
	BankCode      string `json:"bankCode"`
}