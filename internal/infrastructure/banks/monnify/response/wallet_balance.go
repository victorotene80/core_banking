package response

type WalletBalanceResponse struct {
	RequestSuccessful bool   `json:"requestSuccessful"`
	ResponseMessage   string `json:"responseMessage"`
	ResponseCode      string `json:"responseCode"`
	ResponseBody      struct {
		AvailableBalance float64 `json:"availableBalance"`
		LedgerBalance    float64 `json:"ledgerBalance"`
		AccountNumber    string  `json:"accountNumber"`
		AccountName      string  `json:"accountName"`
		CurrencyCode     string  `json:"currencyCode"`
	} `json:"responseBody"`
}
