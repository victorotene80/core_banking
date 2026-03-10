package response

type TransferResponseBody struct {
	Amount                   float64 `json:"amount"`
	Reference                string  `json:"reference"`
	Status                   string  `json:"status"`
	DateCreated              string  `json:"dateCreated"`
	TotalFee                 float64 `json:"totalFee"`
	SessionID                string  `json:"sessionId"`
	DestinationAccountName   string  `json:"destinationAccountName"`
	DestinationBankName      string  `json:"destinationBankName"`
	DestinationAccountNumber string  `json:"destinationAccountNumber"`
	DestinationBankCode      string  `json:"destinationBankCode"`
	Comment                  string  `json:"comment,omitempty"`
}

type InitiateTransferResponse struct {
	RequestSuccessful bool                 `json:"requestSuccessful"`
	ResponseMessage   string               `json:"responseMessage"`
	ResponseCode      string               `json:"responseCode"`
	ResponseBody      TransferResponseBody `json:"responseBody"`
}

type ValidateAccountResponseBody struct {
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
	BankCode      string `json:"bankCode"`
}

type ValidateAccountResponse struct {
	RequestSuccessful bool                        `json:"requestSuccessful"`
	ResponseMessage   string                      `json:"responseMessage"`
	ResponseCode      string                      `json:"responseCode"`
	ResponseBody      ValidateAccountResponseBody `json:"responseBody"`
}

type DisbursementWebhookPayload struct {
	EventType string `json:"eventType"`
	EventData struct {
		Amount                   float64 `json:"amount"`
		TransactionReference     string  `json:"transactionReference"`
		Fee                      float64 `json:"fee"`
		TransactionDescription   string  `json:"transactionDescription"`
		DestinationAccountNumber string  `json:"destinationAccountNumber"`
		SessionID                string  `json:"sessionId"`
		CreatedOn                string  `json:"createdOn"`
		DestinationAccountName   string  `json:"destinationAccountName"`
		Reference                string  `json:"reference"`
		DestinationBankCode      string  `json:"destinationBankCode"`
		CompletedOn              string  `json:"completedOn"`
		Narration                string  `json:"narration"`
		Currency                 string  `json:"currency"`
		DestinationBankName      string  `json:"destinationBankName"`
		Status                   string  `json:"status"`
	} `json:"eventData"`
}
