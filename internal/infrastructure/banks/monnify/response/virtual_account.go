package response

type ReservedAccountBank struct {
	BankCode      string `json:"bankCode"`
	BankName      string `json:"bankName"`
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
}

type CreateReservedAccountResponse struct {
	RequestSuccessful bool   `json:"requestSuccessful"`
	ResponseMessage   string `json:"responseMessage"`
	ResponseCode      string `json:"responseCode"`
	ResponseBody      struct {
		ContractCode     string                `json:"contractCode"`
		AccountReference string                `json:"accountReference"`
		AccountName      string                `json:"accountName"`
		CurrencyCode     string                `json:"currencyCode"`
		CustomerEmail    string                `json:"customerEmail"`
		CustomerName     string                `json:"customerName"`
		Accounts         []ReservedAccountBank `json:"accounts"`
	} `json:"responseBody"`
}